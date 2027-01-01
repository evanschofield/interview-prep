"""Second solutions, part 5 of 7."""

import re
import statistics
from bisect import bisect, bisect_left
from collections import Counter
from itertools import chain, groupby, pairwise

from .registry import solves
from .shared import LOWER, PRINTABLE


@solves(
    "check-course-availability",
    lambda r: [r.map(1, 100, r.title, lambda: r.choice([r.ints(2, 2, 1, 1000), [k := r.v(1, 1000), k]]))],
)
def _(courses):
    return {k: capacity - registered > 0 for k, (registered, capacity) in courses}


@solves(
    "check-pangram-extended",
    lambda r: [r.text(1, 10**4, "abcd", PRINTABLE), r.text(1, r.choice([3, 10]), "abc", "ab !")],
    extra=[["ABC", "abc"], ["aBc", "abB"]],
)
def _(s, characters):
    return all(c in s for c in characters)


@solves("circular-neighbors", lambda r: (lambda n: [n, r.choice([0, n - 1, r.randrange(n)])])(r.v(3, 10**9)))
def _(n, index):
    return [index - 1 if index else n - 1, 0 if index + 1 == n else index + 1]


@solves("clean-string", lambda r: [r.text(0, 1000, PRINTABLE, "a1 -")])
def _(s):
    return re.sub("[^A-Za-z0-9 ]", "", s)


@solves("combined-histogram", lambda r: [r.many(0, 40, lambda: r.ints(1, 30, -(10**6), 10**6))])
def _(data):
    flat = sorted(chain(*data))
    return {k: len(list(g)) for k, g in groupby(flat)}


@solves("common-items-within-budget", lambda r: [r.ints(0, 1000, 0, 10000), r.ints(0, 1000, 0, 10000), r.v(0, 9999)])
def _(a, b, budget):
    return (
        [x for x in range(budget + 1) if x in set(a) and x in set(b)]
        if len(a) < 50
        else sorted(x for x in {*a}.intersection(b) if x <= budget)
    )


@solves("contains-special-letters", lambda r: [r.text(1, 10**5, "bcEx", LOWER + "BCD19 ", PRINTABLE)])
def _(text):
    return re.search("[AEIOU]", text) is not None


@solves("count-common-elements", lambda r: [r.ints(0, 10**4, -(10**9), 10**9), r.ints(0, 10**4, -(10**9), 10**9)])
def _(a, b):
    return len({*a}) + len({*b}) - len({*a, *b})


@solves("count-digits-in-string", lambda r: [r.text(1, 1000, PRINTABLE, "0123456789a")])
def _(s):
    return {d: s.count(d) for d in "0123456789"}


@solves("count-failed-logins", lambda r: r.interval(1, 10**6, touch=True)[::-1])
def _(total, good):
    return total - good


@solves(
    "count-linear-search-comparisons",
    lambda r: [r.unique(1, 1000, lambda: r.v(-(10**9), 10**9)), r.v(-(10**9), 10**9)],
    big=1000,
)
def _(array, target):
    return ([*array, target]).index(target) + (target in array)


@solves("count-unique-characters", lambda r: [r.text(0, 10**5, "abc", PRINTABLE)])
def _(text):
    return sum(c in text for c in PRINTABLE)


@solves("count-unique-elements", lambda r: [r.ints(0, 1000, -(10**9), 10**9)])
def _(lst):
    return sum(1 for _ in groupby(sorted(lst)))


@solves(
    "count-unique-views",
    lambda r: [r.many(0, 200, lambda: [r.choice(["u1", "u.2", "u_3"]), r.choice("pqrstuv")])],
    extra=[[[["u1", "1p"], ["u", "11p"]]]],
)
def _(records):
    return dict(Counter(u for u, _ in sorted({tuple(x) for x in records})))


@solves(
    "count-valid-widgets",
    lambda r: (
        lambda d: [
            r.many(
                1,
                200,
                lambda: r.many(
                    1, 6, lambda: d * r.randint(1, max(1, min(9, 10**6 // d))) if r.random() < 0.9 else r.v(1, 10**6)
                ),
            ),
            d,
        ]
    )(r.choice([1, 2, 3, 7, r.v(1, 10**6)])),
)
def _(widgets, d):
    return sum(sum(p % d for p in w) == 0 for w in widgets)


@solves("custom-modulo", lambda r: [r.v(1, 10**6), r.v(1, 10**6)])
def _(a, b):
    return a - a // b * b


@solves("custom-sum", lambda r: [r.ints(0, 1000, -(10**6), 10**6)])
def _(numbers):
    return sum(numbers)


@solves("cyclic-pattern", lambda r: [r.v(1, 100), r.v(1, 50)])
def _(length, m):
    return (list(range(m)) * length)[:length]


@solves("cyclic-rotate", lambda r: [r.ints(0, 10**4, -(10**9), 10**9)])
def _(arr):
    return arr[-1:] + arr[:-1]


@solves("decode-message", lambda r: [r.text(0, 10, "0123456789"), [[str(d), r.text(1, 5, "abc")] for d in range(10)]])
def _(digits, words):
    return " ".join(dict(words)[d] for d in digits)


@solves("detect-changes", lambda r: [list(x) for x in r.twins(1, 1000, ["ab1", "cd2", "ab"])], big=1000)
def _(a, b):
    return next((i for i, (x, y) in enumerate(zip(a, b, strict=True)) if x != y), -1)


@solves("detect-peaks", lambda r: [r.ints(3, 10**4, -(10**9), 10**9)])
def _(data):
    return [i for i in range(1, len(data) - 1) if data[i] > max(data[i - 1], data[i + 1])]


@solves(
    "discounted-prices",
    lambda r: (lambda n: [r.floats(n, n, 0, 10**4, 2), r.many(n, n, lambda: r.v(0, 100))])(r.n(0, 1000)),
)
def _(prices, percents):
    return [p - p * d / 100 for p, d in zip(prices, percents, strict=True)]


@solves("dna-complement", lambda r: [r.text(1, 1000, "ACGT")])
def _(sequence):
    return sequence.translate(str.maketrans("ATCG", "TAGC"))


@solves("double-numbers", lambda r: [r.ints(1, 10**5, -(10**9), 10**9)])
def _(arr):
    return [x + x for x in arr]


@solves("enhanced-search", lambda r: [r.ints(0, 10**5, -(10**6), 10**6), r.v(-(10**6), 10**6)])
def _(array, query):
    return [array.index(query) if query in array else -1, array.count(query)]


@solves("extract-and-convert", lambda r: [r.few_digits(9)], extra=[["007"], ["x000y"], ["9a99999999"]])
def _(s):
    return int("0" + re.sub("[^0-9]", "", s))


@solves(
    "extract-error-messages",
    lambda r: [
        "\n".join(
            r.many(
                0,
                200,
                lambda: (
                    r.choice(["ERROR: ", "ERROR:", "INFO: ", " ERROR: ", "ERR: "])
                    + r.choice(["a b", "disk", "", "x: ERROR: y"])
                ),
            )
        )
    ],
)
def _(logs):
    return [m.strip(" ") for m in re.findall("(?m)^ERROR:(.*)$", logs)]


@solves("extract-unique-elements", lambda r: [r.ints(0, 10**4, -(10**4), 10**4)])
def _(arr):
    s = [None, *sorted(arr), None]
    once = {b for a, b, c in zip(s, s[1:], s[2:], strict=False) if a != b != c}
    return [x for x in arr if x in once]


@solves("filter-and-reverse", lambda r: [r.ints(0, 1000, -1000, 1000)])
def _(items):
    return [x for x in reversed(items) if x > -1]


@solves("filter-and-sort", lambda r: [r.ints(0, 10**5, -(10**6), 10**6), *r.interval(-(10**6), 10**6, touch=True)])
def _(arr, low, high):
    s = sorted(arr)
    return s[bisect_left(s, low) : bisect(s, high)]


@solves(
    "filter-books-by-price",
    lambda r: [r.map(0, 100, r.title, lambda: r.v(0, 5000) / 100), [x / 100 for x in r.interval(0, 5000, touch=True)]],
)
def _(books, limits):
    return sorted(t for t, p in books if sorted([*limits, p])[1] == p)


@solves(
    "filter-products-by-rating",
    lambda r: [
        r.map(0, 60, lambda: "p" + r.text(1, 3, "ab12"), lambda: r.ints(1, 8, 1, 5)),
        r.choice([1.0, 2.5, 3.0, 3.5, 4.0, 4.25, 5.0]),
    ],
)
def _(reviews, least):
    return sorted(k for k, v in reviews if sum(v) >= least * len(v))


@solves("find-adjacent-duplicates", lambda r: [r.ints(0, 10**5, -(10**9), 10**9, wide=r.large)])
def _(data):
    return next(([a, b] for a, b in pairwise(data) if a == b), None)


@solves("find-closest-match", lambda r: [r.ints(1, 10**4, 1, 10**4), r.v(1, 10**4)])
def _(skills, target):
    return min(skills, key=lambda s: (abs(s - target), s))


@solves("find-elements-with-frequency", lambda r: [r.ints(1, 10**5, -(10**6), 10**6), r.v(1, 4)])
def _(arr, k):
    return [x for x, g in groupby(sorted(arr)) if len(list(g)) >= k]


@solves(
    "find-flight", lambda r: [r.many(1, 100, lambda: r.pair(["A", "B", "a", "C d"])), *r.pair(["A", "B", "a", "C d"])]
)
def _(routes, a, b):
    return [a, b] in routes


@solves("find-high-low-days", lambda r: [r.floats(1, 1000, 0, 1000, 1)])
def _(prices):
    return {"highest": prices.index(max(prices)), "lowest": prices.index(min(prices))}


@solves("find-item-position", lambda r: [r.ints(0, 10**4, -(10**5), 10**5), r.v(-(10**5), 10**5)])
def _(array, target):
    return array.index(target) if target in array else -1


@solves("find-long-duration-calls", lambda r: [r.ints(0, 10**5, 0, 10**5), r.v(0, 10**5)])
def _(calls, threshold):
    return [c for c in calls if not c <= threshold]


@solves(
    "find-missing-items",
    lambda r: (lambda a: [a, r.sample([*a, "zz"], r.randint(0, len(a)))])(
        r.unique(0, 100, lambda: r.text(1, 4, "ab1"))
    ),
)
def _(inventory, shipped):
    return [x for x in inventory if x not in shipped]


@solves("find-mode", lambda r: [r.ints(0, 10**5, -(10**6), 10**6)])
def _(arr):
    return statistics.multimode(arr)


@solves("find-positive-multiples-of-three", lambda r: [r.ints(1, 10**5, -(10**9), 10**9)])
def _(numbers):
    return [x for x in numbers if x > 0 and sum(map(int, str(x))) % 3 == 0]


@solves("find-second-occurrence", lambda r: [r.ints(0, 10**5, -(10**9), 10**9), r.v(-(10**9), 10**9)])
def _(arr, target):
    hits = [i for i, x in enumerate(arr) if x == target]
    return hits[1] if len(hits) > 1 else -1


@solves("find-storage-unit", lambda r: [r.v(1, 10**9), r.unique(0, 10**5, lambda: r.v(1, 10**9))], big=5000)
def _(size, units):
    s = sorted(units)
    i = bisect_left(s, size)
    return s[i] if i < len(s) else -1


@solves("find-trending-tags", lambda r: r.posts())
def _(posts, k):
    c = Counter(" ".join(posts).split(" "))
    return sorted((t for t in c if t[:1] == "#"), key=lambda t: (-c[t], t))[:k]
