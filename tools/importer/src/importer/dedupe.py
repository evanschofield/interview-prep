"""Finds near-duplicates by name, text, code and behavior."""

import ast
import math
import re
from collections import Counter

import yaml

from .config import CORE
from .known import key, stem
from .values import key as json_key

TEXT_LIMIT = 0.5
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
        self.names: dict[tuple, str] = {}  # The types of the signature by name
        self.codes: dict[str, str] = {}
        self.behavior: dict[str, set[str]] = {}
        self.results: dict[str, list[dict[str, str]]] = {}  # The expected results by arguments, for each signature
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
        own = _name_key(name)
        if own in self.names:
            return "has the same name"
        kinds = _kinds(problem)
        for words in () if sort else self.names:
            # "employee preorder traversal" is "preorder traversal" with a story.
            small, large = sorted((set(own), set(words)), key=len)
            if len(small) >= 2 and small < large and self.names[words] == kinds:
                return "has nearly the same name"
        if code is not None and code_key(code) in self.codes:
            return "has the same solution"
        if not sort:
            shared: Counter = Counter()
            for item in _behavior(problem):
                shared.update(self.behavior.get(item, ()))
            if shared and shared.most_common(1)[0][1] >= 2:
                return "gives the same results"
            # Tests with small numbers look alike in many problems, so more of them have to agree, and none can differ.
            mine = _results(problem)
            for theirs in self.results.get(kinds, ()):
                both = mine.keys() & theirs.keys()
                if len(both) >= 4 and all(mine[a] == theirs[a] for a in both) and len({mine[a] for a in both}) > 1:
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
        self.names[_name_key(name)] = _kinds(problem)
        if code is not None:
            self.codes[code_key(code)] = slug
        for item in _behavior(problem):
            self.behavior.setdefault(item, set()).add(slug)
        self.results.setdefault(_kinds(problem), []).append(_results(problem))
        self.vectors.append((slug, self.vector(problem["statement"])))


def _tokens(text: str) -> list[str]:
    return [stem(w) for w in re.findall(r"[a-z]+", text.lower()) if len(w) > 1 and w not in _COMMON]


def _kinds(problem: dict) -> str:
    signature = problem.get("signature", {})
    return json_key([[p["type"] for p in signature.get("params", [])], signature.get("returns")])


def _name_key(name: str) -> tuple:
    text = re.sub(r"(?<=[a-z0-9])(?=[A-Z])|_", " ", name)
    words = key(text)
    # "enhanced prime check" is "is prime".
    return tuple(sorted(words - {"check", "robust", "fast", "verify", "validat"} or words))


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


def _results(problem: dict) -> dict[str, str]:
    return {json_key(t["args"]): json_key(t["expected"]) for t in problem["tests"] if "args" in t and "expected" in t}


def core_problems() -> list[dict]:
    """Reads the curated problems. Only what the comparison needs is used."""
    out = []
    for file in sorted(CORE.glob("*.yaml")):
        problem = yaml.safe_load(file.read_text(encoding="utf-8"))
        out.append(problem)
    return out
