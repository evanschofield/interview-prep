"""Recognizes problems that copy a well-known problem of a practice site by its name or by its phrases."""

import re
from functools import cache
from importlib.resources import files

_STOP = frozenset(
    """a an the of in to and or with for by from at on is are be it that this using use via find get compute calculate
    return determine check implement implementation function problem solve solution number numbers num count array arrays
    list lists string strings str nums arr all given integer integers one element elements algorithm efficient optimized
    optimal advanced simple custom new my improved modified enhanced better version variant perform apply i ii iii iv python coding challenge question assessment max min
    """.split()
)
_SAME = {
    "maximum": "max", "largest": "max", "biggest": "max", "minimum": "min", "smallest": "min", "dups": "duplicate",
    "duplicates": "duplicate", "parenthesis": "parentheses", "brackets": "parentheses", "bracket": "parentheses",
    "trap": "trap", "zeroes": "zero", "zeros": "zero", "distinct": "unique", "3": "three", "2": "two", "4": "four",
    "indices": "index", "bst": "bst", "chars": "character", "char": "character",
}  # fmt: skip


def stem(word: str) -> str:
    """Reduces a word to a form that is the same for its common endings."""
    word = _SAME.get(word, word)
    for ending in ("ing", "ies", "es", "ed", "s"):
        if word.endswith(ending) and len(word) - len(ending) >= 3 and not word.endswith("ss"):
            word = word[: -len(ending)] + ("y" if ending == "ies" else "")
            break
    return word.rstrip("e") if len(word) > 4 else word


def key(text: str) -> frozenset[str]:
    """The set of meaningful words of a title or function name."""
    found = [stem(w) for w in re.findall(r"[a-z]+|\d+", text.lower())]
    stop = {stem(w) for w in _STOP}
    kept = [w for w in found if w not in stop]
    return frozenset(kept if len(kept) > 1 else found)


@cache
def _titles() -> frozenset[frozenset[str]]:
    text = files("importer").joinpath("known_titles.txt").read_text(encoding="utf-8")
    return frozenset(key(t) for t in text.splitlines() if t and not t.startswith("#"))


# Phrases that come from the text of a known problem.
_PHRASES = re.compile(
    r"professional robber|robbing (these |the )?houses|exactly one solution, and you may not use the same element|"
    r"you may not use the same element twice|climbing a stair ?case|climb(ing)? .{0,30}\bstairs|"
    r"trap(ped)? after rain|water (it|that) can (be )?trap|contains the most water|"
    r"buy(ing)? and sell(ing)? .{0,30}(stock|share)|best time to (buy|sell)|prices\[i\]|"
    r"rotten orange|fresh orange|koko|bananas|assign cookies|jewels|ransom note|\bfizz|"
    r"without repeating characters|lucky number|happy number|ugly number|h-index|"
    r"product of all the (elements|numbers|other)|surrounded by water|connecting adjacent lands|"
    r"candies|gas station|balloons|envelopes|skyline|queens|sudoku|parentheses combinations|well-formed parentheses|"
    r"wildcard|begin ?word|word ?ladder|word ?break|segmented into|pacific|provinces|course schedule|"
    r"prerequisites?|spiral|zigzag|pascal'?s triangle|roman numeral|excel|trailing zero|islands?\b|"
    r"rotated sorted array|sorted array .{0,40}rotated|anagram|majority element|consecutive sequence|"
    r"jump(s)? .{0,40}last (index|position)|decode ways|mapped to letters|edit distance|bulls|celebrity|"
    r"open brackets must be closed|closed (by|with) the same type|not (rob|secure|visit|select|pick|choose|take) (any )?two "
    r"(consecutive|adjacent)|first and last (position|occurrence)|starting and ending (position|index)|"
    r"required to make .{1,40} the same|"
    r"non-overlapping intervals|merge (all )?overlapping|meeting rooms?|palindromic substring|sliding window maximum",
    re.I,
)


def is_known(function: str, headings: list[str], text: str) -> str | None:
    """Returns why a problem counts as a copy, or None."""
    titles = _titles()
    for name in (re.sub(r"(?<=[a-z0-9])(?=[A-Z])|_", " ", function), *headings):
        if key(name) in titles:
            return "has the name of a known problem"
    if _PHRASES.search(text):
        return "has the text of a known problem"
    return None
