"""Checks untrusted reference solutions and rewrites them to the form that the Python driver expects."""

import ast
import re
from dataclasses import dataclass, field

from .literals import Evaluator, Unsupported, parse
from .names import camel_case, round_trips, snake_case
from .values import Ambiguous, annotation, python_name

ALLOWED_IMPORTS = frozenset(
    [
        "typing",
        "collections",
        "heapq",
        "bisect",
        "math",
        "itertools",
        "functools",
        "string",
        "operator",
        "copy",
        "__future__",
    ]
)
# Input, output, reflection and anything else that a solution in our sandbox has no use for.
FORBIDDEN_NAMES = frozenset(
    [
        "open",
        "input",
        "print",
        "eval",
        "exec",
        "compile",
        "globals",
        "locals",
        "vars",
        "getattr",
        "setattr",
        "delattr",
        "id",
        "hash",
        "memoryview",
        "breakpoint",
        "help",
        "exit",
        "quit",
        "object",
        "type",
        "super",
        "__import__",
        "__builtins__",
        "__file__",
    ]
)
RANDOM_LIKE = frozenset(
    [
        "random",
        "secrets",
        "time",
        "datetime",
        "uuid",
        "os",
        "sys",
        "socket",
        "subprocess",
        "threading",
        "asyncio",
        "requests",
    ]
)


@dataclass
class Solution:
    """A checked reference solution."""

    tree: ast.Module
    lines: list[str]
    main: ast.FunctionDef
    params: list[str]
    nodes: dict[str, list[str]] = field(default_factory=dict)
    node_kinds: dict[str, str] = field(default_factory=dict)
    defaults: dict = field(default_factory=dict)


def imported_names(test_source: str, defined: set[str] | None = None) -> list[str]:
    """Returns the names that a test file imports from the solution.

    Many test files of the dataset have no import. For those, the names that both files share are used.
    """
    names = []
    for statement in parse(test_source).body:
        if isinstance(statement, ast.ImportFrom) and statement.module == "solution":
            names += [a.name if a.asname is None else "*" for a in statement.names]
        elif isinstance(statement, ast.Import) and any(a.name == "solution" for a in statement.names):
            names.append("*")
    if not names and defined:
        used = [n.id for n in ast.walk(parse(test_source)) if isinstance(n, ast.Name)]
        names = [n for n in dict.fromkeys(used) if n in defined]
    return names


def _node_class(c: ast.ClassDef) -> tuple[str, list[str]]:
    """Recognizes the usual linked list and tree node classes. Returns the kind and the constructor's fields."""
    if len([s for s in c.body if not isinstance(s, ast.Expr)]) != 1 or c.bases or c.decorator_list:
        raise Unsupported("solution defines a class")
    init = next((s for s in c.body if isinstance(s, ast.FunctionDef) and s.name == "__init__"), None)
    if init is None or init.args.vararg or init.args.kwonlyargs:
        raise Unsupported("solution defines a class")
    fields = [a.arg for a in init.args.args[1:]]
    stored = {}
    for s in init.body:
        if (
            isinstance(s, ast.Assign)
            and isinstance(s.targets[0], ast.Attribute)
            and isinstance(s.value, (ast.Name, ast.Constant))
        ):
            stored[s.targets[0].attr] = getattr(s.value, "id", None)
    # The node classes of the driver have exactly these fields.
    if any(stored.get(f) != f for f in fields) or "val" not in stored:
        raise Unsupported("node class has other fields")
    if set(stored) == {"val", "next"}:
        return "linked_list", fields
    if set(stored) == {"val", "left", "right"}:
        return "binary_tree", fields
    raise Unsupported("node class has other fields")


def normalize_nodes(source: str, test_source: str, question: str) -> tuple[str, str, str]:
    """Renames the usual node classes to those of the driver, such as ``Node`` with ``data`` to ``ListNode``."""
    for s in parse(source).body:
        if not isinstance(s, ast.ClassDef) or s.name == "Solution":
            continue
        stored = {
            n.attr
            for n in ast.walk(s)
            if isinstance(n, ast.Attribute) and getattr(n.value, "id", "") == "self" and isinstance(n.ctx, ast.Store)
        }
        links = stored & {"left", "right", "next"}
        values = stored - links
        kind = {frozenset(["next"]): "ListNode", frozenset(["left", "right"]): "TreeNode"}.get(frozenset(links))
        if kind is None or len(values) != 1 or not values <= {"val", "value", "data", "key"}:
            continue
        (value,) = values
        if s.name == kind and value == "val":
            continue
        changes = [(rf"\b{re.escape(s.name)}\b", kind)]
        if value != "val":
            changes += [(rf"\.{value}\b", ".val"), (rf"\b{value}(?=\s*=[^=])", "val"), (rf"(?<=\(self, ){value}\b", "val"),
                        (rf"(?<=self\.val = ){value}\b", "val")]  # fmt: skip
        for old, new in changes:
            source, test_source = re.sub(old, new, source), re.sub(old, new, test_source)
        question = re.sub(rf"\b{re.escape(s.name)}\b", kind, question) if s.name != "Node" else question
    return source, test_source, question


def _is_main_guard(s) -> bool:
    return isinstance(s, ast.If) and any(isinstance(n, ast.Name) and n.id == "__name__" for n in ast.walk(s.test))


def check(source: str, test_source: str) -> Solution:
    """Returns the solution if it is one plain function that only computes. Otherwise raises Unsupported."""
    source = source.replace("\r\n", "\n")
    if re.search(r"[\r\f\v\t\x00\x1e]", source):
        raise Unsupported("control characters in the source")
    tree = parse(source)
    functions = {s.name: s for s in tree.body if isinstance(s, ast.FunctionDef)}
    nodes, kinds = {}, {}
    for s in tree.body:
        if isinstance(s, ast.ClassDef):
            kind, fields = _node_class(s)
            if {"linked_list": "ListNode", "binary_tree": "TreeNode"}[kind] != s.name:
                raise Unsupported("node class has another name")
            nodes[s.name], kinds[s.name] = fields, kind
        elif isinstance(s, (ast.Import, ast.ImportFrom)):
            modules = [a.name for a in s.names] if isinstance(s, ast.Import) else [s.module or ""]
            for m in modules:
                root = m.split(".")[0]
                if root in RANDOM_LIKE:
                    raise Unsupported("uses randomness, the clock, the system or the network")
                if root not in ALLOWED_IMPORTS:
                    raise Unsupported("imports another module")
        elif not (
            isinstance(s, (ast.FunctionDef, ast.Assign, ast.AnnAssign))
            or _is_main_guard(s)
            or (isinstance(s, ast.Expr) and isinstance(s.value, ast.Constant))
        ):
            raise Unsupported("runs code on import")
    defined = {s.name for s in tree.body if isinstance(s, (ast.FunctionDef, ast.ClassDef))}
    tested = [n for n in dict.fromkeys(imported_names(test_source, defined)) if n not in nodes]
    if len(tested) > 1:
        # Some files also import helpers. Only assertions about one function can be converted.
        tested = _asserted(test_source, set(tested))
    if len(tested) != 1:
        raise Unsupported("tests don't test exactly one function")
    main = functions.get(tested[0])
    if main is None:
        raise Unsupported("tested name isn't a function")
    _check_function(main)
    _check_body(tree, main)
    params = [a.arg for a in main.args.args]
    given = main.args.defaults
    try:
        values = [Evaluator({}).eval(d) for d in given]
    except Unsupported as e:
        raise Unsupported("default that isn't a literal") from e
    defaults = dict(zip(params[len(params) - len(given) :], values, strict=True))
    return Solution(tree, source.split("\n"), main, params, nodes, kinds, defaults)


def _single_capital(name: str) -> bool:
    """A parameter such as N becomes n. A and I aren't possible, because they are also words."""
    return re.fullmatch(r"[B-HJ-Z]", name) is not None


def _asserted(test_source: str, names: set[str]) -> list[str]:
    """Returns the functions that assertions call, directly or through a variable."""
    found = []
    for n in ast.walk(parse(test_source)):
        if isinstance(n, (ast.Assert, ast.Assign)):
            found += [
                c.func.id for c in ast.walk(n) if isinstance(c, ast.Call) and getattr(c.func, "id", None) in names
            ]
    return list(dict.fromkeys(found))


def _check_function(main: ast.FunctionDef):
    a = main.args
    if a.vararg or a.kwarg or a.kwonlyargs or a.posonlyargs:
        raise Unsupported("variable or keyword-only parameters")
    if main.decorator_list:
        raise Unsupported("decorated function")
    if not 1 <= len(a.args) <= 8:
        raise Unsupported("number of parameters")
    if camel_case(main.name) is None or not all(round_trips(p.arg) or _single_capital(p.arg) for p in a.args):
        raise Unsupported("name doesn't fit all languages")
    if main.body[0].lineno == main.lineno:
        raise Unsupported("function on one line")


def _check_body(tree: ast.Module, main: ast.FunctionDef):
    docstrings = set()
    for n in ast.walk(tree):
        if isinstance(n, (ast.FunctionDef, ast.ClassDef, ast.Module)) and ast.get_docstring(n) is not None:
            docstrings.add(n.body[0].value)
    guards = [s for s in tree.body if _is_main_guard(s)]
    skipped = {id(n) for g in guards for n in ast.walk(g)}
    for n in ast.walk(tree):
        if id(n) in skipped:
            continue
        if isinstance(n, ast.Name) and (n.id in FORBIDDEN_NAMES or n.id.startswith("__")):
            raise Unsupported("uses input, output or reflection")
        if isinstance(n, ast.Attribute) and n.attr.startswith("__"):
            raise Unsupported("uses input, output or reflection")
        if isinstance(n, (ast.Global, ast.AsyncFunctionDef, ast.Await, ast.Yield, ast.YieldFrom, ast.Try, ast.With)):
            raise Unsupported("generators, exceptions, context managers or globals")
        if (
            isinstance(n, (ast.Constant, ast.JoinedStr))
            and n.end_lineno != n.lineno
            and n not in docstrings
            and not isinstance(getattr(n, "value", ""), (int, float))
        ):
            raise Unsupported("multi-line string")
    for s in tree.body:
        if (
            s is not main
            and not _is_main_guard(s)
            and any(isinstance(n, ast.Name) and n.id == main.name for n in ast.walk(s))
        ):
            raise Unsupported("helper calls the main function")


def declared_types(solution: Solution) -> tuple[list[dict], dict]:
    """Returns the annotated types of the parameters and of the result."""
    try:
        params = [annotation(a.annotation, solution.node_kinds) for a in solution.main.args.args]
        return params, annotation(solution.main.returns, solution.node_kinds)
    except RecursionError as e:
        raise Ambiguous("annotation isn't understood") from e


def _with_comments(lines: list[str], first: int) -> int:
    """Moves a zero-based start line up over the comments directly above it."""
    while first > 0 and lines[first - 1].strip().startswith("#"):
        first -= 1
    return first


def rewrite(solution: Solution, params: list[dict], returns: dict) -> str:
    """Moves the function into the class that the driver calls. Helper functions and constants stay outside."""
    main, lines = solution.main, list(solution.lines)
    calls = [n for s in main.body for n in ast.walk(s) if isinstance(n, ast.Name) and n.id == main.name]
    name = snake_case(camel_case(main.name) or main.name)
    for n in sorted(calls, key=lambda n: (n.lineno, n.col_offset), reverse=True):
        raw = lines[n.lineno - 1].encode()
        raw = raw[: n.col_offset] + f"self.{name}".encode() + raw[n.end_col_offset :]
        lines[n.lineno - 1] = raw.decode()
    body = main.body[1:] if ast.get_docstring(main) is not None else main.body
    if not body:
        raise Unsupported("empty function")
    if body[0].lineno == body[0].end_lineno and body[0].lineno <= main.body[0].lineno and body is not main.body:
        raise Unsupported("function on one line")
    start = max(_with_comments(lines, body[0].lineno - 1), main.body[0].lineno - 1 if body is main.body else 0)
    if body is main.body:
        start = _with_comments(lines, body[0].lineno - 1)
    arguments = "".join(f", {p}: {python_name(t)}" for p, t in zip(solution.params, params, strict=True))
    method = [f"    def {name}(self{arguments}) -> {python_name(returns)}:"]
    method += [("    " + line).rstrip() for line in lines[start : main.end_lineno]]

    outside: list[str] = []
    imports: list[ast.stmt] = []
    for s in solution.tree.body:
        if s is main or isinstance(s, ast.ClassDef) or _is_main_guard(s) or isinstance(s, ast.Expr):
            continue
        if isinstance(s, (ast.Import, ast.ImportFrom)):
            imports.append(s)
            continue
        first = s.decorator_list[0].lineno if isinstance(s, ast.FunctionDef) and s.decorator_list else s.lineno
        if outside and isinstance(s, ast.FunctionDef):
            outside += ["", ""]
        outside += [line.rstrip() for line in lines[_with_comments(lines, first - 1) : s.end_lineno]]
    code = "\n".join([*outside, *method])
    used = set(re.findall(r"\w+", code))
    head = [text for s in imports if (text := _import_line(s, used))]
    parts = [head, outside, ["class Solution:", *method]]
    return "\n\n\n".join("\n".join(p) for p in parts if p).replace("\n\n\n\n", "\n\n\n") + "\n"


def _import_line(s, used: set[str]) -> str:
    """Renders an import with only the names that the rewritten code still uses."""
    if isinstance(s, ast.ImportFrom) and s.module == "__future__":
        return ""
    names = [a for a in s.names if (a.asname or a.name).split(".")[0] in used or a.name == "*"]
    if not names:
        return ""
    text = ", ".join(a.name + (f" as {a.asname}" if a.asname else "") for a in names)
    return f"from {s.module} import {text}" if isinstance(s, ast.ImportFrom) else f"import {text}"
