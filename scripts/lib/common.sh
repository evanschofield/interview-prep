# shellcheck shell=bash
# Shared by the scripts for macOS, Linux and WSL. Source it, don't run it.
# macOS ships Bash 3.2, so this file avoids associative arrays, mapfile and ${x,,}.
# Common.ps1 is the Windows version. Change both together.

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
ENV_FILE="$ROOT/.env"
MODELS_CONFIG="$ROOT/config/models.json"
MODELS_DIR="$ROOT/models"
HOST_DIR="$ROOT/data/host"     # mounted into the app
PRESETS_DIR="$ROOT/data/llm"   # mounted into llama-server
NATIVE_DIR="$ROOT/data/native" # process ID and log of the native llama-server

# llama-server for macOS, from the same build as the images in config/models.json.
METAL_BUILD=b13810
METAL_URL="https://github.com/ggml-org/llama.cpp/releases/download/$METAL_BUILD/llama-$METAL_BUILD-bin-macos-arm64.tar.gz"
METAL_SIZE=17971837
METAL_SHA256=cd053a6d0989273f9527c96f09f9de423dabf3940d7a9f6f1572f6f0f812c192
METAL_DIR="$ROOT/.tools/llama-$METAL_BUILD"

# With pipefail, "grep -q" can fail a pipeline because it stops reading early. Pipes here use grep >/dev/null.
MIN_COMPOSE=2.24

# Tests replace these with fake files.
PROC_DIR="${PROC_DIR:-/proc}"
DRM_DIR="${DRM_DIR:-/sys/class/drm}"

say() { printf '%s\n' "$*"; }
step() { printf '\n==> %s\n' "$*"; }
warn() { printf 'Warning: %s\n' "$*" >&2; }
die() {
  printf 'Error: %s\n' "$*" >&2
  exit 1
}

interactive() { [ -t 0 ]; }

# confirm QUESTION DEFAULT(y|n)
confirm() {
  local answer hint='[y/N]'
  [ "$2" = y ] && hint='[Y/n]'
  read -r -p "$1 $hint " answer || answer=n
  case "${answer:-$2}" in [yY] | [yY][eE][sS]) return 0 ;; *) return 1 ;; esac
}

# --- .env -------------------------------------------------------------------------------------------------------------

env_get() {
  [ -f "$ENV_FILE" ] || return 0
  sed -n "s/^$1=//p" "$ENV_FILE" | tail -n 1 | tr -d '\r'
}

# env_set KEY VALUE. Keeps comments and unknown keys. The body is a subshell, so that umask stays local.
env_set() (
  umask 077
  VALUE="$2" awk -v key="$1" '
    index($0, key "=") == 1 { if (!done) print key "=" ENVIRON["VALUE"]; done = 1; next }
    { print }
    END { if (!done) print key "=" ENVIRON["VALUE"] }' "$ENV_FILE" >"$ENV_FILE.tmp"
  mv -f "$ENV_FILE.tmp" "$ENV_FILE"
)

random_token() { od -An -v -N32 -tx1 /dev/urandom | tr -d ' \n'; }

# Creates .env when it is missing, and fills in empty tokens. Never replaces a token.
ensure_env() {
  [ -f "$ENV_FILE" ] || (umask 077 && tr -d '\r' <"$ROOT/.env.example" >"$ENV_FILE")
  chmod 600 "$ENV_FILE"
  local key
  for key in SANDBOX_TOKEN LLM_API_KEY; do
    [ -n "$(env_get "$key")" ] || env_set "$key" "$(random_token)"
  done
  if ! env_is_private; then
    warn "this file system ignores permissions, so other users of this computer may be able to read .env."
  fi
}

env_is_private() {
  case "$(ls -l "$ENV_FILE")" in -rw-------*) return 0 ;; *) return 1 ;; esac
}

project_name() {
  local name
  name="${COMPOSE_PROJECT_NAME:-$(env_get COMPOSE_PROJECT_NAME)}"
  printf '%s' "${name:-interview-prep}"
}

# --- Docker -----------------------------------------------------------------------------------------------------------

# Runs Compose with .env as the only source of settings, so exported variables can't change what gets started.
dc() (
  local project
  project="$(project_name)"
  unset APP_PORT SANDBOX_TOKEN LLM_API_KEY COMPOSE_FILE COMPOSE_PROFILES COMPOSE_PATH_SEPARATOR \
    TUTOR_TIER TUTOR_GPU TUTOR_GPU_OVERRIDE LLM_FLAGS LLM_MEMORY APP_UID APP_GID DOCKER_SOCKET
  cd "$ROOT" || exit 1
  exec docker compose -p "$project" "$@"
)

# version_at_least ACTUAL MINIMUM, comparing major and minor
version_at_least() {
  awk -v a="${1#v}" -v b="$2" 'BEGIN { split(a, x, "."); split(b, y, "."); exit !(x[1]+0 > y[1]+0 || (x[1]+0 == y[1]+0 && x[2]+0 >= y[2]+0)) }'
}

# Prints a problem and its fix, or nothing when Docker is usable.
docker_problem() {
  local version os
  if ! command -v docker >/dev/null 2>&1; then
    if [ "$(host_os)" = macos ]; then
      say "Docker isn't installed. Install Docker Desktop: https://docs.docker.com/desktop/setup/install/mac-install/"
    elif is_wsl; then
      say "Docker isn't available in WSL. Install Docker Desktop on Windows and turn on WSL integration for this distribution in Settings > Resources."
    else
      say "Docker isn't installed. Install Docker Engine: https://docs.docker.com/engine/install/"
    fi
    return
  fi
  if ! os="$(docker info --format '{{.OSType}}' 2>/dev/null)" || [ -z "$os" ]; then
    if [ "$(host_os)" = macos ] || is_wsl; then
      say "Docker isn't running. Start Docker Desktop, wait until it's ready, and try again."
    else
      say "Can't reach Docker. Start it with 'sudo systemctl start docker'. If it's running, your user may need access: https://docs.docker.com/engine/install/linux-postinstall/"
    fi
    return
  fi
  if [ "$os" != linux ]; then
    say "Docker runs Windows containers. Switch it to Linux containers."
    return
  fi
  version="$(docker compose version --short 2>/dev/null || true)"
  if [ -z "$version" ] || ! version_at_least "$version" "$MIN_COMPOSE"; then
    say "Docker Compose $MIN_COMPOSE or later is required, and this is '${version:-missing}'. Update Docker."
  fi
}

require_docker() {
  local problem
  problem="$(docker_problem)"
  [ -z "$problem" ] || die "$problem"
}

docker_is_rootless() { docker info --format '{{.SecurityOptions}}' 2>/dev/null | grep rootless >/dev/null; }

# Disposable containers belong to sandbox-manager, not to Compose. It removes them itself, unless it was killed.
# They inherit the labels that Compose gave their image, which also finds containers from an image before an update.
remove_sandbox_containers() {
  local name ids
  for name in python java cpp typescript; do
    ids="$(docker ps -aq --filter "label=com.docker.compose.project=$(project_name)" --filter "label=com.docker.compose.service=sandbox-$name")"
    # shellcheck disable=SC2086 # one argument per container
    [ -z "$ids" ] || docker rm -f $ids >/dev/null
  done
}

# Only tests change the prefix, so that they don't replace the images of a real install.
sandbox_image_prefix() { printf '%s' "${SANDBOX_IMAGE_PREFIX:-interview-prep-sandbox}"; }

# Gives existing user data to the user that the app now runs as. That user changes when setup moves between Windows and
# WSL, or when another person on Linux runs it.
own_data() {
  local volume
  volume="$(project_name)_app-data"
  docker volume inspect "$volume" >/dev/null 2>&1 || return 0
  dc stop app
  docker run --rm --network none --read-only --cap-drop ALL --cap-add CHOWN --cap-add DAC_OVERRIDE --user 0:0 \
    --volume "$volume:/data" --entrypoint /helper "$(project_name)-app" \
    chown "$(env_get APP_UID)" "$(env_get APP_GID)" /data
}

# --- Hardware ---------------------------------------------------------------------------------------------------------

host_os() {
  case "$(uname -s)" in
    Darwin) echo macos ;;
    Linux) echo linux ;;
    *) echo unsupported ;;
  esac
}

is_wsl() { grep -qi microsoft "$PROC_DIR/version" 2>/dev/null; }

ram_mb() {
  if [ "$(host_os)" = macos ]; then
    echo $(($(sysctl -n hw.memsize) / 1048576))
  else
    awk '/^MemTotal:/ { print int($2 / 1024) }' "$PROC_DIR/meminfo"
  fi
}

run_nvidia_smi() {
  if command -v nvidia-smi >/dev/null 2>&1; then
    nvidia-smi "$@"
  elif [ -x /usr/lib/wsl/lib/nvidia-smi ]; then
    /usr/lib/wsl/lib/nvidia-smi "$@"
  else
    return 1
  fi
}

# Prints "backend<TAB>memory in MB<TAB>name" for each GPU that the tutor can use.
detect_gpus() {
  local ram device memory
  if [ "$(host_os)" = macos ]; then
    if [ "$(uname -m)" = arm64 ]; then
      ram="$(ram_mb)"
      # The GPU shares RAM with everything else. Counting three quarters of it matches the default limit of macOS.
      printf 'metal\t%s\t%s\n' "$((ram * 3 / 4))" "$(sysctl -n machdep.cpu.brand_string)"
    fi
    return
  fi
  run_nvidia_smi --query-gpu=memory.total,name --format=csv,noheader,nounits 2>/dev/null |
    awk -F', *' '$1 ~ /^[0-9]+$/ { name = $2; sub(/\r$/, "", name); printf "cuda\t%d\t%s\n", $1, name }' || true
  for device in "$DRM_DIR"/card*/device; do
    [ -r "$device/mem_info_vram_total" ] && [ "$(cat "$device/vendor" 2>/dev/null)" = 0x1002 ] || continue
    memory=$(($(cat "$device/mem_info_vram_total") / 1048576))
    # Integrated GPUs reserve little memory and are slower than the CPU build when the model doesn't fit.
    [ "$memory" -ge 4000 ] && printf 'vulkan\t%s\tAMD GPU\n' "$memory"
  done
  return 0
}

# True when containers can use an NVIDIA GPU.
docker_has_nvidia() {
  docker info --format '{{range $name, $_ := .Runtimes}}{{$name}} {{end}}' 2>/dev/null | grep -w nvidia >/dev/null ||
    docker info --format '{{json .DiscoveredDevices}}' 2>/dev/null | grep 'nvidia.com/gpu' >/dev/null
}

json_escape() { printf '%s' "$1" | tr -d '\000-\037' | sed 's/\\/\\\\/g; s/"/\\"/g'; }

# hardware_json GPUS, where GPUS is the output of detect_gpus. Matches the Hardware schema in api/openapi.yaml.
hardware_json() {
  local backend memory name separator=''
  printf '{"os":"%s","ram_mb":%s,"gpus":[' "$(host_os)" "$(ram_mb)"
  while IFS="$(printf '\t')" read -r backend memory name; do
    [ -n "$backend" ] || continue
    printf '%s{"name":"%s","memory_mb":%s,"backend":"%s"}' "$separator" "$(json_escape "$name")" "$memory" "$backend"
    separator=,
  done <<EOF
$1
EOF
  printf ']}\n'
}

# best_gpu GPUS prints "backend<TAB>memory" for the GPU with the most memory, or "cpu<TAB>0".
best_gpu() {
  printf '%s\n' "$1" | awk -F'\t' 'BEGIN { b = "cpu"; m = 0 } $2 + 0 > m { b = $1; m = $2 + 0 } END { print b "\t" m }'
}

# --- Model tiers ------------------------------------------------------------------------------------------------------

models_flat() {
  [ -n "${MODELS_FLAT:-}" ] || MODELS_FLAT="$(awk -f "$ROOT/scripts/lib/json.awk" "$MODELS_CONFIG")"
  printf '%s\n' "$MODELS_FLAT"
}

tier_ids() { models_flat | awk -F'\t' '$1 ~ /^tiers\.[0-9]+\.id$/ { print $2 }'; }

# tier_field ID FIELD
tier_field() {
  models_flat | awk -F'\t' -v id="$1" -v field="$2" '
    $1 ~ /^tiers\.[0-9]+\.id$/ && $2 == id { split($1, p, "."); key = "tiers." p[2] "." field }
    { values[$1] = $2 }
    END { if (key != "") print values[key] }'
}

tier_exists() { tier_ids | grep -xF -- "$1" >/dev/null; }

# recommend_tier MEMORY_MB prints the largest tier that fits.
recommend_tier() {
  models_flat | awk -F'\t' -v memory="$1" '
    { split($1, p, ".") }
    p[1] == "tiers" && p[3] == "id" { id[p[2]] = $2 }
    p[1] == "tiers" && p[3] == "min_vram_mb" { need[p[2]] = $2 + 0 }
    END {
      best = -1
      for (i in id) if (need[i] <= memory + 0 && need[i] > best) { best = need[i]; answer = id[i] }
      print answer
    }'
}

gigabytes() { awk -v b="$1" 'BEGIN { printf "%.1f GB", b / 1e9 }'; }

print_tiers() {
  local id mark
  for id in $(tier_ids); do
    mark=''
    [ "$id" = "$1" ] && mark='  (recommended)'
    printf '  %-6s %-34s %8s download, %s license%s\n' "$id" "$(tier_field "$id" model_name)" \
      "$(gigabytes "$(tier_field "$id" size_bytes)")" "$(tier_field "$id" license)" "$mark"
  done
}

common_flags() { models_flat | awk -F'\t' '$1 ~ /^server\.common_flags\./ { printf "%s%s", sep, $2; sep = " " }'; }

# write_presets MODELS_DIR writes one llama-server preset per tier, named after the tier ID.
write_presets() {
  mkdir -p "$PRESETS_DIR"
  models_flat | awk -F'\t' -v dir="$1" '
    function emit(  i, flag, setting) {
      if (id == "") return
      printf "\n[%s]\nmodel = %s/%s\nctx-size = %s\n", id, dir, file, context
      for (i = 0; i < count; i++) {
        flag = flags[i]
        sub(/^--/, "", flag)
        setting = "true"
        if (i + 1 < count && flags[i + 1] !~ /^--/) setting = flags[++i]
        printf "%s = %s\n", flag, setting
      }
    }
    BEGIN { print "; Written by setup from config/models.json. Changes here are lost.\nversion = 1" }
    { split($1, p, ".") }
    p[1] != "tiers" { next }
    p[2] != current { emit(); current = p[2]; id = ""; count = 0 }
    p[3] == "id" { id = $2 }
    p[3] == "file" { file = $2 }
    p[3] == "context_tokens" { context = $2 }
    p[3] == "flags" && p[4] != "" { flags[count++] = $2 }
    END { emit() }' >"$PRESETS_DIR/presets.ini.tmp"
  mv -f "$PRESETS_DIR/presets.ini.tmp" "$PRESETS_DIR/presets.ini"
}

# --- Downloads --------------------------------------------------------------------------------------------------------

file_size() { wc -c <"$1" | tr -d ' '; }

sha256_of() {
  if command -v sha256sum >/dev/null 2>&1; then sha256sum <"$1"; else shasum -a 256 <"$1"; fi | cut -d ' ' -f 1
}

# download_verified URL DESTINATION SIZE SHA256
# Resumes DESTINATION.part. DESTINATION appears only after the checksum matches.
download_verified() {
  local url="$1" destination="$2" size="$3" sha256="$4" part="$2.part" have=0 status=0
  if [ -f "$destination" ] && [ "$(file_size "$destination")" = "$size" ]; then
    say "Already downloaded: $(basename "$destination")"
    return 0
  fi
  mkdir -p "$(dirname "$destination")"
  [ -f "$part" ] && have="$(file_size "$part")"
  if [ "$have" -gt "$size" ]; then
    rm -f "$part"
    have=0
  fi
  if [ "$have" -lt "$size" ]; then
    [ "$have" -eq 0 ] || say "Resuming at $(gigabytes "$have") of $(gigabytes "$size")"
    local progress='--progress-bar'
    [ -t 2 ] || progress='--no-progress-meter'
    curl --fail --location "$progress" --retry 5 --retry-delay 2 --connect-timeout 20 \
      --continue-at - --output "$part" "$url" || status=$?
    # 33: the server can't resume. Start again from the beginning.
    if [ "$status" -eq 33 ]; then
      rm -f "$part"
      status=0
      curl --fail --location "$progress" --retry 5 --connect-timeout 20 --output "$part" "$url" || status=$?
    fi
    if [ "$status" -ne 0 ]; then
      warn "the download stopped (curl error $status). Run the same command again to resume it."
      return 1
    fi
  fi
  say "Checking the SHA-256 checksum"
  if [ "$(file_size "$part")" != "$size" ] || [ "$(sha256_of "$part")" != "$sha256" ]; then
    rm -f "$part"
    warn "the checksum of $(basename "$destination") doesn't match, so the file was deleted. Run the same command again."
    return 1
  fi
  mv -f "$part" "$destination"
}

# INTERVIEW_PREP_MODEL_HOST replaces the download host, for a mirror or a test. The checksum still applies.
model_url() {
  printf '%s/%s/resolve/%s/%s' "${INTERVIEW_PREP_MODEL_HOST:-https://huggingface.co}" \
    "$(tier_field "$1" repo)" "$(tier_field "$1" revision)" "$(tier_field "$1" file)"
}

download_tier() {
  download_verified "$(model_url "$1")" "$MODELS_DIR/$(tier_field "$1" file)" \
    "$(tier_field "$1" size_bytes)" "$(tier_field "$1" sha256)"
}

tier_is_downloaded() {
  local file
  file="$MODELS_DIR/$(tier_field "$1" file)"
  [ -f "$file" ] && [ "$(file_size "$file")" = "$(tier_field "$1" size_bytes)" ]
}

# --- Ports and disk ---------------------------------------------------------------------------------------------------

port_in_use() { (exec 3<>"/dev/tcp/127.0.0.1/$1") 2>/dev/null; }

port_is_ours() {
  [ -n "$(docker ps -q --filter "label=com.docker.compose.project=$(project_name)" --filter "publish=$1" 2>/dev/null)" ]
}

port_available() { ! port_in_use "$1" || port_is_ours "$1"; }

valid_port() {
  case "$1" in '' | *[!0-9]* | ??????*) return 1 ;; esac
  [ "$1" -ge 1 ] && [ "$1" -le 65535 ]
}

next_free_port() {
  local port
  for port in 8080 8088 8888 18080 18081 18082 18083 18084 18085; do
    if port_available "$port"; then
      echo "$port"
      return 0
    fi
  done
  return 1
}

free_disk_mb() { df -Pk "$1" | awk 'NR == 2 { print int($4 / 1024) }'; }
disk_of() { df -Pk "$1" | awk 'NR == 2 { print $1 }'; }

# Prints a folder on the disk where Docker stores images. Docker Desktop keeps them in a virtual disk of the user.
docker_store() {
  local folder
  folder="$(docker info --format '{{.DockerRootDir}}' 2>/dev/null || true)"
  if ! is_wsl && [ "$(host_os)" = linux ] && [ -d "$folder" ]; then
    echo "$folder"
  elif is_wsl && [ -d /mnt/c ]; then
    echo /mnt/c
  else
    echo "$HOME"
  fi
}

app_url() {
  local port
  port="$(env_get APP_PORT)"
  if [ "${port:-80}" = 80 ]; then echo "http://localhost"; else echo "http://localhost:$port"; fi
}

# --- Native llama-server on macOS -------------------------------------------------------------------------------------

native_pid() {
  local pid
  pid="$(cat "$NATIVE_DIR/llama-server.pid" 2>/dev/null || true)"
  # The process ID may have been reused after a restart, so check what it is.
  case "$pid" in '' | *[!0-9]*) return 1 ;; esac
  case "$(ps -p "$pid" -o command= 2>/dev/null)" in *"$METAL_DIR/llama-server"*) echo "$pid" ;; *) return 1 ;; esac
}

install_metal_server() {
  [ -x "$METAL_DIR/llama-server" ] && return 0
  local archive="$ROOT/.tools/dl/llama-$METAL_BUILD.tar.gz"
  download_verified "$METAL_URL" "$archive" "$METAL_SIZE" "$METAL_SHA256" || return 1
  rm -rf "$METAL_DIR.tmp"
  mkdir -p "$METAL_DIR.tmp"
  tar -xzf "$archive" -C "$METAL_DIR.tmp" --strip-components 1
  mv "$METAL_DIR.tmp" "$METAL_DIR"
  rm -f "$archive"
}

start_native_llm() {
  if native_pid >/dev/null; then return 0; fi
  [ -x "$METAL_DIR/llama-server" ] || { warn "llama-server is missing. Run scripts/setup.sh again."; return 1; }
  if port_in_use 8081; then
    warn "port 8081 is in use by another program, so the tutor can't start."
    return 1
  fi
  mkdir -p "$NATIVE_DIR"
  # shellcheck disable=SC2046 # one argument per flag. The schema of models.json allows no spaces in practice.
  LLAMA_API_KEY="$(env_get LLM_API_KEY)" nohup "$METAL_DIR/llama-server" --host 127.0.0.1 --port 8081 \
    --models-preset "$PRESETS_DIR/presets.ini" --models-max 1 $(common_flags) \
    >"$NATIVE_DIR/llama-server.log" 2>&1 </dev/null &
  echo $! >"$NATIVE_DIR/llama-server.pid"
}

stop_native_llm() {
  local pid
  if pid="$(native_pid)"; then kill "$pid"; fi
  rm -f "$NATIVE_DIR/llama-server.pid"
}

# --- Start ------------------------------------------------------------------------------------------------------------

start_app() {
  local gpu tier
  gpu="$(env_get TUTOR_GPU)"
  tier="$(env_get TUTOR_TIER)"
  mkdir -p "$MODELS_DIR" "$HOST_DIR" "$PRESETS_DIR"
  if ! dc up -d --wait --wait-timeout 180 sandbox-manager app; then
    warn "the app didn't start. If the message above mentions a port, choose another one with 'scripts/setup.sh --port 8080'."
    say "To find the cause, run scripts/doctor.sh." >&2
    return 1
  fi
  if [ "${tier:-none}" = none ] || [ "$gpu" = metal ]; then
    dc --profile tutor rm -sf llm >/dev/null 2>&1 || true
  fi
  if [ "${tier:-none}" = none ]; then
    stop_native_llm
  elif [ "$gpu" = metal ]; then
    start_native_llm || warn "the tutor didn't start. The rest of the app works without it."
  else
    stop_native_llm
    dc up -d llm || warn "the tutor didn't start. The rest of the app works without it. Run scripts/doctor.sh to find the cause."
  fi
}
