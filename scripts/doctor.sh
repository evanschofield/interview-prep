#!/usr/bin/env bash
# Finds common problems and suggests fixes. Changes nothing. Exits with 1 when it finds a problem.
set -euo pipefail
# shellcheck source=scripts/lib/common.sh
. "$(dirname "${BASH_SOURCE[0]}")/lib/common.sh"

verify_model=false
case "${1:-}" in
  '') ;;
  --verify-model) verify_model=true ;;
  --help | -h)
    say "Usage: scripts/doctor.sh [--verify-model]"
    say "  --verify-model  Also compare the model with its checksum, which takes up to a minute"
    exit 0
    ;;
  *) say "Usage: scripts/doctor.sh [--verify-model]" >&2; exit 2 ;;
esac

failures=0
ok() { printf '  ok    %s\n' "$1"; }
note() { printf '  note  %s\n        %s\n' "$1" "$2"; }
bad() {
  printf '  FAIL  %s\n        Fix: %s\n' "$1" "$2"
  failures=$((failures + 1))
}
finish() {
  say ""
  if [ "$failures" -eq 0 ]; then say "No problems found."; exit 0; fi
  say "Problems found: $failures"
  exit 1
}

# Prints the state and health of a service, such as "running healthy". Empty when it has no container.
service_state() {
  local id
  id="$(dc --profile tutor ps -aq "$1" 2>/dev/null | head -n 1)"
  [ -z "$id" ] || docker inspect --format '{{.State.Status}} {{if .State.Health}}{{.State.Health.Status}}{{end}}' "$id"
}

check_service() {
  local state
  state="$(service_state "$1")"
  case "$state" in
    'running healthy' | 'running ') ok "$1 is running" ;;
    'running starting') note "$1 is still starting" "Wait a minute and run doctor again." ;;
    '') bad "$1 has no container" "Run scripts/start.sh." ;;
    *) bad "$1 is $state" "Read its log with: docker compose logs $1. Then run scripts/start.sh." ;;
  esac
}

say "Docker"
problem="$(docker_problem)"
if [ -n "$problem" ]; then
  bad "Docker isn't usable" "$problem"
  finish
fi
ok "Docker $(docker version --format '{{.Server.Version}}') with Compose $(docker compose version --short)"
memory=$(($(docker info --format '{{.MemTotal}}') / 1048576))
if [ "$memory" -ge 6000 ]; then ok "Docker has $((memory / 1024)) GB of memory"; else
  note "Docker has only $memory MB of memory" "Give it at least 6 GB in the Docker Desktop settings."
fi
free="$(free_disk_mb "$ROOT")"
if [ "$free" -ge 5000 ]; then ok "$((free / 1024)) GB of disk space is free"; else
  bad "Only $free MB of disk space is free" "Free some space. 'docker builder prune' removes the build cache of all your projects."
fi

say "Setup"
if [ ! -f "$ENV_FILE" ]; then
  bad "The app isn't set up" "Run scripts/setup.sh."
  finish
fi
if [ -n "$(env_get SANDBOX_TOKEN)" ] && [ -n "$(env_get LLM_API_KEY)" ]; then ok "Tokens are set"; else
  bad "A token is missing in .env" "Run scripts/setup.sh. It fills in missing tokens."
fi
if env_is_private; then ok "Only you can read .env"; else
  note "Other users may be able to read .env" "Run: chmod 600 .env. This has no effect on Windows drives in WSL."
fi
if dc config --quiet 2>/dev/null; then ok "The Compose configuration is valid"; else
  bad "The Compose configuration isn't valid" "Run scripts/setup.sh. For details, run: docker compose config --quiet"
fi
prefix="$(sandbox_image_prefix)"
for name in python java cpp typescript; do
  if docker image inspect "$prefix-$name:local" >/dev/null 2>&1; then ok "The $name image exists"; else
    bad "The $name image is missing" "Run scripts/setup.sh to build it."
  fi
done

say "App"
check_service sandbox-manager
check_service app
port="$(env_get APP_PORT)"
if port_is_ours "$port"; then
  if curl --noproxy '*' --silent --fail --max-time 5 --output /dev/null "http://127.0.0.1:$port/api/v1/health"; then
    ok "The app answers at $(app_url)"
  else
    bad "The app doesn't answer on port $port" "Read its log with: docker compose logs app"
  fi
elif port_in_use "$port"; then
  bad "Another program uses port $port" "Stop that program, or choose another port with: scripts/setup.sh --port 8080"
fi

say "Tutor"
tier="$(env_get TUTOR_TIER)"
gpu="$(env_get TUTOR_GPU)"
if [ "${tier:-none}" = none ]; then
  ok "No tutor model is installed, by choice. To add one, run scripts/setup.sh with --tier and an ID from config/models.json."
  finish
fi
if ! tier_exists "$tier"; then
  bad "Tier '$tier' no longer exists" "Run scripts/setup.sh and choose another one."
  finish
fi
file="$MODELS_DIR/$(tier_field "$tier" file)"
if ! tier_is_downloaded "$tier"; then
  bad "The model file is missing or incomplete" "Run: scripts/setup.sh --tier $tier"
elif [ "$verify_model" = true ] && [ "$(sha256_of "$file")" != "$(tier_field "$tier" sha256)" ]; then
  bad "The model file is damaged" "Delete $file and run: scripts/setup.sh --tier $tier"
else
  ok "$(tier_field "$tier" model_name) is downloaded"
fi
if [ "$gpu" = metal ]; then
  if native_pid >/dev/null && curl --noproxy '*' --silent --fail --max-time 5 --output /dev/null http://127.0.0.1:8081/health; then
    ok "llama-server is running"
  else
    bad "llama-server isn't running" "Run scripts/start.sh. Its log is $NATIVE_DIR/llama-server.log. It doesn't start by itself after a restart."
  fi
else
  check_service llm
  if [ "$gpu" != cpu ] && [ "$(service_state llm)" = 'running healthy' ]; then
    if dc exec -T llm /app/llama-server --list-devices 2>/dev/null | grep -iE 'cuda|vulkan' >/dev/null; then ok "The tutor can use the GPU"; else
      bad "The tutor can't use the GPU" "Update the GPU driver and restart Docker, or run: scripts/setup.sh --gpu cpu"
    fi
  elif [ "$gpu" = cpu ]; then
    note "The tutor runs on the CPU, so replies are slow" "If this computer has a supported GPU, run scripts/setup.sh again."
  fi
fi
finish
