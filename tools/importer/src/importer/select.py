"""Removes near-duplicates and balances the topics and difficulties of the bank."""

import re
from collections import Counter, defaultdict
from functools import cache
from importlib.resources import files

import yaml

from .config import DROP_TRIVIAL, TRIVIAL_LINES
from .convert import Candidate
from .dedupe import Index, core_problems, sort_method

# How many problems one topic can have. The dataset has far more simple array and string problems than anything else.
TOPIC_LIMITS = {"arrays-hashing": 600, "math-geometry": 150}
DEFAULT_LIMIT = 150
TARGET = 1_000


def quality(c: Candidate) -> float:
    """Ranks candidates. Clear statements come first: solved often, with examples, constraints and enough detail."""
    p = c.problem
    score = c.passed
    score += 0.1 * min(sum(t["visibility"] == "sample" for t in p["tests"]), 3)
    score += 0.02 * min(len(p["tests"]), 15)
    score += 0.2 * c.constrained
    score += 0.1 * ("**Input**" in p["statement"]) + 0.1 * ("**Output**" in p["statement"])
    score -= 0.2 * (len(p["statement"]) < 250)
    return score


def unique(found: list[Candidate]) -> tuple[list[Candidate], Counter]:
    """Keeps the best problem of each group of near-duplicates. The curated problems always win."""
    index = Index()
    core = core_problems()
    # The curated problems don't count here. Otherwise each new one would shift the weights and could change the bank,
    # although it has nothing in common with any problem of it.
    index.learn([c.problem["statement"] for c in found])
    for p in core:
        code = p["solutions"][0]["code"].get("python") if p["signature"]["kind"] == "function" else None
        index.add(p["signature"]["name"], p, code)
    kept, rejected = [], Counter()
    for c in sorted(found, key=lambda c: (-quality(c), c.problem["source"]["question_id"])):
        reason = index.find(c.function, c.problem, c.code)
        if reason is None:
            index.add(c.function, c.problem, c.code)
            kept.append(c)
        else:
            rejected["Duplicates", reason] += 1
    return kept, rejected


@cache
def exceptions() -> tuple[frozenset[str], frozenset[str]]:
    """Returns the question_ids that a reviewer keeps although a rule calls them trivial, and those of more trivial ones."""
    saved = yaml.safe_load(files("importer").joinpath("reviewed.yaml").read_text(encoding="utf-8"))
    return frozenset(saved["keep"]), frozenset(saved["trivial"])


def is_trivial(problem: dict) -> str | None:
    """Returns why a problem counts as a trivial exercise, or None. The bank keeps them unless DROP_TRIVIAL is set."""
    keep, more = exceptions()
    if problem["source"]["question_id"] in more:
        return "was found by a reviewer"
    if problem["source"]["question_id"] in keep:
        return None
    name = problem["signature"]["name"]
    if problem["difficulty"] != "easy":
        return None
    if sort_method(name) and not re.search(r"[a-z]Sorted|^merge", name):
        return "names a sorting method"
    if problem["topics"][0] != "arrays-hashing":
        return None
    # The code is formatted, and the body of the method starts at the second level.
    lines = problem["solutions"][0]["code"]["python"].splitlines()
    body = [x for x in lines if x.startswith(" " * 8) and x.strip() and not x.strip().startswith("#")]
    return "has a very short solution" if len(body) <= TRIVIAL_LINES else None


def without_trivial(found: list[Candidate], drop: bool = DROP_TRIVIAL) -> tuple[list[Candidate], Counter]:
    """Removes trivial exercises if the setting asks for it."""
    reasons = [is_trivial(c.problem) if drop else None for c in found]
    rejected = Counter(("Trivial", r) for r in reasons if r)
    return [c for c, r in zip(found, reasons, strict=True) if r is None], rejected


def balance(found: list[Candidate], target: int = TARGET) -> tuple[list[Candidate], Counter]:
    """Fills the bank in rounds over all pairs of topic and difficulty, so that rare pairs are complete."""
    groups: dict[tuple[str, str], list[Candidate]] = defaultdict(list)
    for c in found:
        groups[c.problem["topics"][0], c.problem["difficulty"]].append(c)
    kept: list[Candidate] = []
    topics: Counter = Counter()
    position = 0
    while len(kept) < target:
        # Hard and medium problems are rarer, so they come before easy ones in every round.
        progress = False
        for level in ("hard", "medium", "easy"):
            for (topic, difficulty), items in sorted(groups.items()):
                if difficulty != level or position >= len(items) or len(kept) >= target:
                    continue
                if topics[topic] >= TOPIC_LIMITS.get(topic, DEFAULT_LIMIT):
                    continue
                kept.append(items[position])
                topics[topic] += 1
                progress = True
        position += 1
        if not progress and all(position >= len(items) for items in groups.values()):
            break
        if not progress:
            remaining = [t for (t, _), items in groups.items() if position < len(items)]
            if all(topics[t] >= TOPIC_LIMITS.get(t, DEFAULT_LIMIT) for t in remaining):
                break
    rejected = (
        Counter({("Balance", "topic or bank is already full"): len(found) - len(kept)})
        if len(found) > len(kept)
        else Counter()
    )
    return kept, rejected
