"""Turns a question about a Python function into a language-neutral statement, or rejects it.

The rules only remove, translate and reorder text of the dataset. They never add behavior that the text doesn't state.
"""

import ast
import re
import textwrap
from dataclasses import dataclass

from .literals import Unsupported
from .names import camel_case

HEADING = re.compile(r"^\s{0,3}(?:(#{1,6})\s*(.+?)\s*#*|\*\*([^*]+?)\*\*\s*(:?)|__([^_]+?)__\s*(:?))\s*$")
# "**Input**: text on the same line"
LABEL = re.compile(r"^\s{0,3}\*\*([^*]{2,60}?)\*\*\s*:?\s+(\S.*)$")
PLAIN_LABEL = re.compile(
    r"^\s{0,3}(Input|Output|Inputs|Outputs|Constraints|Examples?|Example \d+|Notes?|Function Signature|Returns?|"
    r"Parameters|Requirements|Explanation|Input Format|Output Format|Expected Output|Hints?|Task|Context|Objective|"
    r"Description|Problem Statement)\s*:\s*(.*)$",
    re.I,
)

# What to do with a section, by the first pattern that its heading matches.
SECTIONS = [
    (r"input.*output|output.*input", "both"),
    (r"\b(example|sample|test|usage|explanation|demonstrat|illustrat|expected)|output (true|false|\d)", "example"),
    (r"signature|function (definition|to implement|template|prototype|declaration|header)|template|"
     r"your (code|implementation|solution)|code here|starter|boilerplate", "drop"),
    (r"hint|tip|approach|steps|implementation|performance|efficien|evaluation|complexity|follow ?up|bonus|guidance|"
     r"guideline|algorithm|instruction|solution|submission|deliverable|documentation|learning|principle|"
     r"characteristic|core identification|consideration|challenge$|expectation|analysis|optimi[sz]", "drop"),
    (r"constraint|limits", "constraints"),
    (r"^(input|parameter|argument)", "input"),
    (r"^(output|return)", "output"),
    (r"edge", "edge"),
    (r"note|requirement|detail|information|assumption|rule|definition|condition|specification|clarification|"
     r"special", "notes"),
]  # fmt: skip

SITES = re.compile(
    r"leet\s*code|hacker\s*(rank|earth)|code\s*(forces|wars|chef|signal)|geeks\s*for|top\s*coder|project euler|"
    r"interview\s*bit|at\s*coder|kattis|advent of code|rosetta|exercism|cracking the coding|spoj|usaco|kaggle",
    re.I,
)
# Text that only makes sense for Python, or for a program that prints, reads or fails on purpose.
PYTHON_ONLY = re.compile(
    r"\bpython|\bpep ?8|\braises?\b|\bexceptions?\b|\w+Error\b|\blambda|\bgenerators?\b|\byield|\bdecorat|"
    r"\bdocstring|\btype hint|\bdef \w|\bprint(s|ed|ing)?\b|\bstdin\b|\bstdout\b|\bconsole\b|\bstandard (in|out)put|"
    r"\bimport(s|ing)?\b (?!ant)|(?-i:\bNone\b)|\bself\b(?!-)|\*\*?kwargs|\bpytest|\bunit tests?\b|\bassert|\bisinstance|"
    r"\blist comprehension|\bheapq|\bdeque\b|\bdefaultdict|\bnamedtuple|\bfrozenset|\bitertools|"
    r"\bfunctools|\bnumpy|\bpandas|\bslicing\b|\bkeyword argument|\bdefault (argument|parameter)|\biterables?\b|"
    r"\biterators?\b|\bin[- ]place\b|\bmodif(y|ies) the (input|original|list|array)|\bmutat|\bnonlocal|\bglobal var|"
    r"\brandom|\bshuffle|\bcurrent (time|date)|\b(a|the|your) class\b(?! of)|\bclass (named|called|definition|`)|"
    r"\binvalid (input|type)|\b(any|different|various|mixed) (data )?types?\b|\bobject[- ]oriented|\bnot an? (integer|string|list|number)\b|\bnon-(integer|string|list)\b",
    re.I,
)
UNCLEAR = re.compile(
    r"<\||\b(TODO|TBD|FIXME|placeholder|lorem ipsum|(as )?(shown|described|given|seen|specified|mentioned|stated|outlined|"
    r"defined|listed|discussed) (above|below|earlier|previously)|see (above|below)|similar to the `|helper functions?|"
    r"(input )?lines? contains?|(first|second|third|next) (input )?line|pre-?defined|(provided|given) [\w ]{0,60}\b(functions|methods|classes|analysis|template)|"
    r"(above|below|following|given|provided|previous|existing|original) (code|function|implementation|snippet|"
    r"table|diagram|figure|image|example|class)|the code (above|below|snippet)|image|figure|diagram|"
    r"refactor|debug|bug|fix the|complete the (function|code|implementation)|similar function|snippets?|"
    r"as an ai|language model|website|https?:)\b|\?\?|\.\.\.\s*$|…\s*$",
    re.I | re.M,
)
# A sentence or bullet that is about writing or grading code rather than about the behavior.
ABOUT_CODE = re.compile(
    r"\b(time|space|memory|runtime|computational) complexit|\bO\(|\befficien|\bperforman(ce|t)\b|\boptimi[sz]|\bpython|"
    r"\bimport\b|\blibrar|\bbuilt-?in|\bdocstring|\btype hint|\bpep ?8|\breadab|\bmaintainab|\bmodular|\btest cases?\b|"
    r"\bunit test|\bcomments?\b|\btime limit|\bmemory limit|\bwithin \d+ ?(ms|second|millisecond)|\bseconds?\b.*\brun|"
    r"\bmust be named|\bshould be named|\bsignature\b|\brecursion (limit|depth)|\bscalab|\bin a reasonable time|"
    r"\bwell[- ]documented|\bcode should|\byour (code|solution|implementation) (should|must|needs|has)|"
    r"\b(good|best) (coding )?practice|\bdata structures? and algorithm|\bedge cases?\b[^.:]*(gracefully|properly|"
    r"correctly|appropriately|effectively)\W*$|\bhandle (all |various |any )?(possible |potential )?edge cases? (such|like|where|when|including)"
    r"(?!.*\breturn)|\bbe mindful|\byou are encouraged|\bproficien|\bthe implementation process|\bin a timely|"
    r"\bfunction name\b|\b(rigorous|thorough)(ly)? test|\bensure handling of|\byou are expected to implement|"
    r"\bthe purpose of this|\bbelow description|\b(definition|signature|code|class|function) (given |provided )?below|\bimplementation challenges|\bgood luck\b|\bthis (task|problem|exercise|question) (will|is designed|tests|aims)|"
    r"\bcoding interviews?\b|\binput and output formats?|\binteger overflow|\bshould handle edge cases|"
    r"\bhandle (all |various |any |potential )?(possible )?edge cases\W*$|"
    r"\b(match|adher\w+ to|achieve|satisf\w+|meet|fulfil+) the above|\bdescribed in the (analysis|text|article)|"
    r"\bdocument the behavior|\bhandle gracefully if|"
    r"\bthis question (examines|assesses|evaluates|checks)|\bexistence of an? \W?\w+\W? class|"
    r"\bvalidat(e|ing) (that )?(the |all |your |its )?inputs?\b|\binput validation\b",
    re.I,
)
# A list item that tells how to work instead of what the function does.
_DIRECTIVE = re.compile(
    r"(implement|use|ensure|include|leverage|(?:begin|start)(?! with\b)|create|write|consider|utili[sz]e|avoid|try|make sure|think|"
    r"define|document|provide|validate that|note that you (should|can|may) use|you (should|must|may|can|are)( not)?( \w+)? "
    r"(use|implement|consider|try)|do not use|don't use|aim|focus|test|follow|pay attention|design|develop|apply|"
    r"the (function|solution|implementation|algorithm|code) (should|must) (be able to )?(handle|use|be|run|work|not use))\b",
    re.I,
)
# Such an item says something about the result, although it starts with a word such as "Ensure".
_BEHAVIOR = re.compile(
    r"(ensure|make sure|the function (should|must))\b(?!.*\b(additional|intermediate|temporary|prices1)\b)"
    r".*\b(rounded|decimal places|case-insensitive|lower ?case|upper ?case|wraps?|relative order|stable|ties|"
    r"leading zeros?|alphabetical(ly)?|order (of|in|they)|provided order|exact overlapping|bit boundary)\b",
    re.I,
)
KEEP_VERB = re.compile(r"\b(return|calculate|compute|determine|find|check|count)", re.I)

NUMBER_WORDS = {"int": "integer", "str": "string", "bool": "boolean", "float": "number"}


@dataclass
class Statement:
    """A cleaned statement and the constraints that the dataset lists."""

    text: str
    constraints: list[str]


@dataclass
class _Section:
    kind: str
    lines: list[str]


# The same labels as list items, as in "- **Input**: a list".
_BULLET_LABEL = re.compile(
    r"^\s*(?:[-*+]|\d+[.)])\s+\*\*((?:Expected )?(?:Inputs?|Outputs?|Constraints?|Examples?|Notes?|Function Signature|"
    r"Returns?|Parameters|Explanation|Performance|Hints?)(?: Formats?| \d+| Requirements?)?):?\*\*\s*:?\s*(.*)$",
    re.I,
)


def type_phrase(expr: ast.expr, plural: bool = False) -> str:
    """Describes a Python annotation in words, such as "list of integers"."""
    s = "s" if plural else ""
    name = getattr(expr, "id", None)
    if name in NUMBER_WORDS:
        return NUMBER_WORDS[name] + s
    if name in ("list", "List", "tuple", "Tuple"):
        return "list" + s
    if name in ("dict", "Dict"):
        return "map" + s
    if name == "TreeNode":
        return "binary tree" + s
    if name == "ListNode":
        return "linked list" + s
    if isinstance(expr, ast.Constant) and expr.value is None:
        return "`null`"
    if isinstance(expr, ast.BinOp) and isinstance(expr.op, ast.BitOr):
        return f"{type_phrase(expr.left, plural)} or {type_phrase(expr.right, plural)}"
    if isinstance(expr, ast.Subscript) and isinstance(expr.value, ast.Name):
        outer = expr.value.id
        inner = expr.slice.elts if isinstance(expr.slice, ast.Tuple) else [expr.slice]
        if outer == "Optional":
            return type_phrase(inner[0], plural) + " or `null`"
        if outer == "Union":
            return " or ".join(type_phrase(x, plural) for x in inner)
        if outer in ("dict", "Dict") and len(inner) == 2:
            return f"map{s} from {type_phrase(inner[0], True)} to {type_phrase(inner[1], True)}"
        if outer in ("list", "List", "tuple", "Tuple"):
            inner = [x for x in inner if not (isinstance(x, ast.Constant) and x.value is Ellipsis)]
            phrases = list(dict.fromkeys(type_phrase(x, True) for x in inner))
            if len(phrases) == 1:
                word = "pair" if outer in ("tuple", "Tuple") and len(inner) == 2 else "list"
                return f"{word}{s} of {phrases[0]}"
    raise Unsupported("statement uses a type that has no neutral name")


_TYPE_START = re.compile(r"\b(?:Optional|Union|List|Tuple|Dict|list|dict|tuple)\[")


def _translate_types(text: str) -> str:
    """Replaces annotations such as ``List[int]`` with words, together with the code marks around them."""
    out, position = [], 0
    while m := _TYPE_START.search(text, position):
        end, depth = m.end(), 1
        while end < len(text) and depth:
            depth += {"[": 1, "]": -1}.get(text[end], 0)
            end += 1
        source = text[m.start() : end]
        if depth or len(source) > 200:
            raise Unsupported("statement uses a type that has no neutral name")
        try:
            phrase = type_phrase(ast.parse(source, mode="eval").body)
        except (SyntaxError, ValueError, RecursionError, MemoryError) as e:
            raise Unsupported("statement uses a type that has no neutral name") from e
        start = m.start()
        if text[start - 1 : start] == "`" and text[end : end + 1] == "`":
            start, end = start - 1, end + 1
        out += [text[position:start], phrase]
        position = end
    return "".join(out) + text[position:]


_LATEX = [
    (r"\\\(|\\\)|\\\[|\\\]", "`"), (r"\\leq?\b", "<="), (r"\\geq?\b", ">="), (r"\\neq?\b", "!="), (r"\\times\b", "*"),
    (r"\\cdot\b", "*"), (r"\\(?:text|texttt|mathrm|mathbf|textbf)\{([^{}]*)\}", r"\1"), (r"\\([_%#&])", r"\1"),
    (r"\\[lc]?dots\b", "..."), (r"\\log\b", "log"), (r"\\quad\b|\\,|\\;", " "), (r"\\lt\b", "<"), (r"\\gt\b", ">"),
    (r"\\(min|max|sum)\b", r"\1"), (r"\^\{([^{}]{1,12})\}", r"^\1"), (r"_\{([^{}]{1,12})\}", r"_\1"),
]  # fmt: skip


def _math(text: str) -> str:
    """Converts simple formulas to code marks. Anything more complex is rejected later."""
    text = re.sub(r"(?<!\$)\$\$?([^$\n]{1,120}?)\$\$?(?!\d)", _dollar, text)
    if "\\" not in text:
        return text
    for pattern, new in _LATEX:
        text = re.sub(pattern, new, text)
    return re.sub(r"`\s*([^`\n]*?)\s*`", r"`\1`", text)


def _dollar(m: re.Match) -> str:
    inner = m[1]
    # "$5 and $10" is money, not a formula.
    if re.match(r"\d", inner) and not re.search(r"[\\<>=^]", inner):
        return m[0]
    return f"`{inner.strip()}`"


class _Cleaner:
    def __init__(self, function: str, params: list[str], nullable: bool):
        self.function, self.params, self.nullable = function, params, nullable
        self.renames = {n: camel_case(n) or n for n in [function, *params]}
        name = re.escape(function)
        self.call = re.compile(rf"(?:def\s+)?\b{name}\((?:[^()\n]|\([^()\n]*\))*\)\s*(?:->\s*[\w\[\], |]+)?:?")

    def code(self, text: str) -> str:
        """Translates the content of an inline code span."""
        if self.call.fullmatch(text.strip()):
            return self.renames[self.function]
        text = re.sub(r"\blen\(\s*(\w+(?:\[\w+\])*)\s*\)", r"\1.length", text)
        text = re.sub(r"\bTrue\b", "true", re.sub(r"\bFalse\b", "false", text))
        if self.nullable:
            text = re.sub(r"\bNone\b", "null", text)
        text = _lists(text)
        return self.rename(_other_names(text))

    def rename(self, text: str) -> str:
        for old, new in self.renames.items():
            if old != new:
                text = re.sub(rf"\b{re.escape(old)}\b", new, text)
        return text

    def prose(self, text: str) -> str:
        """Translates text outside code spans."""
        text = self.call.sub(lambda m: f"`{self.renames[self.function]}`" + (" " if m[0].endswith(" ") else ""), text)
        text = re.sub(r"\blen\(\s*(\w+(?:\[\w+\])*)\s*\)", r"the length of `\1`", text)
        text = re.sub(r"\bTrue\b", "`true`", re.sub(r"\bFalse\b", "`false`", text))
        if self.nullable:
            text = re.sub(r"\bNone\b(?! of)", "`null`", text)
        for name in (self.function, *self.params):
            if "_" in name or (len(name) == 1 and name.isupper()):
                text = re.sub(rf"(?<![\w`]){re.escape(name)}(?![\w`])", f"`{self.renames[name]}`", text)
        for old, new in [
            (r"\b[Pp]ython('s)? (?=function|program|code|script|method|implementation|solution|list|string|dict|int)", ""),
            (r"\s+(in|using|with) [Pp]ython( ?3)?\b", ""),
            (r"\bthe above (?=rules|criteria|requirements|conditions)|\bthe (?=rules above)", "the "),
            (r"\bdictionaries\b", "maps"), (r"\bDictionaries\b", "Maps"), (r"\bdictionary\b", "map"),
            (r"\bDictionary\b", "Map"), (r"\bdicts\b", "maps"), (r"\bdict\b", "map"), (r"\btuples\b", "lists"),
            (r"\bTuples\b", "Lists"), (r"\btuple\b", "list"), (r"\bTuple\b", "List"),
        ]:  # fmt: skip
            text = re.sub(old, new, text)
        # A bare type name in parentheses, as in "nums (list)" or "k (int): ...".
        text = re.sub(r"\((int|str|bool|float)\)", lambda m: f"({NUMBER_WORDS[m[1]]})", text)
        text = re.sub(r"\((int|str|bool|float)(?=[,;:])", lambda m: f"({NUMBER_WORDS[m[1]]}", text)
        text = re.sub(r"(?<=\*\*)(int|str|bool|float)(?=\*\*)", lambda m: NUMBER_WORDS[m[1]], text)
        text = re.sub(r"(?<![\w`'\"])(str|bool)(?![\w`'\"])", lambda m: NUMBER_WORDS[m[1]], text)
        return re.sub(r"(?<=[:(,] )(int|float)(?=[:,.)]|$)|^(\W*)(int|float)(?=[:,.)]|$)",
                      lambda m: NUMBER_WORDS[m[1]] if m[1] else m[2] + NUMBER_WORDS[m[3]], text)  # fmt: skip

    def line(self, text: str) -> str:
        text = _math(text)
        text = re.sub(r"`(\w+) ?(\([^`()]*\))`", lambda m: m[0] if m[1] == self.function else f"`{m[1]}` {m[2]}", text)
        text = re.sub(r"\[\(.*?\)\]", lambda m: _lists(m[0]), text)
        # Lists of the driver have no other form, so a pair such as (-1, -1) is a list too.
        text = re.sub(r"(?<=`)\((-?\d+(?:, ?-?\d+)+)\)(?=`)|(?<=return )\((-?\d+(?:, ?-?\d+)+)\)",
                      lambda m: f"[{m[1] or m[2]}]", text)  # fmt: skip
        text = self.call.sub(self._whole_call, text)
        text = _translate_types(text)
        pieces = re.split(r"(`[^`\n]*`)", text)
        out = []
        for p in pieces:
            if len(p) > 1 and p.startswith("`") and p.endswith("`"):
                inner = p[1:-1].strip()
                out.append(NUMBER_WORDS[inner] if inner in NUMBER_WORDS else f"`{self.code(inner)}`" if inner else "")
            else:
                out.append(self.prose(p))
        text = "".join(out).replace("``", "`")
        text = re.sub(r"\(\*\*([^*()]+)\*\*\)\*\*", r"(\1)", text)
        # "- `dict`: A map with ..." names a type of Python where the name of a value belongs.
        text = re.sub(
            r"^(\s*[-*+]\s+)\W{0,3}(dict|map|list|tuple|set|array)\W{0,3}(?:\(\w+\)\W{0,2})?:\W{0,2}\s+(?=[A-Z])",
            r"\1",
            text,
        )
        return re.sub(r"(?<=\S) {2,}", " ", text).rstrip()

    def _whole_call(self, m: re.Match) -> str:
        # Keep a call that shows values, because a rule can refer to it. Remove only signatures.
        text = m[0]
        inside = text[text.index("(") + 1 :]
        if "->" in text or text.startswith("def") or re.fullmatch(r"[\w\s,:\[\]|]*\)\s*:?", inside):
            return self.function
        return text


def split_sections(question: str) -> list[_Section]:
    """Splits a question at its headings and labels. Fenced code blocks stay together as one item."""
    sections = [_Section("intro", [])]
    lines = question.replace("\r\n", "\n").split("\n")
    first = next((i for i, x in enumerate(lines) if x.strip()), 0)
    if re.fullmatch(r"\s*\w[^.:`!?]{2,90}", lines[first]) and not "".join(lines[first + 1 : first + 2]).strip():
        # A title without the marks of a heading.
        lines[first] = "## " + lines[first].strip()
    i = 0
    while i < len(lines):
        line = lines[i]
        if m := re.match(r"^\s*(```+|~~~+)", line):
            end = i + 1
            while end < len(lines) and not lines[end].strip().startswith(m[1]):
                end += 1
            sections[-1].lines.append("\n".join(lines[i : end + 1]))
            i = end + 1
            continue
        i += 1
        heading, rest = None, ""
        line = re.sub(r"^\s*\*\*(Title|Problem|Question)\*\*\s*:\s*|^\s*\*\*(Title|Problem|Question):\*\*\s*", "", line)
        if m := HEADING.match(line):
            heading = m[2] or m[3] or m[5]
        elif (m := _BULLET_LABEL.match(line)) or (m := LABEL.match(line)) or (m := PLAIN_LABEL.match(line)):
            heading, rest = m[1], m[2]
        if heading is None:
            sections[-1].lines.append(line)
            continue
        kind = _kind(heading, sections)
        if rest and kind == "other":
            # Bold text that starts a sentence, not a label.
            sections[-1].lines.append(line)
            continue
        sections.append(_Section(kind, [rest] if rest else []))
    return sections


def _kind(heading: str, sections: list[_Section]) -> str:
    title = re.sub(r"[^a-z0-9 ]+", " ", heading.lower()).strip()
    first = all(not x.strip() for section in sections for x in section.lines)
    kind = next((kind for pattern, kind in SECTIONS if re.search(pattern, title)), None)
    if first and kind == "drop" and not re.search(r"signature|template|your code", title):
        # The title of the whole question, such as "Shell sort implementation".
        return "other"
    if kind is not None:
        return kind
    # A title or a story. After an example, a story only repeats what was said.
    return "late" if any(s.kind == "example" for s in sections) else "other"


def _sentences(text: str) -> list[str]:
    return re.split(r"(?<=[.!?])\s+(?=[A-Z`*\"'])", text)


def _drop_code_talk(line: str) -> str:
    """Removes sentences about how to write the code, and keeps those that also say what to return."""
    marker, text = re.match(r"^(\s*(?:[-*+]|\d+[.)])?\s*)(.*)$", line).groups()
    if marker.strip() and _DIRECTIVE.match(text) and not (re.search(r"\breturn", text, re.I) or _BEHAVIOR.match(text)):
        return ""
    kept = [s for s in _sentences(text) if not ABOUT_CODE.search(s)]
    for s in _sentences(text):
        if s not in kept and re.match(r"(write|implement|create|develop|design|your task)", s, re.I):
            # "Implement an efficient function that ..." only needs its adjective removed.
            t = re.sub(r"\s+in an (efficient|optimi[sz]ed) (manner|way)\b", "", s, flags=re.I)
            t = re.sub(r"\b(efficient(ly)?|optimi[sz]ed|python)\s+", "", t, flags=re.I)
            t = re.sub(r"\bAn (?=function|algorithm)", "A ", re.sub(r"\ban (?=function)", "a ", t))
            if not ABOUT_CODE.search(t) and KEEP_VERB.search(t):
                kept.append(t)
    return (marker + " ".join(kept)).rstrip() if kept else ""


BULLET = re.compile(r"^\s*(?:[-*+•]|\d+[.)])\s+")


def _clean_lines(section: _Section, cleaner: _Cleaner) -> list[str]:
    out = []
    for item in section.lines:
        if re.match(r"^\s*(```|~~~)", item):
            if section.kind in ("input", "output", "both", "constraints", "notes", "other", "intro") and not re.search(
                r"\bdef |>>>|\bassert\b|\w\(|Input|Output|=|^\s*#", item, re.M
            ):
                raise Unsupported("statement needs a code block")
            continue
        if re.fullmatch(r"\s*([-*_]\s*){3,}", item):
            continue
        if re.match(r"^\s*(?:[-*+]|\d+[.)])?\s*(?:\*\*|\*|_)?(example|for example|e\.g\.)s?( \d+)?\W*:", item, re.I):
            continue
        line = _tidy(_drop_code_talk(cleaner.line(item)), set(cleaner.renames.values()))
        out.append(line.replace("•", "-", 1) if line.lstrip().startswith("•") else line)
    # A colon that announced a removed block or list has nothing after it.
    result = []
    for i, line in enumerate(out):
        following = next((x for x in out[i + 1 :] if x.strip()), "")
        if line.rstrip().endswith(":") and (not BULLET.match(following) or _same_level(line, following)):
            if BULLET.match(line) or len(line) < 60:
                continue
            raise Unsupported("statement refers to a removed part")
        result.append(line)
    text = re.sub(r"\n{3,}", "\n\n", "\n".join(_renumber(result))).strip("\n")
    return textwrap.dedent(text).split("\n") if text.strip() else []


def _same_level(a: str, b: str) -> bool:
    """Whether two list items have the same indentation and the same kind of mark."""
    marks = [re.match(r"^(\s*)(?:(\d+[.)])|[-*+•])\s", x) for x in (a, b)]
    return all(marks) and marks[0][1] == marks[1][1] and bool(marks[0][2]) == bool(marks[1][2])


def _renumber(lines: list[str]) -> list[str]:
    """Closes the gaps that removed items leave in numbered lists."""
    out, last = [], 0
    for line in lines:
        m = re.match(r"^(\d+)([.)])(\s.*)$", line)
        if m:
            last = 1 if m[1] == "1" else last + 1
            line = f"{last}{m[2]}{m[3]}"
        elif line.strip() and not line.startswith((" ", "\t")):
            last = 0
        out.append(line)
    return out


def _lists(text: str) -> str:
    """Writes pairs such as ``(1, 5)`` as lists, because the driver has no other form for them."""
    return re.sub(r"(?<![\w)\]])\(([^()<>=]*,[^()<>=]*)\)", r"[\1]", text)


def _other_names(text: str) -> str:
    """Converts names that only the text uses, such as ``max_length``, unless they are in quotes."""

    def convert(m: re.Match) -> str:
        return camel_case(m[0]) or m[0]

    return re.sub(r"(?<![\w\"'])[a-z][a-z0-9]*(?:_[a-z0-9]+)+(?![\w\"'])", convert, text)


def _tidy(line: str, params: set[str]) -> str:
    """Marks a parameter that starts a list item as code, and keeps its type outside the marks."""
    line = re.sub(r"`(\w+) ?(\([^`()]*\))`", r"`\1` \2", line)
    m = re.match(r"^(\s*(?:[-*+]|\d+[.)])?\s*)(\*\*)?(\w+)(\*\*)?(?=\s*(?:[:(–-]|is\b))", line)  # noqa: RUF001
    if m and m[3] in params:
        return f"{m[1]}`{m[3]}`" + line[m.end() :]
    return line


def _bullets(lines: list[str]) -> list[str]:
    """Joins the lines of a section to one text per bullet."""
    out: list[str] = []
    for line in lines:
        if not line.strip():
            continue
        if BULLET.match(line) or not out:
            out.append(BULLET.sub("", line).strip())
        else:
            out[-1] += " " + line.strip()
    return [x for x in out if len(x) >= 3 and not x.endswith(":")]


def build(question: str, function: str, params: list[str], nullable: bool) -> Statement:
    """Returns the neutral statement, or raises Unsupported with the reason."""
    if SITES.search(question):
        raise Unsupported("statement names another site")
    if "\ufffd" in question or re.search(r"[\u0400-\u04ff\u3040-\u30ff\u4e00-\u9fff\uac00-\ud7af]", question):
        raise Unsupported("statement has damaged or non-English text")
    cleaner = _Cleaner(function, params, nullable)
    parts: dict[str, list[str]] = {"main": [], "input": [], "output": [], "notes": []}
    constraints: list[str] = []
    for section in split_sections(question):
        if section.kind in ("drop", "example", "late"):
            continue
        lines = _clean_lines(section, cleaner)
        if section.kind == "edge":
            # Lists of edge cases often only name inputs. Without a result, they read like rules.
            lines = [x for x in lines if re.search(r"\breturn|\bresult|\boutput", x, re.I)]
            section.kind = "notes"
        if not lines:
            continue
        if section.kind == "constraints":
            constraints += _bullets(lines)
        elif section.kind == "both":
            raise Unsupported("statement mixes input and output")
        else:
            key = "main" if section.kind in ("intro", "other") else section.kind
            parts[key] += ["", *lines] if parts[key] else lines
    for line in parts["input"]:
        m = re.match(r"^\W*`([a-z]\w*)`\W", line)
        if m and m[1] not in cleaner.renames.values() and m[1] not in ("true", "false", "null"):
            raise Unsupported("statement describes another parameter")
    if not parts["main"]:
        raise Unsupported("statement has no description")
    text = "\n".join(parts["main"])
    for key, title in (("input", "Input"), ("output", "Output"), ("notes", "Notes")):
        if parts[key]:
            text += f"\n\n**{title}**\n\n" + "\n".join(parts[key])
    text = re.sub(r"\n{3,}", "\n\n", text).strip() + "\n"
    if m := re.match(r"(Specifically|Additionally|Therefore|Thus|Hence|In particular), (.)", text):
        text = m[2].upper() + text[m.end() :]
    if re.match(r"(They|It|These|Those|This (function|will|is|can|should|includes|would|requires|means)|Such|However|One such|"
                r"One (important|common|key|specific|particular) \w+|Each|The (function|system|goal|output|result) (should|must|is|will)|"
                r"Additional|Moreover|Also|Instead|Your function|Note)\b", text):  # fmt: skip
        raise Unsupported("statement refers to a removed part")
    constraints = list(dict.fromkeys(c for c in constraints if not ABOUT_CODE.search(c)))
    _check(text, constraints, cleaner)
    return Statement(text, constraints)


# A line that is only a value, without a word that says what it is.
_LOOSE_VALUE = re.compile(r"^\s*(\[[\d\s,.\-\[\]\"']*\]|-?\d+|\"[^\"]*\")\s*$", re.M)
_TASK = re.compile(
    r"\b(write|implement|create|design|develop|build|function|task is|need to|goal is|determine|"
    r"find|calculate|compute|count|check|sort|convert)\b",
    re.I,
)


def _check(text: str, constraints: list[str], cleaner: _Cleaner):
    everything = text + "\n" + "\n".join(constraints)
    without_important = re.sub(r"\bimportan\w+", "", everything)
    if m := PYTHON_ONLY.search(without_important):
        raise Unsupported("depends on Python, output, errors or objects: " + m[0].lower().strip())
    if UNCLEAR.search(everything):
        raise Unsupported("statement refers to something missing")
    if re.search(r"</?[a-zA-Z][^>\n]*>|[\\$]|[^\x00-\x7f–—‘’“”≤≥≠×→°€£é²³]", everything):  # noqa: RUF001
        raise Unsupported("statement has HTML, formulas or unusual symbols")
    plain = re.sub(r"`[^`\n]*`|\*\*|^\s*\* | \* ", "", everything, flags=re.M)
    if any(line.count("*") % 2 for line in plain.split("\n")):
        raise Unsupported("statement has broken formatting")
    if everything.count("`") % 2 or everything.count("**") % 2 or "__" in everything:
        raise Unsupported("statement has broken formatting")
    if re.search(r"^\W*(input|output|example|explanation)s?\W*\d*\W*:|^\s*`[^`<>≤]*`\s*$", everything, re.I | re.M):
        raise Unsupported("statement has parts of an example")
    if _LOOSE_VALUE.search(everything):
        raise Unsupported("statement has parts of an example")
    if not _TASK.search(re.sub(r"`[^`\n]*`", "", text)):
        raise Unsupported("statement doesn't name a task")
    if not 150 <= len(text) <= 2_200:
        raise Unsupported("statement is too short or too long")
    if not re.search(r"\breturn|\boutput", text, re.I):
        raise Unsupported("statement doesn't say what to return")
    for name in cleaner.params:
        new = cleaner.renames[name]
        # A name that only the constraints have was never explained.
        if not re.search(rf"\b{re.escape(new)}\b", text):
            raise Unsupported("statement doesn't name every parameter")
    known = set()
    for word in re.findall(r"(?<![\w\"'])[a-zA-Z][a-zA-Z0-9]*(?:_[a-zA-Z0-9]+)+(?![\w\"'])", everything):
        if word not in known:
            raise Unsupported("statement uses other Python names")


def headings(question: str) -> list[str]:
    """Returns the headings of a question."""
    found = (HEADING.match(line) for line in question.splitlines())
    return [m[2] or m[3] or m[5] for m in found if m]
