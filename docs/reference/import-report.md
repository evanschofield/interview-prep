# KodCode import report

The community bank has 345 problems from [KodCode/KodCode-V1](https://huggingface.co/datasets/KodCode/KodCode-V1) at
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
| Tests | 6,866 | 17,383 |
| Types | 1,753 | 15,630 |
| Statement | 6,297 | 9,333 |
| Known problem | 4,528 | 4,805 |
| Technique | 2,649 | 2,156 |
| Results | 155 | 2,001 |
| Duplicates | 1,199 | 802 |
| Review | 452 | 350 |
| Trivial | 0 | 350 |
| Sandbox | 5 | 345 |
| Balance | 0 | 345 |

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
| arrays-hashing | 258 | 6 | 0 | 264 |
| math-geometry | 38 | 0 | 0 | 38 |
| binary-search | 8 | 0 | 0 | 8 |
| graphs | 0 | 7 | 0 | 7 |
| bit-manipulation | 7 | 0 | 0 | 7 |
| advanced-graphs | 0 | 2 | 2 | 4 |
| trees | 4 | 0 | 0 | 4 |
| two-pointers | 2 | 1 | 0 | 3 |
| intervals | 1 | 0 | 1 | 2 |
| dp-1d | 1 | 1 | 0 | 2 |
| heaps | 0 | 2 | 0 | 2 |
| dp-2d | 0 | 1 | 0 | 1 |
| greedy | 0 | 0 | 1 | 1 |
| sliding-window | 1 | 0 | 0 | 1 |
| linked-lists | 1 | 0 | 0 | 1 |
| **Total** | 321 | 20 | 4 | 345 |

- The dataset has no useful difficulty. The importer combines its pass rate with the technique and the length of the
  reference solution.
- Most of the dataset asks for one pass over a list or a string, so `arrays-hashing` is the largest topic.
- Hard problems are rare, because most hard questions of the dataset are copies of known problems, have several correct
  results or use classes. The importer doesn't relabel others to fill the gap.

## Trivial exercises

Many problems need only a few lines. The setting `DROP_TRIVIAL` in `config.py` leaves them out, and it is
off. It removes easy problems of the topic `arrays-hashing` whose solution has at most 8 lines, and easy
problems that only name a sorting method.

| Group | All | Without trivial exercises |
|---|---:|---:|
| Topic: arrays-hashing | 264 | 69 |
| Topic: math-geometry | 38 | 38 |
| Topic: binary-search | 8 | 8 |
| Topic: graphs | 7 | 7 |
| Topic: bit-manipulation | 7 | 7 |
| Topic: advanced-graphs | 4 | 4 |
| Topic: trees | 4 | 4 |
| Topic: two-pointers | 3 | 3 |
| Topic: intervals | 2 | 2 |
| Topic: dp-1d | 2 | 2 |
| Topic: heaps | 2 | 2 |
| Topic: dp-2d | 1 | 1 |
| Topic: greedy | 1 | 1 |
| Topic: sliding-window | 1 | 1 |
| Topic: linked-lists | 1 | 1 |
| Difficulty: easy | 321 | 126 |
| Difficulty: medium | 20 | 20 |
| Difficulty: hard | 4 | 4 |
| **Total** | 345 | 150 |

An agent read 30 of the problems that the setting would remove (seed 2025). It found 26 trivial. "Is submatrix present",
"Radix sort", "Remove consecutive duplicates" and "K nearest neighbors" need more thought, and the last one was then
removed as a copy of a known problem. So about one in ten of the removed problems is a good short one. Others that the setting
would remove although they are useful are "Is string accepted", "Rename on conflict", "Replace words", "Find missing
integer", "Insertion sort with trace", "Find intersecting intervals" and "Polynomial derivative".

## Checks

- **Reference solutions:** each one ran twice in new containers against all tests of its problem. Both runs had to give
  the expected results in less than a third of the time limit. The bank files contain 2,862 tests.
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
- **Promises about the input:** rules read each sentence of the constraints and of the input section, and drop tests that
  break it. They can't read every sentence, so an agent also compared the constraints with the start of every test.
- **Known problems:** the importer compares names, parts of names, tasks, phrases and examples with lists that were
  written from memory. A copy that uses other words and examples can remain.

## Review of all statements

An agent read the statement, the constraints, two tests and the bounds of every problem that passed the filters, and the
code of short solutions. After an independent review it read all of them again. It removed 169 faulty problems and
345 copies of known problems or of a problem that stays. The file `reviewed.yaml` has the reason for each one.
Problems that the sandbox rejects later are included in these numbers.

## Review of a random sample

An agent read the statement, tests, solution, bounds and notes of 50 problems, chosen with the seed
3141 when the bank had 352 problems. It found 2 with a fault that breaks or confuses the problem. The limit is 5%. No sample was
drawn after the last removals.

| ID | Title | Verdict | Note |
|---|---|---|---|
| community-0278 | Normalize duration | ok |  |
| community-0250 | Reformat string | ok |  |
| community-0168 | Bitwise multiplication | ok |  |
| community-0348 | Normalize vector | ok |  |
| community-0016 | Process flash sale | ok |  |
| community-0535 | Find pair with difference | ok |  |
| community-0265 | Custom modulo | ok |  |
| community-0238 | Longest power of two subsequence | ok | It is the same as counting the powers of two. |
| community-0243 | Find trending tags | ok | The parameters are in the notes. |
| community-0326 | Most frequent pair | ok | The result for a product that was always bought alone isn't stated. No test has that case. |
| community-0094 | Remove duplicates preserve order | ok |  |
| community-0307 | Evaluate XOR expression | ok |  |
| community-0264 | Longest doubling subsequence length | ok |  |
| community-0189 | Is point in circle | ok |  |
| community-0056 | Simulate counter | ok |  |
| community-0304 | Verify data alignment | ok |  |
| community-0047 | Compute and operations | ok |  |
| community-0097 | Top influencers | ok |  |
| removed | Has any two flags set | fault | The statement says 32-bit integer, but tests have larger values. The problem was removed. |
| community-0048 | Is XOR sequence | ok |  |
| community-0327 | Analyze review scores | fault | The statement says integers, but a test had fractions. A rule now removes such tests. |
| community-0475 | Check pangram extended | ok |  |
| community-0518 | Selection sort | ok |  |
| community-0493 | Radix sort | ok | The name of the function differs from the title. |
| community-0055 | Extract error messages | ok |  |
| community-0126 | Summarize inventory | ok | The parameters have no section of their own. |
| community-0035 | Smallest permutation if permutation | ok |  |
| community-0263 | Top k expensive products | ok |  |
| community-0242 | Normalize floats | ok |  |
| community-0423 | Find earliest start time | ok | Sorting isn't needed, so the bound is higher than the best one. |
| community-0321 | Maximize packages | ok | The level hard is high for this task. |
| community-0338 | Is valid string | ok |  |
| community-0542 | Flag fraudulent transactions | ok |  |
| community-0391 | Sort words by frequency | ok |  |
| community-0153 | Remove consecutive duplicates | ok |  |
| community-0285 | Top k scores | ok |  |
| community-0157 | Maximum deliveries | ok | The number of days is never needed. |
| community-0068 | Sum squared differences | ok |  |
| community-0186 | Find missing integer | ok |  |
| community-0313 | Reorder strings | ok |  |
| community-0192 | Merge department data | ok |  |
| community-0305 | Are favorites in playlists | ok |  |
| community-0300 | Dec to binary | ok |  |
| community-0246 | Fibonacci sequence | ok |  |
| community-0024 | Count events | ok |  |
| community-0245 | Unique words | ok |  |
| community-0065 | Filter products by rating | ok |  |
| community-0201 | Balanced parentheses sequences | ok |  |
| community-0319 | Vending machine | ok |  |
| community-0003 | Clean and sort names | ok |  |

Earlier samples of 50 had more faults, so the filters were tightened and the import was repeated:

- **Seed 101:** the first bank of 972 problems had too many faults and copies.
- **Seeds 202 and 303:** about 10% of the problems had a fault. After that, an agent read every statement.
- **Seed 404:** 3 of 50 had a fault. Two didn't state a result or contradicted their tests, and the notes of one didn't
  fit its solution. All tests with inputs that the constraints rule out were then removed by a rule.
- **Seed 505:** 3 of 50 had a fault. One test broke a minimum length, one problem copied a known one, and one range gave
  results that fit no integer type. The whole bank was then searched for the same faults and for more copies.
- **Seed 606:** 1 of 50 had a fault, and that bank of 534 problems went to an independent reviewer.
- **Seed 90210:** an independent reviewer found 5 of 50 with a fault and more copies of known problems. An agent then read
  all statements again with a stricter standard, and rules now check the tests against every promise about the input.
- **Seed 1207:** 5 of 50 had a fault, mostly tests that broke a promise that the rules didn't understand. The rules were
  extended, and an agent compared the constraints with the start of every test.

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
| Tests: a test computes its values | 2,883 |
| Tests: another form of test | 1,560 |
| Tests: an assertion isn't a comparison with one call | 1,476 |
| Tests: a comparison isn't an equality | 618 |
| Tests: fewer than five usable tests | 329 |
| Types: mixed types | 1,155 |
| Types: annotation isn't understood | 172 |
| Types: integer above 64 bits | 137 |
| Types: sets | 124 |
| Types: tests contradict the annotation | 117 |
| Types: map key isn't an integer or string | 23 |
| Types: type is too complex | 14 |
| Types: type can't be determined | 11 |
| Statement: too few language models solved it, so the statement may be unclear | 1,060 |
| Statement: statement needs a code block | 705 |
| Statement: statement refers to something missing | 621 |
| Statement: depends on Python, output, errors or objects | 597 |
| Statement: statement has parts of an example | 531 |
| Statement: statement refers to a removed part | 452 |
| Statement: statement doesn't name every parameter | 314 |
| Statement: statement doesn't name a task | 290 |
| Statement: statement has no description | 277 |
| Statement: statement has broken formatting | 238 |
| Statement: statement has HTML, formulas or unusual symbols | 195 |
| Statement: statement doesn't say what to return | 191 |
| Statement: statement mixes input and output | 179 |
| Statement: statement uses other Python names | 176 |
| Statement: statement names another site | 142 |
| Statement: an example breaks the constraints | 109 |
| Statement: statement describes another parameter | 79 |
| Statement: has a word that no other question has | 64 |
| Statement: function name says nothing | 21 |
| Statement: statement is too short or too long | 17 |
| Statement: statement uses a type that has no neutral name | 17 |
| Statement: an example contradicts the tests | 13 |
| Statement: statement has damaged or non-English text | 6 |
| Statement: an example doesn't fit the tests | 3 |
| Known problem: has the name of a known problem | 3,614 |
| Known problem: has the text of a known problem | 729 |
| Known problem: has a test with the example of a known problem | 155 |
| Known problem: is close to a question of a public benchmark | 30 |
| Technique: complexity can't be derived | 1,972 |
| Technique: no technique recognized | 677 |
| Results: results can be too large for 64 bits | 87 |
| Results: order of the result isn't defined | 26 |
| Results: several results are correct | 21 |
| Results: the order of neighbors isn't stated | 21 |
| Duplicates: has the same name | 627 |
| Duplicates: gives the same results | 182 |
| Duplicates: has the same solution | 150 |
| Duplicates: has a similar statement | 129 |
| Duplicates: has nearly the same name | 77 |
| Duplicates: asks for an unusual sorting method | 34 |
| Review: copies another problem | 296 |
| Review: is faulty | 156 |
| Sandbox: disagrees with an example of the statement | 2 |
| Sandbox: fails with an error | 2 |
| Sandbox: gives different results in two runs | 1 |

## Size

The bank has 1.6 MB in 345 files.

## License

The dataset has the license [CC BY-NC 4.0](https://creativecommons.org/licenses/by-nc/4.0/), and so has the bank. Each
file names the dataset, its revision, the ID of the question and the license. The importer changed the content: it
cleaned and translated the statements, converted the tests and wrote the titles, constraints and tutor notes.

## Repeat the import

You need Docker, the sandbox images and about 1.5 GB of free space. All steps are cached in `tools/importer/.cache`.
On the computer that built the bank, the conversion takes about one minute. The sandbox runs and the compilation after it
took about four minutes with two parallel runs.

```bash
. scripts/dev-env.sh
eval "$(bash sandbox/dev.sh up 8120 importer)"
cd tools/importer && uv run importer -j 2 && cd ../..
bash sandbox/dev.sh down importer
just check-content
```

To run the bank through the same judge as the app, export it as YAML files and check them:

```bash
cd tools/importer && uv run importer --export .cache/check/problems && cd ../..
just check-solutions 8120 importer tools/importer/.cache/check
```
