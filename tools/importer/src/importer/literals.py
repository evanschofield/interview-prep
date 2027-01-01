"""A small evaluator for literal values in untrusted test code.

It folds constants, such as ``[0] * 3`` or ``list(range(5))``, by walking the syntax tree. It never calls ``eval`` and
has hard limits on size, so hostile input can't run code or use up memory.
"""

import ast
from dataclasses import dataclass, field

MAX_SOURCE = 64 * 1024
MAX_ITEMS = 20_000
MAX_DIGITS_BITS = 256
MAX_DEPTH = 60
MAX_WORK = 2_000_000


class Unsupported(Exception):
    """The code isn't a literal value or a form that the importer converts. The message is the reason."""


@dataclass
class Node:
    """A linked list or tree node that a test builds with a constructor of the solution."""

    cls: str
    val: object = None
    links: dict = field(default_factory=dict)


def parse(source: str) -> ast.Module:
    """Parses untrusted source code. Every failure becomes Unsupported."""
    if len(source) > MAX_SOURCE:
        raise Unsupported("source too long")
    try:
        return ast.parse(source)
    except (SyntaxError, ValueError, RecursionError, MemoryError) as e:
        raise Unsupported("not valid Python") from e


def size(value) -> int:
    """Counts the scalars and characters in a value.

    Counting stops at a limit, because a node cycle never ends and ``[[x] * 9999] * 9999`` is far larger than it looks.
    """
    count, stack = 0, [value]
    while stack and count <= MAX_ITEMS:
        v = stack.pop()
        count += 1 + (len(v) if isinstance(v, str) else 0)
        if isinstance(v, (list, tuple, set)):
            stack.extend(v)
        elif isinstance(v, dict):
            count += len(v)
            stack.extend(v.values())
        elif isinstance(v, Node):
            stack.extend(v.links.values())
    return count


@dataclass
class Budget:
    """The work that is left for all expressions of a file.

    A limit for each expression isn't enough. In ``x = [x, x]``, repeated 60 times, every line is small, but the value
    doubles each time.
    """

    left: int = MAX_WORK

    def spend(self, amount: int):
        """Counts work, and raises Unsupported if the file needs too much."""
        self.left -= amount
        if self.left < 0:
            raise Unsupported("file needs too much work")


def _size(value) -> int:
    return len(value) if isinstance(value, (str, list, tuple, dict, set)) else 1


def _limit(value, budget: Budget):
    # Strings and numbers cost one step. Lists cost what is in them, at every level.
    amount = size(value) if isinstance(value, (list, tuple, dict, set)) else 1
    budget.spend(amount)
    if max(amount, _size(value)) > MAX_ITEMS:
        raise Unsupported("value too large")
    if isinstance(value, int) and value.bit_length() > MAX_DIGITS_BITS:
        raise Unsupported("integer too large")
    return value


class Evaluator:
    """Evaluates expressions. ``env`` maps the names of variables to values, and ``nodes`` node classes to fields."""

    def __init__(self, env: dict, nodes: dict[str, list[str]] | None = None, budget=None):
        self.env = env
        self.budget = budget or Budget()
        self.nodes = nodes or {}
        self.depth = 0
        self.steps = 0

    def eval(self, node: ast.expr):
        """Returns the value of an expression, or raises Unsupported."""
        self.depth += 1
        self.steps += 1
        if self.depth > MAX_DEPTH or self.steps > 10 * MAX_ITEMS:
            self.depth -= 1
            raise Unsupported("expression too deep or too long")
        try:
            handler = getattr(self, "_" + type(node).__name__.lower(), None)
            if handler is None:
                raise Unsupported(f"{type(node).__name__} isn't a literal")
            return _limit(handler(node), self.budget)
        except (TypeError, ValueError, ZeroDivisionError, OverflowError, IndexError, KeyError, AttributeError) as e:
            raise Unsupported("expression fails") from e
        finally:
            self.depth -= 1

    def _constant(self, node):
        if node.value is None or type(node.value) in (bool, int, float, str):
            return node.value
        raise Unsupported(f"{type(node.value).__name__} values")

    def _items(self, items):
        return [self.eval(x) for x in items]

    def _list(self, node):
        return self._items(node.elts)

    def _tuple(self, node):
        return tuple(self._items(node.elts))

    def _set(self, node):
        return set(self._items(node.elts))

    def _dict(self, node):
        if None in node.keys:
            raise Unsupported("dictionary unpacking")
        return dict(zip(self._items(node.keys), self._items(node.values), strict=True))

    def _name(self, node):
        if node.id not in self.env:
            raise Unsupported("unknown name")
        value = self.env[node.id]
        if isinstance(value, Unsupported):
            raise value
        return value

    def _unaryop(self, node):
        value = self.eval(node.operand)
        if isinstance(node.op, ast.Not):
            return not value
        if not isinstance(value, (int, float)):
            raise Unsupported("operator on a non-number")
        if isinstance(node.op, ast.USub):
            return -value
        if isinstance(node.op, ast.UAdd):
            return value
        raise Unsupported("operator")

    def _binop(self, node):
        a, b = self.eval(node.left), self.eval(node.right)
        if isinstance(a, Node) or isinstance(b, Node):
            raise Unsupported("operator on a node")
        match node.op:
            case ast.Add():
                if _size(a) + _size(b) > MAX_ITEMS:
                    raise Unsupported("value too large")
                return a + b
            case ast.Sub() if isinstance(a, (int, float)):
                return a - b
            case ast.Mult():
                count = a if isinstance(a, int) else b if isinstance(b, int) else 1
                sequence = b if isinstance(a, int) else a
                if not isinstance(sequence, (int, float)) and _size(sequence) * max(count, 0) > MAX_ITEMS:
                    raise Unsupported("value too large")
                return a * b
            case ast.Div() if isinstance(a, (int, float)):
                return a / b
            case ast.FloorDiv() if isinstance(a, (int, float)):
                return a // b
            case ast.Mod() if isinstance(a, (int, float)):
                return a % b
            case ast.Pow() if isinstance(a, (int, float)) and isinstance(b, int) and abs(b) <= MAX_DIGITS_BITS:
                if isinstance(a, int) and a.bit_length() * abs(b) > 8 * MAX_DIGITS_BITS:
                    raise Unsupported("integer too large")
                return a**b
        raise Unsupported("operator")

    def _listcomp(self, node):
        """Evaluates simple comprehensions, such as ``[[0] * 3 for _ in range(3)]``."""
        if len(node.generators) != 1:
            raise Unsupported("ListComp isn't a literal")
        generator = node.generators[0]
        items = self.eval(generator.iter)
        if (
            not isinstance(items, (list, tuple, str))
            or not isinstance(generator.target, ast.Name)
            or generator.is_async
        ):
            raise Unsupported("ListComp isn't a literal")
        name, outer = generator.target.id, self.env
        out = []
        for item in items:
            self.env = outer | {name: item}
            try:
                if all(self.eval(test) for test in generator.ifs):
                    out.append(self.eval(node.elt))
            finally:
                self.env = outer
        return out

    def _compare(self, node):
        if len(node.ops) != 1:
            raise Unsupported("Compare isn't a literal")
        a, b = self.eval(node.left), self.eval(node.comparators[0])
        match node.ops[0]:
            case ast.Eq():
                return a == b
            case ast.NotEq():
                return a != b
            case ast.Lt() if isinstance(a, (int, float)):
                return a < b
            case ast.Gt() if isinstance(a, (int, float)):
                return a > b
        raise Unsupported("Compare isn't a literal")

    def _subscript(self, node):
        value, index = self.eval(node.value), node.slice
        if not isinstance(value, (list, tuple, str, dict)) or isinstance(index, ast.Slice):
            raise Unsupported("subscript")
        return value[self.eval(index)]

    def _call(self, node):
        if not isinstance(node.func, ast.Name) or node.func.id in self.env:
            raise Unsupported("call to a method")
        name = node.func.id
        if name in self.nodes:
            return self._construct(name, node)
        if node.keywords:
            raise Unsupported("call with keywords")
        args = self._items(node.args)
        match name, args:
            case "range", _ if 1 <= len(args) <= 3 and all(type(a) is int for a in args):
                r = range(*args)
                if len(r) > MAX_ITEMS:
                    raise Unsupported("value too large")
                return list(r)
            case "list", [] | [list() | tuple() | str()]:
                return list(*args)
            case "tuple", [] | [list() | tuple()]:
                return tuple(*args)
            case "set", [] | [list() | tuple() | set()]:
                return set(*args)
            case "dict", []:
                return {}
            case "sorted", [list() | tuple() | set()]:
                return sorted(args[0])
            case "len", [str() | list() | tuple() | dict() | set()]:
                return len(args[0])
            case "sum", [list() | tuple()] if all(type(a) in (int, float) for a in args[0]):
                return sum(args[0])
            case "str", [int()] if type(args[0]) is int:
                return str(args[0])
        raise Unsupported("call to a function")

    def _construct(self, name, node):
        fields = self.nodes[name]
        value = Node(name)
        if len(node.args) > len(fields):
            raise Unsupported("node constructor")
        given = dict(zip(fields, node.args, strict=False))
        for keyword in node.keywords:
            if keyword.arg not in fields:
                raise Unsupported("node constructor")
            given[keyword.arg] = keyword.value
        for key, expr in given.items():
            set_field(value, key, self.eval(expr))
        return value


def set_field(node: Node, name: str, value):
    """Sets the value or a link of a node, as ``node.left = value`` does."""
    if name in ("val", "value", "data", "key"):
        if type(value) is not int:
            raise Unsupported("node value isn't an integer")
        node.val = value
    elif name in ("left", "right", "next") and (value is None or isinstance(value, Node)):
        node.links[name] = value
    else:
        raise Unsupported("node field")
