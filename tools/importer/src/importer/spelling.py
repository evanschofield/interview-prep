"""Finds damaged text. Some questions of the dataset have words that a language model garbled."""

import re
from collections import Counter

_CODE = re.compile(r"```.*?```|`[^`]*`|\"[^\"\n]*\"|'[^'\n]*'", re.S)
# Capitals can start names, so only words in lower case, or at the start of a sentence, count.
_WORD = re.compile(r"(?<![\w.\-/@])[A-Za-z][a-z]{4,}(?![\w\-/@])")


def _words(text: str) -> set[str]:
    return {w.lower() for w in _WORD.findall(_CODE.sub(" ", text))}


def frequencies(questions: list[str]) -> Counter:
    """In how many questions each word occurs."""
    found: Counter = Counter()
    for q in questions:
        found.update(_words(q))
    return found


def odd_words(text: str, known: Counter) -> list[str]:
    """Words of a statement that at most one question of the whole dataset has."""
    return sorted(w for w in _words(text) if known[w] <= 1)
