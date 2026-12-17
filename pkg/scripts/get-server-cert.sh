#!/bin/bash

# Prints the node's server certificate. RavenDB runs this at startup and on every
# certificate check, and switches to whatever it prints.
#
# The file mounted from the certificate secret can trail the secret by a minute or
# more, so right after a renewal it may still be the old certificate. The secret is
# read through the Kubernetes API first, and the mounted file is the fallback.

KUBE_API="https://kubernetes.default.svc"
SERVICE_ACCOUNT_DIR="/var/run/secrets/kubernetes.io/serviceaccount"
MOUNTED_CERT="/ravendb/certs/server.pfx"

function kube_api() {
    curl -sS --fail --max-time 10 \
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

function certificate_from_secret() {
    local ns="${POD_NAMESPACE:-}"
    local secret_name pfx

    [ -n "$ns" ] || return 1

    secret_name=$(certificate_secret_name "$ns")
    [ -n "$secret_name" ] && [ "$secret_name" != "null" ] || return 1

    pfx=$(kube_api "$KUBE_API/api/v1/namespaces/$ns/secrets/$secret_name" | jq -r '.data["server.pfx"] // empty')
    [ -n "$pfx" ] || return 1

    # Decode once to check it, so a bad value never reaches RavenDB half printed.
    base64 -d <<< "$pfx" > /dev/null || return 1
    base64 -d <<< "$pfx"
}

certificate_from_secret 2> /dev/null || cat -u "$MOUNTED_CERT"
