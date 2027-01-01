import json
from collections import Counter

import pytest

from importer import corrections, pipeline, sandbox, second
from importer.bank import _slug
from importer.config import BANK, LARGE_BYTES_MEDIUM
from importer.convert import Candidate
from importer.second.registry import Second


def bank():
    return [json.loads(f.read_text(encoding="utf-8")) for f in sorted(BANK.glob("*.json"))]


def test_every_problem_of_the_bank_has_a_second_solution():
    problems = bank()
    assert problems
    assert [p["title"] for p in problems if _slug(p["title"]) not in second.SECOND] == []


def test_second_solutions_agree_with_every_test_of_the_bank():
    """The expected values were confirmed by the reference solutions in the sandbox."""
    wrong = []
    for p in bank():
        solution = second.SECOND[_slug(p["title"])]
        for t in p["tests"]:
            actual = second.expected(solution, p, t["args"])
            if not sandbox.matches(t["expected"], actual, p["signature"]["returns"], p["comparator"]):
                wrong.append((p["slug"], t["id"]))
    assert wrong == []


def test_no_test_of_the_bank_breaks_a_limit():
    assert [(p["slug"], t["id"]) for p in bank() for t in p["tests"] if second.breaks_limits(p, t["args"])] == []


def test_random_inputs_keep_the_limits_and_are_repeatable():
    for p in bank():
        solution = second.SECOND[_slug(p["title"])]
        # random_tests raises an error if an input breaks a limit.
        assert second.random_tests(solution, p, 8) == second.random_tests(solution, p, 8), p["slug"]


SUM = {
    "title": "Add",
    "difficulty": "medium",
    "statement": "Add the numbers.",
    "constraints": ["`1 <= nums.length <= 1000`"],
    "comparator": {"kind": "exact"},
    "signature": {
        "params": [{"name": "nums", "type": {"kind": "list", "of": {"kind": "int"}}}],
        "returns": {"kind": "int"},
    },
    "tests": [{"id": "example-1", "visibility": "sample", "args": [[i]], "expected": i} for i in range(9)],
    "source": {"question_id": "Q"},
    "solutions": [
        {
            "code": {"python": "return 1"},
            "explanation": "This is the reference solution of the dataset, so read it.",
            "time_complexity": "O(n)",
            "space_complexity": "O(1)",
        }
    ],
    "tutor_notes": {"hints": ['The statement puts it like this: "Add the numbers.". Start there.']},
}


def adder(most=10):
    return Second("add", lambda r: [r.ints(1, 1000, 0, most)], sum, [[[2**30]]], 1000)


def test_results_must_fit_the_type():
    assert second.expected(adder(), SUM, [[1, 2]]) == 3
    with pytest.raises(ValueError, match="doesn't fit an int"):
        second.expected(adder(), SUM, [[2**31 - 1, 1]])


def test_inputs_outside_the_limits_are_found():
    assert second.breaks_limits(SUM, [[]])
    assert not second.breaks_limits(SUM, [[1]])


def test_medium_problems_get_a_large_test():
    large = second.add_tests(adder(), SUM, False)["tests"][-1]
    assert large["id"] == "hidden-large"
    assert large["expected"] == sum(large["args"][0])
    assert 400 <= len(json.dumps(large["args"])) <= 2 * LARGE_BYTES_MEDIUM


def test_a_problem_is_rejected_if_the_solutions_differ_or_one_is_missing(monkeypatch, tmp_path):
    def run(jobs, _):
        # The reference solution of "Add" forgets the first number, and the one of "Sum" is right.
        return [
            {"status": "ok", "outputs": [sum(t["args"][0][skip:]) for t in p["tests"]]}
            for skip, p in zip((1, 0), jobs, strict=True)
        ]

    good = SUM | {"title": "Sum"}
    monkeypatch.setattr(second, "SECOND", {"add": adder(), "sum": adder()})
    monkeypatch.setattr(sandbox, "job", lambda _, p: p)
    monkeypatch.setattr(sandbox, "verdict", verdict)
    monkeypatch.setattr(pipeline, "run_jobs", lambda jobs, n: run([j for j, _ in jobs], n))
    monkeypatch.setattr(pipeline, "CACHE", tmp_path)
    found = [Candidate(p, 1, "", "", "", []) for p in (SUM, good, SUM | {"title": "Other"})]
    agreed, rejected = pipeline.compare(found, 1)
    assert [c.problem["title"] for c in agreed] == ["Sum"]
    assert rejected == Counter({("Second solution", "gives another result"): 1, ("Second solution", "is missing"): 1})
    saved = json.loads((tmp_path / "differences.json").read_text(encoding="utf-8"))
    assert saved[0]["second"] != saved[0]["reference"]


def verdict(p, result):
    same = [t["expected"] for t in p["tests"]] == result["outputs"]
    return "ok" if same else "gives a wrong result"


def test_corrections_change_the_text_the_code_and_the_tests():
    c = {
        "statement": [["Add the numbers.", "Return the sum."]],
        "code": [["return 1", "return sum(nums)"]],
        "constraints": ["`1 <= nums.length <= 5`"],
        "difficulty": "easy",
        "time": "O(n) for one pass",
        "drop": [[[8]]],
    }
    p = corrections.apply(SUM, {"Q": c})
    assert p["statement"] == "Return the sum."
    assert p["solutions"][0]["code"]["python"] == "return sum(nums)"
    assert p["solutions"][0]["explanation"].startswith("This is the corrected reference solution")
    assert p["difficulty"] == "easy"
    assert len(p["tests"]) == 8
    # The hint quoted the old sentence.
    assert p["tutor_notes"]["hints"] == ["Start there."]
    assert corrections.apply(SUM, {}) is SUM


def test_a_correction_that_no_longer_fits_is_an_error():
    with pytest.raises(ValueError, match="0 times"):
        corrections.apply(SUM, {"Q": {"statement": [["Multiply", "Add"]]}})
