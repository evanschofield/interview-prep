"""The steps of the import. Each one caches its result in .cache, so an interrupted run continues where it stopped."""

import hashlib
import json
import multiprocessing
import os
import warnings
from collections import Counter
from dataclasses import asdict, replace
from importlib.resources import files
from itertools import zip_longest
from pathlib import Path

import yaml

from . import corrections, dataset, sandbox, second, select, spelling
from .bank import _slug
from .config import CACHE
from .convert import Candidate, Rejected, convert

LANGUAGES = ("python", "java", "cpp", "javascript", "typescript")
RUNS = 2
# Files that don't affect the conversion, so a change to them keeps the cached candidates.
LATER = frozenset(
    [
        "report",
        "review",
        "reviewed",
        "select",
        "cli",
        "pipeline",
        "dedupe",
        "bank",
        "sandbox",
        "dataset",
        "starters",
        "corrections",
        "insights",
    ]
)


def _code_version() -> str:
    """Changes with every file that decides how a row is converted."""
    digest = hashlib.sha256()
    for file in sorted(Path(__file__).parent.iterdir()):
        if file.suffix in (".py", ".txt", ".yaml") and file.stem not in LATER:
            digest.update(file.name.encode() + file.read_bytes())
    return digest.hexdigest()


def _convert(row: dict) -> tuple[dict | None, tuple[str, str] | None]:
    warnings.simplefilter("ignore", SyntaxWarning)  # Code of the dataset has invalid escape sequences.
    try:
        return asdict(convert(row)), None
    except Rejected as e:
        return None, (e.step, e.reason)


def candidates() -> tuple[list[Candidate], Counter, dict]:
    """Converts all rows. Returns the candidates, the number of rows for each reason, and the counts before."""
    rows, counts = dataset.rows()
    cached, version = CACHE / "candidates.json", _code_version()
    if cached.exists():
        saved = json.loads(cached.read_text(encoding="utf-8"))
        if saved["version"] == version:
            reasons = Counter({tuple(k): n for k, n in saved["rejected"]})
            return [Candidate(**c) for c in saved["candidates"]], reasons, counts
    print(f"converting {len(rows)} rows", flush=True)
    found, rejected = [], Counter()
    with multiprocessing.Pool(min(4, os.cpu_count() or 1)) as pool:
        for candidate, reason in pool.imap(_convert, rows, chunksize=200):
            if candidate:
                found.append(candidate)
            else:
                rejected[reason] += 1
    known = spelling.frequencies([r["question"] for r in rows])
    readable = [c for c in found if not spelling.odd_words(c["problem"]["statement"], known)]
    rejected["Statement", "has a word that no other question has"] = len(found) - len(readable)
    found = readable
    text = json.dumps(
        {"version": version, "candidates": found, "rejected": [[list(k), n] for k, n in rejected.items()]},
        ensure_ascii=False,
    )
    cached.write_text(text, encoding="utf-8", newline="\n")
    return [Candidate(**c) for c in found], rejected, counts


def _job_id(job: dict, run: int) -> str:
    content = {k: v for k, v in job.items() if k != "key"} | {"run": run}
    return hashlib.sha256(json.dumps(content, sort_keys=True).encode()).hexdigest()


def run_jobs(jobs: list[tuple[dict, int]], parallel: int) -> list[dict]:
    """Runs jobs in the sandbox and returns their results in order. Finished runs come from the cache."""
    file = CACHE / "runs.jsonl"
    done: dict[str, dict] = {}
    if file.exists():
        with file.open(encoding="utf-8") as f:
            for line in f:
                try:
                    r = json.loads(line)
                except json.JSONDecodeError:
                    continue  # The last line of an interrupted run.
                done[r["key"]] = r
    keys = [_job_id(job, run) for job, run in jobs]
    missing = {k: job | {"key": k} for k, (job, _) in zip(keys, jobs, strict=True) if k not in done}
    if missing:
        print(f"running {len(missing)} programs in the sandbox, {len(jobs) - len(missing)} are cached", flush=True)
        with file.open("a", encoding="utf-8", newline="\n") as f:

            def save(result: dict):
                done[result["key"]] = result
                f.write(json.dumps(result, ensure_ascii=False) + "\n")
                f.flush()

            sandbox.run(missing.values(), parallel, save)
    return [done[k] for k in keys]


def verify(found: list[Candidate], parallel: int) -> tuple[list[Candidate], Counter]:
    """Runs every reference solution twice in new containers. Returns those that pass, and why the others fail."""
    jobs = [(sandbox.job("", c.problem), run) for c in found for run in range(RUNS)]
    results = run_jobs(jobs, parallel)
    passed, rejected = [], Counter()
    for i, c in enumerate(found):
        runs = results[i * RUNS : (i + 1) * RUNS]
        verdicts = [sandbox.verdict(c.problem, r) for r in runs]
        if len({json.dumps(r.get("outputs")) + r["status"] for r in runs}) > 1 or len(set(verdicts)) > 1:
            # Different outputs that are both correct can only differ in an order that doesn't matter.
            if set(verdicts) != {"ok"} or c.problem["comparator"]["kind"] != "unordered":
                rejected["Sandbox", "gives different results in two runs"] += 1
                continue
        if verdicts[0] == "ok":
            passed.append(c)
        else:
            rejected["Sandbox", verdicts[0]] += 1
    return passed, rejected


def reviewed() -> tuple[dict[str, str], dict[str, str]]:
    """Returns the faulty problems and the copies that a reviewer found, with the reason for each question_id."""
    removed = yaml.safe_load(files("importer").joinpath("reviewed.yaml").read_text(encoding="utf-8"))
    return removed["faults"], removed["copies"]


def readable(found: list[Candidate]) -> tuple[list[Candidate], Counter]:
    """Removes what a reviewer rejected, and near-duplicates. A copy still removes its duplicates before it goes."""
    faults, copies = reviewed()
    kept, rejected = select.unique([c for c in found if c.problem["source"]["question_id"] not in faults])
    left = [c for c in kept if c.problem["source"]["question_id"] not in copies]
    left, trivial = select.without_trivial(left)
    rejected += trivial
    rejected["Review", "is faulty"] = sum(c.problem["source"]["question_id"] in faults for c in found)
    rejected["Review", "copies another problem"] = len(kept) - len(left) - trivial.total()
    return left, rejected


def prepare(c: Candidate) -> Candidate:
    """Corrects a problem and adds the tests of its second solution."""
    problem = corrections.apply(c.problem)
    if solution := second.SECOND.get(_slug(problem["title"])):
        problem = second.add_tests(solution, problem, bool(select.is_trivial(problem)))
    return replace(c, problem=problem)


def _difference(problem: dict, result: dict) -> dict:
    """Describes the first input on which a reference solution differs from the second solution."""
    returns, comparator = problem["signature"]["returns"], problem["comparator"]
    first = {"title": problem["title"], "verdict": sandbox.verdict(problem, result), "status": result["status"]}
    for t, actual in zip_longest(problem["tests"], result.get("outputs") or []):
        if actual is None or not sandbox.matches(t["expected"], actual, returns, comparator):
            return first | {"args": t["args"], "second": t["expected"], "reference": actual}
    return first


def compare(found: list[Candidate], parallel: int) -> tuple[list[Candidate], Counter]:
    """Runs the reference solutions on random inputs, and returns those that agree with the second solutions."""
    compared, rejected, checks = [], Counter(), []
    for c in found:
        solution = second.SECOND.get(_slug(c.problem["title"]))
        if solution is None:
            print(f"no second solution: {c.problem['title']} ({c.problem['source']['question_id']})", flush=True)
            rejected["Second solution", "is missing"] += 1
            continue
        compared.append(c)
        checks.append(c.problem | {"tests": second.random_tests(solution, c.problem)})
    results = run_jobs([(sandbox.job("", p), 0) for p in checks], parallel)
    agreed, differences = [], []
    for c, p, r in zip(compared, checks, results, strict=True):
        if sandbox.verdict(p, r) == "ok":
            agreed.append(c)
            continue
        rejected["Second solution", "gives another result"] += 1
        differences.append(_difference(p, r))
        print("differs from the second solution:", json.dumps(differences[-1], ensure_ascii=False)[:600], flush=True)
    (CACHE / "differences.json").write_text(json.dumps(differences, indent=1), encoding="utf-8", newline="\n")
    return agreed, rejected


def choose(found: list[Candidate], parallel: int) -> tuple[list[Candidate], Counter]:
    """Removes duplicates, corrects and runs what is left, compares it with the second solutions and balances the bank.

    Only one problem of a group of duplicates runs. If it fails, another one of the group takes its place.
    """
    rejected: Counter = Counter()
    left = found
    while True:
        kept, removed = readable(left)
        passed, failed = verify([prepare(c) for c in kept], parallel)
        passed, different = compare(passed, parallel)
        failed += different
        if not failed:
            break
        rejected += failed
        # The passed candidates are corrected copies, so the question tells which ones are missing.
        bad = {c.problem["source"]["question_id"] for c in kept} - {c.problem["source"]["question_id"] for c in passed}
        left = [c for c in left if c.problem["source"]["question_id"] not in bad]
    kept, full = select.balance(passed)
    return kept, rejected + removed + full
