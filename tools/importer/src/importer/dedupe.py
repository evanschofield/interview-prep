"""Finds near-duplicates by name, text, code and behavior."""

import ast
import math
import re
from collections import Counter

import yaml

from .config import CORE
from .known import key, stem
from .values import key as json_key

TEXT_LIMIT = 0.55
_COMMON = frozenset(
    """the a an of in to and or with for by from at on is are be it that this you your given write function implement
    return returns input output should will where each which if as can must note list integer integers string number
    array notes representing contains between range length""".split()
)
# Sorting methods that are worth implementing by hand. The tests of all sorts look alike, so only their names differ.
SORTS = ("merge", "quick", "heap", "insertion", "selection", "bubble", "counting", "radix", "bucket", "shell")


class Index:
    """Problems that were accepted so far, with lookups for the ways in which a new one can repeat them."""

    def __init__(self):
        self.names: dict[tuple, str] = {}
        self.codes: dict[str, str] = {}
        self.behavior: dict[str, set[str]] = {}
        self.vectors: list[tuple[str, dict[str, float]]] = []
        self.words: Counter = Counter()
        self.documents = 0

    def learn(self, texts: list[str]):
        """Counts in how many texts each word occurs, so that rare words weigh more."""
        for text in texts:
            self.words.update(set(_tokens(text)))
        self.documents += len(texts)

    def vector(self, text: str) -> dict[str, float]:
        """A normalized tf-idf vector."""
        counts = Counter(_tokens(text))
        weights = {
            w: (1 + math.log(n)) * math.log((1 + self.documents) / (1 + self.words[w])) for w, n in counts.items()
        }
        size = math.sqrt(sum(x * x for x in weights.values())) or 1
        return {w: x / size for w, x in weights.items()}

    def find(self, name: str, problem: dict, code: str | None) -> str | None:
        """Returns why the problem repeats an earlier one, or None."""
        sort = sort_method(name)
        if sort == "other":
            return "asks for an unusual sorting method"
        if _name_key(name, problem) in self.names:
            return "has the same name"
        if code is not None and code_key(code) in self.codes:
            return "has the same solution"
        if not sort:
            shared: Counter = Counter()
            for item in _behavior(problem):
                shared.update(self.behavior.get(item, ()))
            if shared and shared.most_common(1)[0][1] >= 2:
                return "gives the same results"
        vector = self.vector(problem["statement"])
        limit = 0.9 if sort else TEXT_LIMIT
        for _, other in self.vectors:
            if sum(x * other.get(w, 0) for w, x in vector.items()) >= limit:
                return "has a similar statement"
        return None

    def add(self, name: str, problem: dict, code: str | None):
        """Remembers an accepted problem."""
        slug = problem["title"]
        self.names[_name_key(name, problem)] = slug
        if code is not None:
            self.codes[code_key(code)] = slug
        for item in _behavior(problem):
            self.behavior.setdefault(item, set()).add(slug)
        self.vectors.append((slug, self.vector(problem["statement"])))


def _tokens(text: str) -> list[str]:
    return [stem(w) for w in re.findall(r"[a-z]+", text.lower()) if len(w) > 1 and w not in _COMMON]


def _name_key(name: str, problem: dict) -> tuple:
    text = re.sub(r"(?<=[a-z0-9])(?=[A-Z])|_", " ", name)
    return tuple(sorted(key(text)))


def sort_method(name: str) -> str | None:
    """Returns the method of a function such as shell_sort, "other" for an unusual one, or None."""
    text = re.sub(r"(?<=[a-z])(?=[A-Z])", "_", name).lower()
    if m := re.search(r"([a-z]+)_?sort(?:_|$|er|ed)", text):
        for method in SORTS:
            if method in text:
                return method
        if re.search(r"comb|gnome|cocktail|shaker|pigeon|pancake|stooge|cycle|exchange|bogo|bitonic|tim|cartesian|"
                     r"strand|odd_even|brick|intro|smooth|library|patience|bead|sleep", text) and m:  # fmt: skip
            return "other"
    return None


def code_key(code: str) -> str:
    """The syntax tree of a solution with neutral names, so that renaming variables doesn't hide a copy."""
    names: dict[str, str] = {}
    tree = ast.parse(code)
    for n in ast.walk(tree):
        if isinstance(n, ast.Name):
            n.id = names.setdefault(n.id, f"v{len(names)}")
        elif isinstance(n, ast.arg):
            n.arg, n.annotation = names.setdefault(n.arg, f"v{len(names)}"), None
        elif isinstance(n, ast.FunctionDef):
            n.name, n.returns = names.setdefault(n.name, f"v{len(names)}"), None
        elif isinstance(n, ast.Attribute) and getattr(n.value, "id", "") == "self":
            n.attr = names.setdefault(n.attr, f"v{len(names)}")
    return ast.dump(tree)


def _behavior(problem: dict) -> list[str]:
    out = []
    for t in problem["tests"]:
        if "args" in t and "expected" in t:
            text = json_key([t["args"], t["expected"]])
            if len(text) >= 12:
                out.append(text)
    return out


def core_problems() -> list[dict]:
    """Reads the curated problems. Only what the comparison needs is used."""
    out = []
    for file in sorted(CORE.glob("*.yaml")):
        problem = yaml.safe_load(file.read_text(encoding="utf-8"))
        out.append(problem)
    return out
