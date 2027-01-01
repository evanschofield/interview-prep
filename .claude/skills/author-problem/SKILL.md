---
name: author-problem
description: Write and validate one core coding problem in content/problems/core. Use when creating or changing a curated problem.
---

# Author a problem

Use `content/problems/core/shortest-return.yaml` (function) or `seat-holds.yaml` (class) as the model, and `schemas/problem.schema.json` as the definition.

## Write

1. **Pick the technique, then invent the situation.** Never start from an existing site's problem. If you recognize the title, story or examples from anywhere, start again.
2. State exactly what to return, including for empty input and when no answer exists.
3. Write at least 15 tests. Give a `purpose` to each one that catches a specific mistake. Cover the smallest input, ties, duplicates, extremes and a wrong but tempting approach.
4. If the target complexity matters, add a generated test that the brute force fails on time, and mark that solution `expected_verdict: time_limit_exceeded`. See [generators.md](generators.md). Class problems have no generator.
5. Write the solutions in Python, Java, C++ and TypeScript. Include two approaches where a real alternative exists.
6. Write `tutor_notes` in prose. They are sent to the model while the problem is unsolved, so they must never contain code, pseudocode or the complete algorithm. Hints follow the five levels in section 7.4.

## Format

- Quote any text in `{ ... }` that contains a comma, or use block style. YAML otherwise splits it into extra keys.
- Quote text that starts with a backtick.
- Quote strings such as `"1"` and `"true"` in tests, or they become numbers and booleans.
- Work out expected values by hand or from an independent approach. Never copy them from the solution that you are testing.

## Mistakes that reviews found

- **Cycles:** include a graph where storing an unfinished search result gives a wrong answer.
- **Order of numbers:** include 9 and 10 in one ordering decision, because JavaScript sorts numbers as text by default.
- **Combined keys:** include a case where a base that is too small makes two keys collide.
- **Depth:** if a test has a path of more than 1,000 nodes, say in `constraints` which depth a recursive solution must handle. Don't claim that recursion fails: the sandbox sets large stacks, and 100,000 levels worked in every language.
- **Trade-offs:** look for a counterexample to every "this also works for" claim.
- **Complexity:** give the tight bound for the code shown. If the languages differ, say so in the field.
- **Inputs that must agree:** if the statement promises something about the input, such as "all totals are correct", check every test with a script. A contradiction can make a correct solution fail.
- **Overflow:** if a solution needs 64-bit numbers, add a test where 32-bit sums give a wrong answer. In C++, check intermediate results too: write `total + (end - now)`, not `total + end - now`.
- **Mismatches:** put a wrong value in the middle at least once, not only at the ends.
- **Slow solutions on grids:** limit rows times columns, not each side, and test a tall and a wide grid. A slow Java solution often comes close to the limit.
- **Level 5 hints:** run the example in code. If it compares two ways, they must give different results. Each listed mistake that the example could show, such as the wrong direction, must also give a different result.
- **Common mistakes:** check that no shipped solution does what the notes call a mistake. Write a wrong solution for each condition of each mistake. A small literal test must catch it, not only a generated one. Run it against the test whose purpose names it.
- **Highest bit:** use a test where ignoring the highest allowed bit gives a different answer.
- **Remainders:** if a number may overflow but only its remainder matters, use a test whose true remainder isn't 0.
- **Subsets:** also try walking over the subsets of each input in C++, with many inputs that have nearly all bits set.
- **Originality:** compare by solution too. The same code with another story is the same problem.
- **Two wordings of one rule:** when an explanation says "in other words", both versions must describe the same condition as the code.

## Validate

1. Run `just check-content`. It must report 0 errors.
2. Run your files in the sandbox: `just check-solutions <port> <name> <files>`, with the port and name from your brief. Every solution must give its expected verdict in every language. A solution that should pass must need less than a third of the time limit. The checker gives a solution that should be too slow twice the time, so it must exceed even that.
3. Write a separate, obvious program from the statement alone, and compare it with every literal test and with a few hundred small random inputs. Hand-worked answers are often wrong.
4. For each `purpose`, write the wrong solution that it should catch, and check that it fails. Also write at least two likely wrong solutions and a slow one without looking at your tests.
5. Read the statement again as someone who has never seen it. Could it be understood in two ways?
