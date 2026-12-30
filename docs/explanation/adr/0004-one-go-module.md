---
status: accepted
date: 2026-12-30
---

# Use one Go module with a shared problem package

## Context and problem statement

The backend, `sandbox-manager` and `content-check` all need Go code. The problem model, codec and input generators must behave the same everywhere. Go doesn't let code outside `backend/` import `backend/internal`.

## Considered options

- A module per component with copied code
- One module with `internal/problem` at the root

## Decision outcome

Use one module at the repository root. `internal/problem` holds the shared model. This adds one folder to the structure in the brief.

### Consequences

- Good: one lockfile and one definition of the codec.
- Bad: `sandbox-manager` could import more than it should. Keep its imports to a minimum and check them in review.
