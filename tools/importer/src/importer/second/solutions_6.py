"""Second solutions, part 6 of 7."""

import math
import re
from itertools import chain, groupby, pairwise

from .registry import solves
from .shared import LOWER, PRINTABLE


@solves("flag-fraudulent-transactions", lambda r: [r.floats(0, 1000, 0.01, 1000, 2), r.v(1, 10**5) / 100], big=5000)
def _(transactions, threshold):
    return [i for i, x in enumerate(transactions) if not x <= threshold]


@solves("flatten-and-sort", lambda r: [r.many(0, 50, lambda: r.ints(0, 20, -(10**9), 10**9))])
def _(array):
    return sorted(chain(*array))


@solves("format-name", lambda r: [" ".join(r.words(1, 6, 1, 12, "aBcDe"))])
def _(name):
    return " ".join(p[0].upper() + p[1:].lower() for p in name.split(" "))


@solves("format-number-with-commas", lambda r: [r.v(-(2**31), 2**31 - 1)])
def _(n):
    return re.sub(r"(\d)(?=(\d{3})+$)", r"\1,", str(n))


@solves("generate-square-lookup", lambda r: [r.unique(1, 100, lambda: r.v(-1000, 1000))], big=100)
def _(numbers):
    return {x: x * x for x in numbers}


@solves(
    "group-and-sort-employees",
    lambda r: (lambda e: [e, [r.choice(["HR", "IT", "Sales"]) for _ in e]])(r.many(0, 1000, r.title)),
)
def _(employees, departments):
    pairs = sorted(zip(departments, employees, strict=True))
    return {k: [e for _, e in g] for k, g in groupby(pairs, key=lambda x: x[0])}


@solves(
    "group-scores-by-name",
    lambda r: (lambda s: [[r.choice(["Ann", "Bo", "Cy"]) for _ in s], s])(r.ints(1, 1000, 0, 100, wide=True)),
)
def _(names, scores):
    pairs = sorted(zip(names, scores, strict=True), reverse=True)
    return {k: [s for _, s in g] for k, g in groupby(pairs, key=lambda x: x[0])}


@solves("is-alternating-sequence", lambda r: [r.zigzag()], extra=[[[0]], [[]], [[1, 0, -1]]])
def _(arr):
    signs = [(x > 0) - (x < 0) for x in arr]
    return len(arr) < 2 or all(a + b == 0 != a for a, b in pairwise(signs))


@solves("is-alternating", lambda r: [r.bits_text()])
def _(s):
    return "00" not in s and "11" not in s


@solves("is-arithmetic-sequence", lambda r: [r.arithmetic()], extra=[[[-(10**9), 0, 10**9]], [[10**9, -(10**9)]]])
def _(nums):
    return len({b - a for a, b in pairwise(nums)}) == 1


@solves(
    "is-k-in-intervals",
    lambda r: [r.many(1, 200, lambda: r.interval(-(10**6), 10**6, touch=True)), r.v(-(10**6), 10**6)],
    big=5000,
)
def _(intervals, k):
    return any(sorted([a, k, b])[1] == k for a, b in intervals)


@solves("is-permutation", lambda r: r.shuffled())
def _(a, b):
    return sorted(a) == sorted(b)


@solves(
    "is-positive-review",
    lambda r: [
        " ".join(r.many(0, 30, lambda: r.choice(["good", "great", "fine", "good", "bad"]))),
        r.sample(["good", "great", "fine", "nice", "bad"], r.randint(0, 5)),
    ],
)
def _(review, positive):
    return {*review.split(" ")} - {""} <= {*positive}


@solves("is-sorted-non-decreasing", lambda r: [r.maybe_sorted(r.ints(0, 10**5, -(10**9), 10**9))])
def _(nums):
    return nums == sorted(nums)


@solves(
    "is-temperature-within-limits",
    lambda r: [r.floats(1, 100, -10, 10, 2), r.v(-1500, 0) / 100, r.v(1, 1500) / 100],
    big=1000,
)
def _(temperatures, low, high):
    return low <= min(temperatures) and max(temperatures) <= high


@solves("is-valid-integer", lambda r: [r.v(-(10**6), 10**6)])
def _(value):
    return math.gcd(value, 15) > 1 or str(value)[-1] == "7"


@solves(
    "is-valid-string",
    lambda r: [
        " ".join(r.words(1, 10**5, 1, 6, "abc")) if r.large else r.text(0, 10**5, "ab ", "abcdef", "abA ", "ab1")
    ],
    extra=[[""], [" a b "]],
)
def _(s):
    return re.fullmatch("([a-z]| (?! ))*", s) is not None


@solves("jaccard-similarity", lambda r: [r.ints(0, 10**4, -(10**9), 10**9), r.ints(0, 10**4, -(10**9), 10**9)])
def _(a, b):
    both = {*a, *b}
    return (
        sum(x in {*a} and x in {*b} for x in both) / len(both)
        if both and len(both) < 500
        else len({*a}.intersection(b)) / max(1, len(both))
    )


@solves("largest-element", lambda r: [r.matrix(1, 100, 1, 100, -(10**5), 10**5)])
def _(matrix):
    return max(chain(*matrix))


@solves("letter-frequency-analysis", lambda r: [r.text(0, 5000, PRINTABLE, "aAb!")])
def _(s):
    return {c: k for c in LOWER if (k := s.count(c) + s.count(c.upper()))}


@solves("linear-search-with-duplicates", lambda r: [r.ints(1, 10**5, -(10**9), 10**9), r.v(-(10**9), 10**9)])
def _(array, query):
    return [i for i, x in enumerate(array) if x == query]


@solves("longest-word-length", lambda r: [r.words(1, 1000, 1, 30, "aB")])
def _(words):
    return len(max(words, key=len))


@solves("mask-digits", lambda r: [r.text(1, 10**5, PRINTABLE, "a1")])
def _(s):
    return re.sub("[0-9]", "#", s)


@solves("maximize-task-importance", lambda r: [r.ints(1, 1000, 1, 10000), r.v(1, 100)], big=1000)
def _(tasks, processors):
    return sum(sorted(tasks)[-processors:])
