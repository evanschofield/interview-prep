---
name: author-question
description: Write and validate system design prompts in content/system-design and rapid fire questions in content/rapid-fire. Use when creating or changing either.
---

# Author design prompts and rapid fire questions

`docs/reference/content-plan.md` assigns IDs, topics and categories. All text is Markdown. Put code in backticks, or in a fenced block if it has more than one line. Write everything originally.

## System design prompts

Use `content/system-design/clinic-reminders.yaml` as the model and `schemas/system-design.schema.json` as the definition. Invent a scenario with constraints that the usual memorized answer doesn't fit.

Check the sample answer against these questions, because this is where mistakes hide:

1. **Data:** does the API receive, and the data model store, every fact that a later stage uses?
2. **Crashes:** for each pair of consecutive steps, including commands to devices and refunds, which stored row lets recovery continue?
3. **Order:** if two consumers read one log, does either depend on the other's output? State the order if so.
4. **Parts:** if an entity has parts, such as sensors or items, does a clarification say how the rule combines them? Size and key the state at that level.
5. **Secrets:** if a secret protects data, can the same data be reached another way, such as the destination address, logs, caches or history?
6. **Durability:** where you promise that acknowledged data survives, which replication mode makes that true, and what does it cost?
7. **Clocks and lag:** what happens to late, repeated and wrongly timed data, and when the system itself falls behind?
8. **Follow-ups:** can each one be answered from the sample answer?
9. **Races:** if two actions exclude each other, such as confirm and cancel, are both decided on the same row?
10. **Restore:** after a restore from backup, which numbers, cursors, logs or marks held elsewhere are ahead of the database?
11. **Reused numbers:** can a version or sequence number restart, for example when its row is deleted and created again?
12. **Check and read:** are permission and data read in one statement, and again after any wait?
13. **Busy rows:** how many callers want each lock at the peak, and is the lock needed at all?
14. **States:** what moves an entity out of every state?
15. **Isolation:** if an argument needs a fresh read, which isolation level or constraint makes it true?
16. **Devices:** does the design rely on a phone running a background task on time? Phones don't promise that.
17. **Coverage:** does the sample answer handle every clarification?
18. **Stalls:** is each expiry computed from when the data was read, and not from when it is used? A server can pause between any two lines.
19. **Full updates:** does each request that replaces a list or a setting carry the version that it was based on?
20. **Failover:** which standby may be promoted, and what stops the old primary from accepting writes and serving reads?
21. **Handover:** when one part tells another, does it repeat until the work is done, or only until it was heard?
22. **Size limits:** does a value with a limit still fit at its busiest, with everything that it retains?
23. **Same instant:** what happens when two events have equal timestamps, for example when the clocks change?
24. **Capacity:** does each stated capacity name its unit, such as commits or rows? Does "one database isn't enough" survive batching, a cache or a filter? If the gap is under 5 times, give a second reason.
25. **Replay:** if safety depends on every server computing the same result, how does a code change roll out?
26. **Restored jobs and settings:** after a restore, which scheduled jobs run again and create a new ID for something that others already applied? Does the recovery cover settings such as budgets, limits and pauses, or only events?
27. **Proof of completeness:** if the design says that nothing is missing, what could disappear without the observer ever knowing that it existed? Whose clock does the proof use?
28. **Copies between databases:** which row records that a copy is outstanding? Is the copying time part of the promised limit? When a worker deletes such a row, does it delete only the version that it handled? Before you add copies, ask whether data that is checked together can live in one database.
29. **Compared pairs:** for a pair such as generation and revision, which one is compared first?
30. **Lock order:** when one transaction updates several shared rows, in which order does it lock them?
31. **Too late to act:** when a plan is recalculated, is there still time to carry it out?
32. **Units in formulas:** does each formula combine the same units, for example money with money and not with a count?

A sample answer is what a strong candidate can explain in 45 minutes. If a part needs many special cases to be right, choose a simpler design and name its cost.

Never claim exactly-once delivery over a network.

- **Estimates:** build record sizes from a list of fields plus row, index and copy overhead. Name any compression that you assume. Recompute every number with a script.
- **Stage guidance** is neutral and doesn't point at rubric items or name the key insight. Clarifications don't name the solution.
- **Rubric:** a person can mark each item from written notes. In `look_for`, separate what is required from what is extra. No required point may reject one of your own alternatives, or need a number that the prompt never gives.

## Rapid fire questions

Use `content/rapid-fire/hash-tables.yaml` as the model and `schemas/rapid-fire.schema.json` as the definition.

- One answer is right, and an expert wouldn't dispute it. Name the assumption it depends on: average or worst case, the variant, or the implementation and version.
- Wrong options are the same kind of thing as the right one, plausible, and wrong for a clear reason. The right option isn't the only one that repeats the key idea of the prompt, and isn't regularly the longest or the shortest.
- The explanation teaches why, including the step that people miss.
- Mix true and false answers. A `true_false` prompt asks for a reason.
- Check language-specific claims in the documentation or source code.
- The app shuffles options. Quote an option, and never refer to its position.
- Use Θ in complexity questions, or ask for the tightest bound. A looser O bound is also true.
- Recompute the numbers in explanations too, including those about wrong options.
- For a lookup, say whether the item is present.
- Compare with the lesson's `self_check` and example data. Renamed letters are still a copy. Then search all topic files for the same idea.
- The linked lesson must cover the idea.
- Don't use a dash as a colon, above all near numbers.
- Don't ask "about how many" when two options are close together.
- When a wrong option is another strategy, show by argument or simulation that it fails under the stated numbers.
- In SQL, use literals that match the column type.
- If the explanation relies on a condition, the prompt states it.
- Security advice is at least as strict as the lesson.
- In interview questions, at least one wrong option is honest and reasonable, but weaker for the stated goal.
- Open the official documentation for claims about a product or standard, and name the version.

## Validate

1. Run `just check-content`. It must report 0 errors.
2. Go through your questions again from the prompts alone. Answer each one, then compare.
