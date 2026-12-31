import ast

import pytest

from importer.literals import MAX_ITEMS, Evaluator, Unsupported, parse
from importer.pytest_parser import size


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
    value = evaluate("[[[0] * 10**4] * 10**4] * 10**4")
    assert size(value) > MAX_ITEMS


def test_deep_nesting_is_rejected():
    with pytest.raises(Unsupported):
        parse("x = " + "[" * 5_000 + "]" * 5_000)
    with pytest.raises(Unsupported):
        parse("x = " + "-" * 50_000 + "1")


def test_null_bytes_are_rejected():
    with pytest.raises(Unsupported):
        parse("x = 1\0")
