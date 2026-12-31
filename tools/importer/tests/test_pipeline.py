import pytest

from importer import bank, known, pipeline, sandbox, select
from importer.convert import Candidate, Rejected, convert

ROW = {
    "question_id": "Algorithm_1_I",
    "question": """Write a function `count_steps(readings: List[int], limit: int) -> int` that counts how often the value
of a step counter goes above a limit between two neighboring readings. A reading that is equal to the limit is not above it.

**Input**
- `readings` (List[int]): the values of the counter in the order in which they were read.
- `limit` (int): the limit.

**Output**
- Return the number of readings above the limit whose previous reading was not above it.

**Constraints**
- `0 <= len(readings) <= 100`
""",
    "solution": """def count_steps(readings, limit):
    count = 0
    for i in range(1, len(readings)):
        if readings[i] > limit and readings[i - 1] <= limit:
            count += 1
    return count
""",
    "test": """from solution import count_steps

def test_basic():
    assert count_steps([1, 5, 1, 6], 3) == 2
    assert count_steps([5, 5, 5], 3) == 0

def test_empty():
    assert count_steps([], 1) == 0

def test_more():
    assert count_steps([0, 2], 1) == 1
    assert count_steps([3, 4, 9], 3) == 1
""",
    "gpt_pass_percentage": 0.9,
    "gpt_difficulty": "easy",
    "benchmark_similarity": 0.1,
}


def test_conversion():
    p = convert(ROW).problem
    assert p["signature"]["name"] == "countSteps"
    assert p["signature"]["params"][0] == {"name": "readings", "type": {"kind": "list", "of": {"kind": "int"}}}
    assert len(p["tests"]) == 5
    assert p["constraints"] == ["`0 <= readings.length <= 100`"]
    assert p["solutions"][0]["time_complexity"].startswith("O(n)")
    assert len(p["tutor_notes"]["hints"]) == 5
    assert "def " not in str(p["tutor_notes"])


def test_known_example_is_rejected():
    row = ROW | {"test": ROW["test"].replace("[1, 5, 1, 6], 3", "[7, 1, 5, 3, 6, 4], 3")}
    with pytest.raises(Rejected, match="example of a known problem"):
        convert(row)


def test_known_names():
    assert known.is_known("max_profit", [], "")
    assert known.is_known("solve", ["Two Sum"], "")
    assert not known.is_known("count_steps", ["Step Counter"], "")


def test_ids_stay_the_same():
    def candidate(question, title):
        problem = {"title": title, "source": {"question_id": question}}
        return Candidate(problem, 1, "", "", "", [])

    found = [candidate("B", "One"), candidate("A", "Two"), candidate("C", "Two")]
    result = bank.assign(found, {"B": "community-0001"}, {"one"})
    assert [(p["id"], p["slug"]) for p in result] == [
        ("community-0002", "two"),
        ("community-0001", "one-2"),
        ("community-0003", "two-2"),
    ]


def test_expected_values_never_go_to_the_sandbox():
    job = sandbox.job("k", convert(ROW).problem)
    assert "expected" not in str(job)


@pytest.mark.parametrize(
    ("actual", "comparator", "same"),
    [
        ([2, 1], {"kind": "exact"}, False),
        ([2, 1], {"kind": "unordered", "depth": 1}, True),
        ([1, 2.0000001], {"kind": "float", "tolerance": 1e-6}, True),
        ([1], {"kind": "float", "tolerance": 1e-6}, False),
    ],
)
def test_comparison(actual, comparator, same):
    returns = {"kind": "list", "of": {"kind": "int"}}
    assert sandbox.matches([1, 2], actual, returns, comparator) is same


def test_large_sums_need_a_wider_type():
    row = ROW | {
        "question": ROW["question"]
        .replace("- `0 <= len(readings) <= 100`", "- `0 <= readings[i] <= 10^9`")
        .replace("Return the number of", "Return the sum of the"),
        "solution": ROW["solution"].replace("count += 1", "count += readings[i]"),
        "test": """from solution import count_steps

def test_all():
    assert count_steps([1, 5, 1, 6], 3) == 11
    assert count_steps([5, 5, 5], 3) == 0
    assert count_steps([], 1) == 0
    assert count_steps([0, 2], 1) == 2
    assert count_steps([3, 4, 9], 3) == 4
""",
    }
    assert convert(row).problem["signature"]["returns"] == {"kind": "long"}


def test_constraints_drop_tests_that_break_them():
    line = "- The list is guaranteed to be non-empty."
    more = "\ndef test_last():\n    assert count_steps([9], 3) == 0\n"
    row = ROW | {"question": ROW["question"].replace("- `0 <= len(readings) <= 100`", line), "test": ROW["test"] + more}
    assert [] not in [t["args"][0] for t in convert(row).problem["tests"]]


def reviewed_ids(monkeypatch, faults, copies):
    def candidate(name, text, tests):
        p = {"title": name, "statement": text, "constraints": ["x"], "source": {"question_id": name}, "tests": tests}
        return Candidate(p, 1, "", f"def f():\n    return [{name!r}]\n", name, [])

    tests = [{"visibility": "hidden", "args": [["a long list"], i], "expected": i} for i in range(3)]
    monkeypatch.setattr(select, "core_problems", list)
    monkeypatch.setattr(pipeline, "reviewed", lambda: (faults, copies))
    found = [
        candidate("first_train", "Find the first train of a day.", tests),
        candidate("the_earliest", "Say when somebody can leave.", tests),
        candidate("oldest_tree", "Compare the age of trees.", []),
    ]
    left, _ = pipeline.readable(found)
    return {c.problem["source"]["question_id"] for c in left}


def test_a_duplicate_replaces_a_faulty_problem_but_not_a_copy(monkeypatch):
    assert reviewed_ids(monkeypatch, {}, {}) == {"first_train", "oldest_tree"}
    assert reviewed_ids(monkeypatch, {"first_train": "x"}, {}) == {"the_earliest", "oldest_tree"}
    assert reviewed_ids(monkeypatch, {}, {"first_train": "x"}) == {"oldest_tree"}


def test_trivial_exercises_stay_unless_the_setting_drops_them():
    found = [convert(ROW)]
    assert found[0].problem["difficulty"] == "easy"
    assert select.without_trivial(found, drop=False) == (found, {})
    left, rejected = select.without_trivial(found, drop=True)
    assert left == []
    assert rejected == {("Trivial", "has a very short solution"): 1}
