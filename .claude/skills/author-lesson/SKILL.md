---
name: author-lesson
description: Write and validate one lesson in content/lessons. Use when creating or changing a lesson.
---

# Author a lesson

Use `content/lessons/data-structures/hash-tables.md` as the model, and `schemas/lesson.schema.json` for the front matter.

## Write

Cover these in order: what it is and why interviewers ask, intuition with a concrete example, how it works, code, complexity with reasoning, common mistakes, when to use it and when not to. The self-check goes in the front matter.

- Write everything originally. Don't follow another site's or book's structure or examples. This includes the program: don't reuse the calls, values, capacity or order of a published problem's example.
- Active voice, second person, present tense and sentence-case headings. Explain a term where it first appears.
- When a topic has code, include complete programs in `python`, `java` (class `Main`), `cpp` and `typescript` that print the same output. After the four blocks, write `All four print:` and the exact output in a `text` block. The checker compares it.
- Separate average, amortized and worst cases, and say what each depends on.
- Use a `text` block for a small diagram. Don't use raw HTML.
- Link only to lessons and problems that exist or are in the same batch.
- For a topic without code, replace the complexity section with the cost that matters, such as messages, latency or money.

### Accuracy

- Before you write "can't", "never", "only", "must" or "no way to", look for a counterexample.
- Test a general formula at its smallest parameters, such as b = 1 or n = 0, and with odd and even values.
- Run any claim about a runtime limit or a crash on the sandbox's version. Documentation can lag behind.
- Name the page that says it when you write "the documentation says".
- When a table defines terms, check every later example, and the lessons that you link to, against it.
- Check that the story of an example and its numeric limits can both be true.
- Run each counterexample in the text through the lesson's own algorithm.
- For "costs O(...) on input X", check whether the code stops early, and count the steps.
- Say what an expected bound assumes about the whole history, including deletions.
- When a library feature is optional, say so.
- In C++, delete copying, or define it, for a class that stores iterators or pointers into its own members.
- State the valid range of every parameter in the function comment, and try the value just outside it in all four languages.
- In Java and C++, check the width of each subexpression, and not only of the variable that receives it.
- Before you list a common mistake, make it in the lesson's own program and confirm that the output is wrong.
- When a claim holds for one variant, such as Lomuto partitioning, don't name the whole family.
- Compare the step-through figure with the text: the same variant, tie rule and problem. Otherwise add a sentence that links them. The figures are in `frontend/src/features/learn/visualizations/`.
- Don't name an example item after a term that the lesson defines.
- For a theorem, state its model and read its corollaries, not only the headline.
- In a space claim, count every allocation, including copies, the output and the call stack. State the base case with any recursion count.
- Write each language's code as that language's users would. Explain the differences, such as an overflow check that Python doesn't need.
- For a recursive Python program, measure the longest input that works and state at most a third of it. The frames per level differ between versions.
- When you give an exact operation count, count it in the program shown, including repeated tests.
- Give the valid range for formulas in tables too, not only for functions.
- When a common mistake gives a number, say exactly which line changes.
- When a claim is about JavaScript, check whether TypeScript accepts the code.
- For system design, name the capacity that an estimate is compared with, and check it against the sample answers in `content/system-design`.
- A version check protects only what was read in one snapshot, and only if every change to that content raises the version.
- When data moves or ownership changes, check stale reads as well as stale writes, and what a failover of the old owner forgets.
- Before you write "worst case", try every order of a small input. If a random placement shows a result, repeat it with other names or seeds.
- For each way to pick a server, ask what it does with one that fails quickly.
- When a process can be declared dead, ask what it does if it was only stalled and resumes at its next step.
- Search for the worst case of an approximate method with a script before you write "slightly".
- The wait in a backlog is the backlog divided by the service rate. It isn't the time that the overload has lasted.
- When you write "normally" or "by default" about a kind of product, name one product and its setting.
- Give each statement about a company's policy the month in which you read it.
- Check a "better" sample answer as strictly as code: is it true, and does it answer the question?
- After you introduce a structure such as STAR, label its parts in one example.
- In a quoted dialogue, put an empty `>` line between speakers, because single line breaks disappear.
- "Check first, then retry" isn't safe while the first request can still arrive.
- When you recommend a security setting, name the safe value and the value that turns it off. For a leaked secret, name everything to replace and revoke.
- When the programs in four languages do a step differently, the introduction must be true for all four.
- Run programs that start workers or child processes in the sandbox before the review. Never write the state of your own checks into a lesson.
- Run each command that undoes or recovers work with an uncommitted edit, a staged edit and an untracked file present. Say what happens to each.
- When you state a measurement, name the other indexes, settings and data that were present. Explain a query plan from its own counters.
- When a lesson says that two databases agree, run every query in both.
- When a class protects a rule, try `NaN` in TypeScript, and change the argument after the call.

### Coverage and length

- First list the three to five questions that interviewers ask most often on the topic. Cover each in the body with a method and its cost.
- Explain in the body, with its complexity, anything that the self-check tests.
- Define abbreviations and search terms at first use, such as CAS or CRDT. Give a short gloss for a structure that a later lesson explains.
- Use American spelling: neighbor, meters, color.
- Before you add a second example, check that another lesson doesn't already have it.
- Say each point once. "Common mistakes" adds something new.
- Keep the body under about 1,300 words without code. `minutes` is the words without code divided by 200, plus 3 if there is code, rounded up. Table pipes and bare punctuation aren't words.
- In the report, list every claim that you couldn't check against a source.

## Validate

1. Run `just check-content`. It must report 0 errors.
2. Run your files in the sandbox: `just check-solutions <port> <name> <files>`, with the port and name from your brief. It compares each program's output with the text. Run concurrent examples at least 20 times.
3. Check each claim about complexity, memory and concurrency against the language's own documentation.
