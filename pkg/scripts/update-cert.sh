#!/bin/bash

KUBE_API="https://kubernetes.default.svc"
SERVICE_ACCOUNT_DIR="/var/run/secrets/kubernetes.io/serviceaccount"

function kube_api() {
    curl -sS --fail \
        --cacert "$SERVICE_ACCOUNT_DIR/ca.crt" \
        -H "Authorization: Bearer $(cat "$SERVICE_ACCOUNT_DIR/token")" \
        "$@"
}

function certificate_secret_name() {
    local ns=$1
    local cluster
    cluster=$(kube_api "$KUBE_API/apis/ravendb.ravendb.io/v1/namespaces/$ns/ravendbclusters" | jq '.items[0]')

    if [ "$RAVEN_Setup_Mode" = "LetsEncrypt" ]; then
        jq -r --arg tag "$NODE_TAG" '.spec.nodes[] | select(.tag == $tag) | .certSecretRef' <<< "$cluster"
    fi

    if [ "$RAVEN_Setup_Mode" = "None" ]; then
        jq -r '.spec.clusterCertSecretRef' <<< "$cluster"
    fi
}

function server_pfx_of_secret() {
    local ns=$1
    local secret_name=$2
    kube_api "$KUBE_API/api/v1/namespaces/$ns/secrets/$secret_name" | jq -r '.data["server.pfx"]'
}

function update_secret {
    echo "Reading certificate from stdin..."
    read -re new_cert

    ns="${POD_NAMESPACE:?POD_NAMESPACE is required}"
    secret_name=$(certificate_secret_name "$ns")

    previous_content=$(server_pfx_of_secret "$ns" "$secret_name")
    echo "Previous secret (first 80 chars): ${previous_content:0:80}"

    echo "Updating server certificate on node server by updating the $secret_name secret"
    jq -n --arg pfx "$new_cert" '{data: {"server.pfx": $pfx}}' | \
        kube_api -X PATCH \
            -H "Content-Type: application/merge-patch+json" \
            --data-binary @- \
            "$KUBE_API/api/v1/namespaces/$ns/secrets/$secret_name" >/dev/null

    content=$(server_pfx_of_secret "$ns" "$secret_name")
    echo "New secret (first 80 chars): ${content:0:80}"

    # In self-signed mode every node saves the same certificate into one shared secret,
    # so success is the secret holding the new certificate, not the secret having changed.
    if [[ $content != "$new_cert" ]]; then
        echo "ERROR: the $secret_name secret does not hold the new certificate"
        exit 111
    fi
}

update_secret >> ${HOME}/cert-update.log
