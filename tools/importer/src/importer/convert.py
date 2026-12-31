"""Converts one dataset row to a problem, or says why it can't be used."""

import ast
import json
import re
from dataclasses import dataclass, field

from . import complexity, examples, known, notes, patterns
from . import limits as input_limits
from . import solution as solutions
from . import statement as statements
from . import values as T
from .config import DATASET, MAX_TEST_BYTES, MAX_TESTS, MAX_TESTS_BYTES, MIN_TESTS, REVISION
from .literals import Unsupported, size
from .names import camel_case, words
from .pytest_parser import Case, parse_tests

# Tests that only fail to convert because they build a large input can be left out. Any other assertion that can't be
# converted says something about the function that the result would lose.
LARGE_INPUT = {"value too large", "ListComp isn't a literal"}

ANY_ORDER = re.compile(
    r"\bany order|\border (of [\w` ]{1,40} )?(does not|doesn['’]t|is not|isn['’]t|need not|may) (matter|important|be |vary)|"  # noqa: RUF001
    r"no (particular|specific) order|regardless of (the )?order",
    re.I,
)
SEVERAL = re.compile(
    r"\bany (one )?(valid|of (them|these|the)|such|possible|correct|one)\b|\b(if|when) (there (are|is|exist) )?(multiple|"
    r"several|more than one)|multiple (valid|correct|possible|solutions|answers)",
    re.I,
)
TIE_RULE = re.compile(
    r"\b(first|last|earliest|smallest|lowest|lexicographic\w*|alphabetic\w*|leftmost|tie|ties|unique solution|"
    r"exactly one|all of them|return all)\b",
    re.I,
)
ORDER_WORDS = re.compile(
    r"\border|\bsort|ascending|descending|\bsequence|\bfirst\b|\bindex|\bposition|\brespective|\bcorrespond|"
    r"\bfrom .{1,40} to\b|\bappear",
    re.I,
)


class Rejected(Exception):
    """The row can't be used. ``step`` groups the reasons in the report."""

    def __init__(self, step: str, reason: str):
        super().__init__(f"{step}: {reason}")
        self.step, self.reason = step, reason


@dataclass
class Candidate:
    """A converted problem with the facts that later steps need."""

    problem: dict
    passed: float
    technique: str
    code: str
    function: str
    headings: list[str]
    constrained: bool = True  # Whether the dataset gives the constraints
    contradictions: list[str] = field(default_factory=list)


def convert(row: dict) -> Candidate:
    """Runs every step that needs no sandbox."""
    try:
        source, tests, question = solutions.normalize_nodes(row["solution"], row["test"], row["question"])
        row = row | {"solution": source, "test": tests, "question": question}
        checked = solutions.check(source, tests)
    except Unsupported as e:
        raise Rejected("Reference solution", str(e)) from e
    cases = _cases(row, checked)
    types, returns = _types(checked, cases)
    name = camel_case(checked.main.name)
    shown = [camel_case(p) for p in checked.params]
    if len(set(shown)) != len(shown):
        raise Rejected("Reference solution", "name doesn't fit all languages")

    nullable = any(T.contains(t, k) for t in [*types, returns] for k in ("nullable", *T.NODES))
    try:
        text = statements.build(row["question"], checked.main.name, checked.params, nullable)
    except Unsupported as e:
        raise Rejected("Statement", re.sub(r": .*", "", str(e))) from e
    headings = statements.headings(row["question"])
    if reason := known.is_known(checked.main.name, headings, text.text + " ".join(text.constraints)):
        raise Rejected("Known problem", reason)
    if row["benchmark_similarity"] >= 0.85:
        raise Rejected("Known problem", "is close to a question of a public benchmark")

    returns = _result_size(text, shown, returns)
    if _names_large_numbers(text):
        if re.search(r"10\^(19|[2-9]\d|\d{3,})", (text.text + " ".join(text.constraints)).replace(",", "")):
            raise Rejected("Types", "integer above 64 bits")
        types, returns = [_widen(t) for t in types], _widen(returns)

    fixed = complexity.fixed_lengths(checked.params, types, [c.args for c in cases])
    generates = returns["kind"] == "list" and returns["of"]["kind"] in ("list", "string")
    try:
        bound = complexity.analyze(checked.tree, checked.main, types, shown, fixed, generates)
    except complexity.Unknown as e:
        raise Rejected("Technique", "complexity can't be derived") from e
    returns = _computed_size(checked, text, shown, types, returns)
    technique = patterns.recognize(checked.tree, checked.main, types, shown, bound, text.text)
    if technique is None:
        raise Rejected("Technique", "no technique recognized")

    passed = row["gpt_pass_percentage"]
    advanced = technique.main in patterns.HARD | patterns.MEDIUM
    if passed < (0.3 if advanced else 0.6):
        raise Rejected("Statement", "too few language models solved it, so the statement may be unclear")

    comparator = _comparator(checked, text, cases, types, returns, technique, bound)
    found = _examples(row, checked, types, returns)
    signature = {
        "kind": "function",
        "name": name,
        "params": [{"name": n, "type": t} for n, t in zip(shown, types, strict=True)],
        "returns": returns,
    }
    tests = _tests(checked.main.name, cases, found, types, returns, text, shown)
    try:
        code = solutions.rewrite(checked, types, returns)
    except Unsupported as e:
        raise Rejected("Reference solution", str(e)) from e

    if known.copies_example(tests):
        raise Rejected("Known problem", "has a test with the example of a known problem")

    title = _title(checked.main.name)
    level = patterns.difficulty(technique, code, row["gpt_difficulty"], passed)
    samples = [t["id"] for t in tests if t["visibility"] == "sample"]
    problem = {
        "schema_version": 1,
        "id": "community-0000",
        "slug": "",
        "title": title,
        "difficulty": level,
        "topics": technique.topics,
        "patterns": [technique.main, *technique.also],
        "source": {"bank": "community", "dataset": DATASET, "revision": REVISION, "question_id": row["question_id"]},
        "license": "CC-BY-NC-4.0",
        "statement": text.text,
        "examples": [{"test_id": s} for s in samples],
        "constraints": text.constraints or _ranges(signature, tests, text.text),
        "signature": signature,
        "tests": tests,
        "comparator": comparator,
        "limits": {"time_ms": 1000, "memory_mb": 256},
        "tutor_notes": notes.tutor_notes(signature, text.text, tests, technique),
        "solutions": [notes.solution(technique, bound, code)],
    }
    return Candidate(problem, passed, technique.main, code, checked.main.name, headings, bool(text.constraints))


def _cases(row, checked) -> list[Case]:
    try:
        parsed = parse_tests(row["test"], checked.main.name, checked.params, checked.nodes, checked.defaults)
    except Unsupported as e:
        raise Rejected("Tests", str(e)) from e
    for reason in parsed.rejected:
        if reason not in LARGE_INPUT:
            raise Rejected("Tests", _group(reason))
    cases = [c for c in parsed.cases if size(c.args) + size(c.expected) <= 2_000]
    if len(cases) < MIN_TESTS:
        raise Rejected("Tests", "fewer than five usable tests")
    return cases


def _names_large_numbers(text) -> bool:
    """Whether the constraints allow integers above 32 bits, even if no test has one."""
    everything = (text.text + "\n" + "\n".join(text.constraints)).replace(",", "")
    if re.search(r"\b64[- ]bit", everything):
        return True
    powers = [int(x) for x in re.findall(r"10\^(\d{1,3})\b", everything)]
    plain = [int(x) for x in re.findall(r"(?<![\w.\"'])\d{10,30}(?![\w.\"'])", everything)]
    return any(p > 9 for p in powers) or any(n > 2**31 - 1 for n in plain)


def _widen(t: dict) -> dict:
    if t["kind"] == "int":
        return {"kind": "long"}
    return {k: _widen(v) if isinstance(v, dict) and k != "key" else v for k, v in t.items()}


# Beyond the first argument, the result doesn't fit 32 bits, and beyond the second one, it doesn't fit 64 bits.
_FAST = [(r"fibonacci|lucas", 46, 90), (r"factorial|permutation", 12, 20), (r"catalan", 19, 35), (r"\bpaths\b", 17, 33),
         (r"\bways\b", 45, 90)]  # fmt: skip


def _result_size(text, shown, returns) -> dict:
    """Widens a result that the constraints allow to pass 32 bits, and rejects one that can pass 64 bits."""
    everything = text.text + "\n" + "\n".join(text.constraints)
    if re.search(r"modulo|\bmod\b|%", everything) or not any(T.contains(returns, k) for k in ("int", "long")):
        return returns
    for pattern, narrow, wide in _FAST:
        if re.search(pattern, everything, re.I):
            highs = [high for _, what, _, high in bounds(everything, shown) if what == "value" and high < float("inf")]
            if any(high > wide for high in highs):
                raise Rejected("Results", "results can be too large for 64 bits")
            if any(high > narrow for high in highs):
                return _widen(returns)
    return returns


def _computed_size(checked, text, shown, types, returns) -> dict:
    """Widens a result if a product or sum of the largest inputs passes 32 bits."""
    matrix = returns == {"kind": "list", "of": {"kind": "list", "of": {"kind": "int"}}}
    if not matrix and returns not in ({"kind": "int"}, {"kind": "list", "of": {"kind": "int"}}):
        return returns
    everything = text.text + "\n" + "\n".join(text.constraints)
    if re.search(r"modulo|\bmod\b", everything):
        return returns
    nodes = list(ast.walk(checked.main))
    adds = any((isinstance(n, ast.AugAssign) and isinstance(n.op, ast.Add) and not isinstance(n.value, ast.Constant))
               or (isinstance(n, ast.Call) and getattr(n.func, "id", "") == "sum") for n in nodes)  # fmt: skip
    multiplies = any(isinstance(n, (ast.BinOp, ast.AugAssign)) and isinstance(n.op, (ast.Mult, ast.Pow, ast.LShift))
                     and not isinstance(getattr(n, "left", None), (ast.List, ast.Constant)) for n in nodes)  # fmt: skip
    # Rows of a matrix often hold positions and counts next to sums, so only products count there.
    adds = adds and not matrix
    if not adds and not multiplies:
        return returns
    # The statement often limits "each element" without the name of the list, so all numbers count.
    numbers = [abs(_number(x)) for x in re.findall(_NUMBER, everything)]
    top = max((x for x in numbers if x < 2**63), default=0)
    lists = any(t["kind"] in ("list", "map") for t in types)
    if (multiplies and top * top > 2**31 - 1) or (adds and lists and top * min(top, 100) > 2**31 - 1):
        return _widen(returns)
    return returns


def _group(reason: str) -> str:
    if "statement" in reason or "literal" in reason or reason.startswith("call to"):
        return "a test computes its values"
    if reason in ("assertion doesn't use the function", "assertion calls something else", "compares two results"):
        return "an assertion isn't a comparison with one call"
    if reason in ("comparison isn't an equality", "chained comparison"):
        return "a comparison isn't an equality"
    return "another form of test"


def _types(checked, cases) -> tuple[list[dict], dict]:
    try:
        params, returns = solutions.declared_types(checked)
        types = [T.infer([c.args[i] for c in cases], t, checked.node_kinds) for i, t in enumerate(params)]
        result = [c.expected for c in cases]
        if any(c.how == "truthy" for c in cases):
            result = [_as_bool(r) for r in result]
        returns = T.infer(result, returns, checked.node_kinds)
        for c in cases:
            if c.how == "unordered" and isinstance(c.expected, set):
                raise T.Ambiguous("sets")
        return types, returns
    except T.Ambiguous as e:
        raise Rejected("Types", str(e)) from e


def _as_bool(value):
    if not isinstance(value, bool):
        raise T.Ambiguous("mixed types")
    return value


def _comparator(checked, text, cases, types, returns, technique, bound) -> dict:
    """Chooses how results are compared, and rejects problems with several correct results."""
    everything = text.text + "\n" + "\n".join(text.constraints)
    any_order = bool(ANY_ORDER.search(everything))
    tie_rule = bool(TIE_RULE.search(everything))
    kind = returns["kind"]
    if kind in ("list", "string") and SEVERAL.search(everything) and not tie_rule:
        raise Rejected("Results", "several results are correct")
    path = re.search(
        r"\b(path|route|order|topological|longest|shortest|subset|combination|selected|schedule)\b", everything, re.I
    )
    if kind in ("list", "string") and path and not tie_rule and not any_order:
        searches = {"breadth-first-search", "depth-first-search", "dijkstra", "topological-sort", "dynamic-programming",
                    "grid-dynamic-programming", "memoization", "greedy", "union-find", "minimum-spanning-tree"}  # fmt: skip
        if technique.main in searches:
            raise Rejected("Results", "several results are correct")
    if kind == "list" and re.search(r"order (in which )?(they|of appearance|of their|each)|original order", everything):
        last = [s.value for s in ast.walk(checked.main) if isinstance(s, ast.Return) and isinstance(s.value, ast.Call)]
        if any(getattr(v.func, "id", None) == "sorted" and not v.keywords for v in last):
            raise Rejected("Results", "statement and solution disagree about the order")
    neighbors = re.search(r"neighbou?rs?.{0,60}\border|\border.{0,60}(neighbou?r|adjacen|listed)", everything, re.I)
    if kind == "list" and technique.main in ("depth-first-search", "breadth-first-search") and not neighbors:
        if any(t["kind"] == "map" for t in types) and not any_order:
            raise Rejected("Results", "the order of neighbors isn't stated")
    unordered = any_order or any(c.how == "unordered" for c in cases)
    if unordered and kind == "list":
        if T.contains(returns, "float"):
            raise Rejected("Results", "unordered decimal results")
        if not any_order:
            text.text = text.text.rstrip() + "\n\nThe items of the result can be in any order.\n"
        return {"kind": "unordered", "depth": 2 if any_order and returns["of"]["kind"] == "list" else 1}
    if kind == "list" and "set-order" in bound.features and "sort" not in bound.features:
        raise Rejected("Results", "order of the result isn't defined")
    loose = {"frequency-count", "hash-map", "hash-set", "breadth-first-search", "depth-first-search", "tree-traversal"}
    if kind == "list" and technique.main in loose and not ORDER_WORDS.search(everything):
        raise Rejected("Results", "order of the result isn't defined")
    if T.contains(returns, "float"):
        return {"kind": "float", "tolerance": 1e-6}
    return {"kind": "exact"}


def _examples(row, checked, types, returns) -> list[Case]:
    """Examples from the statement that fit the signature. One that doesn't fit shows that the text is wrong."""
    found = examples.find(row["question"], checked.main.name, checked.params)
    for c in found:
        try:
            for value, t in zip([*c.args, c.expected], [*types, returns], strict=True):
                if T.unify(t, T.observe(value, checked.node_kinds)) != t:
                    raise Rejected("Statement", "an example doesn't fit the tests")
        except T.Ambiguous as e:
            raise Rejected("Statement", "an example doesn't fit the tests") from e
    return found


# An ID with one of these words could give the expected result away.
_RESULTS = frozenset(
    """true false yes no not none null draw tie tied win wins winner winning lose loses loss won lost pass passes fail
    fails failed valid invalid success successful impossible possible found exists exist returns return result expected
    correct incorrect accepted rejected positive negative zero one two three four five six seven eight nine ten
    balanced unbalanced""".split()
)


def _test_id(name: str, function: str, used: set[str]) -> str:
    """Names a hidden test. The prefix makes the ID easy to find if it ever leaks, unlike a plain word such as "empty"."""
    parts = [w for w in words(name.removeprefix("test")) if re.fullmatch(r"[a-z0-9]+", w) and w not in _RESULTS]
    for w in words(function):
        if w in parts:
            parts.remove(w)
    while len("-".join(parts)) > 29:
        parts.pop()
    base = "hidden-" + ("-".join(parts) or "case")
    result, i = base, 2
    while result in used:
        result, i = f"{base}-{i}", i + 1
    used.add(result)
    return result


def _tests(function, cases, found, types, returns, text, shown) -> list[dict]:
    """Orders and deduplicates the tests, and drops those that the constraints rule out."""
    limits = bounds(text.text + "\n" + "\n".join(text.constraints), shown)
    lists = [t for t in types if t["kind"] == "list" and t["of"]["kind"] in ("int", "long", "string")]
    several = [t for t in types if t["kind"] in ("list", "string", "map")]
    everything = "\n".join([text.text, *text.constraints])
    if len(several) == 1 and _NOT_EMPTY.search(everything):
        limits.append((shown[types.index(several[0])], "size", 1, float("inf")))
    if len(several) == 1 and (m := _AT_LEAST.search(everything)):
        number = {"two": 2, "three": 3}.get(m[1].lower()) or int(m[1])
        limits.append((shown[types.index(several[0])], "size", number, float("inf")))
    # Many tests try an empty list although the constraints start at 1, and the statement gives no result for it.
    filled = bool(_FROM_ONE.search(everything)) and not _MENTIONS_EMPTY.search(everything)
    filled_items = bool(_ITEMS_FROM_ONE.search(everything)) and not re.search(r"\bempty\b", everything, re.I)
    relations = [(m[1], m[2] or m[3]) for m in _UP_TO_LENGTH.finditer(everything)]
    relations = [(shown.index(a), shown.index(b)) for a, b in relations if a in shown and b in shown]
    distinct = len(lists) == 1 == len(types) and any(_NO_REPEATS.search(c) for c in text.constraints)
    promises = [s for s in input_limits.sentences(text.text, text.constraints) if s.strip()]
    out, seen, used, total = [], {}, set(), 0
    broken = False
    for c in [*found, *cases]:
        try:
            args = [T.to_json(v, t) for v, t in zip(c.args, types, strict=True)]
            expected = T.to_json(c.expected, returns)
        except (Unsupported, RecursionError) as e:
            raise Rejected("Tests", "a value has no neutral form") from e
        key = T.key(args)
        if key in seen:
            if seen[key] != T.key(expected) and returns["kind"] != "float" and c.how != "unordered":
                raise Rejected("Statement", "an example contradicts the tests")
            continue
        seen[key] = T.key(expected)
        if (
            not _allowed(args, types, shown, limits, distinct)
            or not input_limits.allowed(args, types, shown, promises)
            or (filled and any(a in ([], [[]], "") for a in args))
            or (
                filled_items
                and any(_has_empty_item(a) for a, t in zip(args, types, strict=True) if t["kind"] != "binary_tree")
            )
            or any(_is_longer(args[a], args[b]) for a, b in relations)
        ):
            broken = broken or c.name == "example"
            continue
        length = len(json.dumps([args, expected], ensure_ascii=False, separators=(",", ":")).encode())
        if length > MAX_TEST_BYTES or total + length > MAX_TESTS_BYTES or len(out) >= MAX_TESTS:
            continue
        total += length
        out.append((c.name, args, expected, length))
    if broken:
        raise Rejected("Statement", "an example breaks the constraints")
    if len(out) < MIN_TESTS:
        raise Rejected("Tests", "fewer than five usable tests")
    if len({T.key(e) for _, _, e, _ in out}) < 2:
        raise Rejected("Tests", "all tests expect the same result")
    shown_first = [x for x in out if x[0] == "example" and x[3] <= 400][:3]
    if len(shown_first) < 2:
        rest = sorted(
            (x for x in out if x not in shown_first and x[3] <= 400 and _telling(x)), key=lambda x: -min(x[3], 80)
        )
        shown_first += rest[: 2 - len(shown_first)]
    if not shown_first:
        raise Rejected("Tests", "no test is short enough for an example")
    hidden = [x for x in out if x not in shown_first]
    tests = [
        {"id": f"example-{i}", "visibility": "sample", "args": x[1], "expected": x[2]}
        for i, x in enumerate(shown_first, 1)
    ]
    used = {t["id"] for t in tests}
    for name, args, expected, _ in hidden:
        label = "statement" if name == "example" else name
        tests.append(
            {"id": _test_id(label, function, used), "visibility": "hidden", "args": args, "expected": expected}
        )
    return tests


def _telling(test) -> bool:
    """Whether a test shows more than the empty case."""
    return all(a not in ([], "", None) for a in test[1])


_NUMBER = r"(-?\d[\d,]*(?:\.\d+)?(?:\s*(?:\*\s*10\^\d+|\^\s*\d+))?)"


def _number(text: str) -> float:
    text = text.replace(",", "").replace(" ", "")
    if "*10^" in text:
        a, b = text.split("*10^")
        return float(a) * 10.0 ** min(int(b), 300)
    if "^" in text:
        a, b = text.split("^")
        return (
            (-1 if a.startswith("-") else 1) * abs(float(a)) ** min(int(b), 300)
            if abs(float(a)) <= 10
            else float("inf")
        )
    return float(text)


def bounds(text: str, params: list[str]) -> list[tuple[str, str, float, float]]:
    """Reads limits such as ``1 <= n <= 100``. Returns the parameter, what is limited, and the two limits."""
    text = text.replace("≤", "<=").replace("`", "").replace("−", "-")  # noqa: RUF001
    out = []
    for p in params:
        name = re.escape(p)
        for form, what in ((rf"(?:the length of )?{name}\.length|the length of {name}|\|{name}\|", "size"),
                           (rf"{name}\[i\](?:\[j\])?", "item"), (name, "value")):  # fmt: skip
            for m in re.finditer(rf"{_NUMBER}\s*(<=?)\s*(?:{form})(?![\w.\[])\s*(<=?)\s*{_NUMBER}", text):
                if (
                    what == "value"
                    and "length of" in text[max(text.rfind("\n", 0, m.start()), m.start() - 30, 0) : m.end()]
                ):
                    continue
                low, high = _number(m[1]), _number(m[4])
                out.append((p, what, low + (m[2] == "<") * 1e-9, high - (m[3] == "<") * 1e-9))
        if re.search(rf"\bnon-?empty\b[^.\n]{{0,40}}\b{name}\b|\b{name}\b[^.\n]{{0,30}}\b(is|are|will be) (not |never )empty|"
                     rf"\b{name}\b[^.\n]{{0,40}}\bat least one\b", text, re.I):  # fmt: skip
            out.append((p, "size", 1, float("inf")))
        if re.search(rf"\b{name}\b[^.\n]{{0,25}}\bpositive integer\b(?!s)|\bpositive integer {name}\b", text, re.I):
            out.append((p, "value", 1, float("inf")))
        if re.search(
            rf"\b{name}\b[^.\n]{{0,25}}\bnon-negative integer\b(?!s)|\bnon-negative integer {name}\b", text, re.I
        ):
            out.append((p, "value", 0, float("inf")))
    return out


_NO_REPEATS = re.compile(
    r"\b(no|without|not contain( any)?) duplicate|"
    r"\b(elements|integers|values|numbers|items|entries)\b[^.\n]{0,40}\b(are|is|will be|must be) (all )?(unique|distinct)\b",
    re.I,
)


_NOT_EMPTY = re.compile(
    r"\b(contains?|have|has|with|be|is) at least (one|1) (character|element|word|item|integer|number|entry|letter)|"
    r"\b(is|be|are) (guaranteed to be |always )?non-?empty\b|\b(will|can|is|are) (not|never) (be )?empty\b",
    re.I,
)


# "The length of the list is at least 2" and "will contain at least two elements"
_AT_LEAST = re.compile(
    r"\b(?:length of [^.;\n]{0,40}\b(?:is|be)|(?:will|must|always|guaranteed to) (?:contain|have))"
    r" at least `?([2-9]|two|three)\b(?! (?:distinct|unique|different))",
    re.I,
)
_FROM_ONE = re.compile(
    r"\b1`?\s*(<=|≤)\s*[`|]*((the )?(length|len|number|size)\b|[nm]\b|\w+[`|]*\.length|\w+\|)|"
    r"\b(length|size|number|contains?|have|has)\b[^.;\n]{0,60}\b(between|from) `?1`? (and|to)\b|"
    r"\bat least (one|1)\b|\b1\s?(x|\u00d7)\s?1\b|\brange `?\[1,",
    re.I,
)
_MENTIONS_EMPTY = re.compile(r"\bempty\b|\b0`?\s*(<=|≤)\s*[`|]*((the )?(length|len|number|size)|[nm]\b|\w+[`|]*\.length)|"
                             r"\bbetween `?0`? and|\brange `?\[0,|\bzero\b|\bnull\b", re.I)  # fmt: skip
# "k <= arr.length" and "k <= the length of arr"
_UP_TO_LENGTH = re.compile(r"\b(\w+)`?\s*(?:<=|≤)\s*(?:`?(\w+)`?\.length|(?:the )?length of `?(\w+)`?)", re.I)


# "Each product will have at least one review" and "1 <= length of each string <= 100"
_ITEMS_FROM_ONE = re.compile(
    r"\beach \w+ (?:will |must )?(?:have|has|contains?) (?:at least (?:one|1)|a length (?:between|from) `?1)\b|"
    r"\b1`? ?(?:<=|≤) ?(?:the )?length of each\b|\b1`? ?(?:<=|≤) ?`?(?:the length of )?`?\w+\[i\](?:\.length)?`? ?(?:<=|≤)",
    re.I,
)


def _has_empty_item(value) -> bool:
    return isinstance(value, list) and any(x in ([], "") or _has_empty_item(x) for x in value)


def _is_longer(value, other) -> bool:
    return (
        isinstance(value, int) and not isinstance(value, bool) and isinstance(other, (list, str)) and value > len(other)
    )


def _allowed(args, types, shown, limits, distinct: bool) -> bool:
    if distinct and any(isinstance(a, list) and len({str(x) for x in a}) < len(a) for a in args):
        return False
    for name, what, low, high in limits:
        i = shown.index(name)
        value, kind = args[i], types[i]["kind"]
        if what == "size" and isinstance(value, (list, str)) and kind != "binary_tree":
            numbers = [len(value)]
        elif what == "value" and isinstance(value, (list, str)) and kind != "binary_tree":
            # "1 <= s <= 100" for a string can only mean its length.
            numbers = [len(value)]
        elif what == "value" and kind in ("int", "long", "float"):
            numbers = [float(value)]
        elif what == "item" and kind == "list":
            items = [x for v in value for x in (v if isinstance(v, list) else [v])]
            numbers = [float(x) for x in items if isinstance(x, (int, float))]
        else:
            continue
        if any(not low <= n <= high for n in numbers):
            return False
    return True


_LIMIT = re.compile(r"<=|≤|\bbetween\b|\bup to\b|\bat (most|least)\b|\bnot exceed|\brange\b", re.I)


def _is_limited(name: str, text: str) -> bool:
    """Whether a line of the statement limits a parameter."""
    return any(_LIMIT.search(line) and re.search(rf"\b{re.escape(name)}\b", line) for line in text.splitlines())


def _ranges(signature, tests, text) -> list[str]:
    """Limits the inputs when the dataset gives no constraints. All tests keep the limits.

    A parameter that the statement already limits gets no second limit, because two different ones would confuse.
    A number gets the exact limits of the tests, because a wider one could promise a result that doesn't fit its type.
    """
    out = []
    for i, p in enumerate(signature["params"]):
        kind, values = p["type"]["kind"], [t["args"][i] for t in tests]
        name = f"`{p['name']}`"
        if _is_limited(p["name"], text):
            continue
        if kind in ("int", "long", "float"):
            numbers = sorted(values, key=float)
            if float(numbers[0]) < float(numbers[-1]):
                out.append(f"{name} is between {numbers[0]} and {numbers[-1]}.")
        elif kind in ("list", "map", "string", "linked_list", "binary_tree"):
            what = {"string": "characters", "map": "entries", "binary_tree": "nodes"}.get(kind, "items")
            sizes = [sum(x is not None for x in v) if kind == "binary_tree" else len(v) for v in values]
            if min(sizes) != max(sizes):
                high = next(n for n in (10, 100, 1_000, 10_000) if max(sizes) <= n)
                out.append(f"{name} has {min(sizes)} to {high} {what}.")
            else:
                out.append(f"{name} has {max(sizes)} {what}.")
        else:
            out.append(f"{name} is either `true` or `false`.")
    if not out:
        if not _LIMIT.search(text):
            raise Rejected("Tests", "all tests have the same numbers")
        out.append("The input keeps the limits that the statement gives.")
    return out


# Words that say how a function is written, not what it does.
_FILLER = {"optimized", "enhanced", "improved", "custom", "modified", "efficient", "efficiently", "advanced",
           "compute", "calculate", "get", "perform", "my", "solve", "implement", "simple"}  # fmt: skip
_FIXED = {"bfs": "BFS", "dfs": "DFS", "gcd": "GCD", "lcm": "LCM", "bst": "BST", "xor": "XOR", "id": "ID", "ids": "IDs",
          "kth": "k-th", "nth": "n-th", "rpn": "RPN", "kmp": "KMP", "dna": "DNA", "url": "URL", "lis": "LIS",
          "lcs": "LCS", "mst": "MST", "scc": "SCC", "sccs": "SCCs", "ip": "IP", "2d": "2D",
          "dijkstra": "Dijkstra", "min": "minimum", "max": "maximum", "num": "number", "str": "string",
          "arr": "array", "char": "character", "chars": "characters", "len": "length", "freq": "frequency"}  # fmt: skip


def _title(function: str) -> str:
    parts = words(function)
    kept = list(parts)
    # "calculate_and_format" needs both of its verbs.
    while len(kept) > 1 and kept[0] in _FILLER and kept[1] not in ("and", "or"):
        kept.pop(0)
    if len(kept) == 1 and len(kept[0]) < 7:
        kept = parts
    if kept[0] == "num" and len(kept) > 1:
        kept = ["number", "of", *kept[1:]]
    text = " ".join(_FIXED.get(w, w) for w in kept)
    text = text[0].upper() + text[1:]
    vague = {"limit", "solve", "solution", "process", "count", "transform", "function", "calculate", "result", "check",
             "main", "helper", "algorithm", "exist", "convert", "multiply", "data", "test"}  # fmt: skip
    if len(text) < 4 or not set(kept) - vague - {"data", "string", "list", "array", "number", "numbers", "is", "find"}:
        raise Rejected("Statement", "function name says nothing")
    return text
