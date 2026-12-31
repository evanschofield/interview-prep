import ast

import pytest

from importer.complexity import Unknown, analyze

LIST = {"kind": "list", "of": {"kind": "int"}}
INT = {"kind": "int"}


def bounds(source, types):
    tree = ast.parse(source)
    main = tree.body[-1]
    result = analyze(tree, main, types, [a.arg for a in main.args.args], {})
    return result.time, result.space


@pytest.mark.parametrize(
    ("body", "types", "expected"),
    [
        ("    return a[0]", [LIST], ("O(1)", "O(1)")),
        ("    t = 0\n    for x in a:\n        t += x\n    return t", [LIST], ("O(n)", "O(1)")),
        ("    return sorted(a)", [LIST], ("O(n log n)", "O(n)")),
        ("    return [[x + y for x in a] for y in a]", [LIST], ("O(n^2)", "O(n^2)")),
        ("    while a:\n        a //= 2\n    return a", [INT], ("O(log a)", "O(1)")),
        (
            "    out = []\n    for x in a:\n        row = []\n        for y in a:\n            row.append(y)\n"
            "        out.append(row)\n    return out",
            [LIST],
            ("O(n^2)", "O(n^2)"),
        ),
        (
            "    l, r = 0, len(a) - 1\n    while l <= r:\n        m = (l + r) // 2\n        if a[m] < 5:\n"
            "            l = m + 1\n        else:\n            r = m - 1\n    return l",
            [LIST],
            ("O(log n)", "O(1)"),
        ),
        (
            "    s = []\n    for x in a:\n        while s and s[-1] < x:\n            s.pop()\n        s.append(x)\n"
            "    return s",
            [LIST],
            ("O(n)", "O(n)"),
        ),
    ],
)
def test_bounds(body, types, expected):
    assert bounds(f"def f(a):\n{body}\n", types) == expected


@pytest.mark.parametrize(
    "body",
    [
        "    while a != 1:\n        a = a // 2 if a % 2 == 0 else 3 * a + 1\n    return a",
        "    return f(f(a - 1)) if a else 0",
    ],
)
def test_unknown_bounds(body):
    with pytest.raises(Unknown):
        bounds(f"def f(a):\n{body}\n", [INT])


def test_backtracking_over_a_grid_is_not_linear():
    source = """def f(g):
    seen = [[False] * len(g[0]) for _ in g]
    def dfs(i, j):
        if i < 0 or i >= len(g) or j < 0 or j >= len(g[0]) or seen[i][j]:
            return 0
        seen[i][j] = True
        best = max(dfs(i + 1, j), dfs(i, j + 1), dfs(i - 1, j), dfs(i, j - 1))
        seen[i][j] = False
        return best + 1
    return dfs(0, 0)
"""
    with pytest.raises(Unknown):
        bounds(source, [{"kind": "list", "of": LIST}])
