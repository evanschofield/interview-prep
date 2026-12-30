---
name: author-lesson
description: Write and validate one lesson in content/lessons. Use when creating or changing a lesson.
---

# Author a lesson

Use `content/lessons/data-structures/hash-tables.md` as the model, and `schemas/lesson.schema.json` for the front matter.

## Write

Cover these in order: what it is and why interviewers ask, intuition with a concrete example, how it works, code, complexity with reasoning, common mistakes, when to use it and when not to. The self-check goes in the front matter.

- Write everything originally. Don't follow another site's or book's structure or examples.
- Active voice, second person, present tense and sentence-case headings. Explain a term where it first appears.
- When a topic has code, include complete programs in `python`, `java` (class `Main`), `cpp` and `typescript` that print the same output. After the four blocks, write `All four print:` and the exact output in a `text` block. The checker compares it.
- Separate average, amortized and worst cases, and say what each depends on.
- Use a `text` block for a small diagram. Don't use raw HTML.
- Link only to lessons and problems that exist or are in the same batch.
- For a topic without code, replace the complexity section with the cost that matters, such as messages, latency or money.

## Validate

1. Run `just check-content`. It must report 0 errors.
2. Run your files in the sandbox: `just check-solutions <port> <name> <files>`, with the port and name from your brief. It compares each program's output with the text. Run concurrent examples at least 20 times.
3. Check each claim about complexity, memory and concurrency against the language's own documentation.
