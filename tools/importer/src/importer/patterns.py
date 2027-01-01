"""Recognizes the technique of a reference solution, and assigns topics and a difficulty.

A technique is only assigned when the code shows it. Notes and explanations build on it, so a wrong label would teach
something wrong. A problem without a recognized technique is dropped.
"""

import ast
import re
from dataclasses import dataclass

from .complexity import Result

NAMES = {
    "binary-search": "Binary search",
    "two-pointers": "Two pointers",
    "sliding-window": "Sliding window",
    "monotonic-stack": "Monotonic stack",
    "stack": "Stack",
    "heap": "Heap",
    "merge-intervals": "Sorted intervals",
    "breadth-first-search": "Breadth-first search",
    "depth-first-search": "Depth-first search",
    "dijkstra": "Dijkstra's algorithm",
    "union-find": "Union-find",
    "topological-sort": "Topological order",
    "relaxation": "Repeated relaxation",
    "minimum-spanning-tree": "Minimum spanning tree",
    "tree-traversal": "Tree traversal",
    "linked-list-walk": "Linked list walk",
    "divide-and-conquer": "Divide and conquer",
    "backtracking": "Backtracking",
    "dynamic-programming": "Dynamic programming",
    "grid-dynamic-programming": "Dynamic programming on a table",
    "memoization": "Memoization",
    "greedy": "Greedy choice after sorting",
    "bit-manipulation": "Bit operations",
    "divisors": "Trial division",
    "digits": "Digit by digit",
    "greatest-common-divisor": "Euclid's algorithm",
    "matrix": "Matrix by index",
    "prefix-sum": "Prefix sums",
    "frequency-count": "Frequency count",
    "hash-map": "Hash map",
    "hash-set": "Hash set",
    "sorting": "Sorting",
    "comparison-sort": "Sorting by hand",
    "single-pass": "Single pass",
    "nested-loops": "Nested loops",
    "formula": "Direct formula",
    # A reviewer assigns these in insights.yaml.
    "item-by-item": "Item by item",
    "neighbor-comparison": "Comparison of neighbors",
    "linear-search": "Linear search",
    "distribution-sort": "Sorting without comparisons",
    "grouping": "Grouping by key",
    "partition": "Partition into groups",
    "repeated-squaring": "Repeated squaring",
    "running-counter": "Running counter",
}

TOPICS = {
    "binary-search": ["binary-search"],
    "two-pointers": ["two-pointers"],
    "sliding-window": ["sliding-window"],
    "monotonic-stack": ["stacks"],
    "stack": ["stacks"],
    "heap": ["heaps"],
    "merge-intervals": ["intervals"],
    "breadth-first-search": ["graphs"],
    "depth-first-search": ["graphs"],
    "topological-sort": ["graphs"],
    "dijkstra": ["advanced-graphs", "heaps"],
    "union-find": ["advanced-graphs"],
    "relaxation": ["advanced-graphs"],
    "minimum-spanning-tree": ["advanced-graphs"],
    "tree-traversal": ["trees"],
    "linked-list-walk": ["linked-lists"],
    "divide-and-conquer": ["arrays-hashing"],
    "backtracking": ["backtracking"],
    "dynamic-programming": ["dp-1d"],
    "grid-dynamic-programming": ["dp-2d"],
    "memoization": ["dp-1d"],
    "greedy": ["greedy"],
    "bit-manipulation": ["bit-manipulation"],
    "divisors": ["math-geometry"],
    "digits": ["math-geometry"],
    "greatest-common-divisor": ["math-geometry"],
    "matrix": ["arrays-hashing", "math-geometry"],
    "formula": ["math-geometry"],
}


@dataclass
class Technique:
    """The main technique of a solution, others that it also shows, and the topics."""

    main: str
    also: list[str]
    topics: list[str]


class _Code:
    """Facts about the syntax of a solution."""

    def __init__(self, tree: ast.Module, main: ast.FunctionDef):
        self.nodes = [n for s in tree.body if isinstance(s, (ast.FunctionDef, ast.Assign)) for n in ast.walk(s)]
        self.main = main
        names = {n.id for n in self.nodes if isinstance(n, ast.Name)} | {
            n.name for n in self.nodes if isinstance(n, ast.FunctionDef)
        }
        self.names = " ".join(re.sub(r"([a-z])([A-Z])", r"\1_\2", n).lower() for n in sorted(names))
        self.calls = {_called(n) for n in self.nodes if isinstance(n, ast.Call)}
        self.loops = [n for n in self.nodes if isinstance(n, (ast.For, ast.While))]
        self.comprehensions = [
            n for n in self.nodes if isinstance(n, (ast.ListComp, ast.GeneratorExp, ast.SetComp, ast.DictComp))
        ]
        self.bits = sum(
            isinstance(n, (ast.BinOp, ast.AugAssign))
            and isinstance(n.op, (ast.BitXor, ast.BitAnd, ast.LShift, ast.RShift, ast.BitOr))
            for n in self.nodes
        )
        self.floats = any(isinstance(n, ast.Constant) and isinstance(n.value, float) for n in self.nodes)

    def named(self, pattern: str) -> bool:
        return bool(re.search(pattern, self.names))

    def table(self) -> int:
        """The dimensions of a table whose cells are computed from other cells of the same table, or 0."""
        best = 0
        for n in self.nodes:
            if not isinstance(n, (ast.Assign, ast.AugAssign)):
                continue
            targets = n.targets if isinstance(n, ast.Assign) else [n.target]
            for t in targets:
                if not isinstance(t, ast.Subscript):
                    continue
                root, depth = _root(t)
                if root is None or not re.search(
                    r"dp|memo|table|best|cost|ways|dist|lcs|lis|cache|count|sum|length", root
                ):
                    continue
                own = ast.dump(t).replace("Store()", "Load()")
                reads = [
                    x
                    for x in ast.walk(n.value)
                    if isinstance(x, ast.Subscript) and _root(x) == (root, depth) and ast.dump(x) != own
                ]
                if reads:
                    best = max(best, depth)
        return best


def _called(n: ast.Call) -> str:
    return n.func.attr if isinstance(n.func, ast.Attribute) else getattr(n.func, "id", "")


def _root(e) -> tuple[str | None, int]:
    depth = 0
    while isinstance(e, ast.Subscript):
        e, depth = e.value, depth + 1
    return getattr(e, "id", None), depth


def _has_kind(types: list[dict], kind: str) -> bool:
    return any(t["kind"] == kind for t in types)


def recognize(tree: ast.Module, main: ast.FunctionDef, types: list[dict], shown: list[str], result: Result, text: str):
    """Returns the technique, or None if the code shows none that the notes can explain."""
    code, f = _Code(tree, main), result.features
    text = text.lower()
    found: list[str] = []
    numbers_only = all(t["kind"] in ("int", "long") for t in types)
    dictionaries = bool(code.calls & {"defaultdict", "Counter", "dict"}) or any(isinstance(n, (ast.Dict, ast.DictComp)) for n in code.nodes)  # fmt: skip
    seen_test = any(isinstance(n, ast.Compare) and isinstance(n.ops[0], (ast.In, ast.NotIn)) for n in code.nodes)
    graph_like = bool(
        re.search(r"\bgraphs?\b|\bedges?\b(?! cases?)|\bnodes?\b|\bvert(ex|ices)\b|\broads?\b|\bnetwork", text)
    )
    graph_like = graph_like and not _has_kind(types, "binary_tree") and not _has_kind(types, "linked_list")
    grid = any(t["kind"] == "list" and t["of"]["kind"] == "list" for t in types)
    table = code.table()

    if "backtracking" in f:
        found.append("backtracking")
    if _has_kind(types, "linked_list"):
        found.append("linked-list-walk")
    if _has_kind(types, "binary_tree") and "tree" in f:
        found.append("tree-traversal")
    if "dijkstra" in f and ("dist" in code.names or "cost" in code.names or "spanning" in text):
        found.append("minimum-spanning-tree" if "spanning" in text else "dijkstra")
    if graph_like and code.named(r"\bunion\b|\bfind_parent|\bfind_root|\bfind\b") and code.named(r"parent|root"):
        found.append("minimum-spanning-tree" if "spanning" in text else "union-find")
    if graph_like and code.named(r"in_?degree"):
        found.append("topological-sort")
    if graph_like and table and re.search(r"bellman|floyd|all[- ]pairs|transitive closure|negative", text):
        found.append("relaxation")
    if "bfs" in f and (graph_like or grid):
        found.append("breadth-first-search")
    if "dfs" in f and (graph_like or grid):
        found.append("depth-first-search")
    if "memo" in f:
        found.append("memoization")
    if table >= 2 and "relaxation" not in found and not graph_like:
        found.append("grid-dynamic-programming")
    if table == 1 and not graph_like and code.named(r"\bdp\b|memo|\bways\b|\blis\b"):
        found.append("dynamic-programming")
    if "heap" in f and "dijkstra" not in f:
        found.append("heap")
    if "divide" in f:
        found.append("divide-and-conquer")
    if f & {"binary-search", "bisect", "halving"}:
        found.append("binary-search")
    if re.search(r"\bintervals?\b|overlap|time slots?|\bmeetings?\b|\bbookings?\b", text) and grid and "sort" in f:
        found.append("merge-intervals")
    if "stack" in f and code.named(r"stack|deq"):
        found.append("monotonic-stack" if _compares_top(code) else "stack")
    elif "append" in code.calls and "pop" in code.calls and code.named(r"\bstack\b") and not graph_like:
        found.append("stack")
    if re.search(r"\bwindow|substring|subarray|contiguous|consecutive|\bk elements", text) and _window(code):
        found.append("sliding-window")
    if "two-ends" in f and "divide" not in f and code.named(r"left|right|start|end|\bi\b|\blow|\bhigh|pointer"):
        found.append("two-pointers")
    if "gcd" in f or "gcd" in code.names or "lcm" in code.names:
        found.append("greatest-common-divisor")
    if code.bits and re.search(r"\bbits?\b|binary|xor|power of (two|2)|bitwise|exactly once|twice|appears? once", text):
        found.append("bit-manipulation")
    if (
        numbers_only
        and result.time != "O(1)"
        and ("sqrt" in result.time or re.search(r"\bprimes?\b|\bdivisors?\b|\bfactors?\b", text))
    ):
        found.append("divisors")
    if ("digits" in f and "bit-manipulation" not in found) or (
        re.search(r"\bdigits?\b", text) and _digit_strings(code)
    ):
        found.append("digits")
    if code.named(r"prefix|cumulative|running_sum|cum_sum") and re.search(r"sum|total", code.names):
        found.append("prefix-sum")
    if "sort" in f and _greedy(code, text):
        found.append("greedy")
    if "Counter" in code.calls or (dictionaries and _counts(code)):
        found.append("frequency-count")
    elif dictionaries and result.time not in ("O(1)",) and _subscripts_map(code):
        found.append("hash-map")
    elif (code.calls & {"set", "add"} or any(isinstance(n, (ast.Set, ast.SetComp)) for n in code.nodes)) and (
        seen_test or "add" in code.calls or "set" in code.calls
    ):
        found.append("hash-set")
    if grid and "matrix" in text + " ".join(shown).lower() + ("grid" if "grid" in text else "") and not graph_like:
        found.append("matrix")
    if re.search(r"\bsort(s|ed|ing)?\b", text) and _hand_sort(code):
        found.append("comparison-sort")
    if "sort" in f:
        found.append("sorting")
    if numbers_only and result.time == "O(1)" and not code.loops and not code.comprehensions and "recursion" not in f:
        found.append("formula")
    if not found:
        depth = _nesting(tree)
        if result.degree == 1 and "log" not in result.time and depth == 1 and _plain_pass(code):
            found.append("single-pass")
        elif result.degree >= 2 and depth == 2:
            found.append("nested-loops")
        else:
            return None
    found = list(dict.fromkeys(found))
    if found[0] == "greatest-common-divisor":
        # The remainder of Euclid's algorithm also looks like work with digits or divisors.
        found = [x for x in found if x not in ("divisors", "digits")]
    topics: list[str] = []
    for name in found[:3]:
        topics += TOPICS.get(name, ["arrays-hashing"])
    if found[0] == "memoization" and _varying(main, tree) >= 2:
        topics = ["dp-2d", *topics[1:]]
    if numbers_only and found[0] in (
        "single-pass",
        "nested-loops",
        "hash-set",
        "hash-map",
        "frequency-count",
        "sorting",
    ):
        topics = ["math-geometry", *topics]
    if found[0] == "dynamic-programming" and numbers_only:
        topics = ["dp-1d", "math-geometry"]
    return Technique(found[0], found[1:4], list(dict.fromkeys(topics))[:3])


def _varying(main, tree) -> int:
    """How many arguments a memoized function changes."""
    for n in ast.walk(tree):
        if isinstance(n, ast.FunctionDef):
            calls = [c for c in ast.walk(n) if isinstance(c, ast.Call) and getattr(c.func, "id", None) == n.name]
            inside = [c for c in calls if c.args]
            if inside:
                params = [a.arg for a in n.args.args]
                return sum(
                    any(i < len(c.args) and getattr(c.args[i], "id", None) != p for c in inside)
                    for i, p in enumerate(params)
                )
    return 0


def _compares_top(code: _Code) -> bool:
    """Whether a loop pops while the top of a stack compares with a value by size."""
    for n in code.nodes:
        if isinstance(n, ast.While):
            for c in ast.walk(n.test):
                if isinstance(c, ast.Compare) and isinstance(c.ops[0], (ast.Lt, ast.Gt, ast.LtE, ast.GtE)):
                    if "UnaryOp(op=USub(), operand=Constant(value=1))" in ast.dump(c):
                        return "precedence" not in code.names and "prec" not in code.names
    return False


def _window(code: _Code) -> bool:
    if code.named(r"window|max_so_far_window") and code.loops:
        return True
    # A loop over the right end with a left end that only moves on.
    lefts = {
        n.target.id
        for loop in code.loops
        if isinstance(loop, ast.For)
        for n in ast.walk(loop)
        if isinstance(n, ast.AugAssign) and isinstance(n.op, ast.Add) and isinstance(n.target, ast.Name)
    }
    return bool(lefts & {"left", "start", "l", "low", "begin"}) and code.named(r"right|\bend\b|\br\b|\bi\b")


def _digit_strings(code: _Code) -> bool:
    return "str" in code.calls and "int" in code.calls


def _greedy(code: _Code, text: str) -> bool:
    if not re.search(r"\b(maximum|minimum|as many|fewest|most|least|maximize|minimize)\b", text):
        return False
    if not re.search(r"\b(select|choose|assign|schedule|allocate|fit|load|pack|activities|tasks|capacity)", text):
        return False
    depth = max((sum(isinstance(x, (ast.For, ast.While)) for x in ast.walk(n)) for n in code.loops), default=0)
    return depth == 1


def _counts(code: _Code) -> bool:
    for n in code.nodes:
        if isinstance(n, ast.AugAssign) and isinstance(n.op, ast.Add) and isinstance(n.target, ast.Subscript):
            if isinstance(n.value, ast.Constant) and n.value.value == 1:
                return True
        if isinstance(n, ast.Assign) and isinstance(n.targets[0], ast.Subscript) and isinstance(n.value, ast.BinOp):
            if isinstance(n.value.right, ast.Constant) and n.value.right.value == 1 and "get" in ast.dump(n.value.left):
                return True
    return False


def _subscripts_map(code: _Code) -> bool:
    return bool(code.calls & {"get", "items", "setdefault", "defaultdict", "values", "keys"}) or any(
        isinstance(n, ast.Compare) and isinstance(n.ops[0], (ast.In, ast.NotIn)) for n in code.nodes
    )


def _hand_sort(code: _Code) -> bool:
    swaps = any(
        isinstance(n, ast.Assign) and isinstance(n.targets[0], ast.Tuple)
        and all(isinstance(t, ast.Subscript) for t in n.targets[0].elts)
        for n in code.nodes
    )  # fmt: skip
    return swaps or bool(re.search(r"bucket|count|gap|hole", code.names) and not code.calls & {"sorted", "sort"})


def _nesting(tree) -> int:
    """How deep loops and comprehensions are nested."""
    loops = (ast.For, ast.While, ast.ListComp, ast.GeneratorExp, ast.SetComp, ast.DictComp)
    best, todo = 0, [(tree, 0)]
    while todo:
        n, depth = todo.pop()
        depth += isinstance(n, loops)
        best = max(best, depth)
        todo += [(x, depth) for x in ast.iter_child_nodes(n)]
    return best


def _plain_pass(code: _Code) -> bool:
    return len(code.loops) + len(code.comprehensions) <= 3 and "recursion" not in code.names


HARD = {"dijkstra", "union-find", "relaxation", "minimum-spanning-tree", "grid-dynamic-programming", "memoization",
        "backtracking", "topological-sort"}  # fmt: skip
MEDIUM = {"breadth-first-search", "depth-first-search", "dynamic-programming", "heap", "monotonic-stack",
          "merge-intervals", "divide-and-conquer", "sliding-window", "greedy", "prefix-sum"}  # fmt: skip


def difficulty(technique: Technique, code: str, dataset: str, passed: float) -> str:
    """Combines the dataset's label and pass rate with the technique and the length of the reference solution."""
    lines = [x for x in code.splitlines() if x.strip() and not x.strip().startswith(("#", "import ", "from "))]
    score = 0
    score += 3 if technique.main in HARD else 2 if technique.main in MEDIUM else 0
    score += sum(len(lines) > limit for limit in (12, 24, 36))
    score += {"easy": 0, "medium": 1, "hard": 2}[dataset]
    score += passed <= 0.7
    score += len([x for x in technique.also if x in HARD | MEDIUM]) > 1
    # A problem that a language model nearly always solves isn't hard, however long its solution is.
    if score >= 6 and dataset != "easy":
        return "hard"
    return "medium" if score >= 3 else "easy"
