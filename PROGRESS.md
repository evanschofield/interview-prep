# Progress

**Phase 2 is in progress.** Checkpoint B was approved on 2026-12-30. Integration branch: `phase-0-foundation`. `docs/reference/content-plan.md` assigns IDs, slugs and topics.

## Phase 2

- Merged: the study pages (Learn, system design, rapid fire, home, progress and settings). The design review shows the drawing.
- The user chose the full content plan on 2026-12-31. State of the running work, none of it merged:
  - `llm-engineer` evaluates `small` and `8gb`: the code is done, but no tier has a complete run on it. Preliminary: both leak more than Gemma, and `small` often blames the wrong line. Commit `07a1988` changes shared prompts and safeguards, so don't merge it before Gemma's cases have run again. This needs Docker, about 90 minutes, and a graphics card that nothing else uses.
  - `dataset-importer`: the first bank has 534 problems. An independent review found 5 faulty ones in 50 (limit: 2), mostly renamed copies of known problems, so it isn't merged. The agent is fixing that. The other allowed subsets were evaluated and add too little. The user must decide on the size: the brief asks for 1,000, and the reviewer recommends 150 to 200 good ones.
  - System design lessons (`lesson-070` to `lesson-076`, `lesson-078` to `lesson-083`): written. All are reviewed, all findings are fixed, and the lead has read the changes. They are on `worktree-agent-a8be06733148e0df2` at `02f1529`. Four lessons still need `just check-solutions` when Docker is back.
  - Rapid fire: the 15 remaining topics on data structures and algorithms are being written by two authors (about 270 questions). The other 14 topics wait for their lessons, except `interview-skills`.
  - Core computer science lessons (`lesson-090`, `lesson-092` to `lesson-103`): being written by two authors.
  - Core problems batch 1 (`core-0023` to `core-0029`, `core-0040` to `core-0042`): findings fixed. Seven files still need `just check-solutions` when Docker is back.
- Batches started before commit `f728f40` had no web search, so the lead searches for them. Later author agents search themselves.
- Merged after review: 8 pilot problems, 47 lessons (5 pilot, 3 foundations, 16 data structures, 19 algorithms, 4 interview), 25 design prompts and 15 rapid fire questions. The reviews found wrong statements and failure cases, so their rules are now in the `author-lesson` and `author-question` skills.
- All 26 design prompts are merged. Easy ones are still scarce (4 of 26). After the last review of batch 3, `sd-016` was redesigned and `sd-020` to `sd-026` got small fixes. The lead read `sd-016`, `sd-022` and `sd-024` in full, but no reviewer saw these last changes.
- The user approved pushing and merging to GitHub on 2026-12-31. The repository is public. Push after `just check` passes.
- The first run on GitHub (2026-12-31, `f326b7b`) failed in four places. Fixed: a data race in a manager test, and image scans that couldn't find their image. The browser tests and `backend/internal/execution` with the sandbox also failed, and passed in the next run (`da2dbfc`) without a fix aimed at them. They may be unreliable on slow machines. If they fail again, the annotations show which test.
- Docker's engine stopped on this computer at 12:08 on 2026-12-31, probably a crash. The browser tests in a Linux container were still running then.
- Every batch gets an independent review before it is merged. Rapid fire questions wait for the lessons that they link to.
- Originality is partly checked by web search: the 8 pilot problems, 18 design prompts, and the main comparisons or examples in 2 pilot lessons and 5 lessons of batch 1, and 4 of the new comparisons in the second data structure batch. The rest still needs a search before the release. Open points:
  - `holiday-rail-sale` (`sd-014`) shares its topic with the common "Design 12306" exercise. Compared with the one published text that could be read in full: seat model, entry, holds and payment all differ, so it stays.
  - `parcel-tracking-links` must be compared by hand with "System Design Drill Day 14" on c-sharpcorner.com, which also uses short links in order messages. The site refuses automated requests.
- Check `sd-001`, `sd-002`, `sd-010` and `sd-012` against questions 10 to 32 of the `author-question` skill, which came from later reviews. Check the design prompts of batch 1 against questions 17 to 32, and those of batch 2 against questions 26 to 32.
- When all lessons are merged, add the missing links between lessons, problems, prompts and questions.
- Once, Ctrl+Enter in an edited lesson example did nothing. It didn't happen again in 40 tries, so the cause is unknown. A separate focus bug after "Reset" is fixed.
- The author replaced figure data that resembled published examples, judging from memory without a web search.
- For the Phase 3 review: Excalidraw's image export logs two Content Security Policy violations but works, and the study pages were tested only in Chromium and not in the Docker image.
- The user approved the downloads of Qwen3.5 4B (`small`) and 9B (`8gb`) on 2026-12-30. The 24 GB tier stays unevaluated.

## Phase 1

| Agent | State |
|---|---|
| `design-system` | Merged. 40 browser tests pass. Entry JS is 150 KB gzipped. |
| `backend-core` | Merged. The sandbox and tutor are connected. |
| `platform-engineer` | Merged. The hardened app image serves the frontend with 30 MB of memory. Setup and uninstall ran on Windows with the real services, and on WSL with stand-ins only. |
| `sandbox-engineer` | Merged and connected. All 24 reference solutions get the expected verdict through the real API. A container could run up to 71 s past its limit. Since the fix, 40 repeats of four attack tests passed, and the output flood took at most 1.14 s. |
| `llm-engineer` | Merged, connected and tried with the real model in the merged app. No full solution leaked in 2 runs of 186 cases. By a strict reading, 3 and 4 of 106 locked conversations give away the key idea in words. See `docs/reference/tutor-evaluation.md`. |
| `coding-ui` | Merged. Run and Submit work in a browser with the real backend and sandbox in Python, Java, C++ and TypeScript. |
| `tutor-ui` | Merged. Chat and hints work in a browser with the real model. Stop, Retry and Clear are tested against the mock API only. |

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

Review and merge the running batches one at a time, and run `just check` and `just check-solutions` after each. Then assign the next rows of the content plan.
