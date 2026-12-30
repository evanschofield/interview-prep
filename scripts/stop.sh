#!/usr/bin/env bash
# Stops the app and keeps all data. Docker doesn't start it again until you run start.sh.
set -euo pipefail
# shellcheck source=scripts/lib/common.sh
. "$(dirname "${BASH_SOURCE[0]}")/lib/common.sh"

case "${1:-}" in
  '') ;;
  --help | -h) say "Usage: scripts/stop.sh"; exit 0 ;;
  *) say "Usage: scripts/stop.sh" >&2; exit 2 ;;
esac
[ -f "$ENV_FILE" ] || die "The app isn't set up."
stop_native_llm
require_docker
dc --profile tutor stop
remove_sandbox_containers
say "The app is stopped. Your data is kept."
