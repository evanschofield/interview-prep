"""Second solutions, written from the statements and not from the dataset.

The tests and the reference solutions of the dataset come from the same source, so the sandbox can only show that they
agree. Here every problem has another solution, and a source of random inputs that keep the limits of the statement.
The reference solution runs in the sandbox on these inputs, and both results have to be the same. The second solutions
are our own code, so they run on the host.
"""

import copy
import json

from .. import limits
from ..config import (
    LARGE_BYTES,
    LARGE_BYTES_MEDIUM,
    LARGE_BYTES_TRIVIAL,
    MIN_TESTS,
    RANDOM_INPUTS,
)
from ..convert import _allowed, bounds
from ..values import SAFE_MAX
from . import solutions_1, solutions_2, solutions_3, solutions_4, solutions_5, solutions_6, solutions_7  # noqa: F401
from .inputs import MODES, Inputs
from .registry import SECOND, Second

__all__ = ["SECOND", "Second", "add_tests", "breaks_limits", "expected", "random_tests"]


def _form(value, t: dict):
    """Turns a result into the JSON form of the driver protocol."""
    kind = t["kind"]
    if value is None:
        return None
    if kind == "nullable":
        return _form(value, t["of"])
    if kind == "list":
        return [_form(v, t["of"]) for v in value]
    if kind == "map":
        pairs = value.items() if isinstance(value, dict) else value
        return [[_form(k, t["key"]), _form(v, t["value"])] for k, v in pairs]
    if kind == "long":
        return value if abs(value) <= SAFE_MAX else str(value)
    if kind == "float":
        return float(value)
    if kind == "int" and (isinstance(value, bool) or not -(2**31) <= value < 2**31):
        raise ValueError(f"{value} doesn't fit an int")
    return value


def _plain(value, t: dict):
    """Turns a large number, which is a string in JSON, back into a number."""
    if t["kind"] == "long" and isinstance(value, str):
        return int(value)
    if t["kind"] == "list":
        return [_plain(v, t["of"]) for v in value]
    return value


def expected(second: Second, problem: dict, args: list):
    """Returns the result of the second solution."""
    signature = problem["signature"]
    values = [_plain(copy.deepcopy(a), p["type"]) for a, p in zip(args, signature["params"], strict=True)]
    return _form(second.solve(*values), signature["returns"])


def breaks_limits(problem: dict, args: list) -> bool:
    """Whether an input breaks a limit that the statement or the constraints give."""
    params = problem["signature"]["params"]
    shown, types = [p["name"] for p in params], [p["type"] for p in params]
    text = "\n".join([problem["statement"], *problem["constraints"]])
    return not (
        limits.allowed(args, types, shown, list(limits.sentences(problem["statement"], problem["constraints"])))
        and _allowed(args, types, shown, bounds(text, shown), False)
    )


def _inputs(second: Second, problem: dict, seed: str, mode: str, most: int = 0) -> list:
    params = problem["signature"]["params"]
    args = second.inputs(Inputs(f"{second.slug} {seed}", mode, most))
    return [_form(a, p["type"]) for a, p in zip(args, params, strict=True)]


def random_tests(second: Second, problem: dict, count: int = RANDOM_INPUTS) -> list[dict]:
    """Returns different random inputs with the result of the second solution."""
    out = {}
    for i in range(count):
        args = _inputs(second, problem, str(i), MODES[i % len(MODES)])
        if breaks_limits(problem, args):
            raise ValueError(f"{second.slug}: an input breaks the limits: {json.dumps(args)[:300]}")
        key = json.dumps(args)
        if key not in out:
            out[key] = {"id": f"random-{i}", "visibility": "hidden", "args": args}
            out[key]["expected"] = expected(second, problem, args)
    return list(out.values())


def large_test(second: Second, problem: dict, most_bytes: int) -> dict | None:
    """Returns the largest input that fits the size and the limits, or None if the inputs have no lists or strings."""
    most = second.big
    while True:
        args = _inputs(second, problem, "large", "large", most)
        if len(json.dumps(args, separators=(",", ":"))) < 400:
            return None
        if len(json.dumps(args, separators=(",", ":"))) <= most_bytes:
            result = expected(second, problem, args)
            if len(json.dumps([args, result], separators=(",", ":"), ensure_ascii=False)) <= most_bytes:
                break
        most = most * 4 // 5
    if breaks_limits(problem, args):
        raise ValueError(f"{second.slug}: the large input breaks the limits")
    return {"id": "hidden-large", "visibility": "hidden", "args": args, "expected": result}


def add_tests(second: Second, problem: dict, trivial: bool) -> dict:
    """Returns the problem with the tests of the second solution: its special inputs and one large input."""
    tests = list(problem["tests"])
    known = {json.dumps(t["args"]) for t in tests}
    extra = [a for a in second.extra if json.dumps(a) not in known]
    first = sum(t["visibility"] == "hidden" for t in tests) + 1
    for i, args in enumerate(extra, first):
        if breaks_limits(problem, args):
            raise ValueError(f"{second.slug}: a special input breaks the limits: {json.dumps(args)[:300]}")
        tests.append(
            {
                "id": f"hidden-case-{i}",
                "visibility": "hidden",
                "args": args,
                "expected": expected(second, problem, args),
            }
        )
    size = LARGE_BYTES_MEDIUM if problem["difficulty"] != "easy" else LARGE_BYTES_TRIVIAL if trivial else LARGE_BYTES
    if len(tests) < MIN_TESTS:
        raise ValueError(f"{second.slug}: only {len(tests)} tests")
    large = large_test(second, problem, size)
    return problem | {"tests": tests + ([large] if large else [])}
