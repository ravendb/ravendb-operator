# Running on Nutanix Kubernetes Platform (NKP)

The operator runs on NKP like on any conformant Kubernetes cluster. This page covers what is specific to NKP: the platform services it relies on, the Traefik configuration, storage, air-gapped clusters, and node failures.

## What NKP already provides

| Needed by | NKP component |
|---|---|
| Operator webhook certificates | cert-manager, a platform application |
| External access to RavenDB nodes | Traefik (`kommander-traefik`), the default ingress controller |
| Data volumes | the `nutanix-volume` StorageClass (Nutanix Volumes, block storage, `ReadWriteOnce`) |
| Metrics | kube-prometheus-stack |

The operator pod, the RavenDB pods, and the bootstrapper pod all satisfy the `restricted` Pod Security Standard that hardened NKP clusters enforce, so they can run in namespaces that enforce it.

## Install the operator

Install the chart from the OCI registry, which is also what Flux-based catalogs consume:

```bash
helm install ravendb-operator oci://ghcr.io/ravendb/charts/ravendb-operator \
  --version <version> -n ravendb-operator-system --create-namespace
```

Disabling or uninstalling the operator keeps the `RavenDBCluster` CRD, so existing clusters and their data are not affected.

## Create a RavenDB cluster

Use the [`ravendb-cluster`](../../helm/cluster-chart/README.md) chart with [`values-nkp.yaml`](values-nkp.yaml) as a starting point:

```bash
helm install ravendb oci://ghcr.io/ravendb/charts/ravendb-cluster --version <version> \
  -n ravendb --create-namespace \
  -f values-nkp.yaml \
  --set-file secrets.license.file=license.json \
  --set-file secrets.clientCert.file=admin.client.pfx \
  --set-file secrets.clusterCert.file=cluster.server.pfx \
  --set-file secrets.caCert.file=ca.crt
```

What the values change compared with the chart defaults:

- **Traefik entrypoints.** The NKP Traefik configuration has a `websecure` entrypoint on port 443 and no dedicated TCP entrypoint. Point both `traefik.entryPoints.https` and `traefik.entryPoints.tcp` at `websecure` and put the TCP URLs of the nodes on port 443. Traefik routes HTTPS and TCP by SNI with TLS passthrough.
- **Storage.** `storageClassName: nutanix-volume`.
- **Resources.** `spec.resources` sets requests and limits, which namespaces with a `ResourceQuota` require.
- **One RavenDB node per worker.** A `DoNotSchedule` spread constraint on `kubernetes.io/hostname`. Without it the operator still spreads the nodes, but only as a preference.

To spread across NKP failure domains, add a constraint on the node label that identifies the failure domain. When your nodes carry `topology.kubernetes.io/zone`, the default spread already covers it.

## Air-gapped clusters

Mirror two images into the registry your cluster pulls from:

- `ravendb/ravendb-operator:<version>`
- the RavenDB image you set in `spec.image`, for example `ravendb/ravendb:<version>`

The cluster bootstrap and the certificate renewal hook only talk to the RavenDB nodes and the Kubernetes API, so they need no internet access.

## Node failures and upgrades

- **Drains.** Every cluster has a `PodDisruptionBudget` (`ravendb-nodes`) that lets one RavenDB node go down at a time, so NKP node pool upgrades, which drain workers one by one, never take a cluster below quorum.
- **A worker that powers off.** Kubernetes keeps a StatefulSet pod bound to its node until the node comes back, so the RavenDB node on that worker stays down while the others keep serving. To bring it up on another worker, which Nutanix Volumes allows, mark the failed node out of service and remove the taint once the node is back or replaced:

  ```bash
  kubectl taint nodes <node> node.kubernetes.io/out-of-service=nodeshutdown:NoExecute
  kubectl taint nodes <node> node.kubernetes.io/out-of-service-
  ```

## Monitoring

Enable the ServiceMonitor in the operator chart and give it the label your Prometheus selects ServiceMonitors by (see `serviceMonitorSelector` on the `Prometheus` resource):

```bash
helm upgrade ravendb-operator oci://ghcr.io/ravendb/charts/ravendb-operator --version <version> \
  -n ravendb-operator-system --reuse-values \
  --set metrics.serviceMonitor.enabled=true \
  --set metrics.serviceMonitor.labels.<label>=<value>
```
