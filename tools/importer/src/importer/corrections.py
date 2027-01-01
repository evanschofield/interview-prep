"""Applies the corrections of corrections.yaml and reviewed.yaml to problems that are worth keeping."""

import copy
import json
import re
from functools import cache
from importlib.resources import files

import yaml

from .bank import _slug
from .second import SECOND, breaks_limits, expected

_QUOTE = re.compile(r'The statement puts it like this: "(.*?)"\. ', re.S)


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
    return out


def _replace(text: str, pairs: list[list[str]], name: str) -> str:
    for old, new in pairs:
        if text.count(old) != 1:
            raise ValueError(f"{name}: the text to replace is there {text.count(old)} times: {old[:80]}")
        text = text.replace(old, new)
    return text


def _words(text: str) -> str:
    return " ".join(re.findall(r"\w+", text.lower()))


def apply(problem: dict, corrections: dict[str, dict] | None = None) -> dict:
    """Returns the corrected problem, or the same one if it needs no correction."""
    c = (load() if corrections is None else corrections).get(problem["source"]["question_id"])
    if c is None:
        return problem
    p, name = copy.deepcopy(problem), problem["title"]
    p["statement"] = _replace(p["statement"], c.get("statement", []), name)
    p["constraints"] = c.get("constraints", p["constraints"])
    p["difficulty"] = c.get("difficulty", p["difficulty"])
    solution = p["solutions"][0]
    code = _replace(solution["code"]["python"], c.get("code", []), name)
    solution["code"]["python"] = c.get("solution", code)
    if "code" in c or "solution" in c:
        solution["explanation"] = solution["explanation"].replace(
            "This is the reference solution of the dataset,", "This is the corrected reference solution of the dataset,"
        )
    solution["time_complexity"] = c.get("time", solution["time_complexity"])
    solution["space_complexity"] = c.get("space", solution["space_complexity"])
    # A hint that quotes a corrected sentence would contradict the statement.
    statement = _words(p["statement"])
    p["tutor_notes"]["hints"] = [
        _QUOTE.sub(lambda m: m[0] if _words(m[1]) in statement else "", h) for h in p["tutor_notes"]["hints"]
    ]
    _correct_tests(p, c)
    return p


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
    p["tests"] = [t for t in p["tests"] if t["args"] not in c.get("drop", []) and not breaks_limits(p, t["args"])]
    shown = [t["id"] for t in p["tests"] if t["visibility"] == "sample"]
    if not shown:
        raise ValueError(f"{p['title']}: the corrected constraints leave no example")
    p["examples"] = [{"test_id": i} for i in shown]
