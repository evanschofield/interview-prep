# KodCode import report

The community bank has 315 problems from [KodCode/KodCode-V1](https://huggingface.co/datasets/KodCode/KodCode-V1) at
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
| Duplicates | 1,200 | 801 |
| Review | 481 | 320 |
| Trivial | 0 | 320 |
| Sandbox | 5 | 315 |
| Second solution | 0 | 315 |
| Balance | 0 | 315 |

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
| arrays-hashing | 233 | 1 | 0 | 234 |
| math-geometry | 35 | 1 | 0 | 36 |
| binary-search | 8 | 0 | 0 | 8 |
| graphs | 0 | 7 | 0 | 7 |
| bit-manipulation | 7 | 0 | 0 | 7 |
| advanced-graphs | 0 | 4 | 0 | 4 |
| trees | 4 | 0 | 0 | 4 |
| two-pointers | 3 | 0 | 0 | 3 |
| dp-1d | 2 | 1 | 0 | 3 |
| intervals | 1 | 1 | 0 | 2 |
| heaps | 0 | 2 | 0 | 2 |
| stacks | 0 | 1 | 0 | 1 |
| dp-2d | 0 | 1 | 0 | 1 |
| greedy | 1 | 0 | 0 | 1 |
| sliding-window | 1 | 0 | 0 | 1 |
| linked-lists | 1 | 0 | 0 | 1 |
| **Total** | 296 | 19 | 0 | 315 |

- The dataset has no useful difficulty. The importer combines its pass rate with the technique and the length of the
  reference solution.
- Most of the dataset asks for one pass over a list or a string, so `arrays-hashing` is the largest topic.
- No problems are hard, because most hard questions of the dataset are copies of known problems, have several correct
  results or use classes. The importer doesn't relabel others to fill the gap. The corrections below lower some levels.

## Trivial exercises

Many problems need only a few lines. The bank keeps them, because it should have every problem that passes the checks.
The setting `DROP_TRIVIAL` in `config.py` is off. If it is on, it removes easy problems of the topic `arrays-hashing`
whose solution has at most 8 lines, and easy problems that only name a sorting method. The file `reviewed.yaml` lists
19 exceptions that are good short problems, and 8 more trivial ones.

| Group | All | Without trivial exercises |
|---|---:|---:|
| Topic: arrays-hashing | 234 | 80 |
| Topic: math-geometry | 36 | 28 |
| Topic: binary-search | 8 | 8 |
| Topic: graphs | 7 | 7 |
| Topic: bit-manipulation | 7 | 7 |
| Topic: advanced-graphs | 4 | 4 |
| Topic: trees | 4 | 4 |
| Topic: two-pointers | 3 | 3 |
| Topic: dp-1d | 3 | 3 |
| Topic: intervals | 2 | 2 |
| Topic: heaps | 2 | 2 |
| Topic: stacks | 1 | 1 |
| Topic: dp-2d | 1 | 1 |
| Topic: greedy | 1 | 1 |
| Topic: sliding-window | 1 | 1 |
| Topic: linked-lists | 1 | 1 |
| Difficulty: easy | 296 | 134 |
| Difficulty: medium | 19 | 19 |
| **Total** | 315 | 153 |

An agent read 30 of the problems that the setting would remove (seed 2025). It found 26 trivial. "Is submatrix present",
"Radix sort", "Remove consecutive duplicates" and "K nearest neighbors" need more thought, and the last one was then
removed as a copy of a known problem. So about one in ten was a good short one, and the exceptions were added after that.

## Checks

- **Reference solutions:** each one ran twice in new containers against all tests of its problem. Both runs had to give
  the expected results in less than a third of the time limit. The bank files contain 2,927 tests.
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

- **Second solutions:** see the next section.
- **Tests:** expected values come from the dataset, from examples in its statements and from the second solutions.
  257 problems have one large test, which shows whether a solution is fast enough.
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

The solutions and tests of the dataset have the same source, so they can share an error. All 315 problems have a second
solution, which an agent wrote from the statement. The importer ran each reference solution in the sandbox on random inputs
that keep the limits, including the largest values, and compared the results. It compared 54,153 inputs, and between
18 and 200 for each problem. A problem with fewer inputs has few different ones. A problem whose results differ is rejected.

The random inputs don't include the largest lengths. Most lists have at most 12 items more than the shortest one that is
allowed, and one input in five has lists with up to 150 more. Only the large test of a problem has a longer input, and
its size is limited so that the bank stays small. Where the stated limit is higher, no test shows how a solution behaves
at that length.

Both solutions can still have the same error if the statement is misread in the same way.

## Corrections

The file `corrections.yaml` has each correction with its reason. 113 problems only got limits that the dataset didn't
give. The other corrections are listed here.

These 7 reference solutions were changed:

| ID | Title | Reason |
|---|---|---|
| community-0506 | Detect cycle | The solution failed for a node that appears only as a neighbor. |
| community-0202 | Detect negative cycle | The solution searched only from node 0. |
| community-0358 | Find duplicate usernames | The solution used the order in which the second copies appear. |
| community-0389 | Has cycle including target | The solution stopped at the first cycle, even if the target was not on it. |
| community-0076 | Is point inside polygon | The solution failed if a vertex lies on a straight edge. |
| community-0338 | Is valid string | The solution accepted letters such as é. |
| community-0162 | Sort coordinates by distance | The solution compared rounded square roots, which are equal for some different distances. |

The errors of "Is valid string" and "Sort coordinates by distance" need inputs outside the limits that the corrections
added, so no test shows them. The old versions of the others fail the tests of the bank.

These 89 problems had another error in the statement, limits, tests or bounds:

| ID | Title | Reason |
|---|---|---|
| community-0327 | Analyze review scores | Python rounds a half in another way than most languages. |
| community-0110 | Analyze word frequencies | The set of characters was too vague. |
| community-0378 | Arrange alternating | The statement did not say what happens to zeros. |
| community-0276 | Assign trainer | It was unclear whether the first slot is the earliest one or the first in the list. |
| community-0195 | Average book demand | It was unclear whether zeros count. |
| community-0151 | Calculate and format averages | Python rounds a half in another way than most languages. |
| community-0537 | Calculate grades | The result has always five entries. |
| community-0098 | Calculate score | The bound counted the values of a generator as memory. |
| community-0034 | Calculate total | A test broke a limit. |
| community-0437 | Can travel | The result for a passenger who stays in a city was not stated. |
| community-0231 | Check course availability | A test broke a limit. |
| community-0475 | Check pangram extended | The statement did not say that case matters. |
| community-0047 | Compute and operations | A limit was vague. |
| community-0486 | Contains power of two | A test is outside the stated range. |
| community-0224 | Contains special letters | The bound counted the values of a generator as memory. |
| community-0472 | Count digits | No test can check a rule against strings. |
| community-0385 | Count rectangles | The result for the largest rectangle did not fit an integer. |
| community-0262 | Count valid widgets | The bound counted the values of a generator as memory. |
| community-0510 | Counting sort | The bounds used the largest value and not the size of the range. |
| community-0221 | Damerau levenshtein distance | The solution computes the restricted distance, and the statement asked for the general one. |
| community-0298 | Diagonal product | The bound counted the values of a generator as memory. |
| community-0442 | Extract and convert | A long string of digits does not fit an integer. |
| community-0055 | Extract error messages | The statement did not say that spaces around a message are removed. |
| community-0517 | Fast matrix exponentiation | Most results did not fit an integer. |
| community-0065 | Filter products by rating | A constraint gave advice instead of a limit. |
| community-0478 | Filter upvotes | The rules read a promise about the IDs as one about the list. |
| community-0100 | Find available slots | The bounds counted the characters of a time. |
| community-0289 | Find closest match | The range of the target came from the tests. |
| community-0120 | Find most frequent substring | The map keeps every substring. |
| community-0535 | Find pair with difference | The rules read a promise about the target as one about the array. |
| community-0243 | Find trending tags | The wording was wrong or contradictory. |
| community-0342 | Format serial number | The hyphens could not be derived. |
| community-0199 | Generate usernames | The rule for the suffix left open which user gets which number. |
| community-0267 | Heap sort | The statement asked for a new list, and the solution sorts in place. |
| community-0173 | Infix to postfix | The statement did not say that spaces separate the tokens, and the examples were on well-known pages. |
| community-0446 | Is alternating | All examples had the same result. |
| community-0132 | Is fibonacci number | All examples had the same result. |
| community-0109 | Is palindromic substring | The bound was too high. |
| community-0148 | Is positive review | The result for an empty review was not stated. |
| community-0312 | Is sorted non decreasing | All examples had the same result. |
| community-0458 | Is string accepted | A test had a missing transition, which the constraints rule out. |
| community-0093 | Is valid calculation | All examples had the same result. |
| community-0273 | Is valid integer | All examples had the same result. |
| community-0519 | Linear search with duplicates | A note spoke of empty arrays, and the array has at least one element. |
| community-0200 | Longest activity streak | The result for a repeated day was not stated. |
| community-0370 | Longest consecutive bits | The first sentence asked for a count and the second one for a length. |
| community-0325 | Longest positive subarray | The wording was wrong or contradictory. |
| community-0238 | Longest power of two subsequence | A test is above the stated range. |
| community-0060 | Longest word length | The wording was wrong or contradictory. |
| community-0031 | Maximum concurrent users | The order of entries with the same time was not stated. |
| community-0009 | Most frequent ips | The statement promised three addresses, and a log can have fewer. |
| community-0326 | Most frequent pair | The result for a product that was always bought alone was not stated. |
| community-0477 | Next product name | The bound added the cost of one comparison instead of multiplying it. |
| community-0348 | Normalize vector | A test broke a limit. |
| community-0452 | Number of partitions | The statement ruled out the number itself, and the results count it. |
| community-0454 | Optimized LCM | The first sentence said nothing. |
| community-0165 | Polynomial derivative | The statement allowed fractions, and the type is an integer. |
| community-0457 | Preorder with depth | The statement asked for a validation that no test and no result has. |
| community-0384 | Prime factors | The factors of the largest numbers did not fit an integer, and the search for them would be too slow. |
| community-0402 | Process tickets | The constraints ruled out equal arrival times, and the statement has a rule for them. |
| community-0455 | Range query | The constraints promised unique elements, and the statement and the tests have repeated ones. |
| community-0145 | Ranking | The rules read a promise about IDs as one about scores. |
| community-0102 | Rating histogram | The bound ignored that the map has always five keys. |
| community-0203 | Rename on conflict | The bounds ignored the search in the list. |
| community-0205 | Restock amount | The statement did not say what to order if there is enough. |
| community-0544 | Reverse sentence preserve spaces | The examples were on well-known pages. |
| community-0479 | Robust cosine similarity | The statement allowed fractions, and the type is an integer. The bound counted the values of a generator as memory. |
| community-0374 | Running average | A constraint spoke of an empty list, which the statement rules out. |
| community-0059 | Smallest binary to decimal | A number with 32 bits does not fit an integer. |
| community-0073 | Smooth sequence | The result for one element was not stated. |
| community-0532 | Sort intervals | The intervals do not overlap, so together they are not longer than the list. |
| community-0391 | Sort words by frequency | The statement did not say that each word is in the result once. |
| community-0403 | Subtract and square | The constraints used names that the function does not have. |
| community-0386 | Sum and group transactions | The statement did not say what happens to zeros, and the limit was too small. |
| community-0409 | Sum even indexed elements | The solution needs no memory. |
| community-0328 | Sum excluding indices | The sum did not fit an integer. |
| community-0053 | Sum of distinct powers | The statement asked for powers of any base. |
| community-0061 | Sum of integers | The sum did not fit an integer, and the solution needs no memory. |
| community-0068 | Sum squared differences | The sum did not fit an integer, and the solution needs no memory. |
| community-0169 | Summarize signals | The bound ignored that there are only 26 signal types. |
| community-0533 | Ternary search | The bound added the logarithms of two positions. |
| community-0226 | Tic tac toe outcome | The bound ignored that the board has always nine cells. |
| community-0191 | Total discount | A test is above the stated range. |
| community-0398 | Total sales | The sales had no limit. |
| community-0529 | Totient | All divisions together are not more than the steps of the loop. |
| community-0407 | Validate and sort scores | The constraints said that no score is invalid. |
| community-0304 | Verify data alignment | The constraints had no limits for the numbers. |
| community-0004 | Watering plants | A test broke a limit. |
| community-0513 | Weighted histogram | The weights did not fit an integer. |

These 8 difficulties were corrected:

| ID | Title | Difficulty | Reason |
|---|---|---|---|
| community-0537 | Calculate grades | easy | It counts the values of five ranges in one pass. |
| community-0202 | Detect negative cycle | medium | It is the standard check for negative cycles without a change. |
| community-0100 | Find available slots | medium | It is one sort and one pass over the free times, without a hard idea. |
| community-0321 | Maximize packages | easy | Sorting the weights and adding them up is the whole solution. |
| community-0380 | Merge sorted unique | easy | It is the merge step of a sort with one more comparison. |
| community-0014 | Minimum spanning tree cost | medium | The statement names the algorithm, which is a standard one. |
| community-0089 | Predict next value | easy | It puts five sums into a formula. |
| community-0073 | Smooth sequence | easy | It is one pass with an average of at most three numbers. |

The notes and solutions of the importer have general texts for each technique. An agent compared the key insight of every
problem with its solution. The file `insights.yaml` has an own key insight for 264 problems, and another technique
for 103 of them.

## Review of all statements

An agent read the statement, the constraints, two tests and the bounds of every problem that passed the filters, and the
code of short solutions. After an independent review it read all of them again. It removed 169 faulty problems and
375 copies of known problems or of a problem that stays. The file `reviewed.yaml` has the reason for each one.
Problems that the sandbox rejects later are included in these numbers.

## Review of a random sample

An agent read the statement, tests, solution, bounds and notes of 50 problems, chosen with the seed
4711 when the bank had 315 problems. It found 1 with a fault that breaks or confuses the problem. The limit
is 5%. The faults of this sample were then corrected, and no new sample was drawn after that.

| ID | Title | Verdict | Note |
|---|---|---|---|
| community-0131 | Find positive multiples of three | ok |  |
| community-0417 | Neighbor sum replacement | ok |  |
| community-0474 | Bucket sort floats | ok |  |
| community-0034 | Calculate total | ok |  |
| community-0306 | Maximum frequency | ok |  |
| community-0295 | Is prime | ok |  |
| community-0050 | Filter and sort | ok |  |
| community-0262 | Count valid widgets | ok | The memory bound was too high. It was corrected. |
| community-0029 | Detect changes | ok |  |
| community-0371 | Count zeros ones | ok |  |
| community-0261 | Can accept bookings | ok |  |
| community-0288 | Replace words | ok |  |
| community-0455 | Range query | ok |  |
| community-0266 | Is alternating sequence | ok |  |
| community-0166 | Remove stop words | ok |  |
| community-0150 | Format name | ok |  |
| community-0041 | Update inventory | ok |  |
| community-0457 | Preorder with depth | ok |  |
| community-0427 | Count hanoi moves | ok |  |
| community-0319 | Vending machine | ok |  |
| community-0169 | Summarize signals | ok | The memory bound was too high. It was corrected. |
| community-0378 | Arrange alternating | ok |  |
| community-0106 | Are distances symmetric | ok |  |
| community-0203 | Rename on conflict | ok |  |
| community-0238 | Longest power of two subsequence | ok | It is the same as counting the powers of two. |
| community-0016 | Process flash sale | ok |  |
| community-0132 | Is fibonacci number | ok |  |
| community-0126 | Summarize inventory | ok | The parameters have no section of their own, but the examples show their form. |
| community-0102 | Rating histogram | ok | The memory bound was too high. It was corrected. |
| community-0006 | Find reachable nodes | ok |  |
| community-0009 | Most frequent ips | ok |  |
| community-0213 | Discounted prices | ok |  |
| community-0123 | Clean identifiers | ok |  |
| community-0147 | Is arithmetic sequence | ok |  |
| community-0404 | Find storage unit | ok |  |
| community-0121 | Average amount | ok | The list had no limit. It was added. |
| community-0239 | Extract keywords | ok |  |
| community-0364 | Calculate points | ok |  |
| community-0472 | Count digits | ok | No test can check the rule against strings. |
| community-0127 | Group and sort employees | ok |  |
| community-0460 | Is strongly connected | ok |  |
| community-0208 | Sum of top k largest elements | ok |  |
| community-0200 | Longest activity streak | ok |  |
| community-0205 | Restock amount | ok |  |
| community-0276 | Assign trainer | fault | "The first slot" could be the earliest one or the first in the list, and no test showed which. The statement now says it. |
| community-0103 | Find all substrings | ok |  |
| community-0494 | Radix sort alphanumeric | ok |  |
| community-0283 | Zero anti diagonal | ok |  |
| community-0186 | Find missing integer | ok | The values have no stated limit besides the type. |
| community-0226 | Tic tac toe outcome | ok | The memory bound was too high. It was corrected. |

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
- **Seed 3141:** 2 of 50 had a fault in the bank of 352 problems. Both had inputs that the statement ruled out.
- **Second independent review:** 2 of 50 had a fault, and the reviewer found wrong reference solutions in other problems.
  Every problem then got a second solution, and the corrections above were made.
- **Third independent review:** 0 of 50 had a fault, and the reviewer found no wrong reference solution. The reviewer
  found missing limits for values, missing tests, unclear sentences and key insights that didn't fit. They were
  corrected in the whole bank. The search also found that the large tests of "Detect cycle" and "Find leaf nodes" had
  more nodes than allowed, and a rule now checks that.
- **Fourth independent review:** all reference solutions passed, but five tests broke a limit of their own problem, and
  one key insight was false for negative numbers. They were corrected. The reviewer also broke limits on purpose, and the
  rules missed 56 of 86 large numbers, 30 of 51 long lists and all 4 deep trees. They know a few more wordings now.

After the last sample, the whole bank was searched for the faults that it showed: the word "first" with two meanings,
missing limits, and memory bounds that count the values of a generator.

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
| Duplicates: has the same solution | 149 |
| Duplicates: has a similar statement | 131 |
| Duplicates: has nearly the same name | 77 |
| Duplicates: asks for an unusual sorting method | 34 |
| Review: copies another problem | 325 |
| Review: is faulty | 156 |
| Sandbox: disagrees with an example of the statement | 2 |
| Sandbox: fails with an error | 2 |
| Sandbox: gives different results in two runs | 1 |

## Size

The bank has 5.7 MB in 315 files.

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
