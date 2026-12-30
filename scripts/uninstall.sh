#!/usr/bin/env bash
# Removes the app's containers, networks and images. Asks separately before deleting user data and models.
set -euo pipefail
# shellcheck source=scripts/lib/common.sh
. "$(dirname "${BASH_SOURCE[0]}")/lib/common.sh"

usage() {
  cat <<'USAGE'
Usage: scripts/uninstall.sh [options]

  --yes             Don't ask. Keeps user data and models unless you add the options below.
  --delete-data     Also delete your progress, code, notes and chats
  --delete-models   Also delete downloaded models
  --help            Show this help
USAGE
}

yes=false delete_data='' delete_models=''
while [ $# -gt 0 ]; do
  case "$1" in
    --yes | -y) yes=true ;;
    --delete-data) delete_data=true ;;
    --delete-models) delete_models=true ;;
    --help | -h) usage; exit 0 ;;
    *) usage >&2; exit 2 ;;
  esac
  shift
done

require_docker
project="$(project_name)"
if [ "$yes" = false ]; then
  interactive || die "Use --yes to uninstall without a terminal."
  confirm "Remove the containers, networks and images of '$project'?" n || die "Nothing was removed."
  [ -n "$delete_data" ] || ! confirm "Also delete your progress, code, notes and chats? This can't be undone." n || delete_data=true
  [ -n "$delete_models" ] || ! confirm "Also delete downloaded models?" n || delete_models=true
fi

# Compose needs a .env file with tokens even to remove things.
ensure_env
stop_native_llm
dc --profile '*' down --remove-orphans
remove_sandbox_containers
images="$(docker images -q --filter "label=com.docker.compose.project=$project" | sort -u)"
# shellcheck disable=SC2086 # one argument per image
[ -z "$images" ] || docker rmi -f $images >/dev/null

if [ "$delete_data" = true ]; then
  volumes="$(docker volume ls -q --filter "label=com.docker.compose.project=$project")"
  # shellcheck disable=SC2086 # one argument per volume
  [ -z "$volumes" ] || docker volume rm $volumes >/dev/null
  say "Deleted your data."
else
  say "Kept your data in the Docker volume ${project}_app-data."
fi
if [ "$delete_models" = true ]; then
  for id in $(tier_ids); do
    file="$MODELS_DIR/$(tier_field "$id" file)"
    rm -f "$file" "$file.part"
  done
  rmdir "$MODELS_DIR" 2>/dev/null || say "Kept other files in $MODELS_DIR."
  say "Deleted the models."
elif [ -d "$MODELS_DIR" ]; then
  say "Kept models in $MODELS_DIR."
fi
rm -rf "$HOST_DIR" "$PRESETS_DIR" "$NATIVE_DIR" "$METAL_DIR"
rmdir "$ROOT/data" 2>/dev/null || true
rm -f "$ENV_FILE"
say "Uninstalled. The llama.cpp images stay, because other programs may use them. To list them, run: docker images ghcr.io/ggml-org/llama.cpp"
say "You can now delete this folder."
