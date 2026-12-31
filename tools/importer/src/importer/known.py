"""Recognizes problems that copy a well-known problem of a practice site by its name or by its phrases."""

import re
from functools import cache
from importlib.resources import files

_STOP = frozenset(
    """a an the of in to and or with for by from at on is are be it that this using use via find get compute calculate
    return determine check implement implementation function problem solve solution number numbers num count array arrays
    list lists string strings str nums arr all given integer integers one element elements algorithm efficient optimized
    optimal advanced simple custom new my improved modified enhanced better variant perform apply i ii iii iv python coding challenge question assessment max min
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


# "min" and "k" tell tasks apart, so only these words are left out when a part of a title is compared.
_VERBS = frozenset(stem(w) for w in _STOP) - {"min", "max", "count", "k"} | {"generat", "print", "has", "can", "k"}


def task(text: str) -> frozenset[str]:
    """The words that name a task, with "min" and "max", which ``key`` leaves out."""
    return frozenset(stem(w) for w in re.findall(r"[a-z]+|\d+", text.lower())) - _VERBS


@cache
def _titles() -> tuple[frozenset[frozenset[str]], frozenset[frozenset[str]]]:
    lines = files("importer").joinpath("known_titles.txt").read_text(encoding="utf-8").splitlines()
    lines = [t for t in lines if t and not t.startswith("#")]
    return frozenset(key(t) for t in lines), frozenset(task(t) for t in lines)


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
    r"required to make .{1,40} (the same|identical|equal)|any two adjacent|non-?adjacent|distinct subsequences|warmer|\b(1|one) or (2|two) steps|"
    r"ways to reach the top|denominations?|buy(ing)? .{0,40}sell(ing)?\b|version1|increment .{0,40}by one|"
    r"adjacent digits|shifted\W{0,3} (sorted )?array|shifted by an unknown|(merg|combin)(e|es|ing) (all )?(the )?(overlapping|adjacent)|"
    r"or an empty string|permutation of (`\w+`|(the )?(first|one) string) is a substring|(largest|biggest|maximal) square|"
    r"next greater|(rod|cutting) .{0,40}(revenue|profit)|minimum window|swapping .{0,30}adjacent stones|"
    r"minimum number of coins|fewest (number of )?coins|coins? .{0,40}make up|bottom-right corner|lowest common ancestor|"
    r"kth smallest|longest increasing (path|subsequence)|longest (common )?palindrom|longest common (prefix|subsequence)|"
    r"product is maximum|subarray (with|that has) the (largest|maximum) (sum|product)|sum (to|equals) (`?k`?|`?target`?)\b|"
    r"(two|pair of) (distinct )?(numbers|integers|elements|indices) .{0,60}(add up|sum) to|power set|"
    r"flood ?fill|serializ|mirror (image )?of itself|"
    r"non-overlapping intervals|merge (all )?overlapping|meeting rooms?|palindromic substring|sliding window maximum",
    re.I,
)


# The examples of well-known problems. A test with one of these values was copied from there.
_TEXTS = frozenset(
    """rabbbit babgbag eidbaooo eidboaoo intention execution horse abcabcbb pwwkew bbbab cbbd babad leetcode loveleetcode
    eceba adobecodebanc paypalishiring catsandog catsanddog applepenapple aabcccccaaa abccccdd cbaebabacd ababcbacadefegdehijhklij
    barfoothefoobarman dvdf mississippi abcdebdde xyzzy ()()((*)()) (*)) lee(t(c)o)de) 3[a]2[bc] 3[a2[c]] tree
    """.split()
) - {"tree"} | {"the sky is blue", "a man, a plan, a canal: panama", "race a car", "let's take leetcode contest"}
_LISTS = frozenset(
    x.replace(" ", "")
    for x in """[2, 7, 11, 15];[7, 1, 5, 3, 6, 4];[73, 74, 75, 71, 69, 72, 76, 73];[-2, 1, -3, 4, -1, 2, 1, -5, 4];
    [0, 1, 0, 2, 1, 0, 1, 3, 2, 1, 2, 1];[1, 8, 6, 2, 5, 4, 8, 3, 7];[3, 2, 1, 5, 6, 4];[3, 2, 3, 1, 2, 4, 5, 5, 6];
    [10, 9, 2, 5, 3, 7, 101, 18];[2, 3, 1, 1, 4];[3, 2, 1, 0, 4];[4, 2, 0, 3, 2, 5];[100, 4, 200, 1, 3, 2];[2, 3, -2, 4];
    [[1, 3], [2, 6], [8, 10], [15, 18]];[1, 3, 5, 6];[5, 7, 7, 8, 8, 10];[4, 5, 6, 7, 0, 1, 2];[2, 1, 5, 6, 2, 3];
    [2, 7, 9, 3, 1];[1, 2, 3, 1];[3, 4, 5, 1, 2];[1, 3, -1, -3, 5, 3, 6, 7];[-1, 0, 1, 2, -1, -4];[2, 0, 2, 1, 1, 0];
    [[0, 30], [5, 10], [15, 20]];[2, 2, 1, 1, 1, 2, 2];[3, 0, 1];[9, 6, 4, 2, 3, 5, 7, 0, 1];[1, 5, 11, 5];[4, 3, 2, 7, 8, 2, 3, 1];
    [[1, 1, 0], [1, 1, 0], [0, 0, 1]];[[1, 0, 0], [0, 1, 0], [0, 0, 1]];[0, 1, 0, 3, 12];[1, 0, 2, 3, 0, 4, 5, 0];[7, 7, 7, 7, 7, 7, 7];
    [3, 9, 20, None, None, 15, 7];[1, None, 2, 3];[1, 2, 2, 3, 4, 4, 3];[1, 2, 2, None, 3, None, 3];[5, 1, 4, None, None, 3, 6];
    [4, 2, 7, 1, 3, 6, 9];[3, 1, 4, None, 2];[5, 3, 6, 2, 4, None, None, 1];[1, 2, 5, 3, 4, None, 6];[-10, -3, 0, 5, 9];
    [2, None, 3, None, 4, None, 5, None, 6];[-4, -1, 0, 3, 10];[-1, 0, 3, 5, 9, 12];[1, 1, 1, 2, 2, 3];[4, 1, 2, 1, 2];
    [0, 0, 1, 1, 1, 2, 2, 3, 3, 4];[0, 1, 2, 2, 3, 0, 4, 2];[1, 2, 3, 0, 0, 0];[23, 2, 4, 6, 7];[2, 3, 6, 7];[10, 1, 2, 7, 6, 1, 5];
    [1, 7, 3, 6, 5, 6];[8, 1, 2, 2, 3];[2, 5, 1, 3, 4, 7];[3, 30, 34, 5, 9];[1, 1, 0, 1, 1, 1];[1, 12, -5, -6, 50, 3];
    [5, 1, 1, 2, 0, 0];[12, 345, 2, 6, 7896];[1, 5, 9, 10, 13, 15];[60, 100, 120];[2, 3, 1, 2, 4, 3];[3, 1, 5, 8];
    [[1, 3, 5, 7], [10, 11, 16, 20], [23, 30, 34, 60]];[[1, 5, 9], [10, 11, 13], [12, 13, 15]];[[0, 1], [0, 2], [0, 3], [1, 4]]
    """.replace("\n", "").split(";")
)


# Words for the form of the input. "Minimum depth" is the task of "Minimum depth of binary tree".
_FORM = frozenset(stem(w) for w in "binary tree search bst sorted matrix linked k two rotated adjacent query".split())
# Words that change nothing about a task. "Reverse words in text" is the task of "Reverse words".
_SETTING = frozenset(stem(w) for w in "text sequence sentence data value collection position total item basic".split())


def is_same_task(name: frozenset[str], title: frozenset[str]) -> bool:
    """Whether a name is a known title, or differs from it only in words that leave the task as it is."""
    if len(name) >= 2 and name == title:
        return True
    if len(name) >= 2 and name < title:
        return title - name <= _FORM and not name <= _FORM
    return len(title) >= 2 and title < name and name - title <= _SETTING


def copies_example(tests: list[dict]) -> bool:
    """Whether at least one argument of a test is the example of a well-known problem."""
    for t in tests:
        for a in t["args"]:
            if isinstance(a, str) and (a.lower() in _TEXTS or a.startswith("73167176531")):
                return True
            if isinstance(a, list) and str(a).replace(" ", "") in _LISTS:
                return True
    return False


def is_known(function: str, headings: list[str], text: str) -> str | None:
    """Returns why a problem counts as a copy, or None."""
    titles, tasks = _titles()
    for name in (re.sub(r"(?<=[a-z0-9])(?=[A-Z])|_", " ", function), *headings):
        words = task(name)
        if key(name) in titles or any(is_same_task(words, t) for t in tasks):
            return "has the name of a known problem"
    if _PHRASES.search(text):
        return "has the text of a known problem"
    return None
