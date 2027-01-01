"""Second solutions, part 4 of 7."""

import math
import re
import statistics
from collections import Counter
from itertools import chain

from .registry import solves
from .shared import LOWER, PRINTABLE, UPPER, half_up


@solves("adjust-inventory", lambda r: [r.ints(1, 10**5, 0, 10**5), r.v(1, 10**4)])
def _(inventories, k):
    return [k if x > k else x for x in inventories]


@solves("all-unique", lambda r: [r.matrix(1, 5, 1, 5, -(10**6), 10**6)])
def _(matrix):
    return max(Counter(chain(*matrix)).values()) == 1


@solves("analyze-review-scores", lambda r: [r.map(0, 50, r.title, lambda: r.no_tie(r.ints(1, 20, 0, 5), 8))])
def _(reviews):
    return {k: half_up(sum(v), len(v), 2) for k, v in reviews}


@solves("analyze-word-frequencies", lambda r: [r.text(0, 2000, "ab  ", "aA. \t\n", PRINTABLE + " " * 20)])
def _(text):
    return dict(Counter(re.findall(r"[^ \t\n]+", text)))


@solves("apply-discounts", lambda r: [r.floats(0, 1000, 0, 1000, 2), r.floats(0, 12, 0, 300, 2)], big=1000)
def _(prices, discounts):
    return max(0, sum(round(100 * p) for p in prices) - sum(round(100 * d) for d in discounts)) / 100


@solves("are-disjoint-sets", lambda r: [list(dict.fromkeys(r.ints(1, 10**5, -(10**9), 10**9))) for _ in range(2)])
def _(a, b):
    return len({*a, *b}) == len(a) + len(b)


@solves("are-distances-symmetric", lambda r: [r.symmetric()])
def _(m):
    return [list(c) for c in zip(*m, strict=True)] == m


@solves(
    "are-favorites-in-playlists",
    lambda r: [
        r.many(0, 30, lambda: r.sample(range(1, 40), r.randint(0, 12))),
        r.sample(range(1, 40), r.choice([0, 1, 2, 5])),
    ],
)
def _(playlists, favorites):
    return all(any(f in p for p in playlists) for f in favorites)


@solves(
    "assign-trainer",
    lambda r: [r.unique(0, 8, r.slot) for _ in range(2)],
    extra=[[["14:00-15:00", "09:00-10:00"], ["14:00-15:00", "09:00-10:00"]]],
)
def _(customer, trainer):
    return min((s for s in customer if s in trainer), default="No Slot Available")


@solves("atbash-cipher", lambda r: [r.text(0, 1000, PRINTABLE)])
def _(s):
    return s.translate(str.maketrans(LOWER + UPPER, LOWER[::-1] + UPPER[::-1]))


@solves(
    "average-amount",
    lambda r: [r.many(1, 1000, lambda: [r.v(1, 2 * 10**9), r.v(1, 10**5) / 4]), *r.interval(1, 2 * 10**9, touch=True)],
    big=2000,
)
def _(transactions, start, end):
    hits = [a for t, a in transactions if start <= t <= end]
    return math.fsum(hits) / len(hits) if hits else 0.0


@solves("average-temperature", lambda r: [r.ints(0, 100, -100, 100, wide=True)], big=100)
def _(temperatures):
    ok = [t for t in temperatures if abs(t) <= 50]
    return sum(ok) / len(ok) if ok else 0.0


@solves("bubble-sort", lambda r: [r.floats(0, 1000, -1000, 1000, 1)], big=600)
def _(nums):
    return sorted(nums)


@solves("caesar-cipher", lambda r: [r.text(1, 1000, PRINTABLE), r.v(-26, 26)])
def _(s, k):
    k %= 26
    return s.translate(str.maketrans(LOWER + UPPER, LOWER[k:] + LOWER[:k] + UPPER[k:] + UPPER[:k]))


@solves("calculate-and-format-averages", lambda r: [r.map(0, 50, r.title, lambda: r.no_tie(r.ints(1, 20, 0, 100), 8))])
def _(grades):
    return {k: f"{half_up(sum(v), len(v), 2):.2f}" for k, v in grades}


@solves("calculate-median", lambda r: [r.ints(1, 10**6, 0, 10**9)])
def _(distances):
    return float(statistics.median(distances))


@solves("calculate-score", lambda r: [list(x) for x in r.twins(1, 1000, "ABCD")], big=1000)
def _(answers, responses):
    return len(answers) - sum(map(str.__ne__, answers, responses))


@solves("calculate-total", lambda r: r.shopping())
def _(order, prices):
    price = dict(prices)
    return sum(q * round(price[k] * 100) for k, q in order) / 100


@solves("character-frequency", lambda r: [r.text(0, 10**5, "ab1 !", PRINTABLE)])
def _(data):
    return {c: data.count(c) for c in sorted(set(data))}


@solves(
    "can-accept-bookings", lambda r: [r.v(0, 10**6), r.v(0, 10**6), r.v(1, 10**6)], extra=[[20, 5, 25], [20, 6, 25]]
)
def _(current, new, most):
    return most - current >= new
