# KodCode import report

The community bank has 534 problems from [KodCode/KodCode-V1](https://huggingface.co/datasets/KodCode/KodCode-V1) at
revision `97d81f0695ddd7c5c02bfe16436db9a17a4a21e5`. This report is written by the importer, `tools/importer`. Don't edit it by hand.

## Rows after each step

The importer reads the four files of the `train` split that contain the subsets `Algorithm` and `Data_Structure`.
It never reads the `use_with_caution` split.

- 129,092 rows are in the four files.
- 64,249 rows are in the two subsets.
- 38,448 of them have the style `instruct`. The others repeat the same questions as docstrings.

| Step | Rejected | Left |
|---|---:|---:|
| Reference solution | 14,199 | 24,249 |
| Tests | 6,841 | 17,408 |
| Types | 1,752 | 15,656 |
| Statement | 6,367 | 9,289 |
| Known problem | 3,906 | 5,383 |
| Technique | 2,836 | 2,547 |
| Results | 165 | 2,382 |
| Duplicates | 1,539 | 843 |
| Review | 303 | 540 |
| Sandbox | 6 | 534 |
| Balance | 0 | 534 |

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

| Topic | easy | medium | hard | Total |
|---|---:|---:|---:|---:|
| arrays-hashing | 362 | 9 | 0 | 371 |
| math-geometry | 40 | 0 | 0 | 40 |
| graphs | 2 | 18 | 1 | 21 |
| trees | 16 | 0 | 0 | 16 |
| binary-search | 13 | 0 | 0 | 13 |
| bit-manipulation | 13 | 0 | 0 | 13 |
| advanced-graphs | 0 | 6 | 4 | 10 |
| stacks | 8 | 0 | 1 | 9 |
| intervals | 5 | 3 | 1 | 9 |
| heaps | 1 | 7 | 0 | 8 |
| two-pointers | 5 | 1 | 0 | 6 |
| dp-2d | 0 | 3 | 2 | 5 |
| backtracking | 0 | 4 | 0 | 4 |
| dp-1d | 1 | 3 | 0 | 4 |
| greedy | 0 | 1 | 1 | 2 |
| sliding-window | 1 | 1 | 0 | 2 |
| linked-lists | 1 | 0 | 0 | 1 |
| **Total** | 468 | 56 | 10 | 534 |

- The dataset has no useful difficulty. The importer combines its pass rate with the technique and the length of the
  reference solution.
- Most of the dataset asks for one pass over a list or a string, so `arrays-hashing` is the largest topic.
- Hard problems are rare, because most hard questions of the dataset are copies of known problems, have several correct
  results or use classes. The importer doesn't relabel others to fill the gap.

## Checks

- **Reference solutions:** each one ran twice in new containers against all tests of its problem. Both runs had to give
  the expected results in less than a third of the time limit. The bank files contain 4,448 tests.
- **Other languages:** the starter code and driver of 120 problems were compiled in each language. The sample covers
  every type that a parameter or result of the bank uses. The dataset has only Python solutions, so correct solutions
  in other languages weren't tested.

| Language | Compiled | Failed |
|---|---:|---:|
| python | 120 | 0 |
| java | 120 | 0 |
| cpp | 120 | 0 |
| javascript | 120 | 0 |
| typescript | 120 | 0 |

- **Tests:** expected values come from the dataset and from examples in its statements. They aren't checked by a second
  solution.
- **Tutor notes:** the dataset has none. The importer writes them from a text for each technique that it recognizes in the
  reference solution, and from facts about the tests.
- **Complexity:** the importer derives an upper bound from the reference solution. It rejects a problem if it can't. A
  bound can be higher than the best possible one, for example for a list that is built one character at a time.
- **Known problems:** the importer compares names, phrases and examples with lists that were written from memory. A copy
  that uses other words and examples can remain.

## Review of all statements

An agent read the statement, the constraints, two tests and the bounds of every problem that passed the filters, and the
code of short solutions. It removed 130 faulty problems and 183 copies. The file `reviewed.yaml` has the reason for each one.
Problems that the sandbox rejects later are included in these numbers.

## Review of a random sample

An agent read the statement, tests, solution, bounds and notes of 50 problems, chosen with the seed
606. It found 1 with a fault that breaks or confuses the problem. The limit is 5%.

| ID | Title | Verdict | Note |
|---|---|---|---|
| community-0058 | Cyclic pattern | ok |  |
| community-0372 | Create adjacency list | ok | The order of the neighbors isn't stated. The tests use the order of the edges. |
| community-0445 | Sparse matrix mult | ok |  |
| community-0359 | Find most frequent words | ok | The notes repeat some rules. |
| community-0137 | Sublist sum | ok |  |
| community-0466 | Jaccard similarity | ok |  |
| community-0487 | Find second occurrence | ok |  |
| community-0464 | Kruskal MST | ok | The level hard is high for one standard algorithm. |
| community-0168 | Bitwise multiplication | ok |  |
| community-0185 | Count unique elements | ok |  |
| community-0309 | Maximize task importance | ok |  |
| community-0020 | Maximum sum subsequence | ok |  |
| community-0341 | Twisted fibonacci | ok |  |
| community-0423 | Find earliest start time | ok |  |
| community-0347 | Reversefibonacci | ok |  |
| community-0100 | Find available slots | ok | The level hard is high for this task. |
| community-0399 | Find free slots | ok |  |
| community-0094 | Remove duplicates preserve order | ok |  |
| community-0426 | Process commands | ok |  |
| community-0072 | Maximum non overlapping events | ok |  |
| community-0508 | Stutter sentence using stack | ok |  |
| community-0220 | Duplicate count | ok |  |
| community-0518 | Selection sort | ok |  |
| community-0035 | Smallest permutation if permutation | ok | One test uses empty strings, and the constraints start at one character. The rules still give the result. |
| community-0148 | Is positive review | ok |  |
| community-0440 | Run length encoding | ok |  |
| community-0437 | Can travel | ok |  |
| community-0332 | Vertical sum | ok |  |
| community-0133 | Find long duration calls | ok |  |
| community-0002 | Unique sorted elements | ok |  |
| community-0077 | Is cyclic | ok |  |
| community-0183 | Precompute LCM and query | ok |  |
| community-0447 | Three largest unique integers | ok |  |
| community-0113 | Sum of absolute differences | ok |  |
| community-0373 | Inventory manager | ok |  |
| community-0375 | Rpsls | ok | The notes repeat the rules. |
| community-0081 | Hex to binary | ok |  |
| community-0368 | Matrix multiply | fixed | Found that the product of two values can pass 32 bits. The importer now gives such matrices a 64-bit result. |
| community-0076 | Is point inside polygon | ok |  |
| community-0051 | Find heaviest package | ok |  |
| community-0333 | Summarize transactions | ok |  |
| community-0311 | User balances | ok |  |
| community-0232 | Normalize flight code | ok | The input section starts at one character, and the constraints allow an empty string. |
| community-0352 | Detect peaks | ok |  |
| community-0240 | Reachable users | ok | The largest input is unrealistic, but the constraints also show the range of the tests. |
| community-0511 | K-th smallest element | ok |  |
| community-0197 | Sort numbers in string | ok |  |
| community-0325 | Longest positive subarray | ok |  |
| community-0098 | Calculate score | ok |  |
| community-0454 | Optimized LCM | ok |  |

Earlier samples of 50 had more faults, so the filters were tightened and the import was repeated:

- **Seed 101:** the first bank of 972 problems had too many faults and copies.
- **Seeds 202 and 303:** about 10% of the problems had a fault. After that, an agent read every statement.
- **Seed 404:** 3 of 50 had a fault. Two didn't state a result or contradicted their tests, and the notes of one didn't
  fit its solution. All tests with inputs that the constraints rule out were then removed by a rule.
- **Seed 505:** 3 of 50 had a fault. One test broke a minimum length, one problem copied a known one, and one range gave
  results that fit no integer type. The whole bank was then searched for the same faults and for more copies.

## Rejection reasons

| Reason | Rows |
|---|---:|
| Reference solution: solution defines a class | 4,768 |
| Reference solution: tests don't test exactly one function | 2,771 |
| Reference solution: imports another module | 1,818 |
| Reference solution: node class has other fields | 1,700 |
| Reference solution: uses randomness, the clock, the system or the network | 1,615 |
| Reference solution: uses input, output or reflection | 583 |
| Reference solution: name doesn't fit all languages | 359 |
| Reference solution: generators, exceptions, context managers or globals | 303 |
| Reference solution: runs code on import | 222 |
| Reference solution: number of parameters | 24 |
| Reference solution: variable or keyword-only parameters | 17 |
| Reference solution: multi-line string | 8 |
| Reference solution: helper calls the main function | 4 |
| Reference solution: tested name isn't a function | 2 |
| Reference solution: default that isn't a literal | 2 |
| Reference solution: decorated function | 2 |
| Reference solution: control characters in the source | 1 |
| Tests: a test computes its values | 2,893 |
| Tests: another form of test | 1,554 |
| Tests: an assertion isn't a comparison with one call | 1,473 |
| Tests: a comparison isn't an equality | 618 |
| Tests: fewer than five usable tests | 303 |
| Types: mixed types | 1,155 |
| Types: annotation isn't understood | 171 |
| Types: integer above 64 bits | 137 |
| Types: sets | 124 |
| Types: tests contradict the annotation | 117 |
| Types: map key isn't an integer or string | 23 |
| Types: type is too complex | 14 |
| Types: type can't be determined | 11 |
| Statement: too few language models solved it, so the statement may be unclear | 1,147 |
| Statement: statement needs a code block | 705 |
| Statement: statement refers to something missing | 624 |
| Statement: depends on Python, output, errors or objects | 598 |
| Statement: statement has parts of an example | 532 |
| Statement: statement refers to a removed part | 451 |
| Statement: statement doesn't name every parameter | 303 |
| Statement: statement doesn't name a task | 288 |
| Statement: statement has no description | 277 |
| Statement: statement has broken formatting | 238 |
| Statement: statement has HTML, formulas or unusual symbols | 195 |
| Statement: statement doesn't say what to return | 190 |
| Statement: statement mixes input and output | 179 |
| Statement: statement uses other Python names | 176 |
| Statement: statement names another site | 142 |
| Statement: an example breaks the constraints | 85 |
| Statement: statement describes another parameter | 79 |
| Statement: has a word that no other question has | 76 |
| Statement: function name says nothing | 22 |
| Statement: statement is too short or too long | 17 |
| Statement: statement uses a type that has no neutral name | 17 |
| Statement: an example contradicts the tests | 15 |
| Statement: statement has damaged or non-English text | 6 |
| Statement: an example doesn't fit the tests | 5 |
| Known problem: has the name of a known problem | 2,973 |
| Known problem: has the text of a known problem | 795 |
| Known problem: has a test with the example of a known problem | 108 |
| Known problem: is close to a question of a public benchmark | 30 |
| Technique: complexity can't be derived | 2,152 |
| Technique: no technique recognized | 684 |
| Results: results can be too large for 64 bits | 89 |
| Results: order of the result isn't defined | 30 |
| Results: several results are correct | 25 |
| Results: the order of neighbors isn't stated | 21 |
| Duplicates: has the same name | 825 |
| Duplicates: gives the same results | 227 |
| Duplicates: has the same solution | 168 |
| Duplicates: has a similar statement | 163 |
| Duplicates: has nearly the same name | 122 |
| Duplicates: asks for an unusual sorting method | 34 |
| Review: copies another problem | 179 |
| Review: is faulty | 124 |
| Sandbox: disagrees with an example of the statement | 3 |
| Sandbox: fails with an error | 2 |
| Sandbox: gives different results in two runs | 1 |

## Size

The bank has 2.4 MB in 534 files.

## License

The dataset has the license [CC BY-NC 4.0](https://creativecommons.org/licenses/by-nc/4.0/), and so has the bank. Each
file names the dataset, its revision, the ID of the question and the license. The importer changed the content: it
cleaned and translated the statements, converted the tests and wrote the titles, constraints and tutor notes.

## Repeat the import

You need Docker, the sandbox images and about 1.5 GB of free space. All steps are cached in `tools/importer/.cache`.
With the dataset already downloaded and four parallel runs, a complete run without other cached steps took 6 minutes and
45 seconds on the computer that built the bank.

```bash
. scripts/dev-env.sh
eval "$(bash sandbox/dev.sh up 8120 importer)"
cd tools/importer && uv run importer && cd ../..
bash sandbox/dev.sh down importer
just check-content
```

To run the bank through the same judge as the app, export it as YAML files and check them:

```bash
cd tools/importer && uv run importer --export .cache/check/problems && cd ../..
just check-solutions 8120 importer tools/importer/.cache/check
```
