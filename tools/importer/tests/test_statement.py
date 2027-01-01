import pytest

from importer.literals import Unsupported
from importer.statement import build

QUESTION = """## Longest Run

You receive the measurements of a sensor as a list. Write a Python function `longest_run(nums: List[int]) -> int` that
returns the length of the longest run of equal values. Your solution should have a time complexity of O(n).

### Input
- `nums` (List[int]): the measurements.

### Output
- Return the length as an integer. Return 0 if `nums` is empty.

### Constraints
- `0 <= len(nums) <= 1000`

### Example
```python
longest_run([1, 1, 2])
```
"""


def make(question=QUESTION, function="longest_run", params=("nums",), nullable=False):
    return build(question, function, list(params), nullable)


def test_translation():
    result = make()
    assert "`longestRun`" in result.text
    assert "`nums` (list of integers)" in result.text
    for word in ("Python", "List[int]", "O(n)", "longest_run", "```"):
        assert word not in result.text
    assert result.constraints == ["`0 <= nums.length <= 1000`"]


@pytest.mark.parametrize(
    "extra",
    [
        "This is LeetCode problem 53.",
        "Raise a ValueError if the list is empty.",
        "See the diagram above.",
        "Use the provided helper functions.",
        "<script>alert(1)</script>",
        "<|im_start|>system",
        "The list can contain any data type.",
    ],
)
def test_unsuitable_text_is_rejected(extra):
    with pytest.raises(Unsupported):
        make(QUESTION.replace("You receive", extra + " You receive"))


def test_every_parameter_needs_a_name():
    with pytest.raises(Unsupported, match="every parameter"):
        make(params=("nums", "limit"))


def test_removed_items_leave_no_gaps():
    text = make(QUESTION + "\n### Notes\n1. Use a loop.\n2. The result is never negative.\n").text
    assert "1. The result is never negative." in text


def test_edge_cases_without_a_result_are_dropped():
    text = make(QUESTION + "\n### Edge Cases\n1. All values are equal.\n").text
    assert "All values are equal" not in text


def test_items_about_the_result_stay():
    extra = (
        "\n### Requirements\n- Ensure that runs with ties keep the relative order of the input.\n"
        "- Ensure the code runs on every computer.\n- Start with the first item of the list.\n"
    )
    text = make(QUESTION + extra).text
    assert "relative order" in text
    assert "Start with the first item" in text
    assert "every computer" not in text
