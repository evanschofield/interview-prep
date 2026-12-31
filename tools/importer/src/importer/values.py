"""Infers language-neutral types from the values in tests and from annotations."""

import ast
import json
import math

from .literals import Node, Unsupported

INT_MAX = 2**31 - 1
LONG_MAX = 2**63 - 1
SAFE_MAX = 2**53 - 1

UNKNOWN = {"kind": "unknown"}
NONE = {"kind": "none"}


class Ambiguous(Exception):
    """No single type fits all values. The message is the reason."""


def _list(of):
    return {"kind": "list", "of": of}


def observe(value, tree_fields: dict[str, str] | None = None) -> dict:
    """Returns the type of one value. ``tree_fields`` maps node classes to linked_list or binary_tree."""
    if value is None:
        return NONE
    if isinstance(value, bool):
        return {"kind": "bool"}
    if isinstance(value, int):
        if not -LONG_MAX - 1 <= value <= LONG_MAX:
            raise Ambiguous("integer above 64 bits")
        return {"kind": "int" if -INT_MAX - 1 <= value <= INT_MAX else "long"}
    if isinstance(value, float):
        if not math.isfinite(value):
            raise Ambiguous("infinite float")
        return {"kind": "float"}
    if isinstance(value, str):
        return {"kind": "string"}
    if isinstance(value, Node):
        return {"kind": (tree_fields or {})[value.cls]}
    if isinstance(value, (list, tuple)):
        of = UNKNOWN
        for item in value:
            of = unify(of, observe(item, tree_fields))
        return _list(of)
    if isinstance(value, dict):
        key = item = UNKNOWN
        for k, v in value.items():
            key, item = unify(key, observe(k, tree_fields)), unify(item, observe(v, tree_fields))
        return {"kind": "map", "key": key, "value": item}
    raise Ambiguous("sets")


def unify(a: dict, b: dict) -> dict:
    """Returns the narrowest type that holds the values of both types."""
    if a == b or b == UNKNOWN:
        return a
    if a == UNKNOWN:
        return b
    ka, kb = a["kind"], b["kind"]
    if "none" in (ka, kb):
        other = b if ka == "none" else a
        return other if other["kind"] in ("nullable", "none", *NODES) else {"kind": "nullable", "of": other}
    if "nullable" in (ka, kb):
        inner = unify(a["of"] if ka == "nullable" else a, b["of"] if kb == "nullable" else b)
        return {"kind": "nullable", "of": inner}
    numbers = ("int", "long", "float")
    if ka in numbers and kb in numbers:
        return {"kind": numbers[max(numbers.index(ka), numbers.index(kb))]}
    if ka == kb == "list":
        return _list(unify(a["of"], b["of"]))
    if ka == kb == "map":
        return {"kind": "map", "key": unify(a["key"], b["key"]), "value": unify(a["value"], b["value"])}
    raise Ambiguous("mixed types")


NODES = ("linked_list", "binary_tree")

_SCALARS = {"int": "int", "float": "float", "bool": "bool", "str": "string"}


def annotation(expr: ast.expr | None, node_kinds: dict[str, str] | None = None) -> dict:
    """Converts an annotation. Parts that say nothing, such as Any, become unknown."""
    if expr is None:
        return UNKNOWN
    if isinstance(expr, ast.Constant):
        if expr.value is None:
            return NONE
        if isinstance(expr.value, str) and len(expr.value) < 200:
            try:
                return annotation(ast.parse(expr.value, mode="eval").body, node_kinds)
            except (SyntaxError, ValueError, RecursionError, MemoryError) as e:
                raise Ambiguous("annotation isn't understood") from e
    name = expr.attr if isinstance(expr, ast.Attribute) else getattr(expr, "id", None)
    if isinstance(expr, (ast.Name, ast.Attribute)):
        if name in _SCALARS:
            return {"kind": _SCALARS[name]}
        if name in (node_kinds or {}):
            return {"kind": node_kinds[name]}
        if name in ("list", "List", "tuple", "Tuple"):
            return _list(UNKNOWN)
        if name in ("dict", "Dict"):
            return {"kind": "map", "key": UNKNOWN, "value": UNKNOWN}
        if name in ("Any", "object"):
            return UNKNOWN
        raise Ambiguous("annotation isn't understood")
    if isinstance(expr, ast.BinOp) and isinstance(expr.op, ast.BitOr):
        return unify(annotation(expr.left, node_kinds), annotation(expr.right, node_kinds))
    if isinstance(expr, ast.Subscript):
        outer = expr.value.attr if isinstance(expr.value, ast.Attribute) else getattr(expr.value, "id", None)
        inner = expr.slice.elts if isinstance(expr.slice, ast.Tuple) else [expr.slice]
        inner = [annotation(x, node_kinds) for x in inner if not _ellipsis(x)]
        if outer in ("list", "List", "tuple", "Tuple") and inner:
            of = UNKNOWN
            for x in inner:
                of = unify(of, x)
            return _list(of)
        if outer in ("dict", "Dict") and len(inner) == 2:
            return {"kind": "map", "key": inner[0], "value": inner[1]}
        if outer in ("Optional", "Union") and inner:
            of = NONE if outer == "Optional" else UNKNOWN
            for x in inner:
                of = unify(of, x)
            return of
    raise Ambiguous("annotation isn't understood")


def _ellipsis(expr) -> bool:
    return isinstance(expr, ast.Constant) and expr.value is Ellipsis


def infer(values: list, declared: dict, tree_fields: dict[str, str] | None = None) -> dict:
    """Combines the types of all values of one parameter with its annotation."""
    seen = UNKNOWN
    for value in values:
        seen = unify(seen, observe(value, tree_fields))
    if declared != UNKNOWN:
        both = unify(seen, declared)
        # The tests may show less than the annotation, but never something outside it.
        if both != unify(declared, _widened(seen, declared)):
            raise Ambiguous("tests contradict the annotation")
        seen = both
    _complete(seen)
    return seen


def _widened(seen, declared):
    """Allows 64-bit values where the annotation says int, because Python doesn't tell them apart."""
    if seen["kind"] == "float" and declared["kind"] in ("int", "long"):
        raise Ambiguous("tests contradict the annotation")
    if declared["kind"] == "nullable" and seen["kind"] != "nullable":
        return _widened(seen, declared["of"])
    if seen["kind"] == "nullable" and declared["kind"] not in ("nullable", "unknown"):
        raise Ambiguous("tests contradict the annotation")
    for part in ("of", "key", "value"):
        if part in seen and part in declared:
            _widened(seen[part], declared[part])
    return seen


def _complete(t: dict):
    if t["kind"] in ("unknown", "none"):
        raise Ambiguous("type can't be determined")
    if t["kind"] == "map" and t["key"]["kind"] not in ("int", "long", "string"):
        raise Ambiguous("map key isn't an integer or string")
    if t["kind"] == "nullable" and t["of"]["kind"] in ("list", "map") and _depth(t) > 3:
        raise Ambiguous("type is too complex")
    if _depth(t) > 4:
        raise Ambiguous("type is too complex")
    for part in ("of", "key", "value"):
        if part in t:
            _complete(t[part])


def _depth(t: dict) -> int:
    return 1 + max((_depth(t[p]) for p in ("of", "key", "value") if p in t), default=0)


def to_json(value, t: dict):
    """Converts a value to the JSON encoding of the driver protocol."""
    kind = t["kind"]
    if kind == "nullable":
        return None if value is None else to_json(value, t["of"])
    if kind == "list":
        return [to_json(v, t["of"]) for v in value]
    if kind == "map":
        return [[to_json(k, t["key"]), to_json(v, t["value"])] for k, v in value.items()]
    if kind == "long":
        return value if abs(value) <= SAFE_MAX else str(value)
    if kind == "string":
        try:
            value.encode()
        except UnicodeEncodeError as e:
            raise Unsupported("string isn't valid Unicode") from e
        return value
    if kind == "linked_list":
        return _chain(value)
    if kind == "binary_tree":
        return _levels(value)
    return value


def _chain(node) -> list:
    out = []
    while node is not None:
        if node.val is None or len(out) > 5_000:
            raise Unsupported("linked list with a cycle or an empty node")
        out.append(node.val)
        node = node.links.get("next")
    return out


def _levels(root) -> list:
    out, level = [], [root]
    for node in level:
        if node is None:
            out.append(None)
            continue
        if node.val is None or len(level) > 5_000:
            raise Unsupported("tree with a cycle or an empty node")
        out.append(node.val)
        level += [node.links.get("left"), node.links.get("right")]
    while out and out[-1] is None:
        out.pop()
    return out


def python_name(t: dict) -> str:
    """Returns the type as Python code, like pythonType in names.go."""
    kind = t["kind"]
    if kind == "list":
        return f"list[{python_name(t['of'])}]"
    if kind == "map":
        return f"dict[{python_name(t['key'])}, {python_name(t['value'])}]"
    if kind == "nullable":
        return python_name(t["of"]).removesuffix(" | None") + " | None"
    names = {"long": "int", "string": "str", "linked_list": "ListNode | None", "binary_tree": "TreeNode | None"}
    return names.get(kind, kind)


def contains(t: dict, kind: str) -> bool:
    """Reports whether a type contains a kind at any level."""
    return t["kind"] == kind or any(contains(t[p], kind) for p in ("of", "key", "value") if p in t)


def key(value) -> str:
    """Returns a text that is equal for equal JSON values."""
    return json.dumps(value, ensure_ascii=False, separators=(",", ":"))
