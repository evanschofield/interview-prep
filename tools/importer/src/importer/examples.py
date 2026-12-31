"""Finds the calls that a question shows as examples. They become extra tests, and expose statements that are wrong."""

import ast
import re

from .literals import Evaluator, Unsupported
from .pytest_parser import Case

_AFTER = re.compile(
    r"^\s*(?:\)\s*)?(?:==|➞|→|->|=>|#\s*(?:->|=>|→|==)?\s*(?:expected|should|output|returns?|result|will|must|is)?"
    r"[\s\w]{0,20}?(?::|->|=>|→|\breturns?\b|\bbe\b|\bis\b)?|returns?:?|outputs?:?)\s*",
    re.I,
)
_INPUT = re.compile(
    r"input\W*:?\W*?\s*(?P<text>.+?)\n\s*\W*(?:expected )?output\W*?:?\W*?\s*(?P<out>[^\n]+)", re.I | re.S
)


def _call_end(text: str, start: int) -> int | None:
    """Returns the position after the closing bracket of a call. Brackets in strings don't count."""
    depth, quote, i = 0, "", start
    while i < min(len(text), start + 2_000):
        c = text[i]
        if quote:
            if c == "\\":
                i += 1
            elif c == quote:
                quote = ""
        elif c in "\"'":
            quote = c
        elif c in "([{":
            depth += 1
        elif c in ")]}":
            depth -= 1
            if depth == 0:
                return i + 1
        i += 1
    return None


def _literal(text: str):
    """Reads the literal at the start of a line. The rest of the line can only be a comment."""
    text = text.strip().strip("`").rstrip(".;").strip()
    if not text or len(text) > 2_000:
        raise Unsupported("no value")
    try:
        return Evaluator({}).eval(ast.parse(text, mode="eval").body)
    except (SyntaxError, ValueError, RecursionError, MemoryError) as e:
        raise Unsupported("not a literal") from e


def find(question: str, function: str, params: list[str]) -> list[Case]:
    """Returns the examples that can be read without doubt. The others are ignored."""
    out: list[Case] = []
    text = question.replace("\r\n", "\n")
    for m in re.finditer(rf"\b{re.escape(function)}\(", text):
        end = _call_end(text, m.end() - 1)
        if end is None or text[max(0, m.start() - 4) : m.start()].endswith("def "):
            continue
        try:
            call = ast.parse(text[m.start() : end], mode="eval").body
            evaluator = Evaluator({})
            args = [evaluator.eval(a) for a in call.args]
            names = {k.arg: evaluator.eval(k.value) for k in call.keywords}
        except (Unsupported, SyntaxError, ValueError, AttributeError, RecursionError, MemoryError):
            continue
        given = dict(zip(params, args, strict=False)) | names
        if len(args) > len(params) or set(given) != set(params):
            continue
        line, _, rest = text[end:].partition("\n")
        doctest = text[: m.start()].rsplit("\n", 1)[-1].strip() == ">>>"
        candidates = []
        if doctest:
            candidates.append(rest.partition("\n")[0])
        elif after := _AFTER.match(line):
            candidates.append(line[after.end() :])
            candidates.append(line[after.end() :].split("#")[0].split("(")[0])
        for candidate in candidates:
            try:
                out.append(Case("example", [given[p] for p in params], _literal(candidate)))
                break
            except Unsupported:
                continue
    for m in _INPUT.finditer(text):
        try:
            tree = ast.parse(_as_call(m["text"], params), mode="eval").body
            given = {k.arg: Evaluator({}).eval(k.value) for k in tree.keywords}
            if set(given) == set(params):
                out.append(Case("example", [given[p] for p in params], _literal(m["out"].strip().strip("*").strip())))
        except (Unsupported, SyntaxError, ValueError, AttributeError, RecursionError, MemoryError):
            continue
    return out[:20]


def _as_call(text: str, params: list[str]) -> str:
    """Turns "nums = [1, 2], k = 3" into the keywords of a call."""
    text = " ".join(line.strip().strip("`*-").strip() for line in text.strip().splitlines())
    if len(text) > 1_000 or not text:
        raise Unsupported("no assignments")
    if len(params) == 1 and not re.match(rf"\s*{re.escape(params[0])}\s*=", text):
        text = f"{params[0]}={text}"
    text = re.sub(rf"(?<!^)(?<![,(])\s+(?=(?:{'|'.join(map(re.escape, params))})\s*=[^=])", ", ", text)
    return f"f({text})"
