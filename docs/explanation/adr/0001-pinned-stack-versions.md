---
status: accepted
date: 2026-12-30
---

# Pin versions that work together, not the newest ones

## Context and problem statement

The brief asks for exact, current versions. Several newest releases don't work together or don't run on Node.js 22.18, which is installed on the development machine.

## Considered options

- Use the newest release of everything
- Use the newest set whose declared requirements agree

## Decision outcome

Use the newest set whose requirements agree. All versions were checked on 2026-12-30. The differences from the newest release are:

| Package | Pinned | Newest | Reason |
|---|---|---|---|
| TypeScript | 6.0.3 | 7.1.2 | `typescript-eslint` 8.79.0 requires a version below 6.1 |
| jsdom | 29.0.0 | 31.3.0 | Newer major versions need Node.js 22.22 or later |

`openapi-typescript` 7.13.0 declares support for TypeScript 5 only. An npm override lets it use 6.0.3, and its output compiles. `eslint-plugin-jsx-a11y` doesn't support ESLint 10, so axe checks in Playwright cover accessibility instead.

The Go toolchain is 1.27.5, `llama-server` is 1.2.0, and all container images are pinned by digest.

### Consequences

- Good: installs need no `--force`, and `npm audit` reports no known vulnerabilities.
- Bad: TypeScript 7's faster compiler has to wait for `typescript-eslint`.
