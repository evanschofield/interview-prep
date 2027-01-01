"""Writes docs/reference/import-report.md from the counts of a run."""

import random
from collections import Counter
from importlib.resources import files

import yaml

from . import corrections, second
from .bank import _slug
from .config import DATASET, DROP_TRIVIAL, REPORT, REVISION, TRIVIAL_LINES
from .pipeline import reviewed
from .select import exceptions, is_trivial

ORDER = ("Reference solution", "Tests", "Types", "Statement", "Known problem", "Technique", "Results", "Duplicates",
         "Review", "Trivial", "Sandbox", "Second solution", "Balance")  # fmt: skip
LEVELS = ("easy", "medium", "hard")
# The reasons of corrections that only add a limit that was missing.
_ONLY_LIMITS = (
    "The dataset gives no exact limits.",
    "The constraints had no limits of their own.",
    "Some numbers had no limits.",
)


def review_sample(problems: list[dict], seed: int, size: int = 50) -> list[dict]:
    """The problems of the random sample that a reviewer reads."""
    order = sorted(problems, key=lambda p: p["source"]["question_id"])
    return random.Random(seed).sample(order, min(size, len(order)))  # noqa: S311


def _table(header: list[str], rows: list[list]) -> str:
    # Only text columns are first, so all others align to the right.
    lines = ["| " + " | ".join(header) + " |", "|---" + "|---:" * (len(header) - 1) + "|"]
    return "\n".join([*lines, *("| " + " | ".join(str(c) for c in r) + " |" for r in rows)])


def _trivial(problems: list[dict]) -> str:
    """The table that compares the bank with and without its trivial exercises."""
    kept = [p for p in problems if not is_trivial(p)]
    rows = []
    for name, value in (
        ("Topic", lambda p: p["topics"][0]),
        ("Difficulty", lambda p: p["difficulty"]),
    ):
        everything, rest = Counter(map(value, problems)), Counter(map(value, kept))
        rows += [[f"{name}: {k}", n, rest[k]] for k, n in everything.most_common()]
    return _table(["Group", "All", "Without trivial exercises"], [*rows, ["**Total**", len(problems), len(kept)]])


def _corrected(problems: list[dict]) -> tuple[list[list], list[list], list[list], int]:
    """Lists the corrections of the bank: solutions, other errors, difficulties, and the number of added limits."""
    solutions, others, levels, added = [], [], [], 0
    everything = corrections.load()
    for p in sorted(problems, key=lambda p: p["title"]):
        c = everything.get(p["source"]["question_id"], {})
        if "why" in c and c["why"].startswith(_ONLY_LIMITS):
            added += 1
        elif "why" in c:
            (solutions if ("code" in c or "solution" in c) and "types" not in c else others).append(
                [p["id"], p["title"], c["why"]]
            )
        if "difficulty" in c:
            reason = corrections.difficulties()[p["source"]["question_id"]][1].split(": ", 1)[1]
            levels.append([p["id"], p["title"], c["difficulty"], reason])
    return solutions, others, levels, added


def _text_table(header: list[str], rows: list[list]) -> str:
    return _table(header, rows).replace("---:", "---")


def write(problems: list[dict], counts: dict, rejected: Counter, starters: tuple, size: int):
    """Writes the report. All numbers come from this run, and the review from review.yaml."""
    review = yaml.safe_load(files("importer").joinpath("review.yaml").read_text(encoding="utf-8"))
    steps = Counter()
    for (step, _), n in rejected.items():
        steps[step] += n
    left, funnel = counts["instruct"], []
    for step in ORDER:
        left -= steps[step]
        funnel.append([step, f"{steps[step]:,}", f"{left:,}"])
    if left != len(problems):
        raise RuntimeError(f"the counts don't add up: {left} rows left, but {len(problems)} problems")
    reasons = sorted(rejected.items(), key=lambda x: (ORDER.index(x[0][0]), -x[1]))

    topics: dict[str, Counter] = {}
    for p in problems:
        topics.setdefault(p["topics"][0], Counter())[p["difficulty"]] += 1
    rows = [
        [t, *(c[x] for x in LEVELS), sum(c.values())] for t, c in sorted(topics.items(), key=lambda x: -x[1].total())
    ]
    levels = Counter(p["difficulty"] for p in problems)
    rows.append(["**Total**", *(levels[x] for x in LEVELS), len(problems)])

    total, statuses = starters
    compiled = [[lang, total - c["compile_error"], c["compile_error"]] for lang, c in statuses.items()]
    ids = {p["source"]["question_id"]: p["id"] for p in problems}
    bad, lines = 0, []
    for question, (title, verdict, note) in review["notes"].items():
        # A fault that was found in the sample and then fixed still counts as a fault of the sample.
        bad += verdict != "ok"
        lines.append(f"| {ids.get(question, 'removed')} | {title} | {verdict} | {note} |")
    chosen, trivial = review["notes"], _trivial(problems)
    faults, copies = reviewed()
    solutions, others, relabeled, added = _corrected(problems)
    own = [corrections.load().get(p["source"]["question_id"], {}) for p in problems]
    insights, techniques = (sum(k in c for c in own) for k in ("insight", "technique"))
    inputs = [len(second.random_tests(second.SECOND[_slug(p["title"])], p)) for p in problems]
    large = sum(any(t["id"] == "hidden-large" for t in p["tests"]) for p in problems)
    text = f"""# KodCode import report

The community bank has {len(problems):,} problems from [{DATASET}](https://huggingface.co/datasets/{DATASET}) at
revision `{REVISION}`. This report is written by the importer, `tools/importer`. Don't edit it by hand.

## Rows after each step

The importer reads the four files of the `train` split that contain the subsets `Algorithm` and `Data_Structure`.
It never reads the `use_with_caution` split.

- {counts["files"]:,} rows are in the four files.
- {counts["subsets"]:,} rows are in the two subsets.
- {counts["instruct"]:,} of them have the style `instruct`. The others repeat the same questions as docstrings.

{_table(["Step", "Rejected", "Left"], funnel)}

A row counts at the first step that rejects it. If a problem is faulty or fails in the sandbox, another one of its group
of duplicates takes its place. If a problem copies a known one, its whole group goes.

The goal was at least 1,000 problems. The filters leave fewer, because the dataset repeats itself: most candidates that
pass all other steps are near-duplicates of each other. Weaker filters gave about 970 problems, but in random samples
more than 5% of them were broken, confusing or copies.

## Other subsets

The import uses two of the 12 subsets. The others were evaluated once at this revision, with the same filters. The
sources are those that the paper of the dataset names. The rows are those with the style `instruct`.

| Subset | Rows | Result | Reason |
|---|---:|---|---|
| Leetcode | 17,609 | left out | seeded from a third-party platform |
| Codeforces | 17,722 | left out | seeded from a third-party platform |
| Apps | 10,473 | left out | seeded from questions of third-party platforms |
| Taco | 40,520 | left out | seeded from questions of third-party platforms |
| Code_Contests | 19,123 | left out | seeded from questions of third-party platforms |
| Docs | 21,017 | left out | about the documentation of Python packages |
| Package | 6,687 | left out | about Python packages |
| Evol | 6,629 | left out | based on an instruction dataset whose sources and license the paper doesn't state |
| Filter | 76,676 | evaluated, not imported | written by open models without seed questions, CC BY-NC 4.0 |
| Prefill | 21,320 | evaluated, not imported | written by an open model without seed questions |

`Filter` and `Prefill` have 97,996 rows. 1,591 of them pass all filters before the search for duplicates, and 500 of these
aren't duplicates of each other or of the bank.

- 464 of the 500 are easy exercises on lists, strings or numbers, such as the largest of four numbers. In a random sample
  of 30 (seed 707), an agent found 8 with a fault, for example a rule that only the tests show.
- 36 have another topic or a higher difficulty. An agent read all of them, and 10 had no fault and didn't copy a known problem.

With both subsets, the bank could reach about 880 problems at most, and more than 80% of them would be list, string and
number exercises. That is still below the goal and makes the balance worse, so the subsets aren't imported.

## Bank by topic and difficulty

The table uses the first topic of each problem.

{_table(["Topic", *LEVELS, "Total"], rows)}

- The dataset has no useful difficulty. The importer combines its pass rate with the technique and the length of the
  reference solution.
- Most of the dataset asks for one pass over a list or a string, so `arrays-hashing` is the largest topic.
- {levels["hard"] or "No"} problems are hard, because most hard questions of the dataset are copies of known problems, have several correct
  results or use classes. The importer doesn't relabel others to fill the gap. The corrections below lower some levels.

## Trivial exercises

Many problems need only a few lines. The bank keeps them, because it should have every problem that passes the checks.
The setting `DROP_TRIVIAL` in `config.py` is {"on" if DROP_TRIVIAL else "off"}. If it is on, it removes easy problems of the topic `arrays-hashing`
whose solution has at most {TRIVIAL_LINES} lines, and easy problems that only name a sorting method. The file `reviewed.yaml` lists
{len(exceptions()[0])} exceptions that are good short problems, and {len(exceptions()[1])} more trivial ones.

{trivial}

{review["trivial"].strip()}

## Checks

- **Reference solutions:** each one ran twice in new containers against all tests of its problem. Both runs had to give
  the expected results in less than a third of the time limit. The bank files contain {sum(len(p["tests"]) for p in problems):,} tests.
- **Other languages:** the starter code and driver of {total} problems were compiled in each language. The sample covers
  every type that a parameter or result of the bank uses. The dataset has only Python solutions, so correct solutions
  in other languages weren't tested.

{_table(["Language", "Compiled", "Failed"], compiled)}

- **Second solutions:** see the next section.
- **Tests:** expected values come from the dataset, from examples in its statements and from the second solutions.
  {large} problems have one large test, which shows whether a solution is fast enough.
- **Tutor notes:** the dataset has none. The importer writes them from a text for each technique that it recognizes in the
  reference solution, and from facts about the tests.
- **Complexity:** the importer derives an upper bound from the reference solution. It rejects a problem if it can't. A
  bound can be higher than the best possible one, for example for a list that is built one character at a time.
- **Promises about the input:** rules read each sentence of the constraints and of the input section, and drop tests that
  break it. They know only some wordings, so they find some violations and prove nothing. An agent also compared the
  constraints with the start of every test.
- **Known problems:** the importer compares names, parts of names, tasks, phrases and examples with lists that were
  written from memory. A copy that uses other words and examples can remain.

## Second solutions

The solutions and tests of the dataset have the same source, so they can share an error. All {len(problems)} problems have a second
solution, which an agent wrote from the statement. The importer ran each reference solution in the sandbox on random inputs
that keep the limits, including the largest values, and compared the results. It compared {sum(inputs):,} inputs, and between
{min(inputs)} and {max(inputs)} for each problem. A problem with fewer inputs has few different ones. A problem whose results differ is rejected.

The random inputs don't include the largest lengths. Most lists have at most 12 items more than the shortest one that is
allowed, and one input in five has lists with up to 150 more. Only the large test of a problem has a longer input, and
its size is limited so that the bank stays small. Where the stated limit is higher, no test shows how a solution behaves
at that length.

Both solutions can still have the same error if the statement is misread in the same way.

## Corrections

The file `corrections.yaml` has each correction with its reason. {added} problems only got limits that the dataset didn't
give. The other corrections are listed here.

These {len(solutions)} reference solutions were changed:

{_text_table(["ID", "Title", "Reason"], solutions)}

The errors of "Is valid string" and "Sort coordinates by distance" need inputs outside the limits that the corrections
added, so no test shows them. The old versions of the others fail the tests of the bank.

These {len(others)} problems had another error in the statement, limits, tests or bounds:

{_text_table(["ID", "Title", "Reason"], others)}

These {len(relabeled)} difficulties were corrected:

{_text_table(["ID", "Title", "Difficulty", "Reason"], relabeled)}

The notes and solutions of the importer have general texts for each technique. An agent compared the key insight of every
problem with its solution. The file `insights.yaml` has an own key insight for {insights} problems, and another technique
for {techniques} of them.

## Review of all statements

An agent read the statement, the constraints, two tests and the bounds of every problem that passed the filters, and the
code of short solutions. After an independent review it read all of them again. It removed {len(faults)} faulty problems and
{len(copies)} copies of known problems or of a problem that stays. The file `reviewed.yaml` has the reason for each one.
Problems that the sandbox rejects later are included in these numbers.

## Review of a random sample

An agent read the statement, tests, solution, bounds and notes of {len(chosen)} problems, chosen with the seed
{review["seed"]} when the bank had {review["size"]} problems. It found {bad} with a fault that breaks or confuses the problem. The limit
is 5%. The faults of this sample were then corrected, and no new sample was drawn after that.

| ID | Title | Verdict | Note |
|---|---|---|---|
{chr(10).join(lines)}

{review["history"].strip()}

## Rejection reasons

{_table(["Reason", "Rows"], [[f"{step}: {reason}", f"{n:,}"] for (step, reason), n in reasons])}

## Size

The bank has {size / 1e6:.1f} MB in {len(problems):,} files.

## License

The dataset has the license [CC BY-NC 4.0](https://creativecommons.org/licenses/by-nc/4.0/), and so has the bank. Each
file names the dataset, its revision, the ID of the question and the license. The importer changed the content: it
cleaned and translated the statements, converted the tests and wrote the titles, constraints and tutor notes.

## Repeat the import

You need Docker, the sandbox images and about 1.5 GB of free space. All steps are cached in `tools/importer/.cache`.
On the computer that built the bank, a run without cached results took about five minutes with two parallel programs.
That includes about one minute for the conversion.

```bash
. scripts/dev-env.sh
eval "$(bash sandbox/dev.sh up 8120 importer)"
cd tools/importer && uv run importer -j 2 && cd ../..
bash sandbox/dev.sh down importer
just check-content
```

To run the bank through the same judge as the app:

```bash
just check-solutions 8120 importer -j 2 content/problems/community
```
"""
    REPORT.write_text(text, encoding="utf-8", newline="\n")
