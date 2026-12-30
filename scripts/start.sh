#!/usr/bin/env bash
# Starts the app.
set -euo pipefail
# shellcheck source=scripts/lib/common.sh
. "$(dirname "${BASH_SOURCE[0]}")/lib/common.sh"

case "${1:-}" in
  '') ;;
  --help | -h) say "Usage: scripts/start.sh"; exit 0 ;;
  *) say "Usage: scripts/start.sh" >&2; exit 2 ;;
esac
[ -f "$ENV_FILE" ] || die "The app isn't set up. Run scripts/setup.sh first."
require_docker
start_app
say "The app is running at $(app_url)"
