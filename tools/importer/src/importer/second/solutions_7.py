"""Second solutions, part 7 of 7."""

import math
import re
from collections import Counter
from itertools import accumulate, chain, groupby, pairwise

from .registry import solves
from .shared import LOWER


@solves(
    "maximum-deliveries",
    lambda r: (lambda d: [d, r.many(0, 500, lambda: r.randint(1, d)), r.v(1, 1000)])(r.choice([1, 5, 40, 10**6])),
)
def _(days, parcels, most):
    return sum(min(most, len(list(g))) for _, g in groupby(sorted(parcels)))


@solves("maximum-frequency", lambda r: [r.ints(1, 10**5, -(10**9), 10**9)])
def _(nums):
    return max(len(list(g)) for _, g in groupby(sorted(nums)))


@solves("maximum-height-difference", lambda r: [r.ints(2, 10**5, 1, 10**9)])
def _(heights):
    s = sorted(heights)
    return s[-1] - s[0]


@solves("merge-department-data", lambda r: [r.many(0, 30, lambda: r.ints(0, 30, -(10**9), 10**9))])
def _(data):
    return [k for k, _ in groupby(sorted(chain(*data)))]


@solves("minutes-to-time", lambda r: [r.v(0, 1439)])
def _(minutes):
    return "{:02}:{:02}".format(*divmod(minutes, 60))


@solves(
    "most-frequent-ips",
    lambda r: [
        ["10.0.0.1", "10.0.0.2", "192.168.1.1"] * r.choice([0, 1])
        + r.many(3, 200, lambda: f"10.0.0.{r.randint(1, r.choice([4, 12]))}")
    ],
)
def _(log):
    first = list(dict.fromkeys(log))
    return sorted(first, key=log.count, reverse=True)[:3]


@solves("multiply-elements-by-indices", lambda r: [r.matrix(1, 1000, 1, 1000, -1000, 1000)])
def _(matrix):
    return [[x * i * j for j, x in enumerate(row)] for i, row in enumerate(matrix)]


@solves("normalize-floats", lambda r: [r.floats(0, 10**4, -1000, 1000, 2)])
def _(values):
    low, high = min(values, default=0), max(values, default=0)
    return [(v - low) / ((high - low) or 1) for v in values]


@solves("normalize-vector", lambda r: [r.floats(1, 1000, -100, 100, 1)])
def _(vector):
    length = math.hypot(*vector)
    return [v / length if length else 0.0 for v in vector]


@solves(
    "npc-conversation",
    lambda r: [
        r.map(0, 8, lambda: r.text(1, 1, "abcdef"), lambda: r.text(1, 6, "xyz ")),
        r.many(0, 100, lambda: r.text(1, 1, "abcdefgh")),
    ],
)
def _(answers, inputs):
    known = dict(answers)
    return [known.get(i, "I don't understand you.") for i in inputs]


@solves(
    "optimal-display",
    lambda r: (
        lambda s: [
            [[i, p] for i, p in zip(r.sample(range(1, 2 * len(s) + 1), len(s)), s, strict=True)],
            r.randint(0, len(s)),
        ]
    )(r.ints(1, 1000, 1, 10**4)),
    big=1000,
)
def _(items, slots):
    order = sorted(range(len(items)), key=lambda i: (-items[i][1], i))
    return [items[i][0] for i in order[:slots]]


@solves("or-gate-array", lambda r: [list(x) for x in r.twins(1, 1000, [0, 1])], big=1000)
def _(a, b):
    return [int(x + y > 0) for x, y in zip(a, b, strict=True)]


@solves("price-changes", lambda r: [r.ints(1, 10**5, 0, 10**4)])
def _(prices):
    return [b - a for a, b in pairwise(prices)]


@solves("process-tickets", lambda r: [r.many(1, 1000, lambda: [r.v(1, 10**6), r.v(0, 10**6)])], big=1000)
def _(tickets):
    return [t for _, _, t in sorted((time, i, t) for i, (t, time) in enumerate(tickets))]


@solves("product-of-abs-pairs", lambda r: [r.ints(0, 10**4, -(10**4), 10**4) for _ in range(2)])
def _(a, b):
    return [abs(x * y) for x, y in zip(a, b, strict=False)] or None


@solves("rating-histogram", lambda r: [r.ints(1, 10**5, 1, 5)])
def _(ratings):
    return {k: ratings.count(k) for k in range(1, 6)}


@solves("rebalance-portfolio", lambda r: r.portfolio())
def _(current, weights, total):
    return {k: w * total for k, w in weights}


@solves("remove-duplicates-preserve-order", lambda r: [r.ints(0, 10**5, -(10**6), 10**6)])
def _(elements):
    return list(dict.fromkeys(elements))


@solves(
    "remove-stop-words",
    lambda r: [
        r.many(0, 40, lambda: " ".join(r.words(1, 10, 1, 2, "aAt"))),
        r.unique(0, 6, lambda: r.text(1, 2, "aAt")),
    ],
)
def _(sentences, stop):
    return [" ".join(w for w in s.split(" ") if w not in stop) for s in sentences]


@solves("reorder-string", lambda r: [r.text(1, 10**5, "ab12", LOWER + "0123456789")])
def _(s):
    return re.sub("[0-9]", "", s) + re.sub("[a-z]", "", s)


@solves("reorder-strings", lambda r: [r.words(0, 1000, 1, 6, "aBcD")])
def _(items):
    return sorted(items, key=lambda s: s[0] in LOWER)


@solves(
    "replace-words",
    lambda r: [
        " ".join(r.words(0, 400, 1, 2, "abA")),
        r.map(0, 6, lambda: r.text(1, 2, "abA"), lambda: r.text(1, 4, "xyb")),
    ],
)
def _(text, replacements):
    new = dict(replacements)
    return re.sub("[^ ]+", lambda m: new.get(m[0], m[0]), text)


@solves(
    "restock-amount",
    lambda r: (lambda k: [[[x, r.v(0, 10**6)] for x in k], [[x, r.v(0, 10**6)] for x in k]])(r.unique(0, 50, r.title)),
)
def _(stock, least):
    have = dict(stock)
    return {k: n - min(n, have[k]) for k, n in least}


@solves("restore-array", lambda r: [r.ints(1, 10**4, -(10**4), 10**4), r.v(-(10**4), 10**4)])
def _(diffs, first):
    return list(accumulate([first, *diffs]))


@solves(
    "robust-cosine-similarity",
    lambda r: (lambda n: [r.ints(n, n, -1000, 1000), r.ints(n, n, -1000, 1000)])(r.n(1, 1000)),
)
def _(a, b):
    lengths = math.hypot(*a) * math.hypot(*b)
    return sum(map(int.__mul__, a, b)) / lengths if lengths else 0.0


@solves("running-average", lambda r: [r.ints(1, 1000, -(10**6), 10**6)], big=1000)
def _(numbers):
    return [t / n for n, t in enumerate(accumulate(numbers), 1)]


@solves("sanitize-pairs", lambda r: [r.many(0, 1000, lambda: [r.v(-(10**6), 10**6), r.v(-(10**6), 10**6)])], big=1000)
def _(pairs):
    return [[a, b] for a, b in pairs if a - b]


@solves("set-difference", lambda r: [r.ints(0, 10**4, -(10**9), 10**9) for _ in range(2)])
def _(a, b):
    return sorted({*a}.difference(b))


@solves("simulate-counter", lambda r: [r.many(1, 1000, lambda: r.choice(["inc", "dec"]))])
def _(operations):
    return 2 * operations.count("inc") - len(operations)


@solves("smallest-binary-to-decimal", lambda r: [" ".join(r.words(1, 100, 1, 31, "01"))])
def _(binaries):
    best = min((b.lstrip("0") for b in binaries.split(" ")), key=lambda b: (len(b), b))
    return sum(2**i for i, c in enumerate(reversed(best)) if c == "1")


@solves("smallest-permutation-if-permutation", lambda r: r.anagrams())
def _(a, b):
    if any(a.count(c) != b.count(c) for c in LOWER):
        return ""
    return "".join(c * a.count(c) for c in LOWER)


@solves("sort-activities", lambda r: [r.many(1, 1000, r.moment)], big=1000)
def _(timestamps):
    return sorted(timestamps, key=lambda t: [-int(x) for x in re.findall("[0-9]+", t)])


@solves("sort-by-custom-rule", lambda r: [r.ints(1, 1000, 1, 1000)], big=1000)
def _(arr):
    return sorted(arr, key=lambda x: (x % 2, -x if x % 2 else x))


@solves(
    "sort-by-second-element", lambda r: [r.many(0, 200, lambda: [r.v(-(10**9), 10**9), r.v(-(10**9), 10**9)])], big=5000
)
def _(items):
    return [items[i] for _, i in sorted((x[1], i) for i, x in enumerate(items))]


@solves("sort-coordinates-by-distance", lambda r: [r.points(0, 200, -(10**6), 10**6)], big=5000)
def _(points):
    return sorted(points, key=lambda p: (p[0] ** 2 + p[1] ** 2, p))


@solves("sort-events", lambda r: [r.many(0, 200, lambda: sorted([r.moment()[:16], r.moment()[:16]]))])
def _(events):
    return [events[i] for _, i in sorted((e[0], i) for i, e in enumerate(events))]


@solves("sort-integers", lambda r: [r.ints(1, 10**5, -(10**9), 10**9)])
def _(nums):
    return sorted(nums, key=lambda x: 0 if x > 0 else 1 if x < 0 else 2)


@solves("sort-items-by-quantity", lambda r: [r.map(0, 1000, r.title, lambda: r.v(1, 10**6))])
def _(items):
    return [k for _, k in sorted((-q, k) for k, q in items)]


@solves("sort-k-elements", lambda r: (lambda a: [a, r.randint(0, len(a))])(r.ints(1, 10**4, -(10**6), 10**6)))
def _(nums, k):
    return sorted(nums[:k]) + nums[k:]


@solves(
    "sort-messages-by-priority",
    lambda r: [r.many(0, 200, lambda: [r.text(1, 2, "abc"), r.choice(["low", "medium", "high"])])],
)
def _(messages):
    return [m for level in ("low", "medium", "high") for m in messages if m[1] == level]


@solves(
    "sort-numbers-in-string",
    lambda r: [
        " ".join(
            r.shuffle_of(
                [str(r.v(0, 10**9)), *r.many(0, 200, lambda: r.choice([str(r.v(0, 10**9)), r.text(1, 3, "ab")]))]
            )
        )
    ],
)
def _(text):
    return sorted(map(int, re.findall("[0-9]+", text)))


@solves("sort-phone-numbers", lambda r: [r.ints(0, 10**5, 0, 2 * 10**9)])
def _(numbers):
    return sorted(numbers)


@solves("sort-tuples", lambda r: [r.many(0, 200, lambda: [r.v(-(10**9), 10**9), r.v(-(10**9), 10**9)])], big=5000)
def _(arr):
    return sorted(sorted(arr, key=lambda p: p[1], reverse=True), key=lambda p: p[0])


@solves("sort-words-by-frequency", lambda r: [r.words(0, 1000, 1, 3, "ab", "abc")])
def _(words):
    return sorted(sorted({*words}), key=words.count, reverse=True)


@solves("stable-length-sort", lambda r: [r.words(1, 1000, 1, 8, "abc")])
def _(strings):
    return [s for n in range(1, 101) for s in strings if len(s) == n]


@solves("subtract-and-square", lambda r: [r.ints(1, 1000, -1000, 1000), r.v(-1000, 1000)])
def _(items, target):
    return [x * x - 2 * x * target + target * target for x in items]


@solves("sum-even-indexed-elements", lambda r: [r.ints(0, 10**5, -(10**9), 10**9)])
def _(numbers):
    return sum(numbers[::2])


@solves(
    "sum-excluding-indices",
    lambda r: (lambda a: [a, r.sample(range(len(a)), r.randint(0, len(a)))])(r.ints(1, 2000, 0, 10**6)),
    big=2000,
)
def _(array, exclude):
    return sum(array) - sum(array[i] for i in exclude)


@solves(
    "sum-of-integers",
    lambda r: [r.ints(0, 2000, -(10**6), 10**6), r.choice([-7, -2, -1, 1, 2, 3, 10, r.v(1, 10**6)])],
    big=2000,
)
def _(items, divisor):
    return sum(x for x in items if abs(x) // abs(divisor) * abs(divisor) == abs(x))


@solves("sum-of-top-k-largest-elements", lambda r: [r.ints(0, 10**5, -(10**6), 10**6), r.v(1, 100)])
def _(arr, k):
    return sum(sorted({*arr})[-k:])


@solves(
    "sum-squared-differences",
    lambda r: (lambda n: [r.ints(n, n, 0, 1000), r.ints(n, n, 0, 1000)])(r.n(1, 1000)),
    big=1000,
)
def _(a, b):
    return sum(x * x + y * y - 2 * x * y for x, y in zip(a, b, strict=True))


@solves(
    "summarize-inventory",
    lambda r: (lambda c: [r.many(0, 200, lambda: [r.title(), r.choice(c)]), c])(
        r.unique(1, 6, lambda: r.text(1, 2, "aB "))
    ),
)
def _(items, categories):
    return {c: sum(x[1] == c for x in items) for c in categories}


@solves("three-largest-unique-integers", lambda r: [r.ints(1, 10**5, -(10**9), 10**9)])
def _(arr):
    return sorted({*arr})[-3:][::-1]


@solves("top-influencers", lambda r: [r.graph("ABCDEFG", closed=True), r.v(0, 9)])
def _(graph, k):
    return [n for _, n in sorted((-len(v), n) for n, v in graph)][:k]


@solves(
    "top-k-expensive-products",
    lambda r: (
        lambda k: [[[x, p] for x, p in zip(k, r.sample(range(1, 10**4), len(k)), strict=True)], r.randint(1, len(k))]
    )(r.unique(1, 100, r.title)),
)
def _(products, k):
    return [n for _, n in sorted(((p, n) for n, p in products), reverse=True)][:k]


@solves("top-k-scores", lambda r: (lambda s: [s, r.randint(1, len(s))])(r.ints(1, 1000, -(10**6), 10**6)), big=1000)
def _(scores, k):
    return sorted(range(len(scores)), key=lambda i: (-scores[i], i))[:k]


@solves("total-discount", lambda r: [r.ints(0, 10**5, 1, 10**5)])
def _(amounts):
    return sum(a // 10 for a in amounts if a % 10 == 0)


@solves("total-sales", lambda r: [r.many(0, 200, lambda: [r.v(1, 20), r.v(1, 100), r.v(1, 1000)])])
def _(records):
    return {k: sum(q * p for i, q, p in records if i == k) for k, _, _ in records}


@solves(
    "total-stock",
    lambda r: [
        r.map(1, 20, r.title, lambda: r.map(1, 5, lambda: r.choice("PQRST"), lambda: r.v(0, 10**6))),
        r.choice("PQRSTU"),
    ],
)
def _(stock, product):
    return sum(n for _, w in stock for p, n in w if p == product)


@solves("track-enrollments", lambda r: [r.many(0, 200, lambda: [r.choice(["u1", "u2"]), r.choice(["c1", "c2", "c3"])])])
def _(enrollments):
    return dict(Counter(c for _, c in enrollments))


@solves(
    "track-order-status",
    lambda r: [
        "ORD1",
        [
            [t, r.choice(["Ordered", "Packed", "Shipped", "Shipped", "Delivered", "Cancelled"])]
            for t in sorted(r.many(1, 8, r.moment))
        ],
    ],
)
def _(order, logs):
    states = [s for _, s in logs]
    return "Cancelled" if "Cancelled" in states else states[-1]


@solves(
    "update-inventory", lambda r: [r.map(0, 12, lambda: r.text(1, 2, "abcd"), lambda: r.v(0, 1000)) for _ in range(2)]
)
def _(inventory, sold):
    out = dict(sold)
    return {k: n - min(n, out.get(k, 0)) for k, n in inventory}


@solves("validate-and-sort-scores", lambda r: [r.ints(0, 1000, -200, 300, wide=True)])
def _(scores):
    return sorted((s for s in scores if s in range(101)), reverse=True)


@solves("validate-transactions", lambda r: [[x / 4 for x in r.ints(0, 1000, -400, 400)], r.v(0, 4000) / 4])
def _(transactions, balance):
    return min(accumulate(transactions, initial=balance)) >= 0


@solves("vending-machine", lambda r: (lambda n: [r.ints(n, n, 1, 10000), r.ints(n, n, 1, 10000)])(r.n(0, 1000)))
def _(prices, amounts):
    return [max(a - p, -1) for p, a in zip(prices, amounts, strict=True)]


@solves("verify-data-alignment", lambda r: r.aligned())
def _(a, b, tolerance):
    return max(abs(x - y) for x, y in zip(a, b, strict=True)) <= tolerance if a else True


@solves(
    "watering-plants",
    lambda r: (lambda n: [r.ints(n, n, 1, 1000), r.ints(n, n, 1, 1000), r.v(1, 1000)])(r.n(1, 1000)),
    big=1000,
)
def _(heights, rates, time):
    return max(h + g * time for h, g in zip(heights, rates, strict=True))


@solves(
    "weekly-summary",
    lambda r: [
        [
            [d, r.map(0, 5, lambda: r.choice(["run", "swim", "row", "ski", "bike", "yoga"]), lambda: r.v(0, 1440))]
            for d in ["Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday", "Sunday"]
        ]
    ],
)
def _(data):
    out = Counter()
    for _, day in data:
        for k, n in day:
            out[k] += n
    return dict(out)


@solves("weighted-histogram", lambda r: [r.ints(0, 2000, -(10**6), 10**6)], big=2000)
def _(items):
    return {k: [items.count(k), items.count(k) * k] for k in set(items)}


@solves("word-count", lambda r: [r.words(0, 1000, 1, 2, "aAb")])
def _(words):
    return dict(Counter(map(str.lower, words)))


@solves("zero-anti-diagonal", lambda r: [r.square(1, 60, -(10**6), 10**6)])
def _(matrix):
    return [[0 if i + j == len(matrix) - 1 else x for j, x in enumerate(row)] for i, row in enumerate(matrix)]
