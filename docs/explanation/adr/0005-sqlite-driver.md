---
status: accepted
date: 2026-12-30
---

# Use modernc.org/sqlite

## Context and problem statement

The brief requires a pure-Go SQLite driver with FTS5.

## Considered options

- `modernc.org/sqlite`
- `github.com/ncruces/go-sqlite3`

## Decision outcome

Use `modernc.org/sqlite` 1.64.0, which has a stable 1.x API and works with `database/sql`. The initial migration ran on it with WAL mode, strict tables and an FTS5 prefix search. `oapi-codegen` 2.9.0 was tested in the same way and generates Go that compiles from our OpenAPI 3.1 contract.

### Consequences

- Good: no C compiler is needed to build the backend.
- Neutral: memory use has not been measured yet. Phase 1 checks it against the 150 MB budget.
