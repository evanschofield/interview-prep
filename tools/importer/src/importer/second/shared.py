"""Helpers that several second solutions use."""

import string
from collections.abc import Iterable, Iterator
from decimal import Decimal
from fractions import Fraction

LOWER, UPPER = string.ascii_lowercase, string.ascii_uppercase
ALNUM = string.ascii_letters + string.digits
PRINTABLE = ALNUM + string.punctuation + " "
TEAMS = ["Red", "Blue", "Green", "Gold"]
FIB = [0, 1]
while FIB[-1] < 10**13:
    FIB.append(FIB[-1] + FIB[-2])


def half_up(total: float, count: int, digits: int) -> float:
    """Rounds an average like people do. Python rounds a half to the even digit, so the inputs must avoid halves."""
    scaled = Fraction(total) * 10**digits / count
    return float(Decimal(int(scaled + Fraction(1, 2) if scaled >= 0 else scaled)).scaleb(-digits))


def levels(tree: list) -> Iterator[list]:
    """Yields the values of each level of a tree that is given in level order."""
    row, i = tree[:1], 1
    while row:
        yield row
        children = tree[i : i + 2 * len(row)]
        i += 2 * len(row)
        row = [x for x in children if x is not None]


def nested(tree: list) -> tuple | None:
    """Turns a tree in level order into (value, left, right)."""
    if not tree:
        return None
    root = [tree[0], None, None]
    nodes, rest = [root], iter(tree[1:])
    for node in nodes:
        for side in (1, 2):
            value = next(rest, None)
            if value is not None:
                node[side] = [value, None, None]
                nodes.append(node[side])
    return root


def parts(nodes: Iterable, edges: list) -> list[set]:
    """Returns the connected parts of an undirected graph, by merging sets."""
    part = {x: {x} for x in nodes}
    for a, b in edges:
        small, large = sorted((part[a], part[b]), key=len)
        if small is not large:
            large |= small
            for x in small:
                part[x] = large
    return list({id(p): p for p in part.values()}.values())


def strong_parts(nodes: Iterable, edges: list) -> list[set]:
    """Returns the strongly connected parts of a directed graph with Kosaraju's algorithm."""
    after, before = {x: [] for x in nodes}, {}
    for x in after:
        before[x] = []
    for a, b in edges:
        after[a].append(b)
        before[b].append(a)
    order, seen = [], set()
    for start in after:
        stack = [(start, iter(after[start]))] if start not in seen else []
        seen.add(start)
        while stack:
            x, rest = stack[-1]
            y = next((y for y in rest if y not in seen), None)
            if y is None:
                order.append(stack.pop()[0])
            else:
                seen.add(y)
                stack.append((y, iter(after[y])))
    out, seen = [], set()
    for start in reversed(order):
        if start not in seen:
            seen.add(start)
            part, todo = {start}, [start]
            while todo:
                for y in before[todo.pop()]:
                    if y not in seen:
                        seen.add(y)
                        part.add(y)
                        todo.append(y)
            out.append(part)
    return out


def _turn(o, a, b) -> int:
    return (a[0] - o[0]) * (b[1] - o[1]) - (a[1] - o[1]) * (b[0] - o[0])


def hull(points: list) -> list:
    """Returns the corners of the convex hull in counterclockwise order."""
    points = sorted({tuple(p) for p in points})
    if len(points) < 3:
        return points

    def half(points):
        out = []
        for p in points:
            while len(out) > 1 and _turn(out[-2], out[-1], p) <= 0:
                out.pop()
            out.append(p)
        return out[:-1]

    return half(points) + half(points[::-1])


def area(polygon: list) -> int:
    """Returns twice the area of a polygon, which is an integer for integer points."""
    return abs(sum(a[0] * b[1] - a[1] * b[0] for a, b in zip(polygon, polygon[1:] + polygon[:1], strict=True)))
