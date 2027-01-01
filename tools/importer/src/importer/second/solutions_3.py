"""Second solutions, part 3 of 7."""

import math
import re
from bisect import insort
from collections import Counter
from itertools import accumulate, chain, groupby, pairwise

from .registry import solves
from .shared import ALNUM, PRINTABLE, nested


@solves("preorder-with-depth", lambda r: [r.tree(0, 200, -1000, 1000)])
def _(root):
    out, stack = [], [(nested(root), 0)]
    while stack:
        node, depth = stack.pop()
        if node:
            out.append([node[0], depth])
            stack += [(node[2], depth + 1), (node[1], depth + 1)]
    return out


@solves(
    "prime-factors",
    lambda r: [
        r.choice([r.v(-200, 200), r.v(1 - 2**31, 2**31 - 1), r.choice([2**31 - 1, 1 - 2**31, 46337**2, 2**30])])
    ],
    extra=[[0], [1], [-1]],
)
def _(n):
    out, left = Counter([-1] if n < 0 else []), abs(n)
    d = 2
    while left > 1:
        if left % d == 0:
            out[d] += 1
            left //= d
        else:
            d = d + 1 if d * d <= left else left
    return dict(out)


@solves(
    "process-commands",
    lambda r: [
        r.many(
            0,
            400,
            lambda: r.choice(
                [f"insert {r.v(-(10**9), 10**9)}", f"insert {r.v(-(10**9), 10**9)}", "getMin", "removeMin"]
            ),
        )
    ],
    big=10000,
)
def _(commands):
    items, out = [], []
    for c in commands:
        if c == "getMin":
            out.append(items[0] if items else -1)
        elif c == "removeMin":
            del items[:1]
        else:
            insort(items, int(c[7:]))
    return out


@solves("process-flash-sale", lambda r: [r.v(1, 10**5), r.ints(1, 10**5, 1, 1000)], big=20000)
def _(available, orders):
    sold = [min(available, t) for t in accumulate(orders)]
    return [b - a for a, b in pairwise([0, *sold])]


@solves("pyramid-frequency-analysis", lambda r: [[r.words(k, k, 1, 5, "abcd") for k in range(1, r.randint(1, 6) + 1)]])
def _(pyramid):
    return [dict(Counter("".join(level))) for level in pyramid]


@solves("radix-sort-alphanumeric", lambda r: (lambda k: [r.words(0, 10**4, k, k, "aB1z", ALNUM), k])(r.randint(1, 5)))
def _(arr, k):
    return sorted(arr)


@solves(
    "radix-sort",
    lambda r: (lambda b, d: [r.ints(0, 10**4, 0, min(b**d - 1, 10**9)), b, d])(r.randint(2, 16), r.randint(1, 10)),
)
def _(arr, base, digits):
    return sorted(arr)


@solves("range-query", lambda r: [sorted(r.ints(0, 10**6, -(10**9), 10**9)), *r.interval(-(10**9), 10**9, touch=True)])
def _(array, low, high):
    return [i for i, x in enumerate(array) if low <= x <= high]


@solves(
    "ranking",
    lambda r: [
        (lambda s: [[i, x] for i, x in zip(r.sample(range(1, 2 * len(s) + 1), len(s)), s, strict=True)])(
            r.ints(1, 1000, 0, 10**6)
        )
    ],
    big=1000,
)
def _(scores):
    return [[p, 1 + sum(t > s for _, t in scores)] for p, s in sorted(scores, key=lambda x: (-x[1], x[0]))]


@solves("rectangle-diagonal", lambda r: [r.v(-(10**4), 10**4) for _ in range(4)])
def _(x1, y1, x2, y2):
    return abs(complex(x2 - x1, y2 - y1))


@solves("reformat-string", lambda r: [r.text(1, 10**5, "aB1 !", PRINTABLE)])
def _(s):
    return {
        "letters": re.sub("[^A-Za-z]", "", s),
        "digits": re.sub("[^0-9]", "", s),
        "specials": re.sub("[A-Za-z0-9]", "", s),
    }


@solves(
    "rename-on-conflict",
    lambda r: [r.names(), r.choice(["a", "a1", "b"]) if not r.large else "a"],
    big=1000,
)
def _(files, new):
    names = [new, *(f"{new}{i}" for i in range(1, len(files) + 2))]
    return next(n for n in names if n not in files)


@solves("reorder-by-frequency", lambda r: [r.ints(1, 10**4, -(10**4), 10**4)])
def _(nums):
    return [x for x, k in sorted(Counter(nums).items(), key=lambda p: (-p[1], p[0])) for _ in range(k)]


@solves("reverse-sentence-preserve-spaces", lambda r: [r.text(0, 1000, "ab  ")])
def _(sentence):
    words = re.findall("[^ ]+", sentence)
    return re.sub("[^ ]+", lambda _: words.pop(), sentence)


@solves("run-length-encoding", lambda r: [r.text(0, 10**5, "AAB", "ABC")])
def _(s):
    return "".join(f"{m[1]}{len(m[0])}" for m in re.finditer(r"(.)\1*", s))


@solves("selection-sort", lambda r: [r.ints(0, 1000, -(10**6), 10**6)])
def _(arr):
    return sorted(arr)


@solves("shortest-travel-time", lambda r: r.trip(), big=1000)
def _(n, roads, start, end):
    # Bellman-Ford, because the reference uses Dijkstra's algorithm.
    d = [math.inf] * n
    d[start] = 0
    changed = True
    while changed:
        changed = False
        for u, v, w in roads:
            for a, b in ((u, v), (v, u)):
                if d[a] + w < d[b]:
                    d[b], changed = d[a] + w, True
    return -1 if d[end] == math.inf else d[end]


@solves("smooth-sequence", lambda r: [r.ints(1, 10**5, -1000, 1000)], big=10000)
def _(arr):
    return [sum(w) / len(w) for w in (arr[max(i - 1, 0) : i + 2] for i in range(len(arr)))]


@solves("snake-matrix", lambda r: [r.v(1, 100), r.v(1, 100)])
def _(rows, columns):
    return [list(range(i * columns + 1, (i + 1) * columns + 1))[:: -1 if i % 2 else 1] for i in range(rows)]


@solves("sort-intervals", lambda r: r.segments())
def _(arr, intervals):
    group = {i: k for k, (a, b) in enumerate(intervals) for i in range(a, b + 1)}
    waiting = {k: iter(sorted(arr[a : b + 1])) for k, (a, b) in enumerate(intervals)}
    return [next(waiting[group[i]]) if i in group else x for i, x in enumerate(arr)]


@solves("sparse-matrix-mult", lambda r: r.sparse())
def _(a, b, n, m, p):
    x, y = {(i, j): v for i, j, v in a}, {(i, j): v for i, j, v in b}
    full = ((i, j, sum(x.get((i, k), 0) * y.get((k, j), 0) for k in range(m))) for i in range(n) for j in range(p))
    return [list(c) for c in full if c[2]]


@solves("sum-and-group-transactions", lambda r: [r.ints(0, 1000, -(10**5), 10**5, no_zero=True)])
def _(transactions):
    return [sum(g) for _, g in groupby(transactions, key=lambda x: x > 0)]


@solves("sum-of-digit-squares", lambda r: [r.v(-(10**5), 10**5)])
def _(n):
    return sum(int(c) ** 2 for c in str(n).strip("-"))


@solves("sum-of-digits", lambda r: [r.v(-(10**9), 10**9)])
def _(n):
    return sum(map(int, str(n).strip("-")))


@solves("sum-of-distinct-powers", lambda r: [r.v(1, 10**9)])
def _(n):
    return [2**i for i, c in enumerate(reversed(f"{n:b}")) if c == "1"]


@solves(
    "summarize-signals",
    lambda r: [
        r.many(0, 1000, lambda: "".join(r.choice("ABC") + r.choice("0123456789") for _ in range(r.randint(1, 6))))
    ],
    big=1000,
)
def _(signals):
    pairs = re.findall("(.)(.)", "".join(signals))
    return {k: sum(int(d) for t, d in pairs if t == k) for k, _ in pairs}


@solves("ternary-search", lambda r: r.search_range())
def _(left, right, key, arr):
    return arr.index(key, left, right + 1) if key in arr[left : right + 1] else -1


@solves("tic-tac-toe-outcome", lambda r: [r.game()])
def _(board):
    lines = [*board, *zip(*board, strict=True), [board[i][i] for i in range(3)], [board[i][2 - i] for i in range(3)]]
    for p in "XO":
        if any(list(line) == [p] * 3 for line in lines):
            return f"{p} wins"
    return "Unfinished" if "" in chain(*board) else "Draw"


@solves("toggle-case", lambda r: [r.text(0, 1000, PRINTABLE)])
def _(s):
    return s.swapcase()


@solves("totient", lambda r: [r.v(1, 10**6)], extra=[[1], [999983], [720720]])
def _(n):
    return sum(math.gcd(i, n) == 1 for i in range(1, n + 1))


@solves(
    "validate-string",
    lambda r: [
        r.text(4, 10, "aB1", ALNUM, "aB1_"),
    ],
    extra=[["aB1_cd"], ["Ab3dEf"]],
)
def _(s):
    return re.fullmatch("[A-Za-z0-9]{6}", s) is not None and all(re.search(p, s) for p in ("[a-z]", "[A-Z]", "[0-9]"))


@solves("windowed-sum", lambda r: (lambda a: [a, r.randint(1, len(a))])(r.ints(1, 10**5, -(10**4), 10**4)))
def _(arr, size):
    total = list(accumulate(arr, initial=0))
    return [total[i + size] - total[i] for i in range(len(arr) - size + 1)]
