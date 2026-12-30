#!/usr/bin/env bash
# Tests the shell scripts on Linux and macOS in a temporary copy, with a fake Docker and faked hardware. Needs curl and python3.
# It never touches Docker or the .env file of this checkout.
# shellcheck disable=SC2012,SC2016 # ls shows the mode on every system; snippets expand in the subshell
set -uo pipefail
SOURCE="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
WORK="$(mktemp -d)"
servers=''
# shellcheck disable=SC2086,SC2329 # one argument per process; called by the trap
cleanup() { [ -z "$servers" ] || kill $servers 2>/dev/null; rm -rf "$WORK"; }
trap cleanup EXIT
unset COMPOSE_PROJECT_NAME SANDBOX_IMAGE_PREFIX INTERVIEW_PREP_MODEL_HOST

passed=0 failed=0
check() { # NAME EXPECTED ACTUAL
  if [ "$2" = "$3" ]; then passed=$((passed + 1)); else
    failed=$((failed + 1))
    printf 'FAIL %s\n  expected: %s\n  actual:   %s\n' "$1" "$2" "$3"
  fi
}
check_contains() { case "$3" in *"$2"*) check "$1" x x ;; *) check "$1" "...$2..." "$3" ;; esac; }
check_lacks() { case "$3" in *"$2"*) check "$1" "without $2" "$3" ;; *) check "$1" x x ;; esac; }

# --- A copy of the repository with a tiny model and a fake docker ---------------------------------------------------------

mkdir -p "$WORK/repo/config" "$WORK/bin" "$WORK/server" "$WORK/plain"
cp -R "$SOURCE/scripts" "$WORK/repo/scripts"
cp "$SOURCE/.env.example" "$SOURCE"/compose*.yaml "$WORK/repo/"
head -c 300000 /dev/urandom >"$WORK/model.gguf"
SHA="$(if command -v sha256sum >/dev/null 2>&1; then sha256sum <"$WORK/model.gguf"; else shasum -a 256 <"$WORK/model.gguf"; fi | cut -d ' ' -f 1)"
sed -e "s/\"size_bytes\": [0-9]*/\"size_bytes\": 300000/" -e "s/\"sha256\": \"[0-9a-f]*\"/\"sha256\": \"$SHA\"/" \
  "$SOURCE/config/models.json" >"$WORK/repo/config/models.json"

cat >"$WORK/bin/docker" <<'FAKE'
#!/usr/bin/env bash
# Records each call with the settings that Compose would read, and answers the questions that the scripts ask.
echo "$*" >>"$FAKE_LOG"
case "$*" in
  *OSType*) echo linux ;;
  *MemTotal*) echo 16000000000 ;;
  *Runtimes*) echo "runc ${FAKE_RUNTIME:-}" ;;
  *SecurityOptions*) echo "[${FAKE_SECURITY:-}]" ;;
  *DockerRootDir*) echo /nonexistent ;;
  'compose version --short') echo "${FAKE_COMPOSE:-5.6.0}" ;;
  'ps -q'*publish=*) [ -z "${FAKE_OWN_PORT:-}" ] || echo abc ;;
esac
FAKE
cat >"$WORK/bin/df" <<'FAKE'
#!/usr/bin/env bash
printf 'Filesystem 1024-blocks Used Available Capacity Mounted\n/dev/fake 0 0 %s 0%% /\n' "$((${FAKE_FREE_MB:-900000} * 1024))"
FAKE
chmod +x "$WORK/bin/docker" "$WORK/bin/df"
export FAKE_LOG="$WORK/docker.log"
PATH="$WORK/bin:$PATH"
SETUP="$WORK/repo/scripts/setup.sh"
ENVIRONMENT="$WORK/repo/.env"

serve() { # STATE_DIR [--no-range]
  python3 "$SOURCE/scripts/tests/file_server.py" "$WORK/model.gguf" "$@" &
  servers="$servers $!"
  local tries=0
  until [ -s "$1/port" ]; do
    sleep 0.1
    tries=$((tries + 1))
    [ "$tries" -lt 100 ] || { echo "The test file server didn't start."; exit 1; }
  done
}
serve "$WORK/server"
serve "$WORK/plain" --no-range
HOST_URL="http://127.0.0.1:$(cat "$WORK/server/port")"
PLAIN_URL="http://127.0.0.1:$(cat "$WORK/plain/port")"

# Sources setup.sh in a subshell and runs a snippet in it.
# shellcheck source=scripts/setup.sh
in_setup() { (. "$SETUP"; set +e; eval "$1") 2>&1; }

# --- Arguments --------------------------------------------------------------------------------------------------------

status() { "$@" >/dev/null 2>&1 </dev/null; echo $?; }
check "help succeeds" 0 "$(status bash "$SETUP" --help)"
for arguments in --unknown --tier '--tier nope' '--tier=' '--port abc' '--port 0' '--port 70000' '--gpu tpu' '--tier small --no-tutor' '--no-tutor --tier small'; do
  # shellcheck disable=SC2086
  check "setup rejects '$arguments'" 2 "$(status bash "$SETUP" $arguments)"
done
for script in start stop update uninstall doctor; do
  check "$script rejects an unknown option" 2 "$(status bash "$WORK/repo/scripts/$script.sh" --unknown)"
  check "$script has help" 0 "$(status bash "$WORK/repo/scripts/$script.sh" --help)"
done
check "both option styles work" "8gb 9000" "$(in_setup 'parse_args --tier=8gb --port 9000; echo "$OPT_TIER $OPT_PORT"')"
check "start needs setup first" 1 "$(status bash "$WORK/repo/scripts/start.sh")"

# --- Model configuration ----------------------------------------------------------------------------------------------

check "JSON parser" 'a.b.0	1
a.b.1	x "y" \
a.c	true
d	-1.5e3' "$(printf '{ "a": {"b":[1, "x \\"y\\" \\\\"],"e":[],"f":{},\n"c" :true}, "d":-1.5e3 }' | awk -f "$SOURCE/scripts/lib/json.awk")"
check "JSON parser rejects bad input" 1 "$(printf '{"a" 1}' | awk -f "$SOURCE/scripts/lib/json.awk" >/dev/null 2>&1; echo $?)"
for expectation in 0:small 7799:small 8188:8gb 12282:12gb 16303:12gb 24564:24gb; do
  check "tier for ${expectation%%:*} MB" "${expectation##*:}" "$(in_setup "recommend_tier ${expectation%%:*}")"
done
check_contains "the tier list shows size and license" "0.0 GB download, Apache-2.0 license  (recommended)" "$(in_setup 'print_tiers 12gb')"

in_setup 'write_presets /models' >/dev/null
check "preset with flags" '[8gb]
model = /models/Qwen3.5-9B-Q4_K_M.gguf
ctx-size = 8192
cache-type-k = q8_0
cache-type-v = q8_0' "$(sed -n '/^\[8gb\]/,/^$/p' "$WORK/repo/data/llm/presets.ini" | sed '/^$/d')"
check "one preset per tier" 4 "$(grep -c '^\[' "$WORK/repo/data/llm/presets.ini")"

pin() { sed -n "s/^ *\"$1\": *\"\(ghcr[^\"]*\)\".*/\1/p" "$SOURCE/config/models.json"; }
for pair in cpu:compose.yaml cuda:compose.cuda.yaml vulkan:compose.vulkan.yaml; do
  check "${pair#*:} pins the same image as models.json" "$(pin "${pair%%:*}")" "$(sed -n 's/^ *image: \(ghcr.*\)/\1/p' "$SOURCE/${pair#*:}")"
done

# --- Hardware ---------------------------------------------------------------------------------------------------------

mkdir -p "$WORK/proc" "$WORK/drm/card0/device" "$WORK/no-drm"
echo 'MemTotal:       32768000 kB' >"$WORK/proc/meminfo"
echo 'Linux version 6.18' >"$WORK/proc/version"
export PROC_DIR="$WORK/proc" DRM_DIR="$WORK/no-drm"
LINUX='uname() { if [ "$1" = -m ]; then echo x86_64; else echo Linux; fi; };'
MAC='uname() { if [ "$1" = -m ]; then echo arm64; else echo Darwin; fi; }; sysctl() { case "$2" in hw.memsize) echo $((MEMORY * 1073741824)) ;; *) echo "Apple M4" ;; esac; };'
NO_NVIDIA='run_nvidia_smi() { return 1; };'
NVIDIA='run_nvidia_smi() { printf "8188, NVIDIA GeForce RTX 4060\r\n16303, NVIDIA \"X\" 5070 Ti\r\n"; };'

check "computer without a GPU" '{"os":"linux","ram_mb":32000,"gpus":[]}' "$(in_setup "$LINUX $NO_NVIDIA"' hardware_json "$(detect_gpus)"')"
check "two NVIDIA GPUs" '{"os":"linux","ram_mb":32000,"gpus":[{"name":"NVIDIA GeForce RTX 4060","memory_mb":8188,"backend":"cuda"},{"name":"NVIDIA \"X\" 5070 Ti","memory_mb":16303,"backend":"cuda"}]}' \
  "$(in_setup "$LINUX $NVIDIA"' hardware_json "$(detect_gpus)"')"
check "the GPU with the most memory wins" "cuda	16303" "$(in_setup "$LINUX $NVIDIA"' best_gpu "$(detect_gpus)"')"
check "NVIDIA without the container toolkit uses the CPU" "cpu 0" "$(in_setup "$LINUX $NVIDIA"' OPT_GPU=; choose_gpu "$(detect_gpus)" 2>/dev/null; echo "$GPU $GPU_MEMORY"')"
check "NVIDIA with the container toolkit" "cuda 16303" "$(FAKE_RUNTIME=nvidia in_setup "$LINUX $NVIDIA"' OPT_GPU=; choose_gpu "$(detect_gpus)"; echo "$GPU $GPU_MEMORY"')"
echo 0x1002 >"$WORK/drm/card0/device/vendor"
echo 17163091968 >"$WORK/drm/card0/device/mem_info_vram_total"
check "AMD GPU" "vulkan	16368	AMD GPU" "$(DRM_DIR="$WORK/drm" in_setup "$LINUX $NO_NVIDIA detect_gpus")"
echo 536870912 >"$WORK/drm/card0/device/mem_info_vram_total"
check "integrated AMD GPU is skipped" "" "$(DRM_DIR="$WORK/drm" in_setup "$LINUX $NO_NVIDIA detect_gpus")"
for expectation in 8:small 16:12gb 24:12gb 32:24gb; do
  check "Mac with ${expectation%%:*} GB" "metal ${expectation##*:}" \
    "$(MEMORY="${expectation%%:*}" in_setup "$MAC"' OPT_GPU=; choose_gpu "$(detect_gpus)"; echo "$GPU $(recommend_tier "$GPU_MEMORY")"')"
done
check_contains "Metal needs a Mac" "Apple Silicon" "$(in_setup "$LINUX $NO_NVIDIA"' OPT_GPU=metal; choose_gpu ""')"
check_contains "Windows is sent to PowerShell" "setup.ps1" "$(in_setup 'uname() { echo MINGW64_NT; }; main --no-tutor')"

# --- Docker and ports -------------------------------------------------------------------------------------------------

check "usable Docker" "" "$(in_setup docker_problem)"
check_contains "old Compose" "2.24 or later" "$(FAKE_COMPOSE=2.23.9 in_setup docker_problem)"
check "missing Docker" "Docker isn't installed. Install Docker Engine: https://docs.docker.com/engine/install/" \
  "$(in_setup "$LINUX"' command() { [ "$2" != docker ]; }; docker_problem')"
check "an open port is in use" yes "$(in_setup "port_in_use $(cat "$WORK/server/port") && echo yes")"
check "a closed port is free" no "$(in_setup 'port_in_use 1 || echo no')"
BUSY80='port_in_use() { [ "$1" = 80 ] || [ "$1" = 8080 ]; }; OPT_YES=true;'
check "a busy port gets an alternative" 8088 "$(in_setup "$BUSY80"' OPT_PORT=; choose_port >/dev/null; echo "$PORT"')"
check "our own port isn't busy" 80 "$(FAKE_OWN_PORT=1 in_setup "$BUSY80"' OPT_PORT=; choose_port; echo "$PORT"')"
check_contains "a busy requested port is an error" "isn't available" "$(in_setup "$BUSY80"' OPT_PORT=80; choose_port; echo "$PORT"')"
check "rootless Docker avoids port 80" 8080 "$(FAKE_SECURITY=name=rootless in_setup 'port_in_use() { return 1; }; OPT_YES=true OPT_PORT=; choose_port >/dev/null; echo "$PORT"')"

check_contains "a full disk stops setup" "About 13 GB of free disk space is needed" "$(FAKE_FREE_MB=5000 in_setup 'TIER=none GPU=cpu; check_disk')"
check "enough disk space" "" "$(in_setup 'TIER=24gb GPU=cuda; check_disk')"

# --- Downloads --------------------------------------------------------------------------------------------------------

MODEL="$WORK/repo/models/Qwen3.5-4B-Q4_K_M.gguf"
download() { INTERVIEW_PREP_MODEL_HOST="$1" in_setup 'download_tier small; echo "status $?"'; }
check_contains "download" "status 0" "$(download "$HOST_URL")"
check "the download is complete" same "$(cmp "$MODEL" "$WORK/model.gguf" && echo same)"
check_contains "the URL holds the revision" "/unsloth/Qwen3.5-4B-GGUF/resolve/e87f176479d0855a907a41277aca2f8ee7a09523/Qwen3.5-4B-Q4_K_M.gguf" "$(cat "$WORK/server/requests")"
requests="$(wc -l <"$WORK/server/requests")"
check_contains "a second download does nothing" "Already downloaded" "$(download "$HOST_URL")"
check "a second download sends no request" "$requests" "$(wc -l <"$WORK/server/requests")"
rm "$MODEL"
head -c 100000 "$WORK/model.gguf" >"$MODEL.part"
check_contains "an interrupted download resumes" "status 0" "$(download "$HOST_URL")"
check_contains "it asks only for the rest" "bytes=100000-" "$(tail -n 1 "$WORK/server/requests")"
check "the resumed file is complete" same "$(cmp "$MODEL" "$WORK/model.gguf" && echo same)"
rm "$MODEL"
head -c 100000 "$WORK/model.gguf" >"$MODEL.part"
check_contains "a server without resume support works" "status 0" "$(download "$PLAIN_URL")"
check "that file is complete too" same "$(cmp "$MODEL" "$WORK/model.gguf" && echo same)"
rm "$MODEL"
head -c 100000 /dev/zero >"$MODEL.part"
check_contains "a damaged download fails" "doesn't match" "$(download "$HOST_URL")"
check "a damaged download is deleted" gone "$([ -e "$MODEL" ] || [ -e "$MODEL.part" ] || echo gone)"
check_contains "an unreachable host fails" "status 1" "$(download "http://127.0.0.1:1" 2>&1)"

# --- Setup, twice -----------------------------------------------------------------------------------------------------

rm -rf "$WORK/repo/data" "$WORK/repo/models" "$ENVIRONMENT"
run_setup() { INTERVIEW_PREP_MODEL_HOST="$HOST_URL" bash "$SETUP" "$@" 2>&1 </dev/null; }
value() { sed -n "s/^$1=//p" "$ENVIRONMENT"; }
check_contains "without a terminal it needs a decision" "Choose a tutor model with" "$(run_setup --port 18000)"
output="$(run_setup --tier small --gpu cpu --port 18000)"
check_contains "the first setup finishes" "The app is running at http://localhost:18000" "$output"
token="$(value SANDBOX_TOKEN)" key="$(value LLM_API_KEY)"
check "the token has 256 bits" 64 "${#token}"
check "the tokens differ" yes "$([ "$token" != "$key" ] && echo yes)"
check_lacks "the output has no token" "$token" "$output"
check_lacks "the output has no key" "$key" "$output"
check "only the owner can read .env" -rw------- "$(ls -l "$ENVIRONMENT" | cut -c 1-10)"
check "the tutor profile is on" tutor "$(value COMPOSE_PROFILES)"
before="$(cat "$ENVIRONMENT")"
requests="$(wc -l <"$WORK/server/requests")"
output="$(APP_PORT=1 SANDBOX_TOKEN=x COMPOSE_PROFILES=y run_setup --yes)"
check_contains "the second setup finishes" "The app is running at http://localhost:18000" "$output"
check_contains "the second setup keeps the tier" "Keeping your choice: Qwen3.5 4B" "$output"
check "the second setup changes no setting" "$before" "$(cat "$ENVIRONMENT")"
check "the second setup downloads nothing" "$requests" "$(wc -l <"$WORK/server/requests")"
run_setup --no-tutor >/dev/null
check "the tutor can be removed" "none:compose.yaml:" "$(value TUTOR_TIER):$(value COMPOSE_FILE):$(value COMPOSE_PROFILES)"
check_contains "its container is removed" "--profile tutor rm -sf llm" "$(cat "$FAKE_LOG")"
check "tokens survive that" "$token$key" "$(value SANDBOX_TOKEN)$(value LLM_API_KEY)"
: >"$FAKE_LOG"
COMPOSE_PROJECT_NAME=other run_setup --no-tutor --no-start >/dev/null
check "a project name from the environment is saved" other "$(value COMPOSE_PROJECT_NAME)"
check_lacks "--no-start doesn't start" " up " "$(cat "$FAKE_LOG")"

# Uninstall keeps data and models unless told otherwise.
run_setup --tier small --gpu cpu --no-start >/dev/null
: >"$FAKE_LOG"
uninstall() { bash "$WORK/repo/scripts/uninstall.sh" "$@" 2>&1 </dev/null; }
check_contains "uninstall needs a decision" "Use --yes" "$(uninstall)"
check_contains "uninstall keeps data" "Kept your data" "$(uninstall --yes)"
check_lacks "uninstall doesn't look for volumes" "volume" "$(cat "$FAKE_LOG")"
check "uninstall keeps the model" yes "$([ -f "$WORK/repo/models/Qwen3.5-4B-Q4_K_M.gguf" ] && echo yes)"
touch "$WORK/repo/models/mine.gguf"
uninstall --yes --delete-data --delete-models >/dev/null
check_contains "uninstall finds only its own volumes" "volume ls -q --filter label=com.docker.compose.project=" "$(cat "$FAKE_LOG")"
check "uninstall deletes only its own models" mine.gguf "$(ls "$WORK/repo/models")"
check "uninstall removes .env" gone "$([ -e "$ENVIRONMENT" ] || echo gone)"

# --- Native llama-server on macOS -------------------------------------------------------------------------------------

native="$(in_setup '
  exec 2>/dev/null # Bash reports the stopped process here.
  mkdir -p "$METAL_DIR"
  printf "#!/usr/bin/env bash\necho \"\$LLAMA_API_KEY \$*\"\nsleep 60\n" >"$METAL_DIR/llama-server"
  chmod +x "$METAL_DIR/llama-server"
  port_in_use() { return 1; }
  ensure_env >/dev/null 2>&1
  start_native_llm; sleep 1
  first="$(native_pid)"
  start_native_llm
  [ -n "$first" ] && [ "$first" = "$(native_pid)" ] && echo "started once"
  grep -q "^$(env_get LLM_API_KEY) --host 127.0.0.1 --port 8081 " "$NATIVE_DIR/llama-server.log" && echo "loopback with key"
  stop_native_llm; sleep 1
  kill -0 "$first" 2>/dev/null || echo "stopped"
  echo $$ >"$NATIVE_DIR/llama-server.pid"
  native_pid || echo "ignores other processes"')"
check "native llama-server" "started once
loopback with key
stopped
ignores other processes" "$native"

echo "$passed passed, $failed failed"
[ "$failed" -eq 0 ]
