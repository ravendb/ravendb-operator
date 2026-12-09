#!/bin/bash

set -euo pipefail

COMMON_CURL_ARGS=(
  -H "User-Agent: ravendb-operator/discoverability"
)
ALIVE_ATTEMPTS=60
ALIVE_INTERVAL_SECONDS=5

function log() {
    echo "[$(date '+%H:%M:%S')] $1"
}

function node_answers_alive() {
    local url=$1
    local http_code
    http_code=$(curl -ks "${COMMON_CURL_ARGS[@]}" --max-time 5 -o /dev/null -w "%{http_code}" "$url/setup/alive" || true)
    [[ "$http_code" =~ ^20[0-9]$ ]]
}

function wait_for_node_alive() {
    local tag=$1
    local url=$2
    local attempt

    for ((attempt = 1; attempt <= ALIVE_ATTEMPTS; attempt++)); do
        if node_answers_alive "$url"; then
            log "[$tag] $url is reachable"
            return
        fi
        log "[$tag] $url is not reachable yet ($attempt/$ALIVE_ATTEMPTS)"
        sleep "$ALIVE_INTERVAL_SECONDS"
    done

    log "ERROR: [$tag] $url did not become reachable"
    exit 1
}

log "=== Starting Discoverability Checks ==="

IFS=' ' read -r -a URLS_ARR <<< "${URLS}"
IFS=' ' read -r -a TAGS_ARR <<< "${TAGS}"

for ((i=0; i<${#URLS_ARR[@]}; i++)); do
    wait_for_node_alive "${TAGS_ARR[$i]}" "${URLS_ARR[$i]}"
done

log "=== Discoverability Checks Completed ==="
