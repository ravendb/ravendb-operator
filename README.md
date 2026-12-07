# RavenDB Kubernetes Operator

<table>
<tr>
<td>

The RavenDB Kubernetes Operator provides a fully automated way to deploy and manage secure RavenDB clusters on Kubernetes. 
It handles certificate management, bootstrapping, rolling upgrades with safety gates, external access, persistent storage orchestration, node lifecycle management, and continuous health and status evaluation - all driven from a single `RavenDBCluster` custom resource.
The operator ensures that every component stays aligned with the declared spec, enabling fully reproducible, declarative RavenDB deployments.

</td>
<td align="right" width="250">

<img src="assets/logo.png" width="250"/>

</td>
</tr>
</table>

---
## Table of Contents

- [Prerequisites](#Prerequisites)  
- [Installation](#installation)  
- [Custom Resource (RavenDBCluster)](#custom-resource-ravendbcluster)  
- [Features](#features)


---
## Prerequisites
Before installing the RavenDB Kubernetes Operator, ensure your environment meets the following requirements:
- A running 1.23 or higher **Kubernetes cluster** (such as: [EKS](https://aws.amazon.com/eks/), [AKS](http://azure.microsoft.com/en-us/products/kubernetes-service), [Kubeadm-based-clusters](https://kubernetes.io/docs/reference/setup-tools/kubeadm/), [Kind](https://kind.sigs.k8s.io/), [Minikube (1.25 or higher)](https://minikube.sigs.k8s.io/docs/))
- [kubectl](https://kubernetes.io/docs/tasks/tools/install-kubectl/)
- [Helm](https://helm.sh/docs/intro/install/)
- [cert-manager](https://cert-manager.io/) - The RavenDB Operator uses admission webhooks, which require TLS certificates.
- [RavenDB License](https://ravendb.net/buy)
- [RavenDB Let's Encrypt Setup Package](https://docs.ravendb.net/7.1/server/security/authentication/certificate-configuration)/Self Signed Certificates Materials

## Installation

There are three supported installation methods:

1. **Helm (recommended)** - install via the two official charts published on ArtifactHub.
2. **`make deploy`** - local development / testing from source.
3. **OLM bundle** - for clusters running Operator Lifecycle Manager.

The operator runs in a dedicated namespace (e.g. `ravendb-operator-system`); each `RavenDBCluster` and its Secrets live in their own workload namespace. The operator creates namespace-scoped `ServiceAccount`, `Role`, and `RoleBinding` resources per cluster namespace, scoped to only the operations the operator needs.

### 1. Install via Helm (recommended)

The Helm distribution is split into **two charts**, each owning a clearly-bounded lifecycle:

| Chart | Scope | Installed | Contains |
|---|---|---|---|
| [`ravendb-operator`](helm/chart/README.md) | Cluster-wide | Once per Kubernetes cluster | Controller `Deployment`, `RavenDBCluster` CRD, RBAC, admission webhooks, cert-manager `Certificate`/`Issuer` |
| [`ravendb-cluster`](helm/cluster-chart/README.md) | Per-namespace | Once per RavenDB cluster you want to run | A `RavenDBCluster` CR, its license/cert Secrets (provisioned or referenced), and Traefik `IngressRouteTCP`s when applicable |

Install in that order: the operator first, then one cluster chart per RavenDB cluster.

#### Step 1 - install the operator

```bash
helm repo add ravendb-operator https://ravendb.github.io/ravendb-operator/helm
helm repo update

helm install ravendb-operator ravendb-operator/ravendb-operator \
  -n ravendb-operator-system --create-namespace
```

This installs the controller, CRDs, RBAC, and webhooks. The operator chart **does not** create cluster-side Secrets or `RavenDBCluster` resources. See [`helm/chart/README.md`](helm/chart/README.md) for full documentation, including the **migration guide for users upgrading from operator chart 1.x to 2.0.0** (the legacy `provisioning.*` flow has been removed).

#### Step 2 - install a RavenDB cluster

```bash
helm install my-cluster ravendb-operator/ravendb-cluster \
  -n ravendb --create-namespace \
  -f my-values.yaml \
  --set-file secrets.license.file=/path/to/license.json \
  --set-file secrets.clientCert.file=/path/to/admin-client-cert.pfx \
  --set-file secrets.nodeCerts.files.a=/path/to/node-a/server.pfx \
  --set-file secrets.nodeCerts.files.b=/path/to/node-b/server.pfx \
  --set-file secrets.nodeCerts.files.c=/path/to/node-c/server.pfx
```

`my-values.yaml` mirrors `RavenDBClusterSpec` 1:1 (nodes, mode, domain, external access, storage, …). The chart provisions Secrets from `--set-file` arguments, **or** references pre-existing Secrets you create with `kubectl` if you'd rather manage them yourself (cert-manager, Vault, sealed-secrets, etc.).

For full options - provisioning vs BYO Secrets, Traefik routing, supported networking modes, upgrade and uninstall semantics, limitations - see [`helm/cluster-chart/README.md`](helm/cluster-chart/README.md).

### 2. make deploy (development / local testing)

This installation method is intended **only for local development**, contributing to the operator, or testing changes before building a production image.  
It uses the manifests generated by Kubebuilder under the `config/` directory and deploys the operator **directly from your local source tree**.

```bash
git clone https://github.com/ravendb/ravendb-operator.git
cd ravendb-operator
# Option A: If you're modifying code or testing custom logic, build the operator binary.
# This compiles the controller and ensures your local environment is correct before deploying.
make build

#Option B: If you want to test the operator inside your own cluster (kind, minikube, or remote):
make docker-build IMG=<your-registry>/<repo>:<tag>
make docker-push IMG=<your-registry>/<repo>:<tag> # or load it inside your cluster

# Uninstall (clean up)
make undeploy
```

### 3. **OLM bundle installation**  
```bash
# Install Operator Lifecycle Manager (OLM), a tool to help manage the Operators running on your cluster.
$ curl -sL https://github.com/operator-framework/operator-lifecycle-manager/releases/download/v0.38.0/install.sh | bash -s v0.38.0

# Install the operator by running the following command
$ kubectl create -f https://operatorhub.io/install/ravendb-operator.yaml

# After install, watch the operator come up using next command
$ kubectl get csv -n operators
```
---

## Custom Resource (`RavenDBCluster`)

The `RavenDBCluster` custom resource is the **single source of truth** for your RavenDB deployment.  
It defines node topology, TLS mode (Let's Encrypt or self-signed), external access strategy (Ingress / LoadBalancer), storage layout, images, and bootstrap behavior.  
Once the operator reconciles this resource, it will create and manage all underlying Kubernetes objects (StatefulSets, Services, Ingresses, Jobs, PVCs, etc.) needed to run the cluster.
>Note: Feel free to shape the CRD however you need - the validation webhooks have your back, watching for misconfigurations and letting you know right away if something doesn’t look right.

For a deeper dive into each aspect of the spec, see the dedicated examples and documentation:
- **TLS modes (Let's Encrypt / Self-Signed)** [examples/tls/README.md](examples/tls/readme.md)
- **External access options**  
  - AWS NLB: [examples/networking/external_access/aws-nlb/README.md](examples/networking/external_access/aws-nlb/readme.md)
  - Azure LB: [examples/networking/external_access/azure-lb/README.md](examples/networking/external_access/azure-lb/readme.md)
  - HAProxy: [examples/networking/external_access/haproxy/README.md](examples/networking/external_access/haproxy/readme.md)
  - Traefik: [examples/networking/external_access/traefik/README.md](examples/networking/external_access/traefik/readme.md)
  - NGINX: [examples/networking/external_access/nginx/README.md](examples/networking/external_access/nginx/readme.md)
- **Storage options** [examples/storage/README.md](examples/storage/readme.md)
- **Cluster bootstrapping** [examples/cluster/README.md](examples/cluster/readme.md)
- **Nutanix Kubernetes Platform (NKP)** [examples/nutanix-nkp/readme.md](examples/nutanix-nkp/readme.md)

Below is an **example** of a **Let's Encrypt–based** cluster using the **AWS-NLB** external access mode and **Perssist/Restoring Data**. 

```yaml
apiVersion: ravendb.ravendb.io/v1
kind: RavenDBCluster
metadata:
  labels:
    app.kubernetes.io/name: ravendb-operator
  name: ravendbcluster-sample
  namespace: ravendb-dev
spec:
  nodes:
    - tag: a
      publicServerUrl: https://a.domain.development.run:443
      publicServerUrlTcp: tcp://a-tcp.domain.development.run:443
      certSecretRef: ravendb-certs-a
    - tag: b
      publicServerUrl: https://b.domain.development.run:443
      publicServerUrlTcp: tcp://b-tcp.domain.development.run:443
      certSecretRef: ravendb-certs-b
    - tag: c
      publicServerUrl: https://c.domain.development.run:443
      publicServerUrlTcp: tcp://c-tcp.domain.development.run:443
      certSecretRef: ravendb-certs-c
  image: ravendb/ravendb:latest
  imagePullPolicy: IfNotPresent
  mode: LetsEncrypt
  email: user@ravendb.net
  licenseSecretRef: ravendb-license
  clientCertSecretRef: ravendb-client-cert
  domain: domain.development.run
  env:
    RAVEN_Features_Availability: "Experimental"
  externalAccessConfiguration:
    type: aws-nlb
    awsExternalAccessContext:
      nodeMappings:
        - tag: a
          eipAllocationId: eipalloc-0f12ab34cd56ef789
          subnetId: subnet-0aa1bb22cc33dd44e
          availabilityZone: us-east-1a
        - tag: b
          eipAllocationId: eipalloc-0123abcd4567ef890
          subnetId: subnet-0555aa66bb77cc88d
          availabilityZone: us-east-1b
        - tag: c
          eipAllocationId: eipalloc-0abc1234def567890
          subnetId: subnet-0999ee11ff22gg33h
          availabilityZone: us-east-1c
  storage:
    data:
      size: 10Gi
      storageClassName: gp3
      accessModes:
        - ReadWriteOnce
    logs:
      ravendb:
        size: 1Gi
        storageClassName: gp2
        accessModes:
          - ReadWriteOnce
      audit:
        size: 1Gi
        storageClassName: gp2
    additionalVolumes:
        - name: scripts
            mountPath: /tmp/scripts
            volumeSource:
            configMap:
                name: myscripts
        - name: restore-volume
            mountPath: /tmp/restore
            volumeSource:
            persistentVolumeClaim:
                claimName: restore-backup-pvc      
```

---

## Features
#### Certificate and TLS Management
- Let's Encrypt mode using RavenDB’s built-in LE support
- Self-signed / bring-your-own certificate mode
- Works with:
  - Per-node certificates from a RavenDB Setup Package.
  - A single shared server certificate in self-signed scenarios.
- Manages webhook serving certificates through cert-manager.
- Handles certificate provisioning for nodes and clients.
- Automatically rotated secrets upon server-certificate renewal

#### Cluster Bootstrapper
- Runs a short-lived Kubernetes `Job`, with no internet access required, to:
  - Wait until every node answers on its public URL.
  - Form the cluster (leader + members/watchers) based on `spec.nodes`.
  - Rerun safely over existing data: nodes that already belong to the cluster are skipped, and a node that lost its data is rejoined.
- Authenticates with the ClusterAdmin client certificate only. RavenDB nodes trust it from their first start through its thumbprint (`Security.WellKnownCertificates.Admin`), so server certificates need no Client Authentication usage. To replace the admin certificate later, register the new one in RavenDB before updating the Secret.
- Every attempt runs in its own pod, and failed attempts stay in the namespace with their logs (`kubectl logs -l job-name=ravendb-cluster-init`). `BootstrapCompleted` turns `BootstrapFailed` only once the `Job` gives up retrying.
- Declarative definition of node topology, URLs, and certificate references.

#### External Access Management
- Supports multiple exposure mechanisms:
  - AWS Network Load Balancer (one NLB per node, with explicit `tag` → EIP/subnet/AZ mapping).
  - Azure Load Balancer (per-node public IPs via AKS-managed SLB frontends).
  - NGINX Ingress.
  - HAProxy Ingress.
  - Traefik Ingress.

#### Storage Configuration
- Declarative configuration of data, log, and audit volumes.
- Supports Kubernetes storage backends including:
  - local-path
  - AWS EBS / EBS-CSI
  - Azure Disk / Azure Disk CSI
  - Additional volumes (ConfigMap, Secret, PVC, emptyDir)
- `spec.storage.deletionPolicy` decides what happens to the volumes when the `RavenDBCluster` is deleted: `Retain` (default) keeps them, so recreating the cluster resumes from the same data, and `Delete` removes them with the cluster.

#### Environment Options
  - Ability to set environment variables on RavenDB pods via `spec.env` (for feature flags and advanced configuration).

#### Resources and Scheduling
- `spec.resources` sets CPU and memory requests and limits on every RavenDB pod, using the standard Kubernetes `ResourceRequirements` shape. Namespaces with a `ResourceQuota` reject pods without requests, so set them there.
- The bootstrapper `Job` always declares small requests and a memory limit, so it schedules under quotas as well.
- RavenDB nodes are spread across hosts and zones as evenly as the scheduler can (soft `topologySpreadConstraints` on `kubernetes.io/hostname` and `topology.kubernetes.io/zone`), so a single worker or zone failure takes down as few nodes as possible.
- `spec.scheduling` adds `nodeSelector` and `tolerations` (dedicated node pools) and replaces the default spread with your own `topologySpreadConstraints`. A constraint without a `labelSelector` selects the RavenDB pods of the cluster. For example, `whenUnsatisfiable: DoNotSchedule` on `kubernetes.io/hostname` guarantees one node per worker.
- Every cluster gets a `PodDisruptionBudget` (`ravendb-nodes`) that lets voluntary disruptions, such as node drains during platform upgrades, take down one RavenDB node at a time. Pods that are not ready can always be evicted, so a broken node never blocks a drain.
- Changes to `spec.resources` reach a cluster that already finished bootstrapping together with the next RavenDB version upgrade, the same way other pod template changes do.

#### Rolling Upgrades
- Orchestrates rolling upgrades of RavenDB nodes.
- Ensures availability and ordering requirements during updates.
- Performs node-by-node upgrades in the order defined in the `RavenDBCluster` spec.
- Stops the upgrade on failed gates, keeps the state visible in status and Events, and automatically resumes from the same node once the underlying issue is fixed.
- Prevents accidental version downgrades.

#### Health and Status Reporting
- Exposes a single lifecycle field, `.status.phase` (`Deploying`, `Running`, `Error`), plus a short `.status.message` explaining the current state.
- Maintains detailed `.status.conditions[]` for `Ready`, `Progressing`, `Degraded`, and required health gates such as `CertificatesReady`, `LicensesValid`, `StorageReady`, `NodesHealthy`, `BootstrapCompleted`, and `ExternalAccessReady`.
- Derives `phase` deterministically from these conditions and **emits Kubernetes Events** on every condition transition, so `kubectl describe ravendbclusters <name>` shows exactly what is blocking readiness and why.
- RavenDB pods report `Ready` only once the server answers `/setup/alive` over HTTPS, so `NodesHealthy`, the disruption budget, and platform dashboards reflect the server rather than the container. The per-node Services keep routing to pods that are not ready, so traffic between RavenDB nodes never depends on the probe.

#### Development and Testing Support
- Local deployment via `make deploy` without requiring Helm or OLM.
- Validating and mutating admission webhooks for CRD correctness.
- Server-side apply for consistent updates and ownership.
- Supports incremental and partial reconciliations based on resource changes.


