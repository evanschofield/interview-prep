import pytest

from importer import limits

STRING, INTS = {"kind": "string"}, {"kind": "list", "of": {"kind": "int"}}
WORDS = {"kind": "list", "of": STRING}


@pytest.mark.parametrize(
    ("sentence", "kind", "value"),
    [
        ("The length of the list is between 1 and 1000 inclusive.", INTS, []),
        ("`x` contains at least two elements.", INTS, [1]),
        ("Each string has a length between 1 and 100 characters.", WORDS, ["a", ""]),
        ("1 <= length of `x` <= 5", STRING, "abcdef"),
        ("The string consists only of lowercase letters.", STRING, "aB"),
        ("The string may contain alphabetical characters and spaces only.", STRING, "1984"),
        ("All elements are unique.", INTS, [1, 2, 1]),
        ("`x`: a list of positive integers", INTS, [0, 1]),
        ("Each element is a non-negative integer.", INTS, [-1]),
        ("The input is a non-empty string.", STRING, ""),
        ("Length of `x` (n): 1 ≤ n ≤ 10^5", INTS, []),
        ("0 <= start < end <= 10^9", {"kind": "list", "of": INTS}, [[0, 10**9 + 1]]),
    ],
)
def test_broken_promises(sentence, kind, value):
    assert not limits.allowed([value], [kind], ["x"], [sentence])


@pytest.mark.parametrize(
    ("sentence", "kind", "value"),
    [
        ("The list can contain at least two elements or be empty.", INTS, []),
        ("Return the number of unique elements.", INTS, [1, 1]),
        ("`x`: a list of positive and negative integers", INTS, [-1]),
        ("The string consists of letters, digits and punctuation.", STRING, "a!"),
        ("Each word has at most 3 characters.", WORDS, ["abc", "abc", "abc", "abc"]),
        ("If the string is empty, return 0.", STRING, ""),
    ],
)
def test_kept_promises(sentence, kind, value):
    assert limits.allowed([value], [kind], ["x"], [sentence])


def test_a_sentence_about_another_parameter_does_not_count():
    assert limits.allowed([[], "ab"], [INTS, STRING], ["nums", "s"], ["`s` has at least two characters."])


def test_lengths_that_do_not_fit_together():
    kinds, names = [INTS, INTS], ["a", "b"]
    assert not limits.allowed(
        [[1, 2], [1]], kinds, names, ["The length of `a` will be less than or equal to the length of `b`."]
    )
    assert not limits.allowed([[1, 2], [1]], kinds, names, ["`a` and `b` will have the same length."])
    assert limits.allowed([[1, 2], [1]], kinds, names, ["`a` and `b` do not necessarily have the same length."])
    assert limits.allowed([[1, 2], [1, 3]], kinds, names, ["`a` and `b` will have the same length."])
