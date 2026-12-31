import ast
import time

import pytest

from importer.literals import MAX_ITEMS, Budget, Evaluator, Unsupported, parse, size
from importer.pytest_parser import parse_tests


def evaluate(text):
    return Evaluator({}).eval(ast.parse(text, mode="eval").body)


@pytest.mark.parametrize(
    ("text", "value"),
    [
        ("[1, -2, (3, 4)]", [1, -2, (3, 4)]),
        ("{'a': [True, None]}", {"a": [True, None]}),
        ("[0] * 3 + [1]", [0, 0, 0, 1]),
        ("'ab' * 2", "abab"),
        ("10**3", 1000),
        ("[[0] * 2 for _ in range(2)]", [[0, 0], [0, 0]]),
        ("[x for x in range(6) if x % 2 == 0]", [0, 2, 4]),
    ],
)
def test_values(text, value):
    assert evaluate(text) == value


@pytest.mark.parametrize(
    "text",
    [
        "__import__('os').system('exit 1')",
        "open('/etc/passwd').read()",
        "(lambda: 1)()",
        "[].__class__",
        "10 ** 10 ** 10",
        "'a' * 10**12",
        "[0] * 10**9",
        "[x for x in range(10**12)]",
        "f'{1}'",
        "eval('1')",
        "x",
        "1 << 10**9",
    ],
)
def test_hostile_values(text):
    with pytest.raises(Unsupported):
        evaluate(text)


def test_shared_lists_count_with_their_full_size():
    inner = [0] * 10**4
    assert size([[inner] * 10**4] * 10**4) > MAX_ITEMS
    with pytest.raises(Unsupported):
        evaluate("[[[0] * 10**4] * 10**4] * 10**4")


def test_a_file_has_one_budget():
    lines = ["x = [0]", *["x = [x, x]"] * 60, "def test_a():", "    assert f(1) == 1", "    assert f(x) == 2"]
    started = time.perf_counter()
    parsed = parse_tests("\n".join(lines), "f", ["a"])
    assert time.perf_counter() - started < 5
    assert [c.args for c in parsed.cases] == [[1]]
    assert parsed.rejected


def test_many_small_expressions_use_up_the_budget():
    budget = Budget(1_000)
    with pytest.raises(Unsupported, match="too much work"):
        for _ in range(1_000):
            Evaluator({}, budget=budget).eval(ast.parse("[1, 2, 3]", mode="eval").body)


def test_deep_nesting_is_rejected():
    with pytest.raises(Unsupported):
        parse("x = " + "[" * 5_000 + "]" * 5_000)
    with pytest.raises(Unsupported):
        parse("x = " + "-" * 50_000 + "1")


def test_null_bytes_are_rejected():
    with pytest.raises(Unsupported):
        parse("x = 1\0")
