"""Makes random inputs that keep the limits of a problem."""

import random
from collections.abc import Callable, Iterable
from itertools import pairwise

from .shared import LOWER, UPPER, hull

# Small numbers collide often, so they find most errors. "wide" and "edges" use the limits of the statement, and "long"
# has longer lists of small numbers.
MODES = ("dense", "dense", "wide", "edges", "long")
SMALL = 12
LONG = 150
_NAMES = ["Ada", "Bo", "cat", "Dune", "elm", "Fig", "gum", "Hue"]


class Inputs(random.Random):
    """A source of random values with a fixed seed. ``mode`` is one of MODES or "large".

    A large input has as many items as its limits allow, but at most ``most``.
    """

    def __init__(self, seed: str, mode: str, most: int = 0):
        super().__init__(seed)
        self.mode, self.most = mode, most
        self._lengths = 0

    @property
    def large(self) -> bool:
        """Whether this is the one large input of a problem."""
        return self.mode == "large"

    def word(self) -> str:
        """Returns a word in lowercase."""
        return self._long().lower() if self.large else self.text(1, 4, "abc")

    def n(self, low: int, high: int) -> int:
        """Returns a length."""
        if self.large:
            return max(low, min(high, self.most))
        if self.mode == "edges" and self.random() < 0.4:
            return low
        # Lists inside a list stay short most of the time, or the input would be too large.
        if self.mode == "long" and (not self._lengths or self.random() < 0.2):
            self._lengths += 1
            return self.randint(low, min(high, low + LONG))
        return self.randint(low, min(high, low + SMALL))

    def v(self, low: int, high: int) -> int:
        """Returns one number."""
        if self.mode in ("dense", "long"):
            start = max(low, min(high - SMALL // 2, -SMALL // 4))
            return self.randint(start, min(high, start + SMALL))
        if self.mode == "edges":
            near = [low, high, low + 1, high - 1, 0, 1, -1]
            return self.choice([x for x in near if low <= x <= high])
        return self.randint(low, high)

    def ints(self, n_low: int, n_high: int, low: int, high: int, *, wide: bool = False, no_zero: bool = False) -> list:
        """Returns a list of numbers. ``wide`` always uses the full range, and a large list has some repeats."""
        count = self.n(n_low, n_high)
        if self.large and not wide:
            low = max(low, -count)
            high = min(high, max(low + 1, count))
        out = [self.randint(low, high) if wide or self.large else self.v(low, high) for _ in range(count)]
        return [x or self.choice([-1, 1]) for x in out] if no_zero else out

    def floats(self, n_low: int, n_high: int, low: float, high: float, digits: int) -> list[float]:
        """Returns a list of numbers with a fixed number of decimals."""
        scale = 10**digits
        return [x / scale for x in self.ints(n_low, n_high, round(low * scale), round(high * scale))]

    def many(self, low: int, high: int, make: Callable) -> list:
        """Returns a list of values that ``make`` returns."""
        return [make() for _ in range(self.n(low, high))]

    def unique(self, low: int, high: int, make: Callable) -> list:
        """Returns a list without repeats. It can be shorter than asked if ``make`` has few different values."""
        out, count = {}, self.n(low, high)
        for _ in range(20 * count + 20):
            if len(out) >= count:
                break
            out[make()] = None
        return list(out)

    def map(self, low: int, high: int, key: Callable, value: Callable) -> list[list]:
        """Returns the entries of a map."""
        return [[k, value()] for k in self.unique(low, high, key)]

    def bits(self, low: int, high: int) -> list[int]:
        """Returns zeros and ones, sometimes all equal."""
        chance = self.choice([0, 0.2, 0.5, 1])
        return [int(self.random() < chance) for _ in range(self.n(low, high))]

    def text(self, low: int, high: int, *alphabets: str) -> str:
        """Returns a string with characters of one of the alphabets."""
        return "".join(self.choices(self.choice(alphabets), k=self.n(low, high)))

    def words(self, low: int, high: int, shortest: int, longest: int, *alphabets: str) -> list[str]:
        """Returns a list of short strings."""
        alphabet = self.choice(alphabets)
        longest = min(longest, shortest + SMALL)
        return ["".join(self.choices(alphabet, k=self.randint(shortest, longest))) for _ in range(self.n(low, high))]

    def title(self) -> str:
        """Returns a name."""
        name = self.choice(_NAMES)
        return name + "abcdefghij"[self.randrange(10)] * self.randint(0, 3) if not self.large else self._long()

    def _long(self) -> str:
        return self.choice(UPPER) + "".join(self.choices(LOWER, k=4))

    def interval(self, low: int, high: int, *, touch: bool = False) -> list[int]:
        """Returns a start and an end. They can only be equal with ``touch``."""
        a, b = sorted((self.v(low, high), self.v(low, high)))
        if a == b and not touch:
            a, b = (a, a + 1) if a < high else (a - 1, a)
        return [a, b]

    def pair(self, options: Iterable) -> list:
        """Returns two random options, which can be equal."""
        return self.choices(list(options), k=2)

    def shuffle_of(self, items: list) -> list:
        """Returns the items in another order."""
        return self.sample(items, len(items))

    def matrix(self, r_low: int, r_high: int, c_low: int, c_high: int, low: int, high: int) -> list[list[int]]:
        """Returns a matrix."""
        if self.large:
            side = max(1, round(self.most**0.5))
            rows, columns = max(r_low, min(r_high, side)), max(c_low, min(c_high, side))
        else:
            rows = self.randint(r_low, max(r_low, min(r_high, 6)))
            columns = self.randint(c_low, max(c_low, min(c_high, 6)))
        return [[self.v(low, high) for _ in range(columns)] for _ in range(rows)]

    def square(self, n_low: int, n_high: int, low: int, high: int) -> list[list[int]]:
        """Returns a square matrix."""
        n = max(n_low, min(n_high, round(self.most**0.5) if self.large else self.randint(n_low, 6)))
        return self.matrix(n, n, n, n, low, high)

    def symmetric(self) -> list[list[float]]:
        """Returns a distance matrix, which is symmetric in half of the cases."""
        m = [[x / 2 for x in row] for row in self.square(1, 1000, 0, 200)]
        for i in range(len(m)):
            m[i][i] = 0.0
            for j in range(i):
                m[i][j] = m[j][i]
        if len(m) > 1 and self.random() < 0.5 and not self.large:
            m[-1][self.randrange(len(m) - 1)] += 0.5
        return m

    def points(self, n_low: int, n_high: int, low: int, high: int) -> list[list[int]]:
        """Returns points with integer coordinates."""
        return self.many(n_low, n_high, lambda: [self.v(low, high), self.v(low, high)])

    def tree(self, n_low: int, n_high: int, low: int, high: int, *, unique: bool = False, largest: int = 5000) -> list:
        """Returns a binary tree in level order. A large one is complete, because code may be recursive."""
        count = self.n(n_low, largest if self.large else n_high)
        values = self.sample(range(count), count) if unique else [self.v(low, high) for _ in range(count)]
        out, open_nodes = values[:1], min(count, 1)
        values = values[1:]
        while values:
            # The last open node must have a child if no other one is left.
            has = [self.large or self.random() < 0.6 for _ in range(2)]
            if open_nodes == 1 and not any(has):
                has[self.randrange(2)] = True
            for h in has:
                out.append(values.pop() if h and values else None)
                open_nodes += out[-1] is not None
            open_nodes -= 1
        while out and out[-1] is None:
            out.pop()
        return out

    def graph(self, nodes: Iterable, *, closed: bool, largest: int = 10**4) -> list[list]:
        """Returns a directed graph as lists of neighbors. Unless it is ``closed``, some nodes appear only as neighbors.

        A graph that isn't ``closed`` can have edges from a node to itself.

        A large graph has no cycle and short paths, so code has to look at every node and may be recursive.
        """
        nodes = list(nodes)
        if self.large:
            names = [f"n{i}" if isinstance(nodes[0], str) else i for i in range(min(largest, self.most // 4))]
            layer = len(names) // 20
            return [
                [x, self.sample(names[(i // layer + 1) * layer :][:layer], 3) if i // layer < 19 else []]
                for i, x in enumerate(names)
            ]
        chance = self.choice([0.1, 0.2, 0.4])
        out = [
            [a, [b for b in nodes if (a != b or not closed) and self.random() < chance / (1 + 3 * (a == b))]]
            for a in nodes
        ]
        return self.shuffle_of(out if closed else [e for e in out if self.random() < 0.7])

    def simple_edges(self, first: int, last: int, low: int, high: int) -> list[list[int]]:
        """Returns the edges of an undirected graph without loops and repeats."""
        if self.large:
            last = low + self.most // 2
            high = self.most
        out = {}
        for _ in range(self.n(low, high)):
            a, b = self.sample(range(first, last + 1), 2)
            out[min(a, b), max(a, b)] = [a, b]
        return list(out.values())

    def network(self, first: int, most_nodes: int = 10**4, *, connected: bool = False) -> list:
        """Returns a number of nodes, counted from ``first``, and undirected edges. A large one can be ``connected``."""
        n = min(most_nodes, self.most) if self.large else self.randint(1, 9)
        count = 3 * n if self.large else self.randint(0, 2 * n)
        edges = [[self.randrange(n) + first, self.randrange(n) + first] for _ in range(count)]
        if connected and self.large:
            edges[: n - 1] = [[i + first, self.randrange(i) + first] for i in range(1, n)]
        return [n, self.shuffle_of(edges)]

    def links(self) -> list[list[int]]:
        """Returns undirected edges. A large input has no cycle, so code has to read all of them."""
        if self.large:
            return self.shuffle_of([[i, self.randint(max(1, i - 50), i - 1)] for i in range(2, self.most // 2)])
        return self.many(1, 12, lambda: self.pair(range(1, self.choice([4, 9, 15]))))

    def potentials(self) -> list:
        """Returns a number of nodes and directed edges with weights. A large graph has no negative cycle.

        Its weights are differences between two heights plus something, so each cycle has a sum of at least 0.
        """
        if not self.large:
            n = self.n(1, 7)
            return [n, self.many(0, 12, lambda: [self.randrange(n), self.randrange(n), self.randint(-6, 9)])]
        n = 150
        height = [self.randint(0, 400) for _ in range(n)]
        pairs = [self.pair(range(n)) for _ in range(10 * n)]
        return [n, [[u, v, height[v] - height[u] + self.randint(0, 200)] for u, v in pairs]]

    def booking(self) -> list:
        """Returns a new booking and the existing ones. In a large input the new one is possible."""
        if not self.large:
            return [self.interval(0, 10000), self.many(0, 10**5, lambda: self.interval(0, 10000))]
        starts = [self.choice([self.randint(0, 4900), self.randint(5100, 9900)]) for _ in range(self.most)]
        return [[5000, 5100], [[s, s + self.randint(1, 100)] for s in starts]]

    def short_intervals(self) -> list[list[int]]:
        """Returns many intervals of which only a few intersect."""
        return [[s, s + self.randint(1, 10**5)] for s in (self.randrange(10**8) for _ in range(self.most))]

    def names(self) -> list[str]:
        """Returns file names that differ in their number."""
        if self.large:
            return self.shuffle_of(["a", *(f"a{i}" for i in range(1, self.most))])
        return self.many(0, 30, lambda: "a" + self.choice(["", *map(str, range(1, 12))]))

    def digraph(self) -> list:
        """Returns a number of nodes and directed edges, often with one large cycle."""
        n = min(10**4, self.most) if self.large else self.randint(1, 7)
        order = self.sample(range(n), n)
        edges = [[a, b] for a, b in zip(order, order[1:] + order[:1], strict=True)] if n > 1 else []
        if not self.large and self.random() < 0.5 and edges:
            edges.pop()
        edges += [[self.randrange(n), self.randrange(n)] for _ in range(n if self.large else self.randint(0, n))]
        return [n, self.shuffle_of(edges)]

    def weighted(self) -> list:
        """Returns a number of nodes and undirected edges with weights."""
        n = min(1000, self.most) if self.large else self.randint(1, 7)
        count = 5 * n if self.large else self.randint(0, 3 * n)
        return [n, [[self.randrange(n), self.randrange(n), self.v(1, 10**6)] for _ in range(count)]]

    def trip(self) -> list:
        """Returns cities, roads with travel times, a start and a destination."""
        n = min(1000, self.most) if self.large else self.randint(1, 7)
        count = 5 * n if self.large else self.randint(0, 2 * n)
        roads = [[self.randrange(n), self.randrange(n), self.v(0, 1000)] for _ in range(count)]
        return [n, roads, self.randrange(n), self.randrange(n)]

    def company(self) -> list:
        """Returns the number of employees, and pairs of an employee and the manager."""
        n = max(2, self.n(2, 10**5))
        ids = self.sample(range(1, n + 1), n)
        return [n, self.shuffle_of([[x, ids[self.randrange(i)]] for i, x in enumerate(ids) if i])]

    def small_power(self) -> list:
        """Returns a matrix and a power whose result fits 32 bits."""
        while True:
            power = self.choice([0, 1, 2, 3, 5, 8, 13, 10**4])
            limit = {0: 100, 1: 100, 2: 100, 3: 100, 5: 9, 8: 3, 13: 2}.get(power, 1)
            matrix = self.square(1, 4, -limit, limit)
            if power <= 13:
                largest = max(sum(map(abs, row)) for row in matrix)
                if largest**power < 2**31:
                    return [matrix, power]
            elif all(sum(map(abs, row)) <= 1 for row in matrix):
                return [matrix, power]

    def text_and_size(self, low: int, high: int, alphabet: str) -> list:
        """Returns a string and the length of a part of it."""
        s = self.text(low, high, alphabet)
        return [s, self.randint(1, min(len(s), 12))]

    def paths(self) -> list[str]:
        """Returns paths that often start with the same folders."""
        start = ["".join(self.choices("ab", k=2)) for _ in range(self.randint(0, 3))]
        return self.many(
            1, 10**5, lambda: "/".join([*start, *("".join(self.choices("ab", k=1)) for _ in range(self.randint(1, 3)))])
        )

    def gap(self) -> list:
        """Returns consecutive numbers of which one is missing, and the first number."""
        n, base = self.n(2, 10**6), self.v(-(10**6), 10**6)
        missing = self.choice([base, base + n, self.randint(base, base + n)])
        return [[x for x in range(base, base + n + 1) if x != missing], base]

    def day(self) -> list:
        """Returns booked times in any order, a duration, and the limits of the day."""
        count = 40 if self.large else self.randint(0, 5)
        step = 1 if self.large else self.choice([1, 15, 30])
        start, *times, end = sorted(self.sample(range(0, 1440, step), 2 * count + 2))
        if times and self.random() < 0.3:
            times[0] = start
        booked = [times[i : i + 2] for i in range(0, len(times), 2)]
        for a, b in pairwise(booked):
            if self.random() < 0.3:
                b[0] = a[1]
        clock = [[f"{t // 60:02}:{t % 60:02}" for t in slot] for slot in [*self.shuffle_of(booked), [start, end]]]
        return [clock[:-1], self.randint(1, min(end - start, 90)), *clock[-1]]

    def even(self, items: list) -> list:
        """Cuts a list to an even length."""
        return items[: len(items) // 2 * 2]

    def no_tie(self, items: list, factor: int) -> list:
        """Cuts a list so that its average never lies halfway between two rounded numbers.

        That needs a length that is a multiple of 4 for one decimal, and of 8 for two decimals.
        """
        return items[:-1] if items and len(items) % factor == 0 else items

    def maybe_sorted(self, items: list, *, both: bool = False) -> list:
        """Returns the items as they are, sorted, or sorted with one exchange."""
        kind = "sorted" if self.large else self.choice(["any", "sorted", "swapped"])
        if kind != "any":
            items = sorted(set(items) if both and self.random() < 0.8 else items, reverse=both and self.random() < 0.5)
        if kind == "swapped" and len(items) > 1:
            i = self.randrange(len(items) - 1)
            items[i], items[i + 1] = items[i + 1], items[i]
        return items

    def expression(self) -> str:
        """Returns an expression of at most 100 characters with spaces between its tokens."""

        def make(depth):
            if depth == 0 or self.random() < 0.2:
                return str(self.randint(0, 99))
            text = f"{make(depth - 1)} {self.choice('+-*/^')} {make(depth - 1)}"
            return f"( {text} )" if self.random() < 0.3 else text

        while len(text := make(self.randint(1, 4))) > 100:
            pass
        return text

    def inventory(self) -> list[str]:
        """Returns commands that never remove more than there is."""
        have = dict.fromkeys(["nut", "bolt_2", "Nut"], 0)
        out = []
        for _ in range(self.n(1, 1000)):
            item, action = self.choice(list(have)), self.choice(["ADD", "REMOVE", "QUERY"])
            if action == "QUERY":
                out.append(f"QUERY {item}")
                continue
            count = self.randint(0, have[item]) if action == "REMOVE" else self.randint(0, 100)
            have[item] += count if action == "ADD" else -count
            out.append(f"{action} {item} {count}")
        return out

    def logins(self) -> list[list[str]]:
        """Returns a log in the order of time in which nobody leaves before coming."""
        inside, out = 0, []
        for time in sorted(self.randrange(1440) for _ in range(self.n(1, 1440))):
            login = inside == 0 or self.random() < 0.55
            inside += 1 if login else -1
            out.append([f"{time // 60:02}:{time % 60:02}", "login" if login else "logout"])
        return out

    def board(self) -> list[list[int]]:
        """Returns a chessboard, often with one wrong square."""
        rows, columns = (100, 100) if self.large else (self.randint(2, 5), self.randint(2, 5))
        first = self.randint(0, 1)
        out = [[(i + j + first) % 2 for j in range(columns)] for i in range(rows)]
        if not self.large and self.random() < 0.5:
            out[self.randrange(rows)][self.randrange(columns)] ^= 1
        return out

    def polygon(self) -> list:
        """Returns a convex polygon, sometimes with vertices on a straight edge, and a point."""
        size = self.choice([3, 5, 10, 1000])
        while True:
            corners = [list(p) for p in hull([[self.randint(-size, size) for _ in range(2)] for _ in range(10)])]
            if len(corners) > 2:
                break
        out = []
        for a, b in zip(corners, corners[1:] + corners[:1], strict=True):
            out.append(a)
            if (a[0] + b[0]) % 2 == (a[1] + b[1]) % 2 == 0 and self.random() < 0.7:
                out.append([(a[0] + b[0]) // 2, (a[1] + b[1]) // 2])
        k = self.randrange(len(out))
        out = (out[k:] + out[:k])[:: self.choice([1, -1])]
        return [out, self.choice([[self.randint(-size, size) for _ in range(2)], self.choice(out)])]

    def automaton(self) -> list:
        """Returns the transitions, the first state, the accepting states and a text."""
        states = [f"q{i}" for i in range(self.randint(1, 5))]
        table = [[s, [[c, self.choice(states)] for c in "ab"]] for s in states]
        return [
            table,
            self.choice(states),
            self.sample(states, self.randint(0, len(states))),
            self.text(0, 10**4, "ab"),
        ]

    def submatrix(self) -> list:
        """Returns a matrix, and another one that is often a part of it."""
        matrix = self.matrix(1, 100, 1, 100, 0, self.choice([1, 2]))
        rows, columns = self.randint(1, min(4, len(matrix))), self.randint(1, min(4, len(matrix[0])))
        i, j = self.randint(0, len(matrix) - rows), self.randint(0, len(matrix[0]) - columns)
        part = [row[j : j + columns] for row in matrix[i : i + rows]]
        if self.random() < 0.6:
            part[self.randrange(rows)][self.randrange(columns)] = self.randint(0, 2)
        return [matrix, part]

    def xor_sequence(self) -> list:
        """Returns the first number, the constant and a sequence, often with one wrong number."""
        first, constant = self.v(-(10**9), 10**9) // 2, self.v(-(10**9), 10**9) // 2
        out = [first ^ constant if i % 2 else first for i in range(self.n(1, 10**6))]
        if not self.large and self.random() < 0.5:
            out[self.randrange(len(out))] += 1
        return [first, constant, out]

    def doubling(self) -> list[int]:
        """Returns numbers of which many are the double of another one."""
        return self.many(1, 1000, lambda: self.choice([1, 3, 5]) * 2 ** self.randint(0, 6))

    def search_range(self) -> list:
        """Returns the first and last index of a search, the key, and a sorted list without repeats."""
        arr = (
            sorted(self.sample(range(-(10**9), 10**9), self.most))
            if self.large
            else sorted({*self.ints(1, 10**5, -(10**9), 10**9)})
        )
        left, right = sorted((self.randrange(len(arr)), self.randrange(len(arr))))
        return [left, right, self.choice([self.choice(arr), self.v(-(10**9), 10**9)]), arr]

    def game(self) -> list[list[str]]:
        """Returns a board after some moves of a game that stops when somebody wins."""
        cells = [""] * 9
        lines = [(0, 1, 2), (3, 4, 5), (6, 7, 8), (0, 3, 6), (1, 4, 7), (2, 5, 8), (0, 4, 8), (2, 4, 6)]
        for i, cell in enumerate(self.sample(range(9), self.randint(0, 9))):
            cells[cell] = "XO"[i % 2]
            if any(cells[a] == cells[b] == cells[c] != "" for a, b, c in lines):
                break
        return [cells[0:3], cells[3:6], cells[6:9]]

    def segments(self) -> list:
        """Returns a list, and parts of it that don't overlap."""
        arr = self.ints(1, 1000, -(10**6), 10**6)
        cuts = sorted(self.sample(range(len(arr) + 1), self.randint(1, min(8, len(arr) + 1))))
        parts = [[a, b - 1] for a, b in pairwise(cuts) if self.random() < 0.8]
        return [arr, self.shuffle_of(parts)]

    def sparse(self) -> list:
        """Returns two sparse matrices and their sizes."""
        n, m, p = (30, 30, 30) if self.large else [self.randint(1, 5) for _ in range(3)]

        largest = self.choice([3, 3, 4000])

        def cells(rows, columns):
            chosen = [(i, j) for i in range(rows) for j in range(columns) if self.random() < 0.3]
            return [[i, j, self.randint(-largest, largest) or 1] for i, j in self.shuffle_of(chosen)]

        return [cells(n, m), cells(m, p), n, m, p]

    def slot(self) -> str:
        """Returns a time slot of one hour."""
        hour = self.randint(8, 16)
        return f"{hour:02}:00-{hour + 1:02}:00"

    def twins(self, low: int, high: int, options: Iterable) -> list[list]:
        """Returns two lists of the same length that are equal in most places."""
        a = [self.choice(list(options)) for _ in range(self.n(low, high))]
        chance = self.choice([0, 0.1, 0.5])
        return [a, [self.choice(list(options)) if self.random() < chance else x for x in a]]

    def aligned(self) -> list:
        """Returns two lists of numbers and a tolerance that no difference comes close to."""
        a = self.floats(0, 1000, -100, 100, 1)
        largest = self.choice([0, 0.2, 0.5])
        return [a, [round(x + self.choice([-largest, 0, largest]), 1) for x in a], self.choice([0.1, 0.3, 0.6])]

    def shopping(self) -> list:
        """Returns an order and the prices of at least its items."""
        prices = self.map(1, 100, self.title, lambda: self.v(1, 10**4) / 100)
        chosen = self.sample([k for k, _ in prices], self.randint(1, len(prices)))
        return [[[k, self.v(1, 100)] for k in chosen], prices]

    def portfolio(self) -> list:
        """Returns the current amounts, weights that add up to 1, and the total."""
        names = self.sample(["AAA", "BB", "CCC", "D", "EE"], self.randint(1, 5))
        weights = {1: [1.0], 2: [0.25, 0.75], 3: [0.5, 0.3, 0.2], 4: [0.25] * 4, 5: [0.2] * 5}[len(names)]
        current = [[k, self.v(0, 10**5) / 2] for k in self.sample(["AAA", "BB", "CCC", "D", "EE"], self.randint(1, 5))]
        return [current, [list(x) for x in zip(names, weights, strict=True)], self.v(1, 10**7) / 2]

    def few_digits(self, most: int) -> str:
        """Returns a string with a limited number of digits."""
        s = list(self.text(1, 1000, "ab !", LOWER + UPPER + "-_#"))
        for i in self.sample(range(len(s)), min(len(s), self.randint(0, most))):
            s[i] = self.choice("0123456789")
        return "".join(s)

    def posts(self) -> list:
        """Returns posts with tags, and a number that is at most the number of different tags."""
        tags = ["#a", "#b", "#B", "#ab", "#c", "#d"]
        posts = self.many(
            1, 1000, lambda: " ".join(self.shuffle_of([self.choice(tags), *self.sample([*tags, "hi", "you"], 2)]))
        )
        return [posts, self.randint(1, len({t for p in posts for t in p.split() if t[0] == "#"}))]

    def zigzag(self) -> list[int]:
        """Returns numbers whose sign changes, often with one error."""
        out = [abs(x) * (-1) ** i for i, x in enumerate(self.ints(0, 10**5, 1, 10**6))]
        if out and not self.large and self.random() < 0.6:
            out[self.randrange(len(out))] = self.choice([0, 1, -1])
        return out

    def bits_text(self) -> str:
        """Returns zeros and ones that alternate, often with one error."""
        out = ["01"[i % 2] for i in range(self.n(1, 10**6))]
        if not self.large and self.random() < 0.6:
            out[self.randrange(len(out))] = self.choice("01")
        return "".join(out)

    def arithmetic(self) -> list[int]:
        """Returns numbers with equal steps, often with one error."""
        first, step = self.v(-1000, 1000), self.v(-1000, 1000)
        out = [first + step * i for i in range(self.n(2, 10**4))]
        if not self.large and self.random() < 0.6:
            out[self.randrange(len(out))] += 1
        return out

    def shuffled(self) -> list[list[int]]:
        """Returns two lists that often have the same items."""
        a = self.ints(0, 10**5, -(10**9), 10**9)
        b = self.shuffle_of(a)
        if not self.large and self.random() < 0.5:
            b = [*b[:-1], self.v(-(10**9), 10**9)]
        return [a, b]

    def anagrams(self) -> list[str]:
        """Returns two strings that often have the same letters."""
        a = self.text(1, 1000, "abc", LOWER)
        b = "".join(self.shuffle_of(list(a)))
        return [a, b if self.large or self.random() < 0.6 else b[1:] + self.choice(["a", "b", "ab"])]

    def moment(self) -> str:
        """Returns a date and a time."""
        year = self.choice([1999, 2023, 2024])
        date = f"{year}-{self.randint(1, 12):02}-{self.randint(1, 28):02}"
        return f"{date} {self.randrange(24):02}:{self.randrange(60):02}:{self.randrange(60):02}"
