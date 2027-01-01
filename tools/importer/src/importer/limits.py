"""Finds some of the tests that break what a statement promises about its input.

Every rule reads one sentence of the constraints or of the input section. A sentence that a rule misreads only costs a
test, but a test that breaks a promise makes a correct solution fail, so the rules are strict.

The rules know only some wordings. A test that passes them can still break a limit, so they prove nothing.
"""

import re
from collections.abc import Iterator

_WORDS = {"one": 1, "two": 2, "three": 3, "four": 4, "five": 5, "a": 1, "an": 1}
_N = r"`?(\d[\d,]*(?:\s?\^\s?\d+)?|one|two|three|four|five)`?"
_THINGS = (
    r"(?:elements?|items?|characters?|words?|integers?|numbers?|entr(?:y|ies)|strings?|letters?|digits?|values?|rows?|"
    r"columns?|lists?|pairs?|names?|records?|transactions?|scores?|products?|events?|tasks?|users?|books?|orders?)"
)
_EACH = re.compile(
    r"\b(each|every|all|any|individual)\b|\b(strings|words|names|identifiers|elements|items|lists|rows) "
    r"(are|is|will|have|contain|consist|must|can)\b|\w+\[i\]",
    re.I,
)
# A sentence with one of these words allows something, or speaks about the result.
_LOOSE = re.compile(
    r"\b(may|might|not necessarily|can (be|contain|have|include)|could|if|return|returns|output|result|"
    r"otherwise|e\.g\.|example|such as|unless|handle)\b",
    re.I,
)


_UNIQUE = re.compile(
    r"\b(are|is|be|contains?|all|have|has|of)( \w+)? (unique|uniquely|distinct)\b|\brepresented uniquely|"
    r"\bno duplicates?\b|\bwithout duplicates\b",
    re.I,
)


def _number(text: str) -> int:
    text = text.replace(",", "").replace(" ", "").lower()
    if text in _WORDS:
        return _WORDS[text]
    if "^" in text:
        base, power = text.split("^")
        return int(base) ** min(int(power), 30) if int(base) <= 10 else 10**30
    return int(text)


def _power(text: str) -> float:
    return (-1.0 if text.startswith("-") else 1.0) * _number(text.lstrip("-"))


_BETWEEN = re.compile(
    r"\b(?:between|from|range of|range)\b `?\[?(-?\d[\d,]*(?:\^\d+)?)`?(?:,| and| to) ?`?(-?\d[\d,]*(?:\^\d+)?)(?![\d^]|\.\d)",
    re.I,
)


def sentences(statement: str, constraints: list[str]) -> Iterator[str]:
    """The sentences that describe the input."""
    for c in constraints:
        yield from re.split(r"(?<=[a-z0-9)`])[.;]\s", c)
    section = re.search(r"\*\*Input\*\*(.*?)(?=\n\*\*[A-Z][^*]*\*\*|\Z)", statement, re.S)
    for line in (section[1] if section else "").splitlines():
        yield from re.split(r"(?<=[a-z0-9)`])[.;]\s", line)


# These words introduce the complete set of characters.
_CLOSED = re.compile(
    r"\b(only|consists? (?:solely |entirely |exclusively )?of|consisting (?:only |solely )?of|contains? just|containing|"
    r"composed)\b"
)


def _alphabet(sentence: str) -> str | None:
    """The characters that a sentence allows, as the inside of a regular expression."""
    s = sentence.lower()
    if not _CLOSED.search(s):
        return None
    if re.search(r"\bmix|punctuation|printable|special|symbol|ascii|unicode|operator|parenthes|bracket|underscore|hyphen|"
                 r"dash|dots?\b|periods?\b|comma|other|'[^a-z]'|\"[^a-z]\"|`[^a-z]`|considered|binary|\b[01]\b|hexa|sign|math", s):  # fmt: skip
        return None
    out = ""
    if re.search(r"alphanumeric", s):
        out = "a-zA-Z0-9"
    else:
        lower, upper = "lowercase" in s or "lower case" in s, "uppercase" in s or "upper case" in s
        letters = re.search(r"\b(alphabet\w*|letters?|characters?)\b", s)
        if lower or upper:
            out = "a-z" * lower + "A-Z" * upper
        elif letters and re.search(r"alphabet|letters?", s):
            out = "a-zA-Z"
        if re.search(r"\bdigits?\b|\bnumbers?\b|numeric", s) and "numeric representation" not in s:
            out += "0-9"
    if not out:
        return None
    return out + (r"\s" if re.search(r"space|sentence|words separated", s) else "")


def _strings(value) -> Iterator[str]:
    if isinstance(value, str):
        yield value
    elif isinstance(value, list):
        for v in value:
            yield from _strings(v)


def _numbers(value) -> Iterator[float]:
    if isinstance(value, (int, float)) and not isinstance(value, bool):
        yield value
    elif isinstance(value, list):
        for v in value:
            yield from _numbers(v)


def _repeats(value) -> bool:
    return isinstance(value, list) and len({str(v) for v in value}) < len(value)


def _targets(sentence: str, shown: list[str], types: list[dict]) -> list[int]:
    """The parameters that a sentence is about."""
    named = [i for i, n in enumerate(shown) if re.search(rf"`{re.escape(n)}\b", sentence)]
    if named:
        return named
    # "The total number of work hours is ..." is about `totalHours`.
    told = {w.lower().rstrip("s") for w in re.findall(r"[A-Za-z]+", sentence)}
    for i, n in enumerate(shown):
        words = [w.lower().rstrip("s") for w in re.findall(r"[A-Z]?[a-z]+", n)]
        if len(words) >= 2 and types[i]["kind"] in ("int", "long", "float") and set(words) <= told:
            return [i]
    holders = [i for i, t in enumerate(types) if t["kind"] in ("list", "string", "map", "linked_list")]
    if len(holders) == 1:
        return holders
    texts = [i for i in holders if '"string"' in str(types[i]).replace("'", '"')]
    alike = len({str(types[i]) for i in holders}) == 1 and re.match(r"\W*(each|every|all|elements)\b", sentence, re.I)
    if alike or re.search(r"\b(both|strings|lists|arrays|inputs)\b", sentence, re.I):
        return holders
    return texts if len(texts) == 1 and re.search(r"string|word|character|letter", sentence, re.I) else []


def breaks(sentence: str, value, kind: str) -> bool:
    """Whether the value of a parameter breaks one sentence."""
    s = sentence.replace("≤", "<=").replace("≥", ">=")
    loose, each = bool(_LOOSE.search(s)), bool(_EACH.search(s))
    levels = [v for v in value if isinstance(v, (str, list))] if isinstance(value, list) and each else [value]
    if kind == "map" and isinstance(value, list):
        levels = [v[1] for v in value if isinstance(v[1], (str, list))] if each else [value]
    sized = [v for v in levels if isinstance(v, (str, list))] if kind != "binary_tree" else []
    text = isinstance(value, str) or any(True for _ in _strings(value))

    if (allowed := _alphabet(s)) and text and not re.search(r"\b(key|value)s?\b", s, re.I):
        if any(not re.fullmatch(f"[{allowed}]*", x) for x in _strings(value)):
            return True
    whole = re.search(r"\bintegers?\b", s, re.I) and not re.search(
        r"\b(floats?|floating|decimals?|real|mix)\b", s, re.I
    )
    if whole and any(x != int(x) for x in _numbers(value)):
        return True
    # "can contain between 1 and 100 characters" is a limit although it says "can".
    if m := re.search(rf"\b(?:contain|have|has)s? between {_N} and {_N} (?:\w+ )?{_THINGS}\b", s, re.I):
        if any(not _number(m[1]) <= len(v) <= _number(m[2]) for v in sized):
            return True
    if loose:
        return False
    if re.search(r"\bnon-?empty\b|\b(not|never) (be )?empty\b", s, re.I):
        items = isinstance(value, list) and re.search(r"non-?empty (strings|words|lists)|(strings|words|lists) .{0,20}non-?empty", s, re.I)  # fmt: skip
        if any(len(v) == 0 for v in ([x for x in value if isinstance(x, (str, list))] if items else sized)):
            return True
    if m := re.search(rf"\b(?:at least|minimum of|no fewer than) {_N} (?:\w+ )?{_THINGS}\b", s, re.I):
        if any(len(v) < _number(m[1]) for v in sized):
            return True
    if m := re.search(rf"\b(?:at most|up to|maximum of|no more than|not exceed|exceeding) {_N} (?:\w+ )?{_THINGS}\b", s, re.I):  # fmt: skip
        if any(len(v) > _number(m[1]) for v in sized):
            return True
    if m := re.search(
        rf"\b(?:length|size|number of \w+)\b[^.]{{0,50}}\b(?:between|from|range)\b `?\[?{_N}(?:,| and| to) ?{_N}",
        s,
        re.I,
    ):
        if any(not _number(m[1]) <= len(v) <= _number(m[2]) for v in sized):
            return True
    if m := re.search(rf"{_N} ?(<=?) ?(?:the )?(?:length|size|number)\b[^<]{{0,40}}?(?:<=?) ?{_N}", s, re.I):
        if any(not _number(m[1]) + (m[2] == "<") <= len(v) <= _number(m[3]) for v in sized):
            return True
    if m := re.search(rf"\b(?:length|size)\b[^.<]{{0,40}}?\b{_N} ?<= ?\w+ ?<= ?{_N}", s, re.I):
        if any(not _number(m[1]) <= len(v) <= _number(m[2]) for v in sized):
            return True
    if m := re.search(r"(-?\d[\d^]*) ?<= ?start\w* ?<=? ?end\w* ?<= ?(\d[\d^]*)", s):
        low = -_number(m[1][1:]) if m[1].startswith("-") else _number(m[1])
        if any(not low <= x <= _number(m[2]) for x in _numbers(value)):
            return True
    single = isinstance(value, (int, float)) and not isinstance(value, bool)
    if single or (
        isinstance(value, list)
        and re.search(r"\b(each|all|every) (\w+ )?(element|item|integer|number|value|\w+\[i\])", s, re.I)
    ):
        m = _BETWEEN.search(s)
        # One of several numbers in a sentence can't be told apart from the others.
        clear = s.count("`") <= 2 or "both" in s.lower() or "<=" in s
        if (
            m
            and clear
            and (single or not re.search(r"\b(length|size|number of|characters?|contains?|has|have)\b", s, re.I))
        ):
            low, high = (float(x.replace(",", "")) if "^" not in x else _power(x) for x in m.groups())
            if any(not low <= x <= high for x in _numbers(value)):
                return True
    if _UNIQUE.search(s):
        if isinstance(value, list) and not re.search(r"\b(count|number of|times)\b", s, re.I):
            keys = [v[0] if isinstance(v, list) and v and re.search(r"\b(id|ids|name|names|identifier)\b", s, re.I) else v for v in value]  # fmt: skip
            if _repeats(keys):
                return True
    if m := re.search(r"\b(positive|non-negative|natural)\b (integers?|numbers?|floats?|values?|decimals?)", s, re.I):
        if not re.search(r"negative (or|and)|(or|and) negative|zero or|or zero", s.replace("non-negative", ""), re.I):
            low = 0 if m[1].lower() == "non-negative" else 1e-12
            if any(x < low for x in _numbers(value)):
                return True
    return False


_SHORTER = re.compile(
    r"length of `(\w+)`[^.;`]{0,40}?(?:less than or equal to|not exceed|at most|no longer than|<=|≤) (?:the )?length of `(\w+)`",
    re.I,
)
_EQUAL = re.compile(
    r"(?=.*\b(?:same|equal)\b.{0,20}\b(?:lengths?|size)\b|.*\blengths?\b.{0,60}\b(?:same|equal)\b)"
    r"[^`]*`(\w+)` and [^`]{0,20}`(\w+)`",
    re.I,
)


def _keeps_relations(sentence: str, sizes: dict[str, int]) -> bool:
    """Whether the lengths of two parameters fit together as a sentence says."""
    if (m := _SHORTER.search(sentence)) and m[1] in sizes and m[2] in sizes and sizes[m[1]] > sizes[m[2]]:
        return False
    if _LOOSE.search(sentence) or re.search(r"\bless\b|\bnot\b|\bn't", sentence):
        return True
    m = _EQUAL.match(sentence)
    return not (m and m[1] in sizes and m[2] in sizes and sizes[m[1]] != sizes[m[2]])


_NODES = re.compile(
    r"\b(?:at most|up to|(?:no|not) more than|(?:not |never )exceeds?) " + _N + r" nodes\b|"
    r"\bnumber of nodes\b.*\b(?:at most|up to|(?:no|not) more than|(?:not |never )exceeds?) " + _N,
    re.I,
)


def _keeps_nodes(sentence: str, args: list, types: list[dict]) -> bool:
    """Whether the trees, linked lists and graphs have at most as many nodes as the sentence says."""
    found = _NODES.search(sentence)
    if not found:
        return True
    most = _number(found[1] or found[2])
    return all(_count_nodes(a, t) <= most for a, t in zip(args, types, strict=True))


def _count_nodes(shape, t: dict) -> int:
    if t["kind"] == "map" and t["value"] == {"kind": "list", "of": t["key"]}:
        # Some nodes of a graph appear only as neighbors.
        return len({k for k, _ in shape} | {n for _, neighbors in shape for n in neighbors})
    if t["kind"] in ("binary_tree", "linked_list", "map"):
        return sum(x is not None for x in shape or [])
    return 0


_DEPTH = re.compile(r"\bdepth of the tree is at most " + _N, re.I)


def _depth(tree: list) -> int:
    """The number of levels of a tree in level order, in which a missing node has no children of its own."""
    level, depth, rest = 1 if tree and tree[0] is not None else 0, 0, iter(tree[1:])
    while level:
        depth += 1
        level = sum(next(rest, None) is not None for _ in range(2 * level))
    return depth


_MANY = r"(?:(\d+) \* )?" + _N
_ABOVE = re.compile(r"\bno ([^,;.]+?) (?:is|are) above " + _MANY + r"(?:,? and neither (?:is|are) ([^;.]+))?", re.I)
_MOST = re.compile(r"\beach ([^,;.]+?) (?:is|are) at most " + _MANY + r"()", re.I)


def _words(name: str) -> set[str]:
    return {w.lower().rstrip("s") for w in re.findall(r"[A-Z]?[a-z]+", name)}


def _is_plain(t: dict) -> bool:
    """Whether all numbers of a value mean the same. The numbers of a record, which is a list in a list, don't."""
    numbers = ("int", "long", "float")
    return t["kind"] in numbers or (t.get("value") or t.get("of") or {}).get("kind") in numbers


def _keeps_most(sentence: str, args: list, types: list[dict], shown: list[str]) -> bool:
    """Whether the numbers keep "No X is above N" and "Each X and the Y are at most N"."""
    plain = [i for i, t in enumerate(types) if _is_plain(t)]
    for m in [*_ABOVE.finditer(sentence), *_MOST.finditer(sentence)]:
        most = int(m[2] or 1) * _number(m[3])
        told = _words(f"{m[1]} {m[4] or ''}")
        about = [i for i in plain if _words(shown[i]) <= told or ("number" in told and len(told) == 1)]
        unnamed = [i for i in plain if not _words(shown[i]) <= _words(sentence)]
        if not about and len(unnamed) == 1:
            # "No quantity is above 100" is about `order` if the sentence names all other parameters with numbers.
            about = unnamed
        if any(x > most for i in about for x in _numbers(args[i])):
            return False
    return True


def allowed(args: list, types: list[dict], shown: list[str], text: list[str]) -> bool:
    """Whether a test keeps every promise about its input."""
    sizes = {n: len(a) for n, a in zip(shown, args, strict=True) if isinstance(a, (str, list))}
    for sentence in text:
        if not _keeps_relations(sentence, sizes) or not _keeps_nodes(sentence, args, types):
            return False
        if not _keeps_most(sentence, args, types, shown):
            return False
        if (m := _DEPTH.search(sentence)) and any(
            _depth(a) > _number(m[1]) for a, t in zip(args, types, strict=True) if t["kind"] == "binary_tree" and a
        ):
            return False
        for i in _targets(sentence, shown, types):
            if breaks(sentence, args[i], types[i]["kind"]):
                return False
    return True
