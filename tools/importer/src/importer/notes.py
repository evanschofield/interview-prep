"""Writes tutor notes and solution texts from facts that the importer has verified.

The dataset has no such notes. The texts combine a paragraph about the recognized technique with facts from the tests,
such as "`nums` can be empty". They never contain code or the complete algorithm.
"""

import re
from functools import cache
from importlib.resources import files

import yaml

from .complexity import Result
from .patterns import NAMES, Technique


@cache
def techniques() -> dict[str, dict[str, str]]:
    """The texts of techniques.yaml."""
    return yaml.safe_load(files("importer").joinpath("techniques.yaml").read_text(encoding="utf-8"))


# How a further technique reads after "It also uses".
_ALSO = {
    "binary-search": "a binary search",
    "two-pointers": "two positions that move through the input",
    "stack": "a stack",
    "monotonic-stack": "a stack",
    "heap": "a priority queue",
    "breadth-first-search": "a breadth-first search",
    "depth-first-search": "a depth-first search",
    "prefix-sum": "running totals",
    "frequency-count": "counts of the values",
    "hash-map": "a map",
    "hash-set": "a set",
    "sorting": "sorting",
    "bit-manipulation": "bit operations",
    "greatest-common-divisor": "the greatest common divisor",
}


def input_facts(signature: dict, tests: list[dict]) -> list[str]:
    """Mistakes that at least one test of the problem catches."""
    out = []
    for i, p in enumerate(signature["params"]):
        name, t = f"`{p['name']}`", p["type"]
        values = [x["args"][i] for x in tests]
        kind = t["kind"]
        inner = t.get("of", {}).get("kind")
        if kind in ("list", "map", "string", "binary_tree", "linked_list", "graph") and any(
            len(v) == 0 for v in values
        ):
            if kind == "binary_tree":
                out.append(f"Reading a value of {name} before checking that the tree isn't empty.")
            else:
                out.append(f"Not thinking about an empty {name}.")
        elif kind in ("list", "string") and any(len(v) == 1 for v in values):
            what = "character" if kind == "string" else "item"
            out.append(f"Assuming that {name} has at least two {what}s. It can have just one.")
        if kind in ("int", "long", "float"):
            numbers = [float(v) for v in values]
            if min(numbers) < 0:
                out.append(f"Assuming that {name} is positive. It can be negative.")
            elif 0 in numbers:
                out.append(f"Forgetting that {name} can be 0.")
        if kind == "list" and inner in ("int", "long", "float"):
            if any(float(x) < 0 for v in values for x in v):
                out.append(f"Assuming that all values in {name} are positive. Some can be negative.")
        if kind == "list" and inner in ("int", "long", "float", "string"):
            if any(len(set(map(str, v))) < len(v) for v in values):
                out.append(f"Assuming that all values in {name} are different. Some can repeat.")
        if kind == "string":
            letters = "".join(values)
            if re.search("[A-Z]", letters) and re.search("[a-z]", letters):
                out.append(f"Overlooking that {name} can mix uppercase and lowercase letters.")
            if " " in letters:
                out.append(f"Overlooking that {name} can contain spaces.")
    return out


def result_facts(signature: dict, tests: list[dict]) -> list[str]:
    """Mistakes about special results, such as -1 for "not found"."""
    results = [x["expected"] for x in tests]
    kind = signature["returns"]["kind"]
    if kind == "nullable" and None in results:
        return ["Forgetting that the result can be `null`. Check when the statement asks for that."]
    if kind in ("int", "long"):
        numbers = [int(r) for r in results]
        if min(numbers) == -1 and sum(n < 0 for n in numbers) == numbers.count(-1) and max(numbers) >= 0:
            return ["Forgetting that the result can be `-1`. Check when the statement asks for that."]
        if kind == "long":
            return ["Using a 32-bit integer for the result. It can be larger than that."]
    if kind == "list" and [] in results and any(results):
        return ["Forgetting that the result can be an empty list. Check when that happens."]
    return []


def main_input(signature: dict) -> str:
    """The parameter that a note talks about: the first container, or else the first parameter."""
    params = signature["params"]
    named = next((p for p in params if p["type"]["kind"] not in ("int", "long", "float", "bool")), params[0])
    return f"`{named['name']}`"


def _goal(statement: str) -> str:
    """The sentence of the statement that says what to return."""
    has_output = "**Output**" in statement
    output = statement.split("**Output**", 1)[-1].split("\n**Notes**")[0] if has_output else statement
    for part in re.split(r"\n+|(?<=[.!?])\s+", output):
        if not has_output and not re.search(r"\breturn", part, re.I):
            continue
        text = re.sub(r"^\s*(?:[-*]\s+)?", "", part).strip().strip("*").strip()
        text = re.sub(r"^\(?\W*(list|map|integer|boolean|string|number|float)( of [\w ]+)?\W*[):]\W+(?=\w|`)", "", text)
        if "**" not in text and 12 <= len(text) <= 220 and text.count("`") % 2 == 0 and not text.endswith(":"):
            return text.rstrip(".")
    return ""


def tutor_notes(
    signature: dict, statement: str, tests: list[dict], technique: Technique, own: dict | None = None
) -> dict:
    """Builds the key insight, the common mistakes and the five hints. ``own`` replaces texts of the technique."""
    own = own or {}
    text = {k: v.replace("{x}", main_input(signature)) for k, v in (techniques()[technique.main] | own).items()}
    inputs, results = input_facts(signature, tests), result_facts(signature, tests)
    mistakes = [text["mistake"], *results, *inputs][:4]
    detail = next(iter(results + inputs), "")
    first = "Say in your own words what the function has to return"
    goal = _goal(statement)
    first += f'. The statement puts it like this: "{goal}".' if goal else "."
    if "detail" in own:
        first += f" A detail that is easy to miss: {own['detail']}"
    elif detail:
        first += f" A detail that is easy to miss: {_as_detail(detail)}"
    else:
        first += " Then check your understanding against the first example."
    fifth = (
        f"Take the first example and go through it by hand. After each step, write down {text['track']}. "
        "What changes, and what stays the same?"
    )
    return {
        "key_insight": text["insight"],
        "common_mistakes": mistakes,
        "hints": [first, text["slow"], text["property"], text["structure"], fifth],
    }


def _as_detail(mistake: str) -> str:
    """Turns a mistake into a neutral remark for the first hint."""
    for pattern, new in [
        (r"^Reading a value of (`\w+`) before.*", r"the tree in \1 can be empty."),
        (r"^Not thinking about an empty (`\w+`)\.", r"\1 can be empty."),
        (r"^Assuming that (`\w+`) has at least two \w+\. It can have just one\.", r"\1 can have a length of 1."),
        (r"^Assuming that all values in (`\w+`) are positive.*", r"values in \1 can be negative."),
        (r"^Assuming that all values in (`\w+`) are different.*", r"values in \1 can repeat."),
        (r"^Assuming that (`\w+`) is positive.*", r"\1 can be negative."),
        (r"^Forgetting that (.*?)\.( .*)?$", r"\1."),
        (r"^Overlooking that (.*)$", r"\1"),
        (r"^Using a 32-bit.*", "the result can be too large for a 32-bit integer."),
    ]:
        if re.match(pattern, mistake):
            return re.sub(pattern, new, mistake)
    return mistake


def _about(technique: Technique) -> dict:
    """The name, explanation and trade-offs of a solution."""
    text = techniques()[technique.main]
    explanation = text["explanation"]
    others = [_ALSO[x] for x in technique.also if x in _ALSO][:2]
    if others:
        explanation += f" It also uses {' and '.join(others)}."
    explanation += " This is the reference solution of the dataset, and it passes all tests of this problem."
    memory = "The memory counts the result and other data that the function creates, but not its input."
    return {
        "name": NAMES[technique.main],
        "explanation": explanation,
        "trade_offs": text["trade_offs"].replace("{x}", "the input") + " " + memory,
    }


def solution(technique: Technique, result: Result, code: str) -> dict:
    """Builds the reference solution with its explanation."""
    about = _about(technique)
    where = f", where {result.where}" if result.where else ""
    return {
        "name": about["name"],
        "explanation": about["explanation"],
        "time_complexity": result.time + where,
        "space_complexity": result.space,
        "trade_offs": about["trade_offs"],
        "code": {"python": code},
    }


def rewrite(problem: dict, own: dict | None = None):
    """Writes the notes and the texts of the solution again, after the technique, the statement or the tests changed."""
    main, *also = problem["patterns"]
    technique = Technique(main, also, problem["topics"])
    problem["tutor_notes"] = tutor_notes(problem["signature"], problem["statement"], problem["tests"], technique, own)
    problem["solutions"][0] |= _about(technique)
