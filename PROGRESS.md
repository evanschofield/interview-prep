# Progress

**Phase 1 is ready for review at Checkpoint B.** Don't start Phase 2 before the user approves it. Checkpoint A was approved on 2026-12-30. Integration branch: `phase-0-foundation`.

| Agent | State |
|---|---|
| `design-system` | Merged. 40 browser tests pass. Entry JS is 150 KB gzipped. |
| `backend-core` | Merged. All operations work against fakes. `backend/cmd/server/wire.go` still has to connect the tutor. |
| `platform-engineer` | Merged. The hardened app image serves the frontend with 30 MB of memory. Setup ran on Windows and WSL with stand-in services only. |
| `sandbox-engineer` | Merged and connected. All 24 reference solutions get the expected verdict through the real API. A container could run up to 71 s past its limit. Since the fix, 40 repeats of four attack tests passed, and the output flood took at most 1.14 s. |
| `llm-engineer` | Merged, connected and tried with the real model in the merged app. No full solution leaked in 2 runs of 186 cases. By a strict reading, 3 and 4 of 106 locked conversations give away the key idea in words. See `docs/reference/tutor-evaluation.md`. |
| `coding-ui` | Merged. Run and Submit work in a browser with the real backend and sandbox in Python, Java, C++ and TypeScript. |
| `tutor-ui` | Merged. Chat and hints work in a browser with the real model. Stop, Retry and Clear are tested against the mock API only. |

Before Phase 2: change `PUT /settings` to `PATCH`, because two pages that save at the same time can overwrite each other. Also add the macOS `llama-server` build to `config/models.json` and its schema.

Checkpoint B checks, on Windows 11 with Docker Desktop and an RTX 5070 Ti:

- Setup ran from a fresh clone. Docker's build cache was warm and the model file was linked in, so a first download and build were not timed.
- The exit test passed in Chromium: Run and Submit in four languages, hints with highlights, chat, and solutions after confirming.
- The first hint took 64 s, because the model took 58 s to load. The second took 3 s.
- `just check`, 94 browser tests and the full attack suite pass. Image scans found no high or critical vulnerability that has a fix.

Open items: on a lesson or app page a learner can paste a problem and ask for its solution (checking replies against all unsolved solutions could reject normal lesson code, so this needs a decision), Settings doesn't show which tier setup chose, gVisor is untested, the text that a lesson question quotes and the note on a withdrawn reply are lost on reload, bundled library license texts aren't in the build yet, and no screen reader has been tested, repeated headings can still get the same ID in rare cases (`markdownPlugins.ts` and `backend/internal/content/markdown.go` must change together), exports over 64 MB can't be imported again, and Windows idle memory without Docker was 130 MB.

## Done

- Contracts: `api/openapi.yaml`, `schemas/`, the SQLite migration and the driver protocol
- `internal/problem` (model, codec, generator, checks) and `tools/content-check`
- Frontend with a mock for every API operation
- Sample content: 3 problems, 1 lesson, 5 rapid fire questions, 1 design prompt
- 16 subagents, 3 project skills, CI, `justfile`, licenses and 6 ADRs

## Verified

- All 24 sample solution runs gave the expected verdict in Python, Java, C++ and TypeScript, in the pinned images without network access. This used a throwaway harness, not the real sandbox.
- All four programs in the sample lesson print the output that the lesson states.
- The migration runs on `modernc.org/sqlite`, and `oapi-codegen` output from the contract compiles.
- The skeleton works in a browser with mock data and has no console errors.

## Not verified

- CI has not run, because nothing has been pushed.
- Only the 12 GB tier has been downloaded and tested. Context sizes and VRAM limits of the other tiers are estimates.
- JavaScript solutions have not been run separately from TypeScript.
- macOS and native Linux are untested. Only Windows 11 with Docker Desktop is available.

## Next

Wait for approval of Checkpoint B. Then do the items under "Before Phase 2" and start Phase 2.

Class-design tests have no generator yet, so they can't include a large timed test.
