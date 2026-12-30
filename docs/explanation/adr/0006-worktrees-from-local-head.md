---
status: accepted
date: 2026-12-30
---

# Start subagent worktrees from the local HEAD

## Context and problem statement

Subagents work in separate Git worktrees. By default, Claude Code creates those from the remote default branch, which doesn't have local commits. `PROMPT.md` is also ignored by Git, so a worktree wouldn't contain it.

## Considered options

- Push before every wave
- Set `worktree.baseRef` to `head` and copy `PROMPT.md` with `.worktreeinclude`

## Decision outcome

Set `worktree.baseRef` to `head` in `.claude/settings.json`, and list `PROMPT.md` in `.worktreeinclude`. Each subagent also confirms that the expected commit is present before it starts.

### Consequences

- Good: nothing has to be pushed.
- Bad: the lead must commit before starting a wave.
