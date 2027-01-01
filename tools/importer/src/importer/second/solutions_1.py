"""Second solutions, part 1 of 7."""

import calendar
import math
import re
from collections import Counter
from functools import cache
from itertools import combinations, groupby, pairwise, takewhile

from .registry import solves
from .shared import TEAMS, half_up


@solves("arrange-alternating", lambda r: [r.even(r.ints(2, 1000, -(10**6), 10**6, no_zero=True))])
def _(arr):
    pos, neg = [x for x in arr if x > 0], [x for x in arr if x < 0]
    k = min(len(pos), len(neg))
    return [x for pair in zip(pos[:k], neg[:k], strict=True) for x in pair] + pos[k:] + neg[k:]


@solves("average-book-demand", lambda r: [r.map(0, 50, r.title, lambda: r.no_tie(r.ints(0, 20, 0, 100), 4))])
def _(weekly):
    return {k: half_up(sum(v), len(v), 1) if v else 0.0 for k, v in weekly}


@solves("balanced-parentheses-sequences", lambda r: [r.v(1, 20)])
def _(n):
    return math.comb(2 * n, n) // (n + 1)


@solves("bitwise-multiplication", lambda r: [r.v(0, 10**9), r.v(0, 10**9)])
def _(a, b):
    return a * b


@solves("bucket-sort-floats", lambda r: [r.floats(0, 10**5, 0, 0.999999, 6)])
def _(arr):
    return sorted(arr)


@solves("build-pyramid", lambda r: [r.v(1, 20)])
def _(n):
    return [list(range(i * (i - 1) // 2 + 1, i * (i + 1) // 2 + 1)) for i in range(1, n + 1)]


@solves("calculate-gcd", lambda r: [r.v(0, 10**6), r.v(0, 10**6)])
def _(a, b):
    return next((d for d in range(min(a, b) or max(a, b), 0, -1) if a % d == 0 == b % d), 0)


@solves("calculate-grades", lambda r: [r.ints(0, 1000, 0, 100, wide=True)])
def _(scores):
    names = ["F"] * 6 + ["D", "C", "B", "A", "A"]
    return dict.fromkeys("ABCDF", 0) | dict(Counter(names[s // 10] for s in scores))


@solves(
    "calculate-points",
    lambda r: [r.many(1, 1000, lambda: "{}-{}:{}-{}".format(*r.sample(TEAMS, 2), r.v(0, 100), r.v(0, 100)))],
)
def _(results):
    out = Counter()
    for line in results:
        a, b, x, y = re.fullmatch(r"(\w+)-(\w+):(\d+)-(\d+)", line).groups()
        d = int(x) - int(y)
        out[a] += 3 * (d > 0) + (d == 0)
        out[b] += 3 * (d < 0) + (d == 0)
    return dict(out)


@solves("can-accommodate", lambda r: r.booking(), big=5000)
def _(new, existing):
    return all(min(new[1], e) <= max(new[0], s) for s, e in existing)


@solves("can-reserve", lambda r: [r.bits(1, 1000), r.v(1, 200)], big=1000)
def _(seats, m):
    return "0" * m in "".join(map(str, seats))


@solves("can-travel", lambda r: [r.many(0, 60, lambda: r.pair("ABCDEFG")), r.many(0, 60, lambda: r.pair("ABCDEFG"))])
def _(flights, passengers):
    towns = {t for f in flights for t in f}
    reach = {(a, b) for a, b in flights} | {(t, t) for t in towns}
    for k in towns:
        reach |= {(a, b) for a in towns for b in towns if (a, k) in reach and (k, b) in reach}
    return [a == b or (a, b) in reach for a, b in passengers]


@solves(
    "categorize-books", lambda r: [r.many(0, 200, lambda: [r.title(), r.choice(["", "Fiction", "Science", "fiction"])])]
)
def _(books):
    return dict(Counter(g or "Unknown" for _, g in books))


@solves("categorize-by-decade", lambda r: [r.ints(0, 500, 1, 2500, wide=True)])
def _(years):
    return {d: [y for y in sorted(years) if y - y % 10 == d] for d in {y - y % 10 for y in years}}


@solves("categorize-cart", lambda r: [r.map(1, 100, r.title, lambda: r.v(1, 1000))])
def _(cart):
    return {k: ("few", "moderate", "many")[(q > 3) + (q > 10)] for k, q in cart}


@solves("check-incremental-pattern", lambda r: [r.choice([r.v(0, 2**31 - 1), int("123456789"[r.v(0, 4) : r.v(5, 9)])])])
def _(number):
    return str(number) in "0123456789"


@solves("clean-identifiers", lambda r: [r.words(1, 1000, 1, 100, "AAB12")])
def _(identifiers):
    return ["".join(k for k, _ in groupby(s)) for s in identifiers]


@solves("column-sums", lambda r: [r.matrix(1, 1000, 1, 1000, -1000, 1000)])
def _(matrix):
    return [sum(c) for c in zip(*matrix, strict=True)]


@solves("compute-and-operations", lambda r: [r.many(0, 100, lambda: r.bits(1, 8))])
def _(inputs):
    return [min(row) for row in inputs]


@solves("consecutive-character-count", lambda r: [r.text(1, 10**5, "aab")])
def _(s):
    return [len(list(g)) for _, g in groupby(s)]


@solves("contains-power-of-two", lambda r: [r.ints(0, 10**5, -(2**31), 2**31 - 1)], extra=[[[-2147483648]], [[-8, 0]]])
def _(numbers):
    return not {2**i for i in range(31)}.isdisjoint(numbers)


@solves("count-digits", lambda r: [r.v(-(2**31), 2**31 - 1)])
def _(n):
    return len(str(abs(n)))


@solves(
    "count-events",
    lambda r: [
        sorted(r.ints(0, 10**5, -(10**9), 10**9)),
        r.many(1, 10**4, lambda: r.interval(-(10**9), 10**9, touch=True)),
    ],
    big=6000,
)
def _(timestamps, queries):
    below, total = {}, 0
    points = sorted([(t, 1, 0) for t in timestamps] + [p for a, b in queries for p in ((a, 0, 0), (b, 2, 0))])
    for t, kind, _ in points:
        total += kind == 1
        below[t, kind] = total
    return [below[b, 2] - below[a, 0] for a, b in queries]


@solves("count-hanoi-moves", lambda r: [r.v(1, 20)])
def _(n):
    return sum(2**i for i in range(n))


@solves("count-occurrences", lambda r: [sorted(r.ints(0, 10**6, -(10**9), 10**9)), r.v(-(10**9), 10**9)])
def _(array, target):
    return array.count(target)


@solves("count-rectangles", lambda r: [r.v(1, r.choice([40, 80])), r.v(1, 100)])
def _(w, h):
    return math.comb(w + 1, 2) * math.comb(h + 1, 2)


@solves(
    "count-unique-elements-in-range",
    lambda r: [sorted(r.ints(1, 10**6, -(10**9), 10**9)), *r.interval(-(10**9), 10**9, touch=True)],
)
def _(arr, low, high):
    return len({x for x in arr if low <= x <= high})


@solves("count-zeros-ones", lambda r: [r.matrix(1, 100, 1, 100, 0, 1)])
def _(matrix):
    ones = sum(map(sum, matrix))
    return [sum(map(len, matrix)) - ones, ones]


@solves("counting-sort", lambda r: (lambda a: [a, min(a, default=0), max(a, default=0)])(r.ints(0, 10**4, -1000, 1000)))
def _(arr, low, high):
    return sorted(arr)


@solves(
    "damerau-levenshtein-distance",
    lambda r: [r.text(0, 1000, "abc"), r.text(0, 1000, "abc")],
    extra=[["ca", "abc"], ["ab", "bca"], ["", ""]],
    big=300,
)
def _(s1, s2):
    @cache
    def go(i, j):
        if not i or not j:
            return i + j
        best = min(go(i - 1, j) + 1, go(i, j - 1) + 1, go(i - 1, j - 1) + (s1[i - 1] != s2[j - 1]))
        swapped = i > 1 and j > 1 and s1[i - 2 : i] == s2[j - 2 : j][::-1]
        return min(best, go(i - 2, j - 2) + 1) if swapped else best

    return go(len(s1), len(s2))


@solves("days-in-month", lambda r: [r.v(1000, 9999), r.v(1, 12)], extra=[[1900, 2], [2000, 2]])
def _(year, month):
    return calendar.monthrange(year, month)[1]


@solves("dec-to-binary", lambda r: [r.v(-(2**31), 2**31 - 1)])
def _(n):
    return bin(n)


@solves(
    "detect-cycle",
    lambda r: [r.graph("ABCDEF", closed=False, largest=500)],
    extra=[
        [[["A", ["B"]]]],
        [[["A", ["X", "B"]], ["B", ["X"]]]],
        [[["A", ["B"]], ["B", ["B"]]]],
        [[[f"n{i}", [f"n{i + 1}"]] for i in range(499)]],
        [[[f"n{i}", [f"n{(i + 1) % 500}"]] for i in range(500)]],
    ],
)
def _(graph):
    left = {k: set(v) for k, v in graph}
    while free := [k for k, v in left.items() if not v & left.keys()]:
        for k in free:
            del left[k]
    return bool(left)


@solves(
    "detect-negative-cycle",
    lambda r: r.potentials(),
    extra=[[3, [[1, 2, 1], [2, 1, -2]]], [2, [[1, 1, -1]]]],
)
def _(n, edges):
    d = [[math.inf] * n for _ in range(n)]
    for u, v, w in edges:
        d[u][v] = min(d[u][v], w)
    for k in range(n):
        for i in range(n):
            for j in range(n):
                d[i][j] = min(d[i][j], d[i][k] + d[k][j])
    return any(d[i][i] < 0 for i in range(n))


@solves(
    "diagonal-product", lambda r: [r.choice([r.square(1, 8, -5, 5), r.square(1, 8, 1, 5), r.matrix(1, 4, 1, 4, -5, 5)])]
)
def _(matrix):
    if any(len(row) != len(matrix) for row in matrix):
        return 0
    return math.prod(matrix[i][i] for i in range(len(matrix))) if matrix else 0


@solves("distances", lambda r: [r.points(0, 60, -1000, 1000)])
def _(points):
    return [[math.dist(p, q) for q in points] for p in points]


@solves("duplicate-count", lambda r: [r.ints(1, 10**5, -(10**9), 10**9)])
def _(nums):
    s = sorted(nums)
    return len({a for a, b in pairwise(s) if a == b})


@solves("evaluate-xor-expression", lambda r: [r.bits(2, 100)])
def _(expression):
    return sum(expression) % 2


@solves(
    "extract-keywords",
    lambda r: [
        r.unique(0, 20, lambda: " ".join(r.words(1, 6, 1, 4, "abAB"))),
        r.unique(0, 6, lambda: r.text(1, 3, "abAB")),
        r.choice([True, False]),
    ],
)
def _(feedback, keywords, case):
    same = str if case else str.casefold
    return {k: [f for f in feedback if same(f).count(same(k))] for k in keywords}


@solves("factorial", lambda r: [r.v(0, 20)])
def _(n):
    return math.factorial(n)


@solves(
    "fast-matrix-exponentiation",
    lambda r: r.small_power(),
    extra=[
        [[[3, -7], [0, 5]], 0],
        [[[-1, 2], [3, -4]], 3],
        [[[-2, 1], [1, -3]], 6],
        [[[1, 1], [0, 1]], 10**4],
        [[[0, -1, 0], [0, 0, 1], [1, 0, 0]], 9999],
    ],
)
def _(mat, power):
    n = len(mat)
    out = [[int(i == j) for j in range(n)] for i in range(n)]
    for _ in range(power):
        out = [[sum(a * b for a, b in zip(row, col, strict=True)) for col in zip(*mat, strict=True)] for row in out]
    return out


@solves("fibonacci-sequence", lambda r: [r.v(1, 50)])
def _(n):
    out = [0, 1]
    while len(out) < n:
        out.append(sum(out[-2:]))
    return out[:n]


@solves(
    "filter-upvotes",
    lambda r: [r.many(1, 2000, lambda: [r.text(1, 2, "uv"), r.text(1, 2, "pq")]), r.v(1, 100)],
    extra=[[[["ab", "c"], ["a", "bc"]], 1]],
    big=3000,
)
def _(upvotes, n):
    return [x for i, x in enumerate(upvotes) if i < n or upvotes[:i].count(x) < n]


@solves("final-coordinates", lambda r: [list(r.text(0, 1000, "UDLR"))])
def _(moves):
    c = Counter(moves)
    return [c["R"] - c["L"], c["U"] - c["D"]]


@solves("find-all-substrings", lambda r: r.text_and_size(1, 10000, "ab"))
def _(s, size):
    return list(dict.fromkeys(s[i : i + size] for i in range(len(s) - size + 1)))


@solves("find-available-slots", lambda r: r.day())
def _(booked, duration, start, end):
    def minutes(t):
        return int(t[:2]) * 60 + int(t[3:])

    busy = {m for s, e in booked for m in range(minutes(s), minutes(e))}
    free = [m for m in range(minutes(start), minutes(end)) if m not in busy]
    out = []
    # A booked slot of any length ends a free one, so neighbors in a run differ by exactly one minute.
    for _, run in groupby(enumerate(free), key=lambda x: x[1] - x[0]):
        run = [m for _, m in run]
        if len(run) >= duration:
            out.append([f"{t // 60:02}:{t % 60:02}" for t in (run[0], run[-1] + 1)])
    return out


@solves("find-ceo", lambda r: r.company(), big=8000)
def _(n, relationships):
    return n * (n + 1) // 2 - sum(x for x, _ in relationships)


@solves("find-cycles", lambda r: [r.links()], extra=[[[[1, 2], [2, 1]]]])
def _(edges):
    # A graph without a cycle has as many edges as nodes without one per part.
    nodes = {x for e in edges for x in e}
    parts, left = 0, set(nodes)
    while left:
        parts, todo = parts + 1, [left.pop()]
        while todo:
            x = todo.pop()
            near = {b if a == x else a for a, b in edges if x in (a, b)} & left
            left -= near
            todo += near
    return len(edges) > len(nodes) - parts


@solves("find-duplicate-transactions", lambda r: [r.ints(0, 10**5, 1, 10**9)])
def _(transactions):
    return [k for k, g in groupby(sorted(transactions)) if len(list(g)) > 1]


@solves(
    "find-duplicate-usernames",
    lambda r: [
        r.many(
            0,
            10**4,
            lambda: (
                r.choice(["", " ", "  "])
                + r.choice(["ann", "Ann", "BOB", "bob", "Cy", "cY", "d e", r.title()])
                + r.choice(["", " "])
            ),
        )
    ],
    extra=[[["a", "b", "b", "a"]]],
    big=2500,
)
def _(usernames):
    clean = [u.strip().lower() for u in usernames]
    return sorted({u for u in clean if clean.count(u) > 1}, key=clean.index)


@solves("find-earliest-start-time", lambda r: [r.many(1, 1000, lambda: r.interval(0, 1440))])
def _(meetings):
    return max(e for _, e in meetings)


@solves("find-first-divisible", lambda r: [*r.interval(1, 10000, touch=True), r.v(1, 100)])
def _(start, end, divisor):
    first = -(-start // divisor) * divisor
    return first if first <= end else -1


@solves("find-highest-frequency-element", lambda r: [r.ints(1, 10**6, 1, 10**9)], big=20000)
def _(arr):
    return max(sorted(Counter(arr).items()), key=lambda x: x[1])[0]


@solves(
    "find-intersecting-intervals",
    lambda r: [r.many(1, 40, lambda: r.interval(0, 10**9)) if not r.large else r.short_intervals()],
    big=1500,
)
def _(intervals):
    return [[i, j] for (i, (a, b)), (j, (c, d)) in combinations(enumerate(intervals), 2) if not (b < c or d < a)]


@solves("find-leaf-nodes", lambda r: [r.tree(0, 200, -100, 100, largest=1000)])
def _(root):
    out, nodes, i = [], root[:1], 1
    while nodes:
        x = nodes.pop(0)
        children = [c for c in root[i : i + 2] if c is not None]
        i += 2
        nodes += children
        out += [] if children else [x]
    return sorted(out)


@solves("find-longest-common-path", lambda r: [r.paths()], extra=[[["home/user", "home/users"]], [["a/b", "c/b"]]])
def _(paths):
    parts = zip(*(p.split("/") for p in paths), strict=False)
    return "/".join(p[0] for p in takewhile(lambda p: len(set(p)) == 1, parts))


@solves("find-longest-constant-segment", lambda r: [r.ints(1, 10**6, -(10**9), 10**9)], big=20000)
def _(arr):
    runs = [[k for k, _ in g] for _, g in groupby(enumerate(arr), key=lambda x: x[1])]
    best = max(runs, key=len)
    return [best[0], len(best)]


@solves(
    "find-matching-habitat",
    lambda r: [r.map(0, 26, lambda: r.text(1, 3, "Abc"), lambda: r.sample(["Sea", "Lake", "Wood"], r.randint(1, 3)))],
)
def _(habitats):
    names = sorted({h for _, v in habitats for h in v})
    return {h: sorted(a for a, v in habitats if h in v) for h in names}


@solves("find-minimum-maximum", lambda r: [r.ints(0, 100, -(2**31), 2**31 - 1)])
def _(lst):
    s = sorted(lst)
    return [s[0], s[-1]] if s else [None, None]


@solves(
    "find-missing-integer",
    lambda r: [r.shuffle_of(list(range(r.most)) if r.large else r.ints(0, 10**6, 0, 10**9))],
    extra=[[[*range(1, 60), 0]]],
    big=20000,
)
def _(numbers):
    want = 0
    for x in sorted(numbers):
        want += x == want
    return want


@solves("find-missing-number", lambda r: r.gap(), big=20000)
def _(arr, base):
    return next(i for i, x in enumerate([*arr, None], base) if x != i)


@solves("find-most-frequent-substring", lambda r: r.text_and_size(1, 10**5, "ab"))
def _(s, n):
    c = Counter(s[i : i + n] for i in range(len(s) - n + 1))
    return sorted(k for k, v in c.items() if v == max(c.values()))[0]
