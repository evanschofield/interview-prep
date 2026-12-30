#!/usr/bin/env bash
# Builds the sandbox images and runs sandbox-manager for development and tests.
#
#   sandbox/dev.sh build              build all images
#   sandbox/dev.sh up [port] [name]   start a manager on 127.0.0.1 and print how to reach it (default 8090, dev)
#   sandbox/dev.sh down [name]        stop it, which also removes its containers
#
# The app itself never publishes the manager's port. Several managers can run side by side under different names.
set -euo pipefail
export MSYS_NO_PATHCONV=1
cd "$(dirname "${BASH_SOURCE[0]}")/.."

build() {
  local pids=() pid
  for image in python java cpp typescript; do
    docker build --quiet --file "sandbox/images/$image/Dockerfile" --tag "interview-prep-sandbox-$image:local" . &
    pids+=($!)
  done
  docker build --quiet --file sandbox/manager/Dockerfile --tag interview-prep-sandbox-manager:local . &
  pids+=($!)
  for pid in "${pids[@]}"; do wait "$pid"; done
}

up() {
  local port="${1:-8090}" name="${2:-dev}" token="${SANDBOX_TOKEN:-}"
  [ -n "$token" ] || token="$(od -An -N16 -tx1 /dev/urandom | tr -d ' \n')"
  # The token goes through the environment, so it isn't visible in the process list.
  SANDBOX_TOKEN="$token" docker run --detach --name "interview-prep-manager-$name" --label "interview-prep.manager=$name" \
    --publish "127.0.0.1:$port:8090" --volume /var/run/docker.sock:/var/run/docker.sock \
    --env SANDBOX_TOKEN --env "SANDBOX_INSTANCE=$name" --env SANDBOX_CONCURRENCY \
    --read-only --cap-drop ALL --security-opt no-new-privileges:true --memory 512m \
    interview-prep-sandbox-manager:local >/dev/null
  echo "export SANDBOX_URL=http://127.0.0.1:$port SANDBOX_TOKEN=$token"
}

down() {
  local name="interview-prep-manager-${1:-dev}"
  docker stop --time 30 "$name" >/dev/null && docker rm "$name" >/dev/null
}

case "${1:-}" in
  build | up | down) "$@" ;;
  *) sed -n '2,8s/^# \{0,1\}//p' "${BASH_SOURCE[0]}"; exit 2 ;;
esac
