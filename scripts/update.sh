#!/usr/bin/env bash
# Gets the latest version, rebuilds and restarts. Keeps settings, data and models.
set -euo pipefail
# shellcheck source=scripts/lib/common.sh
. "$(dirname "${BASH_SOURCE[0]}")/lib/common.sh"

main() {
  local pull=true
  local -a setup_args=()
  while [ $# -gt 0 ]; do
    case "$1" in
      --no-pull) pull=false ;;
      --yes | -y) setup_args=(--yes) ;;
      --help | -h)
        say "Usage: scripts/update.sh [--no-pull] [--yes]"
        say "  --no-pull  Rebuild the version that is already here"
        say "  --yes      Don't ask, even when a new version needs another model download"
        exit 0
        ;;
      *) say "Unknown option '$1'. See scripts/update.sh --help." >&2; exit 2 ;;
    esac
    shift
  done
  [ -f "$ENV_FILE" ] || die "The app isn't set up. Run scripts/setup.sh first."
  if [ "$pull" = true ]; then
    step "Getting the latest version"
    git -C "$ROOT" rev-parse --abbrev-ref '@{upstream}' >/dev/null 2>&1 ||
      die "This branch has no remote to update from. To rebuild the current version, use --no-pull."
    [ -z "$(git -C "$ROOT" status --porcelain --untracked-files=no)" ] ||
      die "You have local changes. Commit or undo them first, or use --no-pull."
    git -C "$ROOT" pull --ff-only
  fi
  # Runs the new version of setup, which keeps everything that .env already says.
  exec bash "$ROOT/scripts/setup.sh" ${setup_args[@]+"${setup_args[@]}"}
}

# Bash reads scripts as it runs them, and the pull may replace this file. The exit keeps it from reading further.
main "$@"
exit
