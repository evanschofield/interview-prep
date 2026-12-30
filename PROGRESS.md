# Progress

**Phase 1 is in progress.** Checkpoint A was approved on 2026-12-30. Integration branch: `phase-0-foundation`.

| Agent | State |
|---|---|
| `design-system` | Merged. 40 browser tests pass. Entry JS is 150 KB gzipped. |
| `backend-core` | Merged. All operations work against fakes. `backend/cmd/server/wire.go` still has to connect the tutor. |
| `platform-engineer` | Merged. The hardened app image serves the frontend with 30 MB of memory. Setup ran on Windows and WSL with stand-in services only. |
| `sandbox-engineer` | Merged and connected. All 24 reference solutions get the expected verdict through the real API. Fixing one bug: a container near its memory limit can run up to 71 s past the 3 s limit (6 of 40 runs). The fix, a second timer in `sandbox-manager`, is in progress on branch `worktree-agent-a8b24d3ebc329d853`. |
| `llm-engineer` | Finished, **not merged**: branch `worktree-agent-a567987506d8c7a44`, with the wiring as its last commit. Still to do: finish reviewing `guard.go`, `prompt.go` and `service.go`, check the judgments in `evals/tutor/results`, merge, and test with the real model. It misses one target: 2 of 106 locked conversations give away the key idea in words. |
| `coding-ui` | Merged. Run and Submit work in a browser with the real backend and sandbox in Python, Java, C++ and TypeScript. |
| `tutor-ui` | Merged. Tested against the mock API only. |

Before Phase 2: change `PUT /settings` to `PATCH`, because two pages that save at the same time can overwrite each other.

Before Checkpoint B: decide on the tutor agent's requests (`extra_hosts` for `host.docker.internal`, rapid fire explanations and related unsolved solutions as references, examples in `Page`), run setup with the real services, pass `TUTOR_TIER` from `.env` to the app as the first tier, add the macOS `llama-server` build to `config/models.json`, and check what CI's image scan reports.

Open items: gVisor is untested, the text that a lesson question quotes and the note on a withdrawn reply are lost on reload, bundled library license texts aren't in the build yet, and no screen reader has been tested, repeated headings can still get the same ID in rare cases (`markdownPlugins.ts` and `backend/internal/content/markdown.go` must change together), exports over 64 MB can't be imported again, and Windows idle memory without Docker was 130 MB.

## Done

- Contracts: `api/openapi.yaml`, `schemas/`, the SQLite migration and the driver protocol
- `internal/problem` (model, codec, generator, checks) and `tools/content-check`
- Frontend skeleton with a mock for every API operation. It shows component status only and has no feature pages.
- Sample content: 3 problems, 1 lesson, 5 rapid fire questions, 1 design prompt
- 16 subagents, 3 project skills, CI, `justfile`, licenses and 6 ADRs

## Verified

- All 24 sample solution runs gave the expected verdict in Python, Java, C++ and TypeScript, in the pinned images without network access. This used a throwaway harness, not the real sandbox.
- All four programs in the sample lesson print the output that the lesson states.
- The migration runs on `modernc.org/sqlite`, and `oapi-codegen` output from the contract compiles.
- The skeleton works in a browser with mock data and has no console errors.

## Not verified

- CI has not run, because nothing has been pushed.
- No model has been downloaded or tested. Tiers in `config/models.json` have `evaluated: false`, and their context sizes and VRAM limits are estimates.
- JavaScript solutions have not been run separately from TypeScript.
- Worktree settings have not been tried with a real subagent.
- macOS and native Linux are untested. Only Windows 11 with Docker Desktop is available.

## Next: Phase 1

1. Merge the wave 1 branches one at a time, and run `just check` after each.
2. After the tokens and shell are merged, start `coding-ui` and `tutor-ui`.
3. Stop at Checkpoint B with screenshots, sandbox attack results and early tutor results.

Notes for Phase 1:

- `platform-engineer`: add a script that installs the tools now in `.tools/` with checksum verification.
- `backend-core`: `tutor_endpoint` must accept loopback addresses only, or it becomes a way to send user data elsewhere.
- `sandbox-engineer`: calibrate the default time multipliers. The C++ brute force for `shortest-return` took 6.3 s against a 1 s limit on a fast desktop CPU.
- Class-design tests have no generator yet, so they can't include a large timed test.
