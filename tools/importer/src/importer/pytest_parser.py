"""Reads untrusted pytest files and extracts test cases that compare one call with a literal result."""

import ast
import copy
from dataclasses import dataclass

from .literals import MAX_ITEMS, Evaluator, Node, Unsupported, parse, set_field

MAX_CASES = 200


@dataclass
class Case:
    """One converted assertion. ``how`` is exact, truthy, unordered or float."""

    name: str
    args: list
    expected: object
    how: str = "exact"


@dataclass
class _Pending:
    """A call of the tested function whose result a variable holds."""

    args: list
    how: str = "exact"


@dataclass
class Parsed:
    """The result for one file: the cases, and a reason for each assertion that couldn't be converted."""

    cases: list[Case]
    rejected: list[str]


class _File:
    def __init__(
        self, function: str, params: list[str], nodes: dict[str, list[str]], defaults: dict, module: ast.Module
    ):
        self.function, self.params, self.nodes, self.defaults = function, params, nodes, defaults
        self.globals: dict = {}
        self.out = Parsed([], [])
        for statement in module.body:
            if isinstance(statement, ast.Assign):
                self.assign(statement, self.globals)

    # Values and calls

    def value(self, expr, env):
        return Evaluator(env, self.nodes).eval(expr)

    def call(self, expr, env) -> _Pending:
        """Converts a call of the tested function, or a name that holds its result."""
        if isinstance(expr, ast.Name) and isinstance(env.get(expr.id), _Pending):
            return env[expr.id]
        if not isinstance(expr, ast.Call):
            raise Unsupported("assertion doesn't use the function")
        if isinstance(expr.func, ast.Name) and expr.func.id in ("sorted", "set") and self.function not in env:
            if len(expr.args) == 1 and not expr.keywords:
                return _Pending(self.call(expr.args[0], env).args, "unordered")
            raise Unsupported("sorted with a key")
        name = expr.func.id if isinstance(expr.func, ast.Name) else None
        if name != self.function:
            raise Unsupported("assertion calls something else")
        args = [self.value(a, env) for a in expr.args]
        if len(args) > len(self.params):
            raise Unsupported("wrong number of arguments")
        given = dict(zip(self.params, args, strict=False))
        for keyword in expr.keywords:
            if keyword.arg not in self.params or keyword.arg in given:
                raise Unsupported("unknown keyword argument")
            given[keyword.arg] = self.value(keyword.value, env)
        given = self.defaults | given
        if len(given) != len(self.params):
            raise Unsupported("wrong number of arguments")
        # A copy, because later statements can change a node or the test can reuse a variable.
        return _Pending(copy.deepcopy([given[p] for p in self.params]))

    def assertion(self, test, env) -> tuple[_Pending, object, str]:
        """Returns the call, the expected value and how to compare them."""
        if isinstance(test, ast.UnaryOp) and isinstance(test.op, ast.Not):
            return self.call(test.operand, env), False, "truthy"
        if isinstance(test, ast.Call) and _dotted(test.func) in ("math.isclose", "isclose", "np.isclose"):
            return self.call(test.args[0], env), self.value(test.args[1], env), "float"
        if not isinstance(test, ast.Compare):
            return self.call(test, env), True, "truthy"
        if len(test.ops) != 1:
            raise Unsupported("chained comparison")
        op, left, right = test.ops[0], test.left, test.comparators[0]
        if isinstance(op, (ast.Lt, ast.LtE)):
            return self.closeness(left, env)
        if not isinstance(op, (ast.Eq, ast.Is)):
            raise Unsupported("comparison isn't an equality")
        if not self.mentions(left, env):
            left, right = right, left
        pending = self.call(left, env)
        if isinstance(right, ast.Call) and _dotted(right.func) in ("pytest.approx", "approx"):
            return pending, self.value(right.args[0], env), "float"
        if self.mentions(right, env):
            raise Unsupported("compares two results")
        return pending, self.value(right, env), pending.how

    def closeness(self, left, env):
        """Converts ``abs(f(x) - expected) < tolerance``."""
        if (
            isinstance(left, ast.Call)
            and _dotted(left.func) == "abs"
            and len(left.args) == 1
            and isinstance(left.args[0], ast.BinOp)
            and isinstance(left.args[0].op, ast.Sub)
        ):
            a, b = left.args[0].left, left.args[0].right
            if not self.mentions(a, env):
                a, b = b, a
            return self.call(a, env), self.value(b, env), "float"
        raise Unsupported("comparison isn't an equality")

    def mentions(self, expr, env) -> bool:
        return any(
            isinstance(n, ast.Name) and (n.id == self.function or isinstance(env.get(n.id), _Pending))
            for n in ast.walk(expr)
        )

    # Statements

    def assign(self, statement: ast.Assign, env):
        if len(statement.targets) != 1:
            raise Unsupported("chained assignment")
        target = statement.targets[0]
        try:
            value = self.call(statement.value, env) if self.mentions(statement.value, env) else None
            if value is None:
                value = self.value(statement.value, env)
        except Unsupported as e:
            # Only matters if an assertion uses the variable.
            value = e
        if isinstance(target, ast.Name):
            env[target.id] = value
        elif isinstance(target, (ast.Tuple, ast.List)) and isinstance(value, (list, tuple)):
            self.bind(target, value, env)
        elif isinstance(target, ast.Attribute):
            if isinstance(value, Unsupported):
                raise value
            owner = target.value
            if isinstance(owner, (ast.Name, ast.Attribute)):
                node = self.path(owner, env)
                set_field(node, target.attr, value)
            else:
                raise Unsupported("assignment target")
        else:
            raise Unsupported("assignment target")

    def path(self, expr, env) -> Node:
        """Follows ``root.left.right`` to a node."""
        if isinstance(expr, ast.Name):
            value = env.get(expr.id)
        else:
            value = self.path(expr.value, env).links.get(expr.attr)
        if not isinstance(value, Node):
            raise Unsupported("attribute of something that isn't a node")
        return value

    def bind(self, target, value, env):
        if isinstance(target, ast.Name):
            env[target.id] = value
            return
        if (
            not isinstance(target, (ast.Tuple, ast.List))
            or not isinstance(value, (list, tuple))
            or len(target.elts) != len(value)
        ):
            raise Unsupported("assignment target")
        for t, v in zip(target.elts, value, strict=True):
            self.bind(t, v, env)

    def body(self, statements, env, name):
        for s in statements:
            if isinstance(s, ast.Expr) and isinstance(s.value, ast.Constant):
                continue
            if isinstance(s, (ast.Pass, ast.Import, ast.ImportFrom)):
                continue  # A value that needs the module is unknown and gets rejected where it is used.
            if isinstance(s, ast.Assign):
                self.assign(s, env)
            elif isinstance(s, ast.Assert):
                try:
                    pending, expected, how = self.assertion(s.test, env)
                    if isinstance(expected, Node):
                        raise Unsupported("expected value is a node")
                    self.out.cases.append(Case(name, pending.args, copy.deepcopy(expected), how))
                    if len(self.out.cases) > MAX_CASES:
                        raise Unsupported("too many assertions")
                except Unsupported as e:
                    self.out.rejected.append(str(e))
            elif isinstance(s, ast.For) and not s.orelse:
                items = self.value(s.iter, env)
                if not isinstance(items, (list, tuple)) or len(items) > MAX_CASES:
                    raise Unsupported("loop")
                for item in items:
                    self.bind(s.target, item, env)
                    self.body(s.body, env, name)
            elif isinstance(s, ast.With):
                raise Unsupported("expects an exception")
            else:
                raise Unsupported(f"{type(s).__name__} statement")

    def test(self, node: ast.FunctionDef):
        rows = [{}]
        for decorator in node.decorator_list:
            if not isinstance(decorator, ast.Call) or _dotted(decorator.func) != "pytest.mark.parametrize":
                raise Unsupported("unknown decorator")
            if len(decorator.args) != 2:
                raise Unsupported("parametrize form")
            names, values = (self.value(a, dict(self.globals)) for a in decorator.args)
            names = [n.strip() for n in names.split(",")] if isinstance(names, str) else list(names)
            if not isinstance(values, (list, tuple)) or len(values) * len(rows) > MAX_CASES:
                raise Unsupported("parametrize form")
            grown = []
            for row in rows:
                for value in values:
                    value = (value,) if len(names) == 1 else value
                    if not isinstance(value, (list, tuple)) or len(value) != len(names):
                        raise Unsupported("parametrize form")
                    grown.append(row | dict(zip(names, value, strict=True)))
            rows = grown
        arguments = {a.arg for a in node.args.args}
        if arguments != set(rows[0]):
            raise Unsupported("fixtures")
        for row in rows:
            self.body(node.body, dict(self.globals) | copy.deepcopy(row), node.name)


def _dotted(expr) -> str:
    if isinstance(expr, ast.Name):
        return expr.id
    if isinstance(expr, ast.Attribute):
        return _dotted(expr.value) + "." + expr.attr
    return ""


def parse_tests(
    source: str,
    function: str,
    params: list[str],
    nodes: dict[str, list[str]] | None = None,
    defaults: dict | None = None,
) -> Parsed:
    """Extracts the test cases of ``function``. A file that can't be parsed at all raises Unsupported.

    ``defaults`` has the values of parameters that a call can leave out. The converted tests always have all arguments.
    """
    module = parse(source)
    file = _File(function, params, nodes or {}, defaults or {}, module)
    for statement in module.body:
        if isinstance(statement, ast.ClassDef):
            file.out.rejected.append("test class")
        if not isinstance(statement, ast.FunctionDef) or not statement.name.startswith("test"):
            continue
        try:
            file.test(statement)
        except Unsupported as e:
            file.out.rejected.append(str(e))
        except RecursionError:
            file.out.rejected.append("expression too deep or too long")
    return file.out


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
