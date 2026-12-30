#!/usr/bin/env bash
# Sets up and starts the app on macOS, Linux or WSL. Safe to run again: it keeps tokens, data and finished downloads.
set -euo pipefail
# shellcheck source=scripts/lib/common.sh
. "$(dirname "${BASH_SOURCE[0]}")/lib/common.sh"

# Language images and build cache
IMAGES_DISK_MB=12000

usage() {
  cat <<'USAGE'
Usage: scripts/setup.sh [options]

  --tier ID     Install this tutor model without asking. IDs are in config/models.json.
  --no-tutor    Install without a tutor model
  --yes         Accept the recommended model, or the one you chose before, and any suggested port
  --port N      Serve the app on this port. The default is 80.
  --gpu TYPE    Override GPU detection: cpu, cuda, vulkan or metal. Setup remembers it until you use auto.
  --no-start    Prepare everything, but don't start the app
  --help        Show this help

Without a terminal, use --yes, --tier or --no-tutor.
USAGE
}

usage_error() {
  printf 'Error: %s\n\n' "$1" >&2
  usage >&2
  exit 2
}

parse_args() {
  OPT_TIER='' OPT_YES=false OPT_PORT='' OPT_GPU='' OPT_START=true
  while [ $# -gt 0 ]; do
    case "$1" in
      --tier=* | --port=* | --gpu=*)
        local option="${1%%=*}" argument="${1#*=}"
        shift
        set -- "$option" "$argument" "$@"
        continue
        ;;
      --tier | --port | --gpu)
        [ $# -ge 2 ] && [ -n "$2" ] || usage_error "$1 needs a value."
        ;;
    esac
    case "$1" in
      --tier)
        [ "$OPT_TIER" != none ] || usage_error "Use either --tier or --no-tutor."
        tier_exists "$2" || usage_error "Unknown tier '$2'. Available: $(tier_ids | tr '\n' ' ')"
        OPT_TIER="$2"
        shift
        ;;
      --port)
        valid_port "$2" || usage_error "'$2' isn't a port number."
        OPT_PORT="$2"
        shift
        ;;
      --gpu)
        case "$2" in auto | cpu | cuda | vulkan | metal) OPT_GPU="$2" ;; *) usage_error "Unknown GPU type '$2'." ;; esac
        shift
        ;;
      --no-tutor)
        [ -z "$OPT_TIER" ] || [ "$OPT_TIER" = none ] || usage_error "Use either --tier or --no-tutor."
        OPT_TIER=none
        ;;
      --yes | -y) OPT_YES=true ;;
      --no-start) OPT_START=false ;;
      --help | -h)
        usage
        exit 0
        ;;
      *) usage_error "Unknown option '$1'." ;;
    esac
    shift
  done
}

# Sets PORT.
choose_port() {
  local free
  PORT="${OPT_PORT:-$(env_get APP_PORT)}"
  PORT="${PORT:-80}"
  valid_port "$PORT" || die "APP_PORT in .env isn't a port number."
  # Rootless Docker can't publish ports below 1024.
  if port_available "$PORT" && ! { [ "$PORT" -lt 1024 ] && docker_is_rootless; }; then return; fi
  [ -z "$OPT_PORT" ] || die "Port $PORT isn't available. Choose another one with --port."
  free="$(next_free_port)" || die "Port $PORT and the usual alternatives are in use. Choose one with --port."
  if [ "$OPT_YES" = false ] && interactive; then
    confirm "Port $PORT isn't available. Use $free instead?" y || die "Choose a port with --port."
  else
    say "Port $PORT isn't available. Using $free instead."
  fi
  PORT="$free"
}

# choose_gpu GPUS sets GPU, GPU_MEMORY and GPU_OVERRIDE.
choose_gpu() {
  local best
  GPU_OVERRIDE="${OPT_GPU:-$(env_get TUTOR_GPU_OVERRIDE)}"
  [ "$GPU_OVERRIDE" != auto ] || GPU_OVERRIDE=''
  best="$(best_gpu "$1")"
  GPU="${best%%	*}"
  GPU_MEMORY="${best##*	}"
  if [ -n "$GPU_OVERRIDE" ] && [ "$GPU_OVERRIDE" != "$GPU" ]; then
    GPU="$GPU_OVERRIDE"
    GPU_MEMORY="$(printf '%s\n' "$1" | awk -F'\t' -v b="$GPU" '$1 == b && $2 + 0 > m { m = $2 + 0 } END { print m + 0 }')"
  fi
  if [ "$GPU" = metal ] && { [ "$(host_os)" != macos ] || [ "$(uname -m)" != arm64 ]; }; then
    die "Metal needs a Mac with Apple Silicon."
  fi
  case "$GPU" in
    cuda | vulkan) [ "$(host_os)" = linux ] || die "Containers on macOS can't use the GPU. Use --gpu metal or --gpu cpu." ;;
  esac
  if [ "$GPU" = cuda ] && ! docker_has_nvidia; then
    warn "Docker can't use the NVIDIA GPU, so the tutor will use the CPU. To use the GPU, install the NVIDIA Container Toolkit and run setup again: https://docs.nvidia.com/datacenter/cloud-native/container-toolkit/latest/install-guide.html"
    GPU=cpu GPU_MEMORY=0
  fi
  if [ "$GPU" = vulkan ] && [ ! -d /dev/dri ]; then
    warn "/dev/dri is missing, so the tutor will use the CPU."
    GPU=cpu GPU_MEMORY=0
  fi
}

# Sets TIER to a tier ID or "none".
choose_tier() {
  local recommended previous answer
  recommended="$(recommend_tier "$GPU_MEMORY")"
  previous="$(env_get TUTOR_TIER)"
  if [ -n "$OPT_TIER" ]; then
    TIER="$OPT_TIER"
    return
  fi
  if [ "$previous" = none ]; then
    TIER=none
    say "Keeping your choice: no tutor model. To add one, use --tier."
    return
  fi
  if [ -n "$previous" ] && tier_exists "$previous" && { tier_is_downloaded "$previous" || [ "$OPT_YES" = true ]; }; then
    TIER="$previous"
    say "Keeping your choice: $(tier_field "$TIER" model_name). To change it, use --tier or --no-tutor."
    return
  fi
  if [ "$OPT_YES" = true ]; then
    TIER="$recommended"
    return
  fi
  interactive || die "Choose a tutor model with --tier, accept the recommended one with --yes, or skip it with --no-tutor."
  say "The tutor runs a language model on this computer. Choose one to download from huggingface.co:"
  say ""
  print_tiers "$recommended"
  say "  none   No tutor. Written hints still work."
  say ""
  while :; do
    read -r -p "Model [$recommended]: " answer || die "No answer. Nothing was downloaded."
    TIER="${answer:-$recommended}"
    if [ "$TIER" = none ] || tier_exists "$TIER"; then return; fi
    say "Type one of: $(tier_ids | tr '\n' ' ')none"
  done
}

check_disk() {
  local models=1000 images="$IMAGES_DISK_MB" store
  if [ "$TIER" != none ]; then
    tier_is_downloaded "$TIER" || models=$((models + $(tier_field "$TIER" size_bytes) / 1048576))
    [ "$GPU" != cuda ] || images=$((images + 8000))
  fi
  # Nothing large is left to create once the images exist.
  [ -z "$(dc images -q app 2>/dev/null)" ] || images=2000
  store="$(docker_store)"
  if [ "$(disk_of "$store")" = "$(disk_of "$ROOT")" ]; then
    require_disk "$ROOT" $((models + images)) "the app"
  else
    require_disk "$ROOT" "$models" "the app"
    require_disk "$store" "$images" "Docker images"
  fi
}

require_disk() { # FOLDER MB PURPOSE
  local free
  free="$(free_disk_mb "$1")"
  [ "$free" -ge "$2" ] || die "About $(($2 / 1000)) GB of free disk space is needed for $3, and the disk of $1 has $((free / 1000)) GB."
}

# The container runs as the owner of ./models, because it downloads models that the user picks in Settings.
configure_user() {
  local uid gid
  uid="$(id -u)" gid="$(id -g)"
  if [ "$(host_os)" = macos ]; then
    uid=65532 gid=65532 # Docker Desktop maps file ownership itself.
  elif docker_is_rootless; then
    uid=0 gid=0 # Root in a rootless container is the user on the host.
    env_set DOCKER_SOCKET "${XDG_RUNTIME_DIR:-/run/user/$(id -u)}/docker.sock"
  elif [ "$uid" -eq 0 ]; then
    uid=65532 gid=65532
    chown "$uid:$gid" "$MODELS_DIR"
  fi
  env_set APP_UID "$uid"
  env_set APP_GID "$gid"
}

configure_tutor() {
  local files=compose.yaml profiles='' memory
  if [ "$TIER" != none ]; then
    case "$GPU" in
      metal) files=compose.yaml:compose.metal.yaml ;;
      cpu) profiles=tutor ;;
      *) files="compose.yaml:compose.$GPU.yaml" profiles=tutor ;;
    esac
    # Leave a quarter of Docker's memory to the app and the sandbox.
    memory="$(docker info --format '{{.MemTotal}}')"
    env_set LLM_MEMORY "$((memory * 3 / 4 / 1048576))m"
    env_set LLM_FLAGS "$(common_flags)"
  fi
  env_set COMPOSE_PATH_SEPARATOR :
  env_set COMPOSE_FILE "$files"
  env_set COMPOSE_PROFILES "$profiles"
  env_set TUTOR_GPU "$GPU"
  env_set TUTOR_GPU_OVERRIDE "$GPU_OVERRIDE"
  env_set TUTOR_TIER "$TIER"
}

main() {
  local os gpus
  parse_args "$@"
  os="$(host_os)"
  [ "$os" != unsupported ] || die "On Windows, run scripts\\setup.ps1 in PowerShell."

  step "Checking Docker"
  require_docker
  say "Docker is ready."

  step "Checking hardware"
  gpus="$(detect_gpus)"
  choose_gpu "$gpus"
  mkdir -p "$HOST_DIR" "$MODELS_DIR"
  # A GPU that the tutor can't use would lead the app to recommend a model that is too large.
  [ "$GPU" != cpu ] || gpus=''
  hardware_json "$gpus" >"$HOST_DIR/hardware.json"
  say "$os, $((($(ram_mb) + 512) / 1024)) GB of RAM, tutor on $GPU$([ "$GPU" = cpu ] || echo " with $(((GPU_MEMORY + 512) / 1024)) GB")"

  step "Choosing a tutor model"
  choose_tier
  if [ "$TIER" = none ]; then say "No tutor model."; else
    say "$(tier_field "$TIER" model_name), $(gigabytes "$(tier_field "$TIER" size_bytes)"), $(tier_field "$TIER" license) license"
    if [ "$os" = macos ] && [ "$(ram_mb)" -le 16384 ] && [ "$TIER" != small ]; then
      say "Docker and the model share 16 GB on this Mac. If it gets slow, use a smaller tier."
    fi
  fi
  check_disk

  step "Writing settings"
  ensure_env
  choose_port
  env_set COMPOSE_PROJECT_NAME "$(project_name)"
  env_set APP_PORT "$PORT"
  configure_user
  write_presets "$([ "$GPU" = metal ] && echo "$MODELS_DIR" || echo /models)"
  say "Settings are in .env. Existing tokens are kept."

  if [ "$TIER" != none ]; then
    step "Downloading the model"
    download_tier "$TIER" || die "The model isn't complete. Run setup again to resume, or use --no-tutor."
    if [ "$GPU" = metal ]; then install_metal_server || die "llama-server couldn't be installed. Run setup again."; fi
  fi
  configure_tutor

  step "Building images. The first time takes several minutes."
  dc --profile images build
  own_data
  if [ "$TIER" != none ] && [ "$GPU" != metal ]; then dc pull llm; fi

  if [ "$OPT_START" = false ]; then
    say ""
    say "Setup is complete. Start the app with scripts/start.sh."
    return
  fi
  step "Starting"
  start_app || exit 1
  say ""
  say "The app is running at $(app_url)"
}

# Tests source this file to call single functions.
if [ "${BASH_SOURCE[0]}" = "$0" ]; then main "$@"; fi
