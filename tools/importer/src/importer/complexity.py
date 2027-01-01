"""Derives upper bounds for the time and memory of a reference solution, or refuses.

The analysis walks the syntax tree and tracks how often each statement can run and how large each value can be. It
knows the common ways in which a loop or recursion ends. Anything else raises Unknown, and the importer drops the
problem, because a guessed complexity would teach something wrong.
"""

import ast
import re
from dataclasses import dataclass, field

from .cost import ONE, Cost, sym


class Unknown(Exception):
    """The bound can't be derived. The message says what the analysis doesn't understand."""


@dataclass(frozen=True)
class Shape:
    """What is known about a value. ``size`` is the bound of a number or the length of a container."""

    kind: str  # num, seq, node or any
    size: Cost | None = None
    item: "Shape | None" = None
    key: "Shape | None" = None
    hashed: bool = False
    parts: tuple = ()


MAX_STEPS = 20_000

NUM = Shape("num", ONE)
BIG = Shape("num", None)
ANY = Shape("any")


def seq(size: Cost | None, item: Shape = ANY, hashed: bool = False, key: Shape | None = None) -> Shape:
    """A container of the given length."""
    return Shape("seq", size, item, key, hashed)


def join(a: Shape | None, b: Shape | None) -> Shape:
    """The shape that covers both."""
    if a is None or a == b:
        return b or ANY
    if b is None:
        return a
    if a.kind == "any" or b.kind == "any":
        return b if a.kind == "any" else a
    if a.kind != b.kind:
        return a if a.kind in ("seq", "node") else b
    size = None if a.size is None or b.size is None else a.size + b.size
    if a.kind != "seq":
        return Shape(a.kind, size)
    parts = tuple(join(x, y) for x, y in zip(a.parts, b.parts, strict=True)) if len(a.parts) == len(b.parts) else ()
    item = join(a.item, b.item) if a.item or b.item else ANY
    return Shape("seq", size, item, join(a.key, b.key) if a.key or b.key else None, a.hashed or b.hashed, parts)


def _cut(shape: Shape | None, depth: int = 5) -> Shape | None:
    """Limits the nesting, because a loop such as ``x = [x]`` would never end."""
    if shape is None or shape.kind != "seq":
        return shape
    if depth == 0:
        return ANY
    parts = tuple(_cut(p, depth - 1) for p in shape.parts)
    return Shape("seq", shape.size, _cut(shape.item, depth - 1), _cut(shape.key, depth - 1), shape.hashed, parts)


@dataclass
class Result:
    """The bounds, the meaning of their symbols and what the analysis saw on the way."""

    time: str
    space: str
    where: str
    features: set[str] = field(default_factory=set)
    degree: float = 0


@dataclass
class _Function:
    node: ast.FunctionDef
    parent: "_Function | None"
    names: set[str]


_LINEAR = {"sum", "min", "max", "any", "all", "list", "set", "tuple", "dict", "enumerate", "zip", "reversed", "map",
           "filter", "frozenset"}  # fmt: skip


class _Analyzer:
    def __init__(self, tree: ast.Module, main: ast.FunctionDef, shapes: dict[str, Shape], degrees: dict):
        self.main = main
        self.steps = 0
        self.time = ONE
        self.memory: dict[object, Cost] = {}
        self.env: dict[tuple[int, str], Shape] = {}
        self.born: dict[tuple[int, str], Cost] = {}
        self.pushed: dict[tuple[int, str], Cost] = {}
        self.renewed: dict[tuple[int, str], Cost] = {}
        self.degrees = degrees
        self.features: set[str] = set()
        self.functions: dict[str, _Function] = {}
        self.stack: list[str] = []
        self.entered: list[Cost] = []
        self.outside: list[Cost] = []
        self.worklists: list[str] = []
        self.fewer: dict[int, Cost] = {}
        self.returns: dict[str, Shape] = {}
        self.changed = False
        self.globals = {
            t.id for s in tree.body if isinstance(s, ast.Assign) for t in s.targets if isinstance(t, ast.Name)
        }
        for s in tree.body:
            if isinstance(s, ast.FunctionDef):
                self.define(s, None)
        self.current = self.functions[main.name]
        self.parameters = shapes
        self.constants = [s for s in tree.body if isinstance(s, ast.Assign)]

    def define(self, node: ast.FunctionDef, parent):
        names = {a.arg for a in node.args.args}
        outer = {n for s in ast.walk(node) if isinstance(s, ast.Nonlocal) for n in s.names}
        for n in _own_nodes(node):
            if isinstance(n, ast.Name) and isinstance(n.ctx, ast.Store):
                names.add(n.id)
        function = _Function(node, parent, names - outer)
        if node.name in self.functions and self.functions[node.name].node is not node:
            raise Unknown("two functions with one name")
        self.functions[node.name] = function
        for n in _own_nodes(node):
            if isinstance(n, ast.FunctionDef):
                self.define(n, function)

    # Variables

    def slot(self, name: str) -> tuple[int, str]:
        f = self.current
        while f is not None:
            if name in f.names:
                return id(f.node), name
            f = f.parent
        return 0, name

    def get(self, name: str) -> Shape:
        return self.env.get(self.slot(name), ANY)

    def put(self, name: str, shape: Shape):
        slot = self.slot(name)
        old = self.env.get(slot)
        new = _cut(join(old, shape))
        if new != old:
            self.env[slot] = new
            self.changed = True

    def grow(self, name: str, times: Cost, item: Shape = ANY, key: Shape | None = None):
        old = self.get(name)
        hashed = old.hashed
        slot = self.slot(name)
        # A list that every repetition creates again only has the items of one repetition.
        size = _divide(times, self.renewed[slot]) if slot in self.renewed else times
        self.put(name, Shape("seq", size, item, key, hashed))
        self.pushed[slot] = self.pushed.get(slot, ONE) + times

    # Costs

    def times(self, count: Cost, each: Cost, whole: bool = False) -> Cost:
        """Multiplies, and uses that the neighbors of all nodes together are only the edges.

        A share, such as the neighbors of one node, stays in the bound until something repeats it for all nodes.
        ``whole`` replaces what is left by the total, which is the bound of one share.
        """
        self.steps += 1
        if self.steps > MAX_STEPS or len(count.monos) * len(each.monos) > 64:
            raise Unknown("too many steps")
        product = count * each
        for symbol, (outer, total) in self.degrees.items():
            if symbol not in product.symbols():
                continue
            monos = []
            for m in product.monos:
                powers = {s: (p, q) for s, p, q in m}
                if symbol not in powers or powers[symbol][0] <= 0:
                    # A logarithm of a degree is at most the logarithm of the total.
                    monos.append(
                        Cost([tuple((next(iter(total.symbols()), s) if s == symbol else s, p, q) for s, p, q in m)])
                    )
                    continue
                p, q = powers.pop(symbol)
                rest = Cost([tuple(sorted((s, *v) for s, v in powers.items()))])
                repeated = _divide_any(rest, outer)
                if repeated is not None:
                    rest = repeated * total
                # The squares of all shares together are only bounded by the square of the total.
                for _ in range(int(p) - (repeated is not None)):
                    rest = rest * (total if whole or repeated is not None else sym(symbol))
                if q:
                    rest = rest * total.log()
                monos.append(rest)
            product = sum(monos[1:], monos[0])
        return product

    def spend(self, count: Cost, each: Cost = ONE):
        self.time = self.time + self.times(count, each)

    def allocate(self, what, size: Cost):
        self.memory[what] = self.memory.get(what, ONE) + size

    def length(self, shape: Shape, why: str) -> Cost:
        if shape.kind == "seq" and shape.size is not None:
            return shape.size
        raise Unknown(why)

    # Expressions. Each returns the shape and spends the time of evaluating the expression ``m`` times.

    def expr(self, e: ast.expr | None, m: Cost) -> Shape:
        if e is None:
            return ANY
        handler = getattr(self, "_" + type(e).__name__.lower(), None)
        if handler is None:
            raise Unknown(f"{type(e).__name__} expression")
        return handler(e, m)

    def _constant(self, e, m):
        if isinstance(e.value, str):
            return seq(ONE, Shape("seq", ONE))
        if isinstance(e.value, (int, float)):
            return NUM
        return ANY

    def _joinedstr(self, e, m):
        size = ONE
        for v in e.values:
            if isinstance(v, ast.FormattedValue):
                shape = self.expr(v.value, m)
                if shape.kind == "seq":
                    size = size + self.length(shape, "text of unknown length")
        self.spend(m, size)
        return seq(size, seq(ONE))

    def _name(self, e, m):
        return self.get(e.id)

    def _container(self, items, m, hashed=False):
        shapes = [self.expr(x.value if isinstance(x, ast.Starred) else x, m) for x in items]
        size = ONE
        for x, s in zip(items, shapes, strict=True):
            if isinstance(x, ast.Starred):
                size = size + self.length(s, "unpacking")
                self.spend(m, size)
        item = ANY
        for x, s in zip(items, shapes, strict=True):
            item = join(item, (s.item or ANY) if isinstance(x, ast.Starred) else s)
        parts = () if any(isinstance(x, ast.Starred) for x in items) else tuple(shapes)
        return Shape("seq", size, item, None, hashed, parts if len(parts) <= 6 else ())

    def _list(self, e, m):
        return self._container(e.elts, m)

    _tuple = _list

    def _set(self, e, m):
        return self._container(e.elts, m, True)

    def _dict(self, e, m):
        if None in e.keys:
            raise Unknown("dictionary unpacking")
        key = item = ANY
        for k, v in zip(e.keys, e.values, strict=True):
            key, item = join(key, self.expr(k, m)), join(item, self.expr(v, m))
        return seq(ONE, item, True, key)

    def _unaryop(self, e, m):
        shape = self.expr(e.operand, m)
        return NUM if isinstance(e.op, ast.Not) else shape

    def _boolop(self, e, m):
        shape = ANY
        for v in e.values:
            shape = join(shape, self.expr(v, m))
        return shape

    def _ifexp(self, e, m):
        self.expr(e.test, m)
        return join(self.expr(e.body, m), self.expr(e.orelse, m))

    def _binop(self, e, m):
        a, b = self.expr(e.left, m), self.expr(e.right, m)
        if a.kind == "seq" or b.kind == "seq":
            if isinstance(e.op, ast.Mult):
                s, n = (a, b) if a.kind == "seq" else (b, a)
                if n.kind != "num" or n.size is None:
                    raise Unknown("repeats a list an unknown number of times")
                if not n.size.constant and not self.length(s, "unknown length").constant:
                    raise Unknown("repeats a text of a changing length")
                size = self.times(self.length(s, "unknown length"), n.size)
                self.spend(m, size)
                self.allocate(id(e), size)
                return Shape("seq", size, s.item, s.key, s.hashed)
            if isinstance(e.op, ast.Mod):
                return seq(ONE, seq(ONE))
            if isinstance(e.op, (ast.BitAnd, ast.Sub)) and a.kind == "seq":
                # The common items, or those that are only in the first set.
                self.spend(m, self.length(a, "unknown set"))
                self.allocate(id(e), self.length(a, "unknown set"))
                return Shape("seq", a.size, a.item, a.key, True)
            size = ONE
            for x in (a, b):
                size = size + self.length(x, "joins values of unknown length")
            self.spend(m, size)
            self.allocate(id(e), size)
            both = join(a, b)
            return Shape("seq", size, both.item, both.key, both.hashed)
        x, y = a.size if a.kind == "num" else None, b.size if b.kind == "num" else None
        op = e.op
        if isinstance(op, ast.Mod):
            return Shape("num", y if y is not None else x)
        if isinstance(op, (ast.FloorDiv, ast.Div, ast.Sub, ast.RShift)):
            return Shape("num", x)
        if isinstance(op, ast.BitAnd):
            return Shape("num", x if x is not None else y)
        if isinstance(op, ast.Pow) and isinstance(e.right, ast.Constant) and x is not None:
            if e.right.value == 0.5:
                return Shape("num", x.root())
            if e.right.value in (1, 2, 3):
                size = x
                for _ in range(e.right.value - 1):
                    size = size * x
                return Shape("num", size)
        if x is None or y is None:
            return BIG
        if isinstance(op, ast.Mult):
            return Shape("num", x * y)
        if isinstance(op, (ast.Add, ast.BitOr, ast.BitXor)):
            return Shape("num", x + y)
        if isinstance(op, (ast.LShift, ast.Pow)) and x.constant and len(y.monos) == 1 and y.degree() == 1:
            symbols = y.symbols()
            if len(symbols) == 1:
                return Shape("num", sym("2^" + next(iter(symbols)))) if isinstance(op, ast.LShift) else BIG
        return BIG

    def _compare(self, e, m):
        shapes = [self.expr(x, m) for x in (e.left, *e.comparators)]
        for op, left, right in zip(e.ops, shapes, shapes[1:], strict=False):
            if isinstance(op, (ast.In, ast.NotIn)):
                if right.kind != "seq":
                    raise Unknown("membership in an unknown value")
                if not right.hashed:
                    self.spend(m, self.length(right, "membership in a container of unknown length"))
            elif m.constant and left.kind == right.kind == "seq" and not left.parts and not right.parts:
                sizes = [s.size for s in (left, right) if s.size is not None]
                if any(s.constant for s in sizes):
                    continue
                if not sizes:
                    raise Unknown("compares values of unknown length")
                self.spend(m, sizes[0])
        return NUM

    def _attribute(self, e, m):
        base = self.expr(e.value, m)
        if base.kind == "node":
            return base if e.attr in ("left", "right", "next") else BIG
        if isinstance(e.value, ast.Name) and e.value.id == "sys":
            return BIG
        if isinstance(e.value, ast.Name) and e.value.id == "math" and e.attr in ("inf", "pi", "e"):
            return BIG
        if isinstance(e.value, ast.Name) and e.value.id == "string":
            return seq(ONE, seq(ONE))
        raise Unknown("attribute")

    def _subscript(self, e, m):
        base = self.expr(e.value, m)
        if isinstance(e.slice, ast.Slice):
            bounds = [self.expr(x, m) for x in (e.slice.lower, e.slice.upper) if x is not None]
            size = self.length(base, "slice of an unknown value")
            if e.slice.lower is None and e.slice.upper is not None and bounds[0].kind == "num" and bounds[0].size:
                size = bounds[0].size if bounds[0].size.constant and not _negative(e.slice.upper) else size
            if (
                e.slice.lower is not None
                and isinstance(e.slice.upper, ast.BinOp)
                and isinstance(e.slice.upper.op, ast.Add)
            ):
                # nums[i:i + k] has k items.
                width = e.slice.upper.right
                if ast.dump(e.slice.upper.left) == ast.dump(e.slice.lower) and isinstance(
                    width, (ast.Name, ast.Constant)
                ):
                    known = self.expr(width, ONE)
                    if known.kind == "num" and known.size is not None:
                        size = known.size
            self.spend(m, size)
            self.allocate(id(e), size)
            return Shape("seq", size, base.item, None, False)
        self.expr(e.slice, m)
        if base.kind != "seq":
            return ANY
        if base.parts and isinstance(e.slice, ast.Constant) and isinstance(e.slice.value, int):
            if -len(base.parts) <= e.slice.value < len(base.parts):
                return base.parts[e.slice.value]
        return base.item or ANY

    def _lambda(self, e, m):
        raise Unknown("lambda outside of a sort key")

    def _comprehension(self, e, m, elements, hashed):
        inner = m
        size = ONE
        for g in e.generators:
            n = self.iterate(g.iter, g.target, inner)
            inner, size = self.times(inner, n), self.times(size, n)
            for test in g.ifs:
                self.expr(test, inner)
        shapes = [self.expr(x, inner) for x in elements]
        self.spend(inner)
        self.allocate(id(e), size)
        return seq(size, shapes[-1], hashed, shapes[0] if len(shapes) > 1 else None)

    def _listcomp(self, e, m):
        out = self._comprehension(e, m, [e.elt], False)
        if not _is_view(e.elt) and not isinstance(e.elt, (ast.Subscript, ast.Attribute)):
            self.allocate(id(e), self.total(out))
        return out

    def _generatorexp(self, e, m):
        return self._comprehension(e, m, [e.elt], False)

    def _setcomp(self, e, m):
        return self._comprehension(e, m, [e.elt], True)

    def _dictcomp(self, e, m):
        return self._comprehension(e, m, [e.key, e.value], True)

    # Calls

    def _call(self, e, m):
        if isinstance(e.func, ast.Attribute):
            return self._method(e, m)
        if not isinstance(e.func, ast.Name):
            raise Unknown("indirect call")
        name = e.func.id
        if name in self.functions:
            return self.enter(name, [self.expr(a, m) for a in e.args], e, m)
        return self.builtin(name, e, m)

    def builtin(self, name, e, m):
        for k in e.keywords:
            if k.arg == "key":
                continue
            self.expr(k.value, m)
        args = [
            self.expr(a.value if isinstance(a, ast.Starred) else a, m) for a in e.args if not isinstance(a, ast.Lambda)
        ]
        first = args[0] if args else ANY
        self.spend(m)
        if name == "len":
            return Shape("num", first.size if first.kind == "seq" else None)
        if name == "range":
            if len(e.args) == 3 and _names(e.args[2]) and not _negative(e.args[2]):
                raise Unknown("range with a variable step")
            sizes = [a.size for a in (args[:1] if len(args) == 1 else args[:2])]
            if any(s is None for s in sizes):
                raise Unknown("range over an unknown number")
            size = sum(sizes[1:], sizes[0])
            return seq(size, Shape("num", size))
        if name in ("sorted", "nlargest", "nsmallest"):
            return self.sort(args[-1] if name != "sorted" else first, e, m)
        if name in ("min", "max") and len(e.args) > 1 and not any(isinstance(a, ast.Starred) for a in e.args):
            sizes = [a.size for a in args if a.kind == "num" and a.size is not None]
            if first.kind == "seq":
                return first
            if name == "min" and sizes:
                return Shape(
                    "num", min(sizes, key=lambda c: (c.degree(), str(c.show({s: s for s in c.symbols()}, []))))
                )
            return Shape("num", sum(sizes[1:], sizes[0])) if len(sizes) == len(args) and sizes else BIG
        if name in _LINEAR or name in ("Counter", "deque", "heapify", "OrderedDict"):
            if not args:
                return seq(ONE, ANY, name in ("set", "dict", "Counter", "OrderedDict"))
            return self.linear(name, args, e, m)
        if name == "defaultdict":
            kind = getattr(e.args[0], "id", None) if e.args else None
            if e.args and isinstance(e.args[0], ast.Lambda):
                return seq(ONE, ANY, True)
            item = {"list": seq(ONE), "set": seq(ONE, ANY, True), "deque": seq(ONE), "dict": seq(ONE, ANY, True)}
            return seq(ONE, item.get(kind, BIG), True)
        if name in ("abs", "round", "ceil", "floor"):
            return first if first.kind == "num" else BIG
        if name in ("isqrt", "sqrt"):
            return Shape("num", first.size.root() if first.size else None)
        if name == "int":
            if first.kind == "seq":
                self.spend(m, self.length(first, "number of unknown length"))
                return BIG
            return first if first.kind == "num" else BIG
        if name in ("float", "ord", "bool", "divmod"):
            return NUM if name in ("ord", "bool") else seq(ONE, first, parts=()) if name == "divmod" else BIG
        if name == "chr":
            return seq(ONE, seq(ONE))
        if name in ("str", "bin", "repr", "hex"):
            if first.kind == "seq":
                size = self.length(first, "text of unknown length")
            elif first.kind == "num" and first.size is not None:
                size = first.size.log()
            else:
                size = ONE
            self.spend(m, size)
            return seq(size, seq(ONE))
        if name in ("gcd", "lcm"):
            sizes = [a.size for a in args if a.size is not None]
            self.features.add("gcd")
            self.spend(m, sizes[0].log() if sizes else sym("value").log())
            return first
        if name == "pow":
            if len(args) > 1 and args[1].size is not None:
                self.spend(m, args[1].size.log())
                return BIG
            raise Unknown("power of an unknown number")
        if name in ("heappush", "heappop", "heappushpop", "heapreplace"):
            return self.heap(name, e, args, m)
        if name in ("bisect_left", "bisect_right", "bisect", "insort", "insort_left", "insort_right"):
            size = self.length(first, "search in an unknown list")
            self.features.add("bisect")
            self.spend(m, size if name.startswith("insort") else size.log())
            if name.startswith("insort") and isinstance(e.args[0], ast.Name):
                self.grow(e.args[0].id, m, args[1])
            return Shape("num", size)
        if name in ("isinstance", "callable"):
            return NUM
        if name in ("factorial", "comb", "perm") and args and first.size is not None:
            self.spend(m, first.size)
            return BIG
        if name in ("permutations", "product", "combinations", "combinations_with_replacement"):
            raise Unknown("itertools")
        if name == "deepcopy":
            size = self.total(first)
            self.spend(m, size)
            self.allocate(id(e), size)
            return first
        raise Unknown(f"call to {name}")

    def sort(self, shape, e, m):
        size = self.length(shape, "sorts an unknown value")
        for k in e.keywords:
            if k.arg == "key":
                self.key(k.value, shape.item or ANY, self.times(m, size))
        self.spend(m, size * size.log())
        self.allocate(id(e), size)
        if not size.constant:
            self.features.add("sort")
        return Shape("seq", size, shape.item if not shape.hashed or shape.key is None else shape.key)

    def key(self, e, item, m):
        if isinstance(e, ast.Lambda):
            name = e.args.args[0].arg
            old, names = self.env.get((id(self.current.node), name)), self.current.names
            added = name not in names
            if added:
                names.add(name)
            self.env[(id(self.current.node), name)] = item
            self.expr(e.body, m)
            if added:
                names.discard(name)
            if old is None:
                self.env.pop((id(self.current.node), name), None)
            else:
                self.env[(id(self.current.node), name)] = old
        elif not (isinstance(e, ast.Name) and e.id in ("len", "abs", "int", "str")) and not isinstance(
            e, (ast.Attribute, ast.Call)
        ):
            raise Unknown("sort key")

    def linear(self, name, args, e, m):
        for k in e.keywords:
            if k.arg == "key":
                self.key(
                    k.value, args[0].item or ANY if args else ANY, self.times(m, self.length(args[0], "unknown value"))
                )
        if name in ("map", "filter"):
            shape = args[-1]
            size = self.length(shape, "map over an unknown value")
            function = getattr(e.args[0], "id", "")
            if isinstance(e.args[0], ast.Lambda):
                raise Unknown("map with a lambda")
            if function in self.functions:
                raise Unknown("map with a function")
            self.spend(m, size)
            return seq(size, NUM if function in ("int", "ord", "len") else seq(ONE, seq(ONE)))
        if name == "enumerate":
            size = self.length(args[0], "enumerates an unknown value")
            return Shape("seq", size, Shape("seq", ONE, ANY, parts=(Shape("num", size), args[0].item or ANY)))
        if name == "zip":
            if any(isinstance(a, ast.Starred) for a in e.args):
                raise Unknown("zip with unpacking")
            size = self.length(args[0], "zips an unknown value")
            return Shape("seq", size, Shape("seq", ONE, ANY, parts=tuple(a.item or ANY for a in args)))
        shape = args[0]
        size = self.length(shape, f"{name} of an unknown value")
        self.spend(m, size)
        if name in ("any", "all"):
            return NUM
        if name == "sum":
            item = shape.item or ANY
            return Shape("num", self.times(size, item.size) if item.kind == "num" and item.size is not None else None)
        if name in ("min", "max"):
            item = shape.item or ANY
            if item.size is not None and item.kind in ("num", "seq"):
                # The largest share can be everything, and nothing says how often it is used.
                item = Shape(item.kind, self.times(item.size, ONE, True), item.item, item.key, item.hashed, item.parts)
            return item
        if name != "reversed":
            self.allocate(id(e), size)
        if name in ("list", "tuple") and shape.hashed and shape.key is None:
            self.features.add("set-order")
        item = shape.key if shape.key is not None and name not in ("Counter", "dict", "OrderedDict") else shape.item
        if name == "Counter":
            # The counts of all keys together are the number of items.
            symbol = f"part of {ast.dump(e)[:60]}{e.lineno}"
            self.degrees.setdefault(symbol, (size, size))
            return seq(size, Shape("num", size if size.constant else sym(symbol)), True, shape.item)
        if name == "dict":
            return seq(size, ANY if shape.key is None else shape.item, True, shape.key)
        return Shape("seq", size, item, None, name in ("set", "frozenset"))

    def heap(self, name, e, args, m):
        target = e.args[0]
        if not isinstance(target, ast.Name):
            raise Unknown("heap that isn't a variable")
        self.features.add("heap")
        if name != "heappop":
            self.grow(target.id, m, args[1])
        shape = self.get(target.id)
        self.spend(m, self.length(shape, "heap of unknown size").log())
        return self.popped(target.id, shape.item or ANY)

    def popped(self, name, item: Shape) -> Shape:
        """Forgets the length of texts and lists that a work list hands from one step to the next.

        A path that every step extends by one looks constant to an analysis without an order of statements.
        """
        if name not in self.worklists:
            return item
        if item.parts:
            parts = tuple(Shape("seq", None, p.item) if p.kind == "seq" else p for p in item.parts)
            return Shape("seq", item.size, ANY, parts=parts)
        return Shape("seq", None, item.item) if item.kind == "seq" else item

    def _method(self, e, m):
        attr, owner = e.func.attr, e.func.value
        if isinstance(owner, ast.Name) and owner.id in ("math", "heapq", "bisect", "collections", "copy", "functools"):
            return self.builtin(attr, e, m)
        if isinstance(owner, ast.Name) and owner.id in ("itertools", "operator", "string"):
            raise Unknown("itertools")
        base = self.expr(owner, m)
        args = [self.expr(a, m) for a in e.args if not isinstance(a, ast.Lambda)]
        first = args[0] if args else ANY
        name = owner.id if isinstance(owner, ast.Name) else None
        self.spend(m)
        if attr in ("append", "appendleft", "add"):
            if name:
                self.grow(name, m, first)
            else:
                self.nested_growth(owner, m, first)
            return ANY
        if attr in ("extend", "update"):
            size = self.length(first, "extends with an unknown value")
            total = self.times(m, size)
            self.spend(total)
            if name:
                self.grow(name, total, first.item or ANY, first.key)
            else:
                self.nested_growth(owner, total, first.item or ANY)
            return ANY
        if attr in ("pop", "popleft", "popitem"):
            if attr == "pop" and args and not base.hashed and not _is_minus_one(e.args[0]):
                self.spend(m, self.length(base, "pop from an unknown list"))
            if attr == "popitem":
                return Shape("seq", ONE, ANY, parts=(base.key or ANY, base.item or ANY))
            return self.popped(name, base.item or ANY)
        if attr in ("remove", "insert", "index", "count", "reverse", "copy", "discard", "clear", "rotate"):
            if attr in ("discard", "clear") or (attr == "remove" and base.hashed):
                return ANY
            size = self.length(base, "unknown value")
            self.spend(m, size)
            if attr == "insert" and name:
                self.grow(name, m, args[-1])
            if attr == "copy":
                self.allocate(id(e), size)
                return base
            return Shape("num", size)
        if attr == "sort":
            self.sort(base, e, m)
            return ANY
        if attr == "get":
            return join(base.item, args[1] if len(args) > 1 else ANY)
        if attr == "setdefault":
            if name:
                self.grow(name, m, args[1] if len(args) > 1 else ANY, first)
            return base.item or ANY
        if attr in ("keys", "values", "items"):
            size = self.length(base, "unknown map")
            key, item = base.key or ANY, base.item or ANY
            shapes = {"keys": key, "values": item, "items": Shape("seq", ONE, ANY, parts=(key, item))}
            return Shape("seq", size, shapes[attr], None, attr != "values")
        if attr == "most_common":
            self.sort(base, e, m)
            pair = Shape("seq", ONE, ANY, parts=(base.key or ANY, base.item or ANY))
            return Shape("seq", base.size, pair)
        if attr in ("union", "intersection", "difference", "issubset", "issuperset", "symmetric_difference"):
            size = self.length(base, "unknown set")
            own = size
            for a in args:
                size = size + self.length(a, "unknown set")
            self.spend(m, size)
            if attr in ("intersection", "difference"):
                size = own
            return NUM if attr.startswith("iss") else Shape("seq", size, base.item, None, True)
        if attr == "join":
            size = self.length(first, "joins an unknown value")
            if first.item and first.item.kind == "seq" and first.item.size is not None:
                size = self.times(size, first.item.size)
            self.spend(m, size)
            self.allocate(id(e), size)
            return seq(size, seq(ONE))
        if attr in ("lower", "upper", "strip", "lstrip", "rstrip", "replace", "split", "title", "capitalize", "swapcase",
                    "splitlines", "zfill", "ljust", "rjust", "center", "translate"):  # fmt: skip
            size = self.length(base, "unknown text")
            self.spend(m, size)
            if attr in ("split", "splitlines"):
                self.allocate(id(e), size)
                # The words together are as long as the text.
                symbol = f"part of {ast.dump(e)[:40]}{e.lineno}"
                self.degrees.setdefault(symbol, (size, size))
                return seq(size, seq(sym(symbol), seq(ONE)))
            return seq(size, seq(ONE))
        if attr in ("isalpha", "isdigit", "isalnum", "isspace", "isupper", "islower", "startswith", "endswith", "find",
                    "rfind", "isnumeric", "isdecimal", "format"):  # fmt: skip
            self.spend(m, self.length(base, "unknown text"))
            return seq(ONE, seq(ONE)) if attr == "format" else Shape("num", base.size)
        raise Unknown(f"method {attr}")

    def nested_growth(self, owner, m, item):
        """Handles ``graph[u].append(v)``, where all inner lists together grow by ``m``."""
        if isinstance(owner, ast.Call) and isinstance(owner.func, ast.Attribute) and owner.func.attr == "setdefault":
            root = owner.func.value
        elif isinstance(owner, ast.Subscript):
            root = owner.value
        else:
            raise Unknown("adds to an unknown container")
        if not isinstance(root, ast.Name):
            raise Unknown("adds to an unknown container")
        slot = self.slot(root.id)
        symbol = f"degree of {root.id}{slot[0]}"
        shape = self.get(root.id)
        outer = shape.size if shape.size is not None and not shape.size.constant else m
        _, total = self.degrees.get(symbol, (outer, ONE))
        if self.degrees.get(symbol) != (outer, total + m):
            self.degrees[symbol] = (outer, total + m)
            self.changed = True
        old = shape.item or ANY
        self.put(
            root.id, Shape("seq", outer, Shape("seq", sym(symbol), item, None, old.hashed), shape.key, shape.hashed)
        )

    # Loops

    def iterate(self, iterable, target, m) -> Cost:
        shape = self.expr(iterable, m)
        n = self.length(shape, "loop over an unknown value")
        if shape.hashed and shape.key is None:
            self.features.add("set-order")
        item = shape.key if shape.key is not None else shape.item
        self.bind(target, item or ANY)
        return n

    def bind(self, target, shape: Shape):
        if isinstance(target, ast.Name):
            self.put(target.id, shape)
        elif isinstance(target, (ast.Tuple, ast.List)):
            for i, t in enumerate(target.elts):
                t = t.value if isinstance(t, ast.Starred) else t
                known = shape.parts and len(shape.parts) == len(target.elts)
                self.bind(t, shape.parts[i] if known else (shape.item or ANY) if shape.kind == "seq" else ANY)

    def block(self, statements, m):
        for s in statements:
            handler = getattr(self, "_s_" + type(s).__name__.lower(), None)
            if handler is None:
                raise Unknown(f"{type(s).__name__} statement")
            m = self.fewer.get(id(s), m)
            self.spend(m)
            handler(s, m)

    def _s_expr(self, s, m):
        if not isinstance(s.value, ast.Constant):
            self.expr(s.value, m)

    def _s_pass(self, s, m):
        pass

    _s_break = _s_continue = _s_functiondef = _s_nonlocal = _s_import = _s_importfrom = _s_pass

    def _s_return(self, s, m):
        # A return ends the call, so it runs once per call, even inside a loop.
        shape = self.expr(s.value, self.entered[-1]) if s.value is not None else ANY
        name = self.current.node.name
        self.returns[name] = join(self.returns.get(name), shape)

    def _s_assert(self, s, m):
        self.expr(s.test, m)

    def _s_raise(self, s, m):
        # The importer only keeps problems whose statement and tests have no errors, so this never runs.
        pass

    def _s_delete(self, s, m):
        for t in s.targets:
            if not isinstance(t, ast.Subscript):
                continue
            base = self.expr(t.value, m)
            if not base.hashed and not _is_minus_one(t.slice):
                self.spend(m, self.length(base, "deletes from an unknown value"))

    def _s_annassign(self, s, m):
        if s.value is not None:
            self.assign(s.target, s.value, self.expr(s.value, m), m)

    def _s_assign(self, s, m):
        shape = self.expr(s.value, m)
        for t in s.targets:
            self.assign(t, s.value, shape, m)

    def assign(self, target, value, shape, m):
        if isinstance(target, ast.Name):
            slot = self.slot(target.id)
            self.born[slot] = self.born.get(slot, ONE) + m
            if _created_once(self.current.node, target):
                self.renewed[slot] = m
            self.store(target.id, value, shape, m)
            if shape.kind == "seq" and shape.size is not None and not _is_view(value):
                self.pushed[slot] = self.pushed.get(slot, ONE) + self.times(m, shape.size)
                self.allocate(slot, self.total(shape))
        elif isinstance(target, (ast.Tuple, ast.List)):
            if isinstance(value, ast.Tuple) and len(value.elts) == len(target.elts):
                for t, v, part in zip(target.elts, value.elts, shape.parts or [ANY] * len(value.elts), strict=True):
                    self.assign(t, v, part, m)
            else:
                self.bind(target, shape)
        elif isinstance(target, ast.Subscript):
            base = self.expr(target.value, m)
            index = self.expr(target.slice, m) if not isinstance(target.slice, ast.Slice) else None
            if index is None:
                self.spend(m, self.length(base, "slice of an unknown value"))
            root = target.value
            if index is None:
                shape = shape.item or ANY
            if isinstance(root, ast.Name) and base.hashed:
                self.grow(root.id, m, shape, index)
            elif isinstance(root, ast.Name):
                self.put(root.id, Shape("seq", base.size, shape, base.key, base.hashed))
            elif isinstance(root, ast.Subscript) and base.hashed:
                self.nested_growth(root, m, shape)
        elif isinstance(target, ast.Attribute):
            self.expr(target.value, m)
        else:
            raise Unknown("assignment")

    def store(self, name, value, shape, m):
        """Stores a new value. A number that depends on its own old value can grow in every repetition."""
        mentions = any(isinstance(n, ast.Name) and n.id == name for n in ast.walk(value))
        if shape.kind == "num" and mentions and not m.constant and isinstance(value, ast.BinOp):
            other = value.right if isinstance(value.left, ast.Name) and value.left.id == name else value.left
            step = self.expr(other, ONE)
            if isinstance(value.op, ast.Add) and step.kind == "num" and step.size is not None:
                shape = Shape("num", self.times(m, step.size))
            elif isinstance(value.op, (ast.Sub, ast.FloorDiv, ast.Div, ast.Mod, ast.RShift, ast.BitAnd)):
                shape = self.get(name)
            else:
                shape = BIG
        if shape.kind == "seq" and mentions and not m.constant and isinstance(value, ast.BinOp):
            other = value.right if isinstance(value.left, ast.Name) and value.left.id == name else value.left
            step = self.expr(other, ONE)
            if step.kind == "seq" and step.size is not None:
                shape = Shape("seq", self.times(m, step.size), shape.item, shape.key, shape.hashed)
        self.put(name, shape)

    def _s_augassign(self, s, m):
        step = self.expr(s.value, m)
        t = s.target
        if isinstance(t, ast.Name):
            old = self.get(t.id)
            if old.kind == "seq" and isinstance(s.op, (ast.BitAnd, ast.Sub)):
                self.spend(m, self.length(step, "removes an unknown value"))
            elif step.kind == "seq" or old.kind == "seq":
                size = self.length(step, "adds an unknown value")
                total = self.times(m, size)
                self.spend(total)
                self.grow(t.id, total, step.item or ANY)
                self.allocate(self.slot(t.id), total)
            elif isinstance(s.op, ast.Add) and step.size is not None and step.kind == "num":
                self.put(t.id, Shape("num", self.times(m, step.size)))
            elif isinstance(s.op, (ast.Sub, ast.FloorDiv, ast.Div, ast.Mod, ast.RShift, ast.BitAnd)):
                pass
            else:
                self.put(t.id, BIG)
        elif isinstance(t, ast.Subscript):
            base = self.expr(t.value, m)
            index = self.expr(t.slice, m)
            if step.kind == "seq":
                raise Unknown("adds to a nested value")
            if isinstance(t.value, ast.Name) and base.hashed:
                self.grow(t.value.id, m, BIG, index)
        elif isinstance(t, ast.Attribute):
            self.expr(t.value, m)

    def _s_if(self, s, m):
        self.expr(s.test, m)
        for branch in (s.body, s.orelse):
            # A branch that leaves the loop or the function runs only once for each time that it was entered.
            last = branch[-1] if branch else None
            once = self.entered[-1] if isinstance(last, ast.Return) else m
            if isinstance(last, ast.Break) and self.outside:
                once = self.outside[-1]
            self.block(branch, once)

    def _s_for(self, s, m):
        n = self.iterate(s.iter, s.target, m)
        self.outside.append(m)
        self.block(s.body, self.times(m, n))
        self.outside.pop()
        self.block(s.orelse, m)

    def _s_while(self, s, m):
        total = self.repetitions(s, m)
        self.expr(s.test, m + total)
        names = [n for n in _names(s.test) if _pops(s.body, n) and _pushes(s.body, n)]
        self.worklists += names
        self.outside.append(m)
        self.block(s.body, total)
        self.outside.pop()
        del self.worklists[len(self.worklists) - len(names) :]
        self.block(s.orelse, m)

    def amortized(self, names, m) -> Cost:
        """How often the variables start again. A counter that is set only once can't run up twice."""
        out = ONE
        for n in names:
            out = out + self.born.get(self.slot(n), ONE)
        return out

    def repetitions(self, s: ast.While, m) -> Cost:
        test, body = s.test, s.body
        halving = _halving(test, body)
        if halving:
            shape = self.get(halving)
            if shape.kind != "num" or shape.size is None:
                raise Unknown("loop over the digits of an unknown number")
            self.features.add("digits")
            return self.times(m, shape.size.log())
        if _binary_search(test, body):
            sizes = [self.get(n).size for n in _names(test) if self.get(n).kind == "num"]
            if not sizes or any(x is None for x in sizes):
                raise Unknown("binary search over an unknown range")
            self.features.add("binary-search")
            return self.times(m, sum(sizes[1:], sizes[0]).log())
        containers = [n for n in _names(test) if self.get(n).kind == "seq"]
        popped = [n for n in containers if _pops(body, n)]
        for name in popped:
            total = self.worklist(name, body, m)
            if total is not None:
                return total
        counters = _counters(test, body)
        if counters:
            bound = ONE
            # In "while right - left > k", left ends at right, whatever k is.
            smaller = _lower_limits(test, counters)
            others = [x for x in _names(test) if self.get(x).kind == "num"]
            others = [x for x in others if not any(x in _names(limit) for limit in smaller)]
            for n in {*counters, *others}:
                size = self.get(n).size if self.get(n).kind == "num" else None
                if size is None:
                    if n in counters:
                        raise Unknown("counter without a limit")
                    continue
                bound = bound + size
            bound = bound + self._limits(test, counters, smaller)
            products = [n for n in ast.walk(test) if isinstance(n, ast.BinOp) and isinstance(n.op, (ast.Mult, ast.Pow))]
            if products:
                if len(products) > 1 or not _is_square(products[0], counters):
                    raise Unknown("counter in a product")
                bound = bound.root()
            self.features.add("two-ends" if len(counters) > 1 else "counter")
            again = self.amortized(counters, m)
            return self.times(m if again.degree() > m.degree() else again, bound)
        climbed = _climbing_loop(test)
        if climbed is not None:
            size = self.length(self.get(climbed), "groups of an unknown size")
            self.features.add("union-find")
            return self.times(m, size.log() if _shortens(self.main, self.functions, climbed) else size)
        chain = _follows_link(test, body)
        if chain and self.get(chain).kind == "node":
            self.features.add("links")
            # A pointer that only moves on, or continues at a saved node, sees every node once.
            return sym("nodes") if _only_moves_on(self.current.node, chain) else self.times(m, sym("nodes"))
        raise Unknown("while loop")

    def _limits(self, test, counters, smaller) -> Cost:
        """The bounds that a loop test compares its counters with."""
        found, bounded = ONE, False
        for c in ast.walk(test):
            if isinstance(c, ast.Compare):
                for x in (c.left, *c.comparators):
                    if x in smaller or (isinstance(x, ast.Name) and x.id in counters):
                        continue
                    shape = self.expr(x, ONE)
                    if shape.kind == "num" and shape.size is not None:
                        found, bounded = found + shape.size, True
        if not bounded and not all(self.get(c).size is not None for c in counters):
            raise Unknown("counter without a limit")
        return found

    def worklist(self, name, body, m) -> Cost | None:
        """Bounds a loop that removes items from a queue or stack until it is empty."""
        pushes = _pushes(body, name)
        slot = self.slot(name)
        if not pushes:
            # Every item is removed at most once, no matter how often the loop runs.
            if self.pushed.get(slot) is None:
                self.length(self.get(name), "removes from an unknown container")
            self.features.add("stack")
            return self.pushed.get(slot, self.get(name).size or ONE)
        if any(_is_child(p) for p in pushes):
            self.features.add("tree")
            self.by_level(name, body, self.times(m, sym("nodes")))
            return self.times(m, sym("nodes"))
        universe, mark = self.visited(body)
        if universe is None:
            return None
        again = self.amortized([mark], m)
        heap = any((isinstance(n, ast.Name) and n.id == "heappop") or (isinstance(n, ast.Attribute) and n.attr == "heappop")
                   for x in body for n in ast.walk(x))  # fmt: skip
        self.features.add("dijkstra" if heap else "bfs" if _uses(body, "popleft") or _pops_front(body) else "dfs")
        edges = next((t for s, (o, t) in self.degrees.items() if o == universe and not s.startswith("part")), None)
        self.by_level(name, body, self.times(again, universe))
        if _guarded_on_push(body, mark):
            return self.times(again, universe)
        # The mark is set when an item is removed, so an item can wait once per edge.
        if not self.once_per_node(body, mark, self.times(again, universe)):
            return None
        if edges is None:
            return self.times(again, universe)
        return self.times(again, universe) + self.times(again, edges)

    def by_level(self, name, body, total):
        """A loop that empties the queue level by level inside another loop still handles every item once."""
        for s in _walk(body):
            if (
                isinstance(s, ast.For)
                and _pops(s.body, name)
                and (name in _names(s.iter) or self.level_sizes(body, name))
            ):
                self.fewer[id(s.body[0])] = total

    def level_sizes(self, body, name) -> bool:
        """Whether a variable holds the length of the queue."""
        return any(isinstance(n, ast.Assign) and _is_length(n.value, name) for n in body)

    def once_per_node(self, body, mark, count) -> bool:
        """Finds the part of a loop that runs only for an item without a mark, or with its final distance."""
        for i, s in enumerate(body):
            if not isinstance(s, ast.If) or mark not in _marks(s.test):
                continue
            if isinstance(s.body[-1], ast.Continue) and i + 1 < len(body):
                self.fewer[id(body[i + 1])] = count
                return True
            if i == len(body) - 1 and not s.orelse:
                self.fewer[id(s.body[0])] = count
                return True
        return False

    def visited(self, body) -> tuple[Cost | None, str]:
        """Finds the container that keeps each node or cell from being handled twice, and how many there are."""
        for x in body:
            for n in ast.walk(x):
                if not isinstance(n, ast.If):
                    continue
                for mark in _marks(n.test):
                    shape = self.get(mark)
                    if shape.kind != "seq" or not _marked(body, mark):
                        continue
                    universe = self.universe(n.test, mark, body)
                    if universe is not None:
                        return universe, mark
        return None, ""

    def universe(self, test, mark, body) -> Cost | None:
        # A grid: the two coordinates are compared with its sides.
        sides = {}
        for x in body:
            for c in ast.walk(x):
                if isinstance(c, ast.Compare) and len(c.ops) >= 1:
                    values = [c.left, *c.comparators]
                    for v, op, limit in zip(values, c.ops, values[1:], strict=False):
                        if isinstance(op, (ast.Lt, ast.GtE)) and isinstance(v, ast.Name):
                            shape = self.expr(limit, ONE)
                            if shape.kind == "num" and shape.size is not None and not shape.size.constant:
                                sides[v.id] = shape.size
        if len(sides) >= 2:
            product = ONE
            for size in list(sides.values())[:2]:
                product = product * size
            return product
        # A graph: the nodes come from a neighbor list.
        for x in body:
            for n in ast.walk(x):
                if isinstance(n, ast.For):
                    symbols = set()
                    shape = self.expr(n.iter, ONE)
                    if shape.kind == "seq" and shape.size is not None:
                        symbols = shape.size.symbols() & set(self.degrees)
                    for s in symbols:
                        if not s.startswith("part"):
                            return self.degrees[s][0]
        shape = self.get(mark)
        if shape.kind == "seq" and shape.size is not None and not shape.hashed and not shape.size.constant:
            return shape.size
        return None

    # Functions

    def enter(self, name, args, e, m) -> Shape:
        function = self.functions[name]
        node = function.node
        if name in self.stack:
            for a, shape in zip(e.args, args, strict=False):
                if shape.kind == "seq" and not _is_view(a) and not isinstance(a, ast.Subscript):
                    raise Unknown("recursion that extends an argument")
            self.pass_arguments(function, args, e, True)
            shape = self.returns.get(name, ANY)
            # The length of what a recursive call returns isn't tracked.
            return (
                Shape("seq", None, shape.item, shape.key, shape.hashed)
                if shape.kind == "seq" and not shape.parts
                else shape
            )
        if len(self.stack) > 6:
            raise Unknown("deep calls")
        self.pass_arguments(function, args, e, False)
        outer, self.current = self.current, function
        self.stack.append(name)
        try:
            count, depth = self.activations(function, m)
            self.allocate(("calls", name), depth)
            self.entered.append(count)
            self.block(node.body, count)
            self.entered.pop()
        finally:
            self.stack.pop()
            self.current = outer
        return self.returns.get(name, ANY)

    def pass_arguments(self, function, args, e, recursive):
        outer, self.current = self.current, function
        try:
            names = [a.arg for a in function.node.args.args]
            for p, shape in zip(names, args, strict=False):
                # The size of a recursive argument is covered by the rule that bounds the recursion.
                if not (recursive and shape.kind == "num"):
                    self.put(p, shape)
            for k in e.keywords:
                if k.arg in names:
                    raise Unknown("keyword call")
            if len(args) < len(names):
                for p, d in zip(names[::-1], function.node.args.defaults[::-1], strict=False):
                    self.put(p, self.expr(d, ONE))
        finally:
            self.current = outer

    def activations(self, function: _Function, m) -> tuple[Cost, Cost]:
        """Bounds how often a function runs in total and how deep its calls nest."""
        node = function.node
        calls = [n for n in _own_nodes(node) if isinstance(n, ast.Call) and getattr(n.func, "id", None) == node.name]
        if not calls:
            for other in self.functions.values():
                if other.node is not node and other.node.name not in self.stack and _calls(node, other.node.name):
                    if _calls(other.node, node.name):
                        raise Unknown("functions call each other")
            return m, ONE
        self.features.add("recursion")
        params = [a.arg for a in node.args.args]
        if all(any(_is_child(a) for a in c.args) for c in calls):
            self.features.add("tree")
            depth = (
                sym("height") if any(a.attr != "next" for c in calls for a in c.args if _is_child(a)) else sym("nodes")
            )
            return self.times(m, sym("nodes")), depth
        if _memoized(node):
            return self.states(node, params, calls, m)
        universe, mark = self.visited(node.body)
        if universe is not None:
            self.features.add("dfs")
            return self.times(self.amortized([mark], m), universe), universe
        return self.shrinking(node, params, calls, m)

    def states(self, node, params, calls, m):
        """Memoization: one run for each combination of arguments."""
        self.features.add("memo")
        total, depth = ONE, ONE
        for i, p in enumerate(params):
            if all(i < len(c.args) and isinstance(c.args[i], ast.Name) and c.args[i].id == p for c in calls):
                continue
            size = self.get(p)
            bound = size.size if size.kind == "num" and size.size is not None else None
            if size.kind == "num" and bound is None:
                raise Unknown("memoized argument without a limit")
            if size.kind != "num":
                raise Unknown("memoized argument isn't a number")
            for c in _own_nodes(node):
                if isinstance(c, ast.Compare) and isinstance(c.left, ast.Name) and c.left.id == p:
                    limit = self.expr(c.comparators[0], ONE)
                    if limit.kind == "num" and limit.size is not None:
                        bound = bound + limit.size
            if not _only_steps(calls, i, p, self):
                raise Unknown("memoized argument changes in an unknown way")
            total, depth = total * bound, depth + bound
        return self.times(m, ONE) + total, depth

    def shrinking(self, node, params, calls, m):
        """Recursion on a smaller part of the input."""
        parent = _climbs(node, params, calls)
        if parent is not None:
            # Union-find. With shortened paths or joining by size, a search takes logarithmic time on average or better.
            size = self.length(self.get(parent), "groups of an unknown size")
            self.features.add("union-find")
            steps = size.log() if _shortens(self.main, self.functions, parent) else size
            return self.times(m, steps), steps
        if len(calls) == 1 and _one_per_run(node, calls) and _heap_step(node, params, calls[0]):
            sizes = [self.get(p).size for p in params if self.get(p).kind == "seq"]
            if len(sizes) == 1 and sizes[0] is not None:
                self.features.add("heap")
                return self.times(m, sizes[0].log()), sizes[0].log()
        loops = [n for n in _own_nodes(node) if isinstance(n, (ast.For, ast.While, ast.ListComp, ast.GeneratorExp))]
        in_loop = any(c in list(ast.walk(loop)) for loop in loops for c in calls)
        if not in_loop and len(calls) == 2 and _splits_in_half(node, calls):
            sizes = [self.get(p).size for p in params if self.get(p).kind == "seq" and self.get(p).size is not None]
            if len(sizes) == 1 and _sequential(node, calls):
                self.features.add("divide")
                raise _Divide(sizes[0])
        if not in_loop and _halves(node, calls, params) and _one_per_run(node, calls):
            ends = [p for p in params if self.get(p).kind == "num" and p in _middle_names(node.body)]
            if len(ends) == 2:
                # The range between two indexes is at most as long as the upper one.
                if re.search(r"^(lo|l|low\w*|left\w*|start\w*|begin\w*|i)$", ends[1]):
                    raise Unknown("search with an unusual order of arguments")
                ends = ends[1:]
            sizes = [self.get(p).size for p in ends]
            if sizes and all(s is not None for s in sizes):
                self.features.add("halving")
                log = sum(sizes[1:], sizes[0]).log()
                return self.times(m, log), log
        if not in_loop and _one_per_run(node, calls):
            for i, p in enumerate(params):
                size = self.get(p).size
                if size is not None and all(_smaller(c.args[i], p) for c in calls if i < len(c.args)):
                    return self.times(m, size), size
        choices = self.choices(node, params, calls)
        if choices is not None:
            self.features.add("backtracking")
            raise _Choices(node, *choices)
        raise Unknown("recursion")

    def choices(self, node, params, calls) -> tuple[Cost, Cost] | None:
        """Bounds a search that decides about one item after the other."""
        loop = next(
            (n for n in _own_nodes(node) if isinstance(n, ast.For) and any(c in list(ast.walk(n)) for c in calls)), None
        )
        if loop is None:
            # Take or skip the item at an index: two calls that both go to the next index.
            steps = [
                i for i, p in enumerate(params) if all(i < len(c.args) and _next_index(c.args[i], p) for c in calls)
            ]
            limit = self._index_limit(node, params[steps[0]]) if steps else None
            if len(calls) != 2 or limit is None:
                return None
            return _exponential(limit, "2^"), limit
        if any(
            isinstance(n, (ast.For, ast.While)) and n is not loop and loop not in _own_nodes(node)
            for n in ast.walk(loop)
        ):
            return None
        if not isinstance(loop.target, ast.Name) or getattr(getattr(loop.iter, "func", None), "id", None) != "range":
            return None
        bounds = loop.iter.args
        limit = self.expr(bounds[-1] if len(bounds) < 3 else bounds[1], ONE)
        if limit.kind != "num" or limit.size is None:
            return None
        variable = loop.target.id
        if len(bounds) == 2 and isinstance(bounds[0], ast.Name) and bounds[0].id in params:
            i = params.index(bounds[0].id)
            if all(i < len(c.args) and _next_index(c.args[i], variable) for c in calls):
                # Every call stands for a different subset of the items.
                return _exponential(limit.size, "2^"), limit.size
            if all(i < len(c.args) and _next_index(c.args[i], params[i]) for c in calls) and _swaps(loop):
                return _exponential(limit.size, "!"), limit.size
        return None

    def _index_limit(self, node, p) -> Cost | None:
        for n in _own_nodes(node):
            if (
                isinstance(n, ast.Compare)
                and getattr(n.left, "id", None) == p
                and isinstance(n.ops[0], (ast.Eq, ast.GtE))
            ):
                shape = self.expr(n.comparators[0], ONE)
                if shape.kind == "num" and shape.size is not None and not shape.size.constant:
                    return shape.size
        return None

    def total(self, shape: Shape) -> Cost:
        if shape.kind != "seq" or shape.size is None:
            return ONE
        inner = shape.item
        if inner is not None and inner.kind == "seq" and inner.size is not None:
            return self.times(shape.size, inner.size)
        return shape.size

    def run(self) -> tuple[Cost, Cost]:
        previous = None
        for _ in range(8):
            self.changed, self.time = False, ONE
            for s in self.constants:
                self.current = _Function(self.main, None, set())
                self._s_assign(s, ONE)
            self.current = self.functions[self.main.name]
            for name, shape in self.parameters.items():
                self.put(name, shape)
            self.stack = [self.main.name]
            count, depth = self.activations(self.current, ONE)
            self.allocate("calls", depth)
            self.entered = [count]
            self.block(self.main.body, count)
            if not self.changed and previous == self.time:
                break
            previous = self.time
        else:
            raise Unknown("sizes keep growing")
        space = ONE
        for slot, size in self.memory.items():
            space = space + self.times(size, ONE, True)
            shape = self.env.get(slot)
            if shape is not None and slot[1] not in self.parameters:
                space = space + self.times(self.total(shape), ONE, True)
        for slot, shape in self.env.items():
            if slot in self.pushed and slot[1] not in self.parameters:
                space = space + self.times(self.total(shape), ONE, True)
        return self.times(self.time, ONE, True), space


class _Choices(Exception):
    def __init__(self, node, count, depth):
        super().__init__("backtracking")
        self.node, self.count, self.depth = node, count, depth


class _Divide(Exception):
    def __init__(self, size):
        super().__init__("divide and conquer")
        self.size = size


# Questions about syntax


def _divide(a: Cost, b: Cost) -> Cost:
    """Divides by a symbol if possible. Otherwise returns a, which is still an upper bound."""
    if len(b.monos) != 1:
        return a
    (wanted,) = b.monos
    out = []
    for m in a.monos:
        powers = {s: [p, q] for s, p, q in m}
        if all(s in powers and powers[s][0] >= p and powers[s][1] >= q for s, p, q in wanted):
            for s, p, q in wanted:
                powers[s][0] -= p
                powers[s][1] -= q
        out.append(tuple(sorted((s, p, q) for s, (p, q) in powers.items() if p or q)))
    return Cost(out)


def _divide_any(a: Cost, b: Cost) -> Cost | None:
    """Divides by one of the terms of b, or returns None if a has none of them."""
    if b.constant:
        return a
    for m in b.monos:
        out = _divide(a, Cost([m]))
        if out != a:
            return out
    return None


def _own_nodes(function):
    """All nodes of a function without those of nested functions."""
    todo = list(function.body)
    while todo:
        n = todo.pop()
        yield n
        if not isinstance(n, (ast.FunctionDef, ast.Lambda)):
            todo.extend(ast.iter_child_nodes(n))


def _names(e) -> list[str]:
    return list(dict.fromkeys(n.id for n in ast.walk(e) if isinstance(n, ast.Name)))


def _negative(e) -> bool:
    return isinstance(e, ast.UnaryOp) and isinstance(e.op, ast.USub)


def _is_minus_one(e) -> bool:
    return _negative(e) and isinstance(e.operand, ast.Constant) and e.operand.value == 1


def _is_view(e) -> bool:
    return isinstance(e, (ast.Name, ast.Subscript)) and not isinstance(getattr(e, "slice", None), ast.Slice)


def _is_child(e) -> bool:
    if isinstance(e, ast.Tuple):
        return any(_is_child(x) for x in e.elts)
    return isinstance(e, ast.Attribute) and e.attr in ("left", "right", "next")


def _calls(node, name) -> bool:
    return any(isinstance(n, ast.Call) and getattr(n.func, "id", None) == name for n in ast.walk(node))


def _walk(body):
    for x in body:
        yield from ast.walk(x)


def _uses(body, attr) -> bool:
    return any(isinstance(n, ast.Attribute) and n.attr == attr for n in _walk(body))


def _pops_front(body) -> bool:
    return any(
        isinstance(n, ast.Call) and isinstance(n.func, ast.Attribute) and n.func.attr == "pop" and n.args
        and isinstance(n.args[0], ast.Constant) and n.args[0].value == 0
        for n in _walk(body)
    )  # fmt: skip


def _pops(body, name) -> bool:
    for n in _walk(body):
        if isinstance(n, ast.Call) and isinstance(n.func, ast.Attribute):
            if n.func.attr in ("pop", "popleft") and getattr(n.func.value, "id", None) == name:
                return True
            if n.func.attr == "heappop" and getattr(n.args[0], "id", None) == name:
                return True
        if (
            isinstance(n, ast.Call)
            and getattr(n.func, "id", None) == "heappop"
            and getattr(n.args[0], "id", None) == name
        ):
            return True
    return False


def _pushes(body, name) -> list[ast.expr]:
    out = []
    for n in _walk(body):
        if isinstance(n, ast.Call):
            attr = n.func.attr if isinstance(n.func, ast.Attribute) else getattr(n.func, "id", "")
            if (
                attr in ("append", "appendleft", "extend")
                and getattr(getattr(n.func, "value", None), "id", None) == name
            ):
                out += n.args
            elif attr == "heappush" and getattr(n.args[0], "id", None) == name:
                out.append(n.args[1])
        elif (isinstance(n, ast.AugAssign) and getattr(n.target, "id", None) == name) or (
            isinstance(n, ast.Assign) and any(getattr(t, "id", None) == name for t in n.targets)
        ):
            out.append(n.value)
    return out


def _marks(test) -> list[str]:
    """Names that a condition uses to ask whether something was seen."""
    out = []
    for n in ast.walk(test):
        if isinstance(n, ast.Compare):
            if isinstance(n.ops[0], (ast.In, ast.NotIn)):
                out.append(_root(n.comparators[0]))
            else:
                out += [_root(x) for x in (n.left, *n.comparators) if isinstance(x, ast.Subscript)]
        elif isinstance(n, ast.Subscript):
            out.append(_root(n))
    return [x for x in dict.fromkeys(out) if x]


def _root(e) -> str | None:
    while isinstance(e, ast.Subscript):
        e = e.value
    return getattr(e, "id", None)


def _marked(body, mark) -> bool:
    """Whether the body records something in the container, but never forgets it."""
    found = False
    for n in _walk(body):
        if isinstance(n, ast.Call) and isinstance(n.func, ast.Attribute) and getattr(n.func.value, "id", None) == mark:
            if n.func.attr in ("remove", "discard", "pop"):
                return False
            found = found or n.func.attr == "add"
        if isinstance(n, ast.AugAssign) and isinstance(n.op, ast.Sub) and isinstance(n.target, ast.Subscript):
            # Counting down open dependencies. An item is added only when its count reaches 0.
            found = found or (_root(n.target) == mark and "degree" in mark.lower())
        if isinstance(n, ast.Assign):
            for t in n.targets:
                if isinstance(t, ast.Subscript) and _root(t) == mark:
                    if isinstance(n.value, ast.Constant) and n.value.value is False:
                        return False
                    found = True
    return found


def _guarded_on_push(body, mark) -> bool:
    """Whether the mark is set right where an item is added."""
    for n in _walk(body):
        if isinstance(n, ast.If) and mark in _marks(n.test):
            inside = list(_walk(n.body))
            pushes = any(
                (isinstance(x, ast.Attribute) and x.attr in ("append", "heappush", "appendleft"))
                or (isinstance(x, ast.Name) and x.id == "heappush")
                for x in inside
            )  # fmt: skip
            if pushes and _marked(n.body, mark) and not _uses(n.body, "heappush"):
                return True
    return False


def _lower_limits(test, counters) -> list[ast.expr]:
    """What a difference must stay above, when a counter is subtracted."""
    out = []
    for c in ast.walk(test):
        if isinstance(c, ast.Compare) and len(c.ops) == 1 and isinstance(c.ops[0], (ast.Gt, ast.GtE)):
            taken = [n.right for n in ast.walk(c.left) if isinstance(n, ast.BinOp) and isinstance(n.op, ast.Sub)]
            if any(set(_names(x)) & set(counters) for x in taken):
                out.append(c.comparators[0])
    return out


def _halving(test, body) -> str | None:
    """Finds the number that a loop divides until nothing is left."""
    names = set(_names(test))
    for s in body:
        if isinstance(s, ast.AugAssign) and isinstance(s.target, ast.Name) and s.target.id in names:
            if isinstance(s.op, (ast.FloorDiv, ast.RShift)):
                return s.target.id
            if isinstance(s.op, ast.BitAnd) and isinstance(s.value, ast.BinOp):
                return s.target.id
        if isinstance(s, ast.Assign) and isinstance(s.targets[0], ast.Name) and s.targets[0].id in names:
            v = s.value
            if isinstance(v, ast.BinOp) and getattr(v.left, "id", None) == s.targets[0].id:
                if isinstance(v.op, (ast.FloorDiv, ast.RShift, ast.BitAnd)):
                    return s.targets[0].id
        if isinstance(s, ast.Assign) and isinstance(s.targets[0], ast.Tuple) and isinstance(s.value, ast.Tuple):
            targets = [getattr(t, "id", None) for t in s.targets[0].elts]
            values = s.value.elts
            # Euclid's algorithm: a, b = b, a % b
            if (
                len(targets) == 2 and targets[1] in names and getattr(values[0], "id", None) == targets[1]
                and isinstance(values[1], ast.BinOp) and isinstance(values[1].op, ast.Mod)
            ):  # fmt: skip
                return targets[1]
    return None


def _only_moves_on(function, name) -> bool:
    """Whether inside loops a node variable only follows links or takes a node from a stack."""
    for loop in _own_nodes(function):
        if not isinstance(loop, (ast.For, ast.While)):
            continue
        for s in _walk(loop.body):
            if isinstance(s, ast.Assign) and any(getattr(t, "id", None) == name for t in s.targets):
                v = s.value
                pops = (
                    isinstance(v, ast.Call) and isinstance(v.func, ast.Attribute) and v.func.attr in ("pop", "popleft")
                )
                if not _is_child(v) and not pops:
                    return False
            if isinstance(s, ast.Assign) and any(isinstance(t, ast.Tuple) and name in _names(t) for t in s.targets):
                return False
    return True


def _middle(body) -> str | None:
    """Finds the variable that holds the middle of two others and is never changed otherwise."""
    name = _any_middle(body)
    stores = [n for n in _walk(body) if isinstance(n, ast.Name) and n.id == name and isinstance(n.ctx, ast.Store)]
    return name if len(stores) == 1 else None


def _any_middle(body) -> str | None:
    for n in _walk(body):
        if isinstance(n, ast.Assign) and isinstance(n.targets[0], ast.Name):
            for b in ast.walk(n.value):
                if (
                    isinstance(b, ast.BinOp)
                    and isinstance(b.op, (ast.FloorDiv, ast.RShift))
                    and len(_names(b.left)) >= 2
                ):
                    return n.targets[0].id
    return None


def _binary_search(test, body) -> bool:
    middle = _middle(body)
    if middle is None:
        return False
    ends = {
        t.id
        for n in _walk(body)
        if isinstance(n, ast.Assign) and middle in _names(n.value)
        for t in n.targets
        if isinstance(t, ast.Name)
    }
    # No other step may exist, such as moving both ends by one when values are equal.
    single = any(isinstance(n, ast.AugAssign) and getattr(n.target, "id", None) in ends for n in _walk(body))
    return len(ends & set(_names(test))) >= 2 and not single


def _counters(test, body) -> list[str]:
    """Variables in the test of which at least one moves by a constant step on every path through the body."""
    names = set(_names(test))
    moved: set[str] = set()

    def step(s) -> bool:
        if isinstance(s, ast.AugAssign) and getattr(s.target, "id", None) in names:
            if isinstance(s.op, (ast.Add, ast.Sub)) and (isinstance(s.value, ast.Constant) or _positive(s.value)):
                moved.add(s.target.id)
                return True
        if isinstance(s, ast.Assign) and isinstance(s.value, ast.BinOp) and getattr(s.targets[0], "id", None) in names:
            v = s.value
            if getattr(v.left, "id", None) == s.targets[0].id and isinstance(v.op, (ast.Add, ast.Sub)):
                if isinstance(v.right, ast.Constant):
                    moved.add(s.targets[0].id)
                    return True
        return False

    def every_path(statements) -> bool:
        for s in statements:
            if step(s) or isinstance(s, (ast.Return, ast.Break)):
                return True
            if isinstance(s, ast.Continue):
                return False
            if isinstance(s, ast.If):
                a, b = every_path(s.body), every_path(s.orelse)
                if a and b:
                    return True
                if any(isinstance(n, ast.Continue) for n in _walk(s.body)) and not a:
                    return False
        return False

    if not every_path(body):
        return []
    for s in _walk(body):
        step(s)
    # A counter that also jumps to another value could run again.
    for s in _walk(body):
        if isinstance(s, ast.Assign):
            for t in s.targets:
                if getattr(t, "id", None) in moved and not step(s):
                    return []
    signs: dict[str, set] = {}
    for s in _walk(body):
        if isinstance(s, ast.AugAssign) and getattr(s.target, "id", None) in moved:
            signs.setdefault(s.target.id, set()).add(type(s.op))
    return sorted(moved) if all(len(x) == 1 for x in signs.values()) else []


def _positive(e) -> bool:
    return False


def _next_index(e, name) -> bool:
    return (
        isinstance(e, ast.BinOp) and isinstance(e.op, ast.Add) and getattr(e.left, "id", None) == name
        and isinstance(e.right, ast.Constant) and e.right.value == 1
    )  # fmt: skip


def _swaps(loop) -> bool:
    return any(
        isinstance(s, ast.Assign)
        and isinstance(s.targets[0], ast.Tuple)
        and isinstance(s.targets[0].elts[0], ast.Subscript)
        for s in loop.body
    )


def _exponential(limit: Cost, form: str) -> Cost:
    symbols = limit.symbols()
    if len(symbols) != 1 or len(limit.monos) != 1 or limit.degree() != 1:
        raise Unknown("exponential in more than one size")
    name = next(iter(symbols))
    return sym(form + name) if form == "2^" else sym(name + form)


def _created_once(function, target) -> bool:
    """Whether a function or loop always assigns a variable in its own body, and nothing else assigns it."""
    stores = [n for n in _own_nodes(function) if isinstance(n, ast.Name) and n.id == target.id and n is not target]
    if any(isinstance(n.ctx, ast.Store) for n in stores):
        return False
    blocks = [function.body] + [n.body for n in _own_nodes(function) if isinstance(n, (ast.For, ast.While))]
    return any(isinstance(s, (ast.Assign, ast.AnnAssign)) and target in ast.walk(s) for b in blocks for s in b)


def _is_length(e, name) -> bool:
    return isinstance(e, ast.Call) and getattr(e.func, "id", None) == "len" and getattr(e.args[0], "id", None) == name


def _climbs(node, params, calls) -> str | None:
    """Finds the list of parents in a function such as ``find(x)``, which calls itself with ``parent[x]``."""
    if len(calls) != 1:
        return None
    for a in calls[0].args:
        if isinstance(a, ast.Subscript) and isinstance(a.value, ast.Name) and getattr(a.slice, "id", None) in params:
            for c in _own_nodes(node):
                if isinstance(c, ast.Compare) and ast.dump(a) in (ast.dump(c.left), ast.dump(c.comparators[0])):
                    return a.value.id
    return None


def _climbing_loop(test) -> str | None:
    """Finds the list of parents in ``while parent[x] != x``."""
    if isinstance(test, ast.Compare) and isinstance(test.ops[0], ast.NotEq):
        for a, b in ((test.left, test.comparators[0]), (test.comparators[0], test.left)):
            if isinstance(a, ast.Subscript) and isinstance(a.value, ast.Name) and ast.dump(a.slice) == ast.dump(b):
                return a.value.id
    return None


def _shortens(main, functions, parent) -> bool:
    """Whether searches shorten paths, or groups are joined by rank or size."""
    for f in functions.values():
        for n in ast.walk(f.node):
            if isinstance(n, ast.Name) and re.search(r"rank|size", n.id.lower()):
                return True
            if isinstance(n, ast.Assign) and isinstance(n.targets[0], ast.Subscript) and _root(n.targets[0]) == parent:
                v = n.value
                if isinstance(v, ast.Call) and getattr(v.func, "id", None) == f.node.name:
                    return True
                if isinstance(v, ast.Subscript) and isinstance(v.slice, ast.Subscript) and _root(v) == parent:
                    return True
    return False


def _heap_step(node, params, call) -> bool:
    """Whether a function goes on with a child of its position in a heap."""
    doubled = any(
        isinstance(n, ast.BinOp) and isinstance(n.op, ast.Mult) and isinstance(n.left, ast.Constant) and n.left.value == 2
        and getattr(n.right, "id", None) in params
        for n in _own_nodes(node)
    )  # fmt: skip
    return doubled and any(getattr(a, "id", None) in ("largest", "smallest", "child") for a in call.args)


def _is_square(e: ast.BinOp, counters: list[str]) -> bool:
    if getattr(e.left, "id", None) not in counters:
        return False
    if isinstance(e.op, ast.Pow):
        return isinstance(e.right, ast.Constant) and e.right.value == 2
    return ast.dump(e.left) == ast.dump(e.right)


def _follows_link(test, body) -> str | None:
    for s in body:
        if isinstance(s, ast.Assign) and isinstance(s.targets[0], ast.Name) and _is_child(s.value):
            if s.targets[0].id in _names(test):
                return s.targets[0].id
    return None


def _memoized(node) -> bool:
    if any("cache" in ast.dump(d) for d in node.decorator_list):
        return True
    for s in node.body:
        if (
            isinstance(s, ast.If)
            and isinstance(s.test, ast.Compare)
            and isinstance(s.test.ops[0], (ast.In, ast.NotEq, ast.IsNot))
        ):
            if any(isinstance(r, ast.Return) and isinstance(r.value, ast.Subscript) for r in s.body):
                memo = _root(next(r.value for r in s.body if isinstance(r, ast.Return)))
                if memo in _names(s.test) and _marked(node.body, memo):
                    return True
    return False


def _only_steps(calls, i, p, analyzer) -> bool:
    """Whether a recursive argument stays, moves by a step, or is a loop variable with a limit."""
    for c in calls:
        if i >= len(c.args):
            return False
        a = c.args[i]
        if (isinstance(a, ast.Name) and a.id == p) or isinstance(a, ast.Constant):
            continue
        if isinstance(a, ast.BinOp) and isinstance(a.op, (ast.Add, ast.Sub)):
            root = a.left
            if isinstance(root, ast.Name):
                if root.id == p:
                    continue
                shape = analyzer.get(root.id)
                if shape.kind == "num" and shape.size is not None:
                    continue
        if isinstance(a, ast.Name):
            shape = analyzer.get(a.id)
            if shape.kind == "num" and shape.size is not None:
                continue
        return False
    return True


def _splits_in_half(node, calls) -> bool:
    middle = next(
        (
            s.targets[0].id
            for s in node.body
            if isinstance(s, ast.Assign) and isinstance(s.targets[0], ast.Name) and isinstance(s.value, ast.BinOp)
            and isinstance(s.value.op, (ast.FloorDiv, ast.RShift))
        ),
        None,
    )  # fmt: skip
    if middle is None:
        return False
    slices = [a for c in calls for a in _sliced(c, node)]
    if len(slices) != 2:
        return False
    lower = [s for s in slices if s.lower is None and getattr(s.upper, "id", None) == middle]
    upper = [s for s in slices if s.upper is None and getattr(s.lower, "id", None) == middle]
    return len(lower) == len(upper) == 1


def _middle_names(body) -> set[str]:
    """The names from which a function computes its middle."""
    middle = _middle(body)
    return {
        name
        for s in _walk(body)
        if isinstance(s, ast.Assign) and getattr(s.targets[0], "id", None) == middle
        for name in _names(s.value)
    }


def _sliced(call, node) -> list[ast.Slice]:
    out = []
    for a in call.args:
        if isinstance(a, ast.Name):
            for s in _own_nodes(node):
                if (
                    isinstance(s, ast.Assign)
                    and getattr(s.targets[0], "id", None) == a.id
                    and isinstance(s.value, ast.Subscript)
                ):
                    a = s.value
                    break
        if isinstance(a, ast.Subscript) and isinstance(a.slice, ast.Slice):
            out.append(a.slice)
    return out


def _sequential(node, calls) -> bool:
    return all(any(c in list(ast.walk(s)) for s in node.body) for c in calls)


def _halves(node, calls, params) -> bool:
    middle = _middle(node.body)
    if middle is None or _sliced(calls[0], node):
        return False
    return all(any(middle in _names(a) for a in c.args) for c in calls)


def _one_per_run(node, calls) -> bool:
    """Whether every path through the function makes at most one recursive call."""

    def count(statements) -> int:
        total = 0
        for s in statements:
            if isinstance(s, ast.If):
                test = sum(c in list(ast.walk(s.test)) for c in calls)
                a, b = count(s.body), count(s.orelse)
                ends = bool(s.body) and isinstance(s.body[-1], ast.Return)
                if ends and not s.orelse:
                    # What follows only runs when the branch doesn't.
                    rest = count(statements[statements.index(s) + 1 :])
                    return total + test + max(a, rest)
                total += test + max(a, b)
            else:
                total += sum(c in list(ast.walk(s)) for c in calls)
        return total

    return count(node.body) <= 1


def _smaller(e, p) -> bool:
    if isinstance(e, ast.BinOp) and isinstance(e.op, ast.Sub) and getattr(e.left, "id", None) == p:
        return isinstance(e.right, ast.Constant) and e.right.value >= 1
    if isinstance(e, ast.Subscript) and isinstance(e.slice, ast.Slice) and getattr(e.value, "id", None) == p:
        lower = e.slice.lower
        return isinstance(lower, ast.Constant) and lower.value >= 1
    return False


# Naming the input


def _describe(params: list[str], types: list[dict], shown: list[str], fixed: dict[str, str]):
    """Chooses a symbol for each size. Returns shapes, neighbor counts, names and descriptions."""
    shapes, degrees, names, where = {}, {}, {}, {}
    graph = any(
        (t["kind"] == "map" and t["value"]["kind"] in ("list", "map")) or "graph" in n.lower()
        for t, n in zip(types, shown, strict=True)
    )
    free = [x for x in ("n", "m", "k", "p", "q", "s", "t", "u") if x not in shown]

    def take(text: str, *preferred: str) -> str:
        choices = [x for x in preferred if x in free] or free
        letter = choices[0]
        free.remove(letter)
        names[letter], where[letter] = letter, text
        return letter

    for param, t, name in zip(params, types, shown, strict=True):
        kind = t["kind"]
        if kind in ("int", "long"):
            symbol = "value of " + name
            names[symbol], where[symbol] = name, ""
            shapes[param] = Shape("num", sym(symbol))
        elif kind == "float":
            shapes[param] = BIG
        elif kind == "bool":
            shapes[param] = NUM
        elif kind == "string" and graph:
            # The name of a node.
            shapes[param] = seq(ONE, seq(ONE))
        elif kind == "list" and fixed.get(param) == "all":
            shapes[param] = seq(ONE, _item(t["of"]))
        elif kind == "string":
            shapes[param] = seq(sym(take(f"the length of `{name}`")), seq(ONE, seq(ONE)))
        elif kind in ("binary_tree", "linked_list"):
            shapes[param] = Shape("node")
            names["nodes"], names["height"] = "n", "h"
            if "n" in free:
                free.remove("n")
            where["nodes"] = "the number of nodes"
            where["height"] = "the height of the tree"
        elif kind == "list":
            of = t["of"]
            if (of["kind"] == "list" and "graph" in name.lower()) or ("adj" in name.lower() and of["kind"] == "list"):
                shapes[param] = _graph(name, of["of"], degrees, names, where, False)
            elif of["kind"] == "list" and fixed.get(param) == "items":
                what = "edges" if "edge" in name.lower() else "items"
                size = take(f"the number of {what} in `{name}`", *(["e"] if what == "edges" else []))
                shapes[param] = seq(sym(size), seq(ONE, _item(of["of"])))
            elif of["kind"] == "list":
                rows = take(f"the number of rows of `{name}`", "n")
                columns = take(f"the number of columns of `{name}`", "m")
                shapes[param] = seq(sym(rows), seq(sym(columns), _item(of["of"])))
            elif of["kind"] == "string":
                size = take(f"the length of `{name}`")
                longest = take(f"the length of the longest string in `{name}`", "k")
                shapes[param] = seq(sym(size), seq(sym(longest), seq(ONE)))
            else:
                shapes[param] = seq(sym(take(f"the length of `{name}`")), _item(of))
        elif kind == "map":
            if t["value"]["kind"] in ("list", "map"):
                shapes[param] = _graph(name, t["value"], degrees, names, where, t["value"]["kind"] == "map")
            else:
                shapes[param] = seq(sym(take(f"the number of keys in `{name}`")), _item(t["value"]), True, ANY)
        else:
            raise Unknown("parameter type")
    return shapes, degrees, names, where


def _item(t: dict) -> Shape:
    if t["kind"] in ("int", "long", "float"):
        return BIG
    if t["kind"] == "bool":
        return NUM
    if t["kind"] == "string":
        return seq(ONE, seq(ONE))
    if t["kind"] == "nullable":
        return _item(t["of"])
    raise Unknown("deeply nested input")


def _graph(name, neighbors, degrees, names, where, mapped) -> Shape:
    if "V" in names:
        raise Unknown("two graphs")
    names["V"], names["E"] = "V", "E"
    if re.search(r"graph|adj|tree|network|edge|neighbo|connection|road|link|depend|route|friend", name.lower()):
        where["V"], where["E"] = f"the number of nodes in `{name}`", "the number of edges"
    else:
        names["V"], names["E"] = "k", "n"
        where["V"], where["E"] = f"the number of keys in `{name}`", "the number of values in all its entries together"
    symbol = f"neighbors in {name}"
    degrees[symbol] = (sym("V"), sym("E"))
    item = neighbors["value"] if mapped else neighbors["of"] if neighbors["kind"] == "list" else None
    if item is None:
        raise Unknown("graph of an unknown form")
    inner = seq(ONE, BIG) if item["kind"] == "list" else _item(item)
    row = seq(sym(symbol), inner, mapped, ANY if mapped else None)
    return seq(sym("V"), row, True, ANY)


def fixed_lengths(params: list[str], types: list[dict], calls: list[list]) -> dict[str, str]:
    """Finds lists with one small length in every test, such as a position, and lists of such items, such as edges."""
    out = {}
    for i, (param, t) in enumerate(zip(params, types, strict=True)):
        if t["kind"] != "list":
            continue
        values = [c[i] for c in calls]
        if t["of"]["kind"] in ("int", "long", "float") and {len(v) for v in values} in ({2}, {3}):
            out[param] = "all"
        elif t["of"]["kind"] == "list":
            inner = {len(x) for v in values for x in v}
            outer = {len(v) for v in values if v}
            # A square matrix in every test isn't a list of pairs.
            if len(inner) == 1 and max(inner) <= 4 and not outer <= inner:
                out[param] = "items"
    return out


def analyze(
    tree: ast.Module,
    main: ast.FunctionDef,
    types: list[dict],
    shown: list[str],
    fixed: dict[str, str],
    generates: bool = False,
) -> Result:
    """Returns the bounds of a solution.

    ``fixed`` tells which lists always have one small length ("all"), and which have such items ("items").
    ``generates`` says that the result is a list of lists, such as all subsets.
    """
    params = [a.arg for a in main.args.args]
    shapes, degrees, names, where = _describe(params, types, shown, fixed)
    analyzer = _Analyzer(tree, main, shapes, degrees)
    try:
        time, space = analyzer.run()
    except _Divide as d:
        time, space = _divide_and_conquer(analyzer, d.size)
    except _Choices as c:
        if not generates:
            raise Unknown("recursion") from None
        time, space = _backtracking(main, c)
    except RecursionError as e:
        raise Unknown("too deep") from e
    except (AttributeError, IndexError, TypeError, ValueError, KeyError) as e:
        # Code of a form that the rules didn't foresee. It isn't understood, so there is no bound.
        raise Unknown("unexpected form") from e
    space = _without_height(space)
    if time + _as_nodes(space) != time:
        # Every cell of memory has to be written once. The rest are texts of the input, which aren't copied.
        unknown = space.symbols() - time.symbols() - ({"height"} if "nodes" in time.symbols() else set())
        space = Cost([tuple(x for x in m if x[0] not in unknown) for m in space.monos])
        if time + _as_nodes(space) != time:
            raise Unknown("more memory than time")
    order = list(names)
    used = [s for s in order if s in _bare(time) | _bare(space)]
    if any(s not in names for s in _bare(time) | _bare(space)):
        raise Unknown("bound uses an internal size")
    if any(_unbalanced(c) for c in (time, space)):
        raise Unknown("bound is loose")
    powers = [p for m in time.monos for s, p, _ in m if not s.startswith("2^") and not s.endswith("!")]
    if powers and max(powers) > max(_nesting(main, analyzer.functions, (main.name,)), 1):
        raise Unknown("bound is loose")
    if time.degree() > 4 or len(time.monos) > 3 or len(space.monos) > 3:
        raise Unknown("bound is too complex")
    parts = [f"{names[s]} is {where[s]}" for s in used if where[s]]
    text = ", ".join(parts[:-1]) + (" and " if len(parts) > 1 else "") + parts[-1] if parts else ""
    return Result(
        f"O({time.show(names, order)})", f"O({space.show(names, order)})", text, analyzer.features, float(time.degree())
    )


def _as_nodes(c: Cost) -> Cost:
    """Replaces the height of a tree by its number of nodes, which is at least as large."""
    out = []
    for m in c.monos:
        product = ONE
        for s, p, q in m:
            product = product * Cost([(("nodes" if s == "height" else s, p, q),)])
        out.append(product)
    return sum(out[1:], out[0])


def _without_height(c: Cost) -> Cost:
    """Drops terms with the height that a term with the number of nodes covers."""
    rest = [m for m in c.monos if "height" not in {s for s, _, _ in m}]
    kept = [m for m in c.monos if m not in rest and (not rest or Cost(rest) + _as_nodes(Cost([m])) != Cost(rest))]
    return Cost([*rest, *kept])


# Calls that take constant time or that a loop around them already pays for.
_CONSTANT_CALLS = frozenset(
    """append appendleft add pop popleft popitem get len abs ord chr range enumerate zip isdigit isalpha isalnum
    heappush heappop bisect bisect_left bisect_right divmod gcd round float bool str int items keys values lower
    upper""".split()
)


def _nesting(node, functions, stack) -> int:
    """How deep the loops of the code nest. A bound with a higher power of one size lost a relation on the way."""

    def level(n) -> int:
        inner = [level(c) for c in ast.iter_child_nodes(n) if not isinstance(c, ast.FunctionDef)]
        deepest = max(inner, default=0)
        if isinstance(n, (ast.For, ast.While)):
            return 1 + deepest
        if isinstance(n, (ast.ListComp, ast.SetComp, ast.DictComp, ast.GeneratorExp)):
            return len(n.generators) + deepest
        if isinstance(n, ast.Call):
            name = n.func.attr if isinstance(n.func, ast.Attribute) else getattr(n.func, "id", "")
            if name in functions and isinstance(n.func, ast.Name):
                if name in stack:
                    return 1 + deepest
                return deepest + _nesting(functions[name].node, functions, (*stack, name))
            if any(k.arg == "key" for k in n.keywords):
                return 1 + deepest
            return deepest if name in _CONSTANT_CALLS else max(deepest, 1)
        if isinstance(n, ast.Compare) and any(isinstance(o, (ast.In, ast.NotIn)) for o in n.ops):
            return max(deepest, 1)
        if isinstance(n, ast.Slice) or (isinstance(n, ast.AugAssign) and isinstance(n.op, ast.Add)):
            return max(deepest, 1)
        if isinstance(n, ast.BinOp) and isinstance(n.op, (ast.Add, ast.Mult)):
            return max(deepest, 1)
        return deepest

    recursive = any(isinstance(n, ast.Call) and getattr(n.func, "id", None) == node.name for n in ast.walk(node))
    # A memoized function runs once for each combination of its arguments.
    count = len(node.args.args) if _memoized(node) else 1
    return max((level(s) for s in node.body), default=0) + (count if recursive else 0)


def _unbalanced(c: Cost) -> bool:
    """Whether a bound has the form a^2 + a*b, which usually means that the analysis lost a relation."""
    squares = {s for m in c.monos for s, p, _ in m if p >= 2}
    if len(squares) > 1:
        return True
    return any(any(o != m and s in {x for x, p, _ in o if p >= 1} for o in c.monos) for m in c.monos for s in squares
               if s in {x for x, p, _ in m if p >= 2})  # fmt: skip


def _bare(c: Cost) -> set[str]:
    return {s.removeprefix("2^").removesuffix("!") for s in c.symbols()}


# Work that one step of a search may do besides its own loop and calls. Each takes at most one pass over the choices.
_STEP_CALLS = frozenset(
    ["append", "pop", "add", "remove", "copy", "join", "list", "tuple", "len", "sum", "min", "max", "set", "range"]
)


def _backtracking(main: ast.FunctionDef, c: _Choices) -> tuple[Cost, Cost]:
    """A search that builds at most ``count`` different choices, and does at most one pass of work for each."""
    loops = [n for n in ast.walk(c.node) if isinstance(n, (ast.For, ast.While, ast.ListComp, ast.GeneratorExp))]
    outside = [n for n in _own_nodes(main) if isinstance(n, (ast.For, ast.While))] if c.node is not main else []
    for n in ast.walk(c.node):
        if isinstance(n, ast.Call):
            name = n.func.attr if isinstance(n.func, ast.Attribute) else getattr(n.func, "id", "")
            if name not in _STEP_CALLS and name != c.node.name:
                raise Unknown("recursion")
    if len(loops) > 1 or outside:
        raise Unknown("recursion")
    keeps = any(isinstance(n, ast.Attribute) and n.attr in ("append", "add") and getattr(n.value, "id", "") not in _path_names(c.node)
                for n in ast.walk(c.node))  # fmt: skip
    return c.count * c.depth, c.count * c.depth if keeps else c.depth


def _path_names(node) -> set[str]:
    """Containers that a step also removes from again."""
    return {
        getattr(n.func.value, "id", "")
        for n in ast.walk(node)
        if isinstance(n, ast.Call) and isinstance(n.func, ast.Attribute) and n.func.attr in ("pop", "remove")
    }


def _divide_and_conquer(analyzer: _Analyzer, size: Cost) -> tuple[Cost, Cost]:
    """Halving a list with two recursive calls: the work of one level, once per level."""
    main = analyzer.main
    if analyzer.stack != [main.name]:
        raise Unknown("recursion")
    # Measure one level by treating the recursive calls as free.
    analyzer.activations = lambda function, m: (m, ONE)
    time, space = analyzer.run()
    if time.degree() > size.degree():
        raise Unknown("divide and conquer with an expensive step")
    return size * size.log(), space + size
