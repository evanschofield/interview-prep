"""Second solutions, part 2 of 7."""

import math
import re
import string
from bisect import bisect
from collections import Counter
from functools import cache
from heapq import heappop, heappush
from itertools import accumulate, groupby, zip_longest

from .registry import solves
from .shared import FIB, area, hull, levels, parts, strong_parts


@solves("find-nodes-at-level", lambda r: [r.tree(0, 200, -100, 100), r.v(0, 8)])
def _(root, level):
    return next((row for i, row in enumerate(levels(root)) if i == level), [])


@solves(
    "find-pair-with-difference",
    lambda r: [r.ints(0, 10**5, -(10**9), 10**9), r.v(0, 20)],
    extra=[[[5, 5], 0], [[5], 0], [[5, 6], 0]],
)
def _(arr, target):
    if target == 0:
        return len(set(arr)) < len(arr)
    return not {x + target for x in arr}.isdisjoint(arr)


@solves("find-reachable-nodes", lambda r: [r.v(1, 9), r.simple_edges(1, 12, 1, 12)])
def _(start, edges):
    seen = {start}
    while more := {b for e in edges for a, b in (e, e[::-1]) if a in seen} - seen:
        seen |= more
    return sorted(seen)


@solves("find-second-largest", lambda r: [r.ints(0, 10**5, -(10**9), 10**9)])
def _(nums):
    s = sorted(set(nums))
    return s[-2] if len(s) > 1 else None


@solves("first-occurrence", lambda r: [sorted(r.ints(0, 10**6, -(10**9), 10**9)), r.v(-(10**9), 10**9)])
def _(array, query):
    return array.index(query) if query in array else -1


@solves(
    "format-serial-number",
    lambda r: [
        r.choice(
            [r.text(0, 14, "AB1a"), "".join(r.choices("ABC", k=3) + r.choices("AZ09", k=6) + r.choices("0189", k=3))]
        )
    ],
)
def _(serial):
    if not re.fullmatch(r"[A-Z]{3}[A-Z0-9]{6}[0-9]{3}", serial):
        return "Invalid serial number"
    return "-".join(serial[i : i + 3] for i in range(0, 12, 3))


@solves("generate-grid", lambda r: [r.v(1, 26), r.v(1, 26)])
def _(m, n):
    return [[string.ascii_uppercase[(i * n + j) % 26] for j in range(n)] for i in range(m)]


@solves("generate-usernames", lambda r: [r.many(1, 1000, lambda: [r.text(1, 2, "aAb"), r.text(1, 2, "abB")])], big=3000)
def _(names):
    low = [(a + b).lower() for a, b in names]
    return [u + (str(k) if (k := low[:i].count(u)) else "") for i, u in enumerate(low)]


@solves("group-and-sort-elements", lambda r: [r.ints(0, 10**5, -(10**6), 10**6)])
def _(arr):
    s = sorted(Counter(arr).items(), key=lambda x: (-x[1], x[0]))
    return [[x for x, _ in g] for _, g in groupby(s, key=lambda x: x[1])]


@solves(
    "has-cycle-including-target",
    lambda r: [r.graph(range(6), closed=False), r.v(0, 6)],
    extra=[
        [[[0, [1]], [1, [0, 2]], [2, [3]], [3, [2]]], 3],
        [[[0, [1]], [1, [2]], [2, [1]]], 0],
        [[[0, [0]]], 0],
        [[], 1],
        [[[0, [1, 2]], [1, [0]], [2, [0]]], 2],
        [[[0, [0, 1]], [1, []]], 1],
        [[[i, [(i + 1) % 2000]] for i in range(2000)], 1000],
    ],
)
def _(graph, target):
    adj = dict(graph)
    seen = set(adj.get(target, []))
    while more := {b for a in seen for b in adj.get(a, [])} - seen:
        seen |= more
    return target in seen


@solves("heap-sort", lambda r: [r.ints(0, 10**5, -(10**9), 10**9)])
def _(arr):
    return sorted(arr)


@solves("hex-to-binary", lambda r: [r.text(1, 1000, "0123456789abcdefABCDEF")])
def _(text):
    return f"{int(text, 16):0{4 * len(text)}b}"


@solves(
    "infix-to-postfix",
    lambda r: [r.expression()],
    extra=[["2 ^ 3 ^ 2"], ["( 2 ^ 3 ) ^ 2"], ["5 * 2 ^ 3 ^ 2 - 1"], ["8 / 4 / 2 * 3"]],
)
def _(expression):
    tokens = expression.split()

    def parse(level):
        if level == 3:
            left = tokens.pop(0)
            if left == "(":
                left = parse(0)
                tokens.pop(0)
            return left
        left = parse(level + 1)
        if level == 2:
            if tokens and tokens[0] == "^":
                tokens.pop(0)
                left += f" {parse(2)} ^"
            return left
        while tokens and tokens[0] in ("+-", "*/")[level]:
            op = tokens.pop(0)
            left += f" {parse(level + 1)} {op}"
        return left

    return parse(0)


@solves("insertion-sort-with-trace", lambda r: [r.ints(0, 60, -10000, 10000)])
def _(arr):
    return [sorted(arr[:i]) + arr[i:] for i in range(1, len(arr) + 1)] or [[]]


@solves("interleave-lists", lambda r: [r.ints(0, 10**5, -100, 100), r.ints(0, 10**5, -100, 100)])
def _(a, b):
    return [x for pair in zip_longest(a, b) for x in pair if x is not None]


@solves("inventory-manager", lambda r: [r.inventory()])
def _(operations):
    ops = [o.split() for o in operations]
    sign = {"ADD": 1, "REMOVE": -1}
    return [
        sum(sign[p[0]] * int(p[2]) for p in ops[:i] if p[0] in sign and p[1] == op[1])
        for i, op in enumerate(ops)
        if op[0] == "QUERY"
    ]


@solves("is-chessboard-pattern", lambda r: [r.board()])
def _(arr):
    return all(x == (i + j + arr[0][0]) % 2 for i, row in enumerate(arr) for j, x in enumerate(row))


@solves(
    "is-fibonacci-number",
    lambda r: [r.choice([r.v(0, 10**12), max(0, r.choice([x for x in FIB if x < 10**12]) + r.randint(-1, 1))])],
)
def _(num):
    return num in FIB


@solves("is-network-stable", lambda r: r.network(0, connected=True))
def _(n, connections):
    return len(parts(range(n), connections)) == 1


@solves(
    "is-palindromic-substring",
    lambda r: (lambda s: [s, *sorted([r.randrange(len(s)), r.randrange(len(s))])])(r.text(1, 1000, "aab")),
)
def _(s, start, end):
    part = s[start : end + 1]
    return part == part[::-1]


@solves(
    "is-point-in-circle",
    lambda r: [r.v(-10000, 10000), r.v(-10000, 10000), r.v(1, 10000), r.v(-10000, 10000), r.v(-10000, 10000)],
    extra=[[0, 0, 5, 3, 4], [0, 0, 5, 4, 4]],
)
def _(cx, cy, radius, px, py):
    return abs(complex(px - cx, py - cy)) <= radius


@solves(
    "is-point-inside-polygon",
    lambda r: r.polygon(),
    extra=[
        [[[0, 0], [2, 0], [4, 0], [4, 4], [0, 4]], [3, 0]],
        [[[0, 0], [2, 0], [4, 0], [4, 4], [0, 4]], [5, 0]],
        [[[0, 4], [4, 4], [4, 0], [2, 0], [0, 0]], [1, 0]],
    ],
)
def _(polygon, point):
    # Without a turn the hull of the vertices with the point has the same area as the polygon.
    return area(hull([*polygon, point])) == area(hull(polygon))


@solves(
    "is-prime",
    lambda r: [r.choice([r.v(0, 200), r.v(0, 10**6), r.choice([2**31 - 1, 46337**2, 2147483629, 2147483643])])],
)
def _(n):
    return n > 1 and all(n % d for d in range(2, math.isqrt(n) + 1))


@solves("is-sorted-linked-list", lambda r: [r.maybe_sorted(r.ints(0, 10**4, -(10**9), 10**9))])
def _(head):
    return head == sorted(head)


@solves("is-strictly-ordered", lambda r: [r.maybe_sorted(r.ints(0, 10**5, -(10**5), 10**5), both=True)])
def _(nums):
    s = sorted(set(nums))
    return nums in (s, s[::-1])


_EVEN = [["even", [["a", "odd"], ["b", "even"]]], ["odd", [["a", "even"], ["b", "odd"]]]]


@solves(
    "is-string-accepted",
    lambda r: r.automaton(),
    extra=[
        [_EVEN, "even", ["even"], ""],
        [_EVEN, "even", ["even"], "abab"],
        [_EVEN, "even", ["odd"], "babb"],
        [_EVEN, "odd", [], "a"],
    ],
)
def _(transitions, state, final, text):
    table = {(a, c): b for a, row in transitions for c, b in row}
    for c in text:
        state = table[state, c]
    return state in final


@solves("is-strongly-connected", lambda r: r.digraph())
def _(n, edges):
    return len(strong_parts(range(n), edges)) == 1


@solves("is-submatrix-present", lambda r: r.submatrix())
def _(matrix, sub):
    h, w = len(sub), len(sub[0])
    windows = (
        [row[j : j + w] for row in matrix[i : i + h]]
        for i in range(len(matrix) - h + 1)
        for j in range(len(matrix[0]) - w + 1)
    )
    return sub in windows


@solves("is-valid-calculation", lambda r: [r.text(0, 1000, "1230+", "12+-*/", "007")], extra=[[""], ["+"], ["0"]])
def _(calculation):
    return re.fullmatch(r"\d+([-+*/]\d+)*", calculation) is not None


@solves("is-xor-sequence", lambda r: r.xor_sequence())
def _(initial, xor, sequence):
    return sequence == [initial ^ xor if i % 2 else initial for i in range(len(sequence))]


@solves("largest-component", lambda r: r.network(1, 1000))
def _(n, connections):
    return max(map(len, parts(range(1, n + 1), connections)))


@solves("least-prime-factor", lambda r: [r.v(-1000, 1000)])
def _(n):
    return next((d for d in range(2, n + 1) if n % d == 0), 0)


@solves("longest-activity-streak", lambda r: [sorted(set(r.ints(0, 10**5, 1, 10**9)))])
def _(data):
    return max((len(list(g)) for _, g in groupby(enumerate(data), key=lambda x: x[1] - x[0])), default=0)


@solves("longest-consecutive-bits", lambda r: [r.text(1, 100, "01", "0", "1", "001"), r.choice("01")])
def _(text, bit):
    return max(k for k in range(len(text) + 1) if bit * k in text)


@solves("longest-digit-sequence", lambda r: [r.text(0, 10**5, "12a", "0123456789", "a!Z ", "1.x")])
def _(s):
    return max(map(len, re.split("[^0-9]", s)))


@solves("longest-doubling-subsequence-length", lambda r: [r.doubling()], big=1000)
def _(seq):
    best = {}
    for x in seq:
        half = best.get(x // 2, 0) if x % 2 == 0 else 0
        best[x] = max(best.get(x, 0), half + 1)
    return max(best.values())


@solves("longest-even-subsequence-length", lambda r: [r.ints(0, 10**6, -(10**9), 10**9)])
def _(data):
    return max(map(len, "".join("x" if x % 2 else "." for x in data).split("x")))


@solves("longest-positive-subarray", lambda r: [r.ints(1, 10**6, -(10**6), 10**6)])
def _(arr):
    runs = [list(g) for k, g in groupby(arr, key=lambda x: x > 0) if k]
    return max(runs, key=len, default=[])


@solves("longest-power-of-two-subsequence", lambda r: [[*r.ints(0, 999, 1, 2**31 - 1), 2 ** r.randint(0, 30)]], big=999)
def _(arr):
    return sum(x in {2**i for i in range(31)} for x in arr)


@solves(
    "manage-contacts",
    lambda r: [
        r.many(
            0,
            200,
            lambda: r.choice(
                [["add", r.choice("ABCDE"), "+" + r.text(4, 8, "0123456789")], ["get", r.choice("ABCDE")]]
            ),
        )
    ],
)
def _(operations):
    return [
        next((o[2] for o in reversed(operations[:i]) if o[:2] == ["add", op[1]]), "Contact not found")
        for i, op in enumerate(operations)
        if op[0] == "get"
    ]


@solves("manhattan-distance", lambda r: [r.v(0, 10**6) for _ in range(4)])
def _(x1, y1, x2, y2):
    return max(x1, x2) - min(x1, x2) + max(y1, y2) - min(y1, y2)


@solves(
    "matrix-multiplication",
    lambda r: (lambda k: [r.matrix(1, 100, k, k, -1000, 1000), r.matrix(k, k, 1, 100, -1000, 1000)])(r.n(1, 60)),
    big=1000,
)
def _(a, b):
    return [[sum(x * y for x, y in zip(row, col, strict=True)) for col in zip(*b, strict=True)] for row in a]


@solves(
    "maximize-packages",
    lambda r: [r.many(0, 1000, lambda: [r.v(0, 10**5), r.v(0, 10**5)]), r.v(1, 10**5), r.v(1, 10**5)],
    big=1000,
)
def _(packages, capacity, limit):
    total = list(accumulate(sorted(w for w, d in packages if d <= limit)))
    return sum(t <= capacity for t in total)


@solves("maximum-concurrent-users", lambda r: [r.logins()], big=1400)
def _(logs):
    return max(accumulate((1 if a == "login" else -1 for _, a in logs), initial=0))


@solves("maximum-price-drop", lambda r: [r.ints(1, 10**4, 1, 10**5)], big=10000)
def _(prices):
    lowest_after = list(accumulate(reversed(prices), min))[::-1]
    return max(a - b for a, b in zip(prices, lowest_after, strict=True))


@solves("maximum-width", lambda r: [r.tree(0, 200, 0, 9999, unique=True)])
def _(root):
    return max(map(len, levels(root)), default=0)


@solves(
    "maximum-word-construct",
    lambda r: [
        r.words(0, 1000, 1, 20, "abc", "abcdef"),
        r.map(0, 26, lambda: r.choice("abcdef"), lambda: r.v(1, 1000)),
    ],
)
def _(words, characters):
    have = dict(characters)
    score = {w: min(have.get(c, 0) // w.count(c) for c in w) for w in words}
    return min((w for w in words if score[w] == max(score.values()) > 0), default="")


@solves("merge-inventories", lambda r: [r.map(0, 1000, r.title, lambda: r.v(0, 10**6)) for _ in range(2)])
def _(a, b):
    x, y = dict(a), dict(b)
    return {k: x.get(k, 0) + y.get(k, 0) for k in x | y}


@solves("merge-sorted-unique", lambda r: [sorted(r.ints(0, 10**4, -(10**9), 10**9)) for _ in range(2)], big=10000)
def _(a, b):
    return sorted({*a, *b})


@solves("minimum-spanning-tree-cost", lambda r: r.weighted(), big=1000)
def _(n, edges):
    # Prim's algorithm, because the reference uses Kruskal's.
    near = {}
    for u, v, w in edges:
        near.setdefault(u, []).append((w, v))
        near.setdefault(v, []).append((w, u))
    done, total, heap = set(), 0, [(0, 0)]
    while heap:
        w, x = heappop(heap)
        if x not in done:
            done.add(x)
            total += w
            for edge in near.get(x, []):
                heappush(heap, edge)
    return total if len(done) == n else -1


@solves(
    "most-frequent-pair",
    lambda r: [r.many(0, 10**4, lambda: r.sample(range(1, 9 + r.most), r.randint(0, 5))), r.v(1, 9)],
    extra=[[[[4]], 4]],
)
def _(transactions, product):
    c = Counter(p for t in transactions if product in t for p in t if p != product)
    return min(c, key=lambda p: (-c[p], p), default=-1)


@solves("neighbor-sum-replacement", lambda r: [r.ints(0, 10**5, -(10**9), 10**9)])
def _(sequence):
    return [a + b for a, b in zip([0, *sequence], [*sequence[1:], 0], strict=False)] if sequence else []


@solves("next-product-name", lambda r: [sorted(r.unique(2, 10**4, r.word)), r.text(1, 4, "abc")])
def _(names, query):
    return min((n for n in names if n > query), default=min(names))


@solves("normalize-duration", lambda r: [r.v(-(10**6), 10**6), r.v(-(10**6), 10**6)])
def _(hours, minutes):
    while minutes < 0:
        minutes += 60 * 20000
        hours -= 20000
    return [hours + minutes // 60, minutes % 60]


@solves("number-of-partitions", lambda r: [r.v(1, 50)])
def _(n):
    @cache
    def ways(left, largest):
        return 1 if left == 0 else sum(ways(left - k, k) for k in range(1, min(left, largest) + 1))

    return ways(n, n)


@solves(
    "optimized-lcm", lambda r: [r.v(-(10**6), 10**6), r.v(-(10**6), 10**6)], extra=[[-4, 6], [0, 0], [999999, 1000000]]
)
def _(a, b):
    return math.lcm(a, b)


@solves("pollution-risk", lambda r: [r.map(0, 500, r.title, lambda: r.choice([r.v(0, 1000) / 1, 49.9, 99.9, 199.9]))])
def _(data):
    return {k: ["Low", "Moderate", "High", "Severe"][bisect([50, 100, 200], x)] for k, x in data}


@solves("polynomial-derivative", lambda r: [r.ints(1, 10**4, -1000, 1000)], big=10000)
def _(coefficients):
    return [i * c for i, c in enumerate(coefficients)][1:]


@solves(
    "precompute-lcm-and-query",
    lambda r: (lambda n: [n, r.many(1, 200, lambda: [r.randint(1, n), r.randint(1, n)])])(r.choice([1, 5, 60, 500])),
)
def _(n, queries):
    return [next(m for m in range(max(q), 250001, max(q)) if m % min(q) == 0) for q in queries]


@solves("predict-next-value", lambda r: [r.floats(2, 1000, -1000, 1000, 2)])
def _(y):
    n = len(y)
    mx, my = (n - 1) / 2, math.fsum(y) / n
    slope = math.fsum((i - mx) * (v - my) for i, v in enumerate(y)) / (n * (n * n - 1) / 12)
    return my + slope * (n - mx)
