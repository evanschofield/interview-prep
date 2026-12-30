---
name: verify-ui
description: Check a page of the running app in a real browser with Playwright. Use after any interface change.
---

# Verify the interface

1. Start the app. For mock data, run `npm run dev:mock` in `frontend/` in the background and open `http://127.0.0.1:5173`. If the port is taken, another worktree is using it. Pass a different one with `-- --port 5174`.
2. Open the page. The mock worker starts first, so wait for the page's heading before you take a snapshot.
3. Take screenshots at 1440x900 and 1024x768. For lessons and rapid fire, also use 390x844. Save them under `test-results/`, which Git ignores.
4. Look at each screenshot and compare it with section 10 of `PROMPT.md`, including the "Do not use" list.
5. Read the console. There must be no errors or warnings.
6. Go through the page with only the keyboard. Focus must be visible and in a sensible order.
7. Check the empty, loading, error and offline states. In mock code, a comment with `mock:wrong_answer`, `mock:compile_error`, `mock:runtime_error` or `mock:time_limit_exceeded` produces that result.
8. Stop the server that you started.

Report what you saw, with the screenshot paths. Don't report a check that you skipped as passed.
