"""Proves on a sample that starter code and driver compile in every language."""

import json
import random
from collections import Counter

from . import sandbox
from .pipeline import LANGUAGES, run_jobs

SAMPLE = 120
SEED = 20261230


def _types(t: dict) -> set[str]:
    """Every type that a type uses, including nested ones."""
    out = {json.dumps(t, sort_keys=True)}
    for part in ("of", "key", "value"):
        if part in t:
            out |= _types(t[part])
    return out


def sample(problems: list[dict]) -> list[dict]:
    """Chooses problems at random, but first those that are needed to cover every parameter and result type."""
    order = sorted(problems, key=lambda p: p["id"])
    random.Random(SEED).shuffle(order)  # noqa: S311
    chosen, seen, rest = [], set(), []
    for p in order:
        signature = p["signature"]
        uses = {("result", t) for t in _types(signature["returns"])}
        uses |= {("parameter", t) for x in signature["params"] for t in _types(x["type"])}
        if uses - seen:
            chosen.append(p)
            seen |= uses
        else:
            rest.append(p)
    return chosen + rest[: max(0, SAMPLE - len(chosen))]


def check(problems: list[dict], parallel: int) -> tuple[int, dict[str, Counter]]:
    """Compiles the starter code of the sample. Returns its size and the statuses for each language.

    sandboxrun fills the empty function with a statement that fails, so a run that compiled ends with a runtime error.
    """
    chosen = sample(problems)
    # A change of the statement in sandboxrun needs another number here, or cached results would be used.
    jobs = [(sandbox.job("", p, language, starter=True), 1) for p in chosen for language in LANGUAGES]
    statuses: dict[str, Counter] = {language: Counter() for language in LANGUAGES}
    for (job, _), result in zip(jobs, run_jobs(jobs, parallel), strict=True):
        statuses[job["language"]][result["status"]] += 1
    return len(chosen), statuses
