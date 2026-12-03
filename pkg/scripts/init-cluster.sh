#!/bin/bash

set -euo pipefail

COMMON_CURL_ARGS=(
  -H "User-Agent: ravendb-operator/init-cluster"
)

function log() {
    echo "[$(date '+%H:%M:%S')] $1"
}

function convert_pfx_to_pem_and_key() {
    local pfx=$1
    local cert_out=$2
    local key_out=$3

    log "Converting $pfx to PEM and KEY..."
    openssl pkcs12 -legacy -in "$pfx" -clcerts -nokeys -out "$cert_out" -passin pass:
    openssl pkcs12 -legacy -in "$pfx" -nocerts -nodes -out "$key_out" -passin pass:
}

function register_admin_cert() {
    log "Registering the admin client certificate on the first node..."

    local certificate_der_base64
    certificate_der_base64=$(openssl x509 -in "$CLIENT_CERT_PEM" -outform DER | base64 -w0)

    local certificate_definition
    certificate_definition=$(jq -n --arg certificate "$certificate_der_base64" \
        '{Name: "client", Certificate: $certificate, SecurityClearance: "ClusterAdmin", Permissions: {}}')

    local http_code
    http_code=$(curl -s -S -o /dev/null -w "%{http_code}" \
        --cert "$SERVER_CERT_PEM" \
        --key "$SERVER_KEY_PEM" \
        "${CURL_CA_ARGS[@]}" \
        "${COMMON_CURL_ARGS[@]}" \
        -X PUT \
        -H "Content-Type: application/json" \
        -d "$certificate_definition" \
        "$LEADER_URL/admin/certificates")

    if [[ ! "$http_code" =~ ^20[0-9]$ ]]; then
        log "Failed to register the admin client certificate. HTTP $http_code"
        exit 1
    fi

    log "Admin client certificate registered."
}

function join_node_to_cluster() {
    local tag=$1
    local url=$2
    local is_watcher=$3

    tag=${tag^^}

    local curl_args=(
        -s -S -w "\n%{http_code}"
        --cert "$CLIENT_CERT_PEM"
        --key "$CLIENT_KEY_PEM"
        "${CURL_CA_ARGS[@]}"
        "${COMMON_CURL_ARGS[@]}"
        -X PUT
        -G "$CLUSTER_LEADER_URL/admin/cluster/node"
        --data-urlencode "url=$url"
        --data-urlencode "tag=$tag"
    )

    if [[ "$is_watcher" == "true" ]]; then  # left here for future use 
        curl_args+=( --data-urlencode "watcher=true" )
    fi

    local response
    local curl_rc
    local http_code
    local failure
    local retryable
    local attempt
    local max_attempts=15

    for ((attempt = 1; attempt <= max_attempts; attempt++)); do
        # curl reports transport errors through its exit code and HTTP errors
        # through the status code, so both have to be inspected. Capture the
        # exit code here so `set -e` cannot abort before the retry decision.
        if response=$(curl "${curl_args[@]}"); then
            curl_rc=0
        else
            curl_rc=$?
        fi

        retryable=false

        if [[ "$curl_rc" -eq 0 ]]; then
            http_code=$(echo "$response" | tail -n1)

            if [[ "$http_code" =~ ^20[0-9]$ ]]; then
                log "[$tag] added as $( [[ "$is_watcher" == "true" ]] && echo Watcher || echo Member )"
                return
            fi

            failure="HTTP $http_code"
            # RavenDB briefly answers 307 while the freshly elected leader is
            # not accepting membership changes yet. Following the redirect
            # could turn a Studio page into a false success, so retry instead.
            if [[ "$http_code" == "307" ]]; then
                retryable=true
            fi
        else
            failure="curl exit $curl_rc"
            # The same leader transition can drop the connection before any
            # status code comes back. Retry those transport errors and keep
            # failing fast on setup problems such as a rejected client cert.
            case "$curl_rc" in
                6 | 7 | 28 | 35 | 52 | 55 | 56) retryable=true ;;
            esac
        fi

        if [[ "$retryable" != "true" || "$attempt" -eq "$max_attempts" ]]; then
            log "Failed to add [$tag] to cluster. $failure"
            if [[ "$curl_rc" -eq 0 ]]; then
                echo "$response" | head -n -1
            fi
            exit 1
        fi

        log "[$tag] membership endpoint not ready ($failure); retrying in 2s ($attempt/$max_attempts)"
        sleep 2
    done
}

function topology_of() {
    local url=$1
    curl -s -S --fail \
        --cert "$SERVER_CERT_PEM" \
        --key "$SERVER_KEY_PEM" \
        "${CURL_CA_ARGS[@]}" \
        "${COMMON_CURL_ARGS[@]}" \
        "$url/cluster/topology" 2>/dev/null || true
}

function topology_id_of() {
    topology_of "$1" | jq -r '.Topology.TopologyId // empty' 2>/dev/null || true
}

function node_is_passive() {
    [[ "$(topology_of "$1" | jq -r '.CurrentState // empty' 2>/dev/null)" == "Passive" ]]
}

function current_leader_url() {
    local leader_url
    leader_url=$(topology_of "$LEADER_URL" | jq -r '.Topology.AllNodes[.Leader] // empty' 2>/dev/null || true)
    echo "${leader_url:-$LEADER_URL}"
}

function node_belongs_to_cluster() {
    local url=$1
    local node_topology_id
    node_topology_id=$(topology_id_of "$url")
    [[ -n "$node_topology_id" && "$node_topology_id" == "$CLUSTER_TOPOLOGY_ID" ]]
}

function cluster_lists_tag() {
    local tag=$1
    topology_of "$CLUSTER_LEADER_URL" | jq -e --arg tag "$tag" \
        '[(.Topology.Members // {}), (.Topology.Promotables // {}), (.Topology.Watchers // {})] | map(keys) | add | index($tag) != null' \
        >/dev/null 2>&1
}

function remove_stale_node() {
    local tag=$1

    log "[$tag] is listed in the cluster topology but is not part of the cluster; removing the stale entry..."

    local http_code
    http_code=$(curl -s -S -o /dev/null -w "%{http_code}" \
        --cert "$CLIENT_CERT_PEM" \
        --key "$CLIENT_KEY_PEM" \
        "${CURL_CA_ARGS[@]}" \
        "${COMMON_CURL_ARGS[@]}" \
        -X DELETE \
        -G "$CLUSTER_LEADER_URL/admin/cluster/node" \
        --data-urlencode "nodeTag=$tag")

    if [[ ! "$http_code" =~ ^20[0-9]$ ]]; then
        log "Failed to remove the stale entry of [$tag]. HTTP $http_code"
        exit 1
    fi
}

function bootstrap_leader_with_tag() {
    local first_tag="${TAGS%% *}"
    first_tag=${first_tag^^}

    log "Bootstrapping leader with tag [$first_tag]..."

    local http_code
    http_code=$(curl -s -S -o /dev/null -w "%{http_code}" \
        --cert "$SERVER_CERT_PEM" \
        --key "$SERVER_KEY_PEM" \
        "${CURL_CA_ARGS[@]}" \
        "${COMMON_CURL_ARGS[@]}" \
        -X POST \
        -G "$LEADER_URL/admin/cluster/bootstrap" \
        --data-urlencode "tag=$first_tag")

    if [[ ! "$http_code" =~ ^20[0-9]$ ]]; then
        log "Failed to bootstrap leader with tag [$first_tag]. HTTP $http_code"
        exit 1
    fi

    log "Leader bootstrapped with tag [$first_tag]."
}

function print_topology() {
    log "Cluster topology:"
    curl -s "${COMMON_CURL_ARGS[@]}" --cert "$CLIENT_CERT_PEM" --key "$CLIENT_KEY_PEM" "${CURL_CA_ARGS[@]}" \
        "$LEADER_URL/cluster/topology" | jq '{
        Leader,
        CurrentState,
        CurrentTerm,
        TopologyId: .Topology.TopologyId,
        Members: (.Topology.Members | keys | join(" ")),
    }'
    echo
}

function tag_from_url() {
    local url="$1"
    printf "%s" "$(echo "$url" | sed -E 's#^https?://([A-Za-z]).*#\1#')"
}

log "=== Starting Cluster Initialization ==="

SERVER_PFX="/ravendb/certs/server.pfx"
CLIENT_PFX="/ravendb/client-certs/client.pfx"
CA_CERT_PATH="/ravendb/ca-cert/ca.crt"
SERVER_CERT_PEM="/tmp/server.pem"
SERVER_KEY_PEM="/tmp/server.key"
CLIENT_CERT_PEM="/tmp/client.pem"
CLIENT_KEY_PEM="/tmp/client.key"

CURL_CA_ARGS=()
if [[ -f "$CA_CERT_PATH" ]]; then
    CURL_CA_ARGS=( --cacert "$CA_CERT_PATH" )
fi

convert_pfx_to_pem_and_key "$SERVER_PFX" "$SERVER_CERT_PEM" "$SERVER_KEY_PEM"
convert_pfx_to_pem_and_key "$CLIENT_PFX" "$CLIENT_CERT_PEM" "$CLIENT_KEY_PEM"

if node_is_passive "$LEADER_URL"; then
    bootstrap_leader_with_tag
else
    log "The first node already belongs to a cluster; skipping the bootstrap."
fi

register_admin_cert

CLUSTER_LEADER_URL=$(current_leader_url)
CLUSTER_TOPOLOGY_ID=$(topology_id_of "$CLUSTER_LEADER_URL")
log "Cluster leader: $CLUSTER_LEADER_URL"

IFS=' ' read -r -a member_urls <<< "$MEMBER_URLS"

for url in "${member_urls[@]}"; do
    tag="$(tag_from_url "$url")"
    tag=${tag^^}

    if node_belongs_to_cluster "$url"; then
        log "[$tag] is already a member of this cluster."
        continue
    fi

    if cluster_lists_tag "$tag"; then
        remove_stale_node "$tag"
    fi

    join_node_to_cluster "$tag" "$url" false
    sleep 3
done

print_topology
echo
log "=== Cluster Initialization Complete ==="
