"""Applies corrections.yaml, insights.yaml and the difficulties of reviewed.yaml to problems that are worth keeping."""

import copy
import json
from functools import cache
from importlib.resources import files

import yaml

from . import notes
from .bank import _slug
from .second import SECOND, breaks_limits, expected

# A solution still shows these techniques if a reviewer finds another one more important.
_STAY = frozenset(["hash-map", "hash-set", "sorting", "frequency-count", "breadth-first-search", "depth-first-search"])
_TEXTS = ("insight", "mistake", "slow", "property", "structure", "track", "detail")


@cache
def difficulties() -> dict[str, tuple[str, str]]:
    """Returns the corrected difficulties by question_id, with the reason."""
    text = files("importer").joinpath("reviewed.yaml").read_text(encoding="utf-8")
    return yaml.safe_load(text)["difficulty"]


@cache
def load() -> dict[str, dict]:
    """Returns the corrections by question_id, with the corrected difficulties."""
    folder = files("importer")
    out = yaml.safe_load(folder.joinpath("corrections.yaml").read_text(encoding="utf-8"))
    for question, (level, _) in difficulties().items():
        out[question] = out.get(question, {}) | {"difficulty": level}
    for question, c in yaml.safe_load(folder.joinpath("insights.yaml").read_text(encoding="utf-8")).items():
        out[question] = out.get(question, {}) | {k: v for k, v in c.items() if k != "title"}
    return out


def _replace(text: str, pairs: list[list[str]], name: str) -> str:
    for old, new in pairs:
        if text.count(old) != 1:
            raise ValueError(f"{name}: the text to replace is there {text.count(old)} times: {old[:80]}")
        text = text.replace(old, new)
    return text


def apply(problem: dict, corrections: dict[str, dict] | None = None) -> dict:
    """Returns the corrected problem, or the same one if it needs no correction."""
    c = (load() if corrections is None else corrections).get(problem["source"]["question_id"])
    if c is None:
        return problem
    p, name = copy.deepcopy(problem), problem["title"]
    p["statement"] = _replace(p["statement"], c.get("statement", []), name)
    p["constraints"] = c.get("constraints", p["constraints"])
    p["difficulty"] = c.get("difficulty", p["difficulty"])
    p["topics"] = c.get("topics", p["topics"])
    for param in p["signature"]["params"]:
        param["type"] = c.get("types", {}).get(param["name"], param["type"])
    for t in p["tests"] if "types" in c else []:
        t["args"] = [_convert(a, x["type"]) for a, x in zip(t["args"], p["signature"]["params"], strict=True)]
    if "technique" in c:
        others = [x for x in p["patterns"] if x in _STAY and x != c["technique"]]
        p["patterns"] = [c["technique"], *others][:4]
    if "also" in c:
        p["patterns"] = [p["patterns"][0], *c["also"]]
    solution = p["solutions"][0]
    code = _replace(solution["code"]["python"], c.get("code", []), name)
    solution["code"]["python"] = c.get("solution", code)
    solution["time_complexity"] = c.get("time", solution["time_complexity"])
    solution["space_complexity"] = c.get("space", solution["space_complexity"])
    _correct_tests(p, c)
    notes.rewrite(p, {k: c[k] for k in _TEXTS if k in c})
    if "code" in c or "solution" in c:
        solution["explanation"] = solution["explanation"].replace(
            "This is the reference solution of the dataset,", "This is the corrected reference solution of the dataset,"
        )
    return p


def _convert(value, t: dict):
    """Writes whole numbers without decimals if the corrected type is an integer."""
    if t["kind"] == "list":
        return [_convert(v, t["of"]) for v in value]
    if t["kind"] == "map":
        return [[k, _convert(v, t["value"])] for k, v in value]
    if t["kind"] == "int":
        if value != int(value):
            raise ValueError(f"{value} isn't an integer")
        return int(value)
    return value


def _correct_tests(p: dict, c: dict):
    if "examples" in c:
        second = SECOND[_slug(p["title"])]
        hidden = [t for t in p["tests"] if t["visibility"] == "hidden"]
        known = {json.dumps(args) for args in c["examples"]}
        p["tests"] = [
            {
                "id": f"example-{i}",
                "visibility": "sample",
                "args": args,
                "expected": expected(second, p, args),
            }
            for i, args in enumerate(c["examples"], 1)
        ] + [t for t in hidden if json.dumps(t["args"]) not in known]
    if "show" in c:
        _show(p, c["show"])
    p["tests"] = [t for t in p["tests"] if t["args"] not in c.get("drop", []) and not breaks_limits(p, t["args"])]
    shown = [t["id"] for t in p["tests"] if t["visibility"] == "sample"]
    if not shown:
        raise ValueError(f"{p['title']}: the corrected constraints leave no example")
    p["examples"] = [{"test_id": i} for i in shown]


def _show(p: dict, shown: list[list]):
    """Makes the tests with these inputs the examples. The old examples stay as hidden tests."""
    tests = {json.dumps(t["args"]): t for t in p["tests"]}
    examples = [tests.pop(json.dumps(args)) for args in shown]
    p["tests"] = [t | {"id": f"example-{i}", "visibility": "sample"} for i, t in enumerate(examples, 1)]
    for t in tests.values():
        if t["visibility"] == "sample":
            t = t | {"id": f"hidden-{t['id']}", "visibility": "hidden"}
        p["tests"].append(t)
