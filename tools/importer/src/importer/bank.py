"""Writes the bank: one JSON file for each problem."""

import json
import re

import yaml

from .config import BANK, CORE
from .convert import Candidate


def _existing_ids() -> dict[str, str]:
    """IDs of the problems that the bank already has. Stored progress refers to them, so they never change."""
    out = {}
    for file in BANK.glob("*.json"):
        p = json.loads(file.read_text(encoding="utf-8"))
        out[p["source"]["question_id"]] = p["id"]
    return out


def _slug(title: str) -> str:
    return re.sub(r"[^a-z0-9]+", "-", title.lower()).strip("-")


def assign(found: list[Candidate], ids: dict[str, str], taken: set[str]) -> list[dict]:
    """Gives every problem an ID and a slug. ``ids`` has the IDs by question, and ``taken`` the slugs of other banks."""
    out = []
    used = set(ids.values())
    number = 0
    for c in sorted(found, key=lambda c: c.problem["source"]["question_id"]):
        p = dict(c.problem)
        question = p["source"]["question_id"]
        if question not in ids:
            number += 1
            while f"community-{number:04}" in used:
                number += 1
            used.add(f"community-{number:04}")
        p["id"] = ids.get(question) or f"community-{number:04}"
        slug, i = _slug(p["title"]), 2
        while slug in taken:
            slug, i = f"{_slug(p['title'])}-{i}", i + 1
        taken.add(slug)
        p["slug"] = slug
        out.append(p)
    return out


def write(found: list[Candidate]) -> list[dict]:
    """Replaces the bank and returns its problems."""
    taken = {yaml.safe_load(f.read_text(encoding="utf-8"))["slug"] for f in CORE.glob("*.yaml")}
    problems = assign(found, _existing_ids(), taken)
    BANK.mkdir(parents=True, exist_ok=True)
    names = {p["slug"] + ".json" for p in problems}
    for old in BANK.glob("*.json"):
        if old.name not in names:
            old.unlink()
    for p in problems:
        text = json.dumps(p, ensure_ascii=False, separators=(",", ":")) + "\n"
        (BANK / f"{p['slug']}.json").write_text(text, encoding="utf-8", newline="\n")
    return problems
