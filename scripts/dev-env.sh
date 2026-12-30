# shellcheck shell=bash
# Source this file to put the project-local toolchain on PATH. It also works from a linked git worktree.
_root="$(cd "$(git rev-parse --git-common-dir)/.." && pwd)"
export PATH="$_root/.tools/go/bin:$_root/.tools/bin:$PATH"
unset _root
