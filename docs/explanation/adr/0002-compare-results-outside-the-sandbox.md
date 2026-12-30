---
status: accepted
date: 2026-12-30
---

# Compare results outside the sandbox

## Context and problem statement

User code runs in the same process as the test driver, so it can write to the driver's result channel. A random nonce alone can't stop code in the same process from finding and using it.

## Considered options

- Send expected outputs to the container and return pass or fail
- Return raw outputs and compare them in the backend

## Decision outcome

Return raw outputs and compare them in the backend. Expected outputs never enter a container. A separate runner process owns the nonce and frames the results, and makes itself unreadable to the user's program.

### Consequences

- Good: a forged result is only a wrong answer, and hidden expected outputs can't be read or printed.
- Good: comparators are written once in Go instead of once per language.
- Bad: outputs cross the container boundary, so they need a size limit.
