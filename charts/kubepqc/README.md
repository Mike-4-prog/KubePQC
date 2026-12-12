# KubePQC

[![Artifact Hub](https://img.shields.io/endpoint?url=https://artifacthub.io/badge/repository/kubepqc&style=flat-square)](https://artifacthub.io/packages/helm/kubepqc/kubepqc)
[![Helm chart version](https://img.shields.io/badge/Helm%20Chart-0.2.0-dev-0F1689?style=flat-square&logo=helm&logoColor=white)](https://artifacthub.io/packages/helm/kubepqc/kubepqc)
[![License](https://img.shields.io/badge/License-Apache--2.0-D97706?style=flat-square&logo=apache&logoColor=white)](https://github.com/jasperjumelet/kubepqc/blob/main/LICENSE)
[![Security policy](https://img.shields.io/badge/Security-Policy-16A34A?style=flat-square&logo=github&logoColor=white)](https://github.com/jasperjumelet/kubepqc/security/policy)

<!-- release-version: 0.2.0-dev -->

KubePQC is an in-cluster TLS and post-quantum readiness scanner. It discovers
TLS-relevant Kubernetes resources, performs local TLS capability probes, and
provides a dashboard, JSON report API, and Prometheus metrics. It does not
export private keys, raw traffic, Secret values, or kubeconfig contents.

`Hybrid-Ready` is evidence that an endpoint accepts a tested TLS 1.3
hybrid ML-KEM key-exchange group. It is not evidence that ordinary
client traffic negotiated hybrid KEX, nor that the certificate uses
post-quantum authentication.

## Local installation

Follow the [operator guide](../../docs/operator-guide.md) for a complete
Minikube walkthrough, [all values](../../docs/operator-guide.md#helm-values),
diagnostics and upgrade instructions. Try the [optional lab](../../docs/tutorial.md)
to compare findings before and after remediation.

Use the local chart with an image built from this checkout and loaded into
Minikube as `kubepqc:local-0.2.0-dev`. Older published images lack the new scanner flags,
history API and readiness probe. This chart defaults to **one namespace**.
On upgrades, explicitly set `rbac.clusterWide=true` to retain all-namespace
discovery. Review permissions before enabling Secret inventory cluster-wide.

Use Helm 3.8 or newer. For every Minikube operation, stop unless the current
context is exactly `minikube`. Commands below run from the repository root.

```sh
test "$(kubectl config current-context)" = minikube || exit 1
helm --kube-context minikube install kubepqc ./charts/kubepqc \
  --namespace kubepqc-system --create-namespace \
  --set image.repository=kubepqc,image.tag=local-0.2.0-dev,image.pullPolicy=Never \
  --skip-crds --wait
```

For cluster-wide scans with minimal access, add
`--set rbac.clusterWide=true,scanner.includeSecrets=false`. Enable Secrets
only after reviewing the implications below. For a single existing namespace,
set `scanner.namespace`. Helm creates the Role and RoleBinding there, with the
ServiceAccount in the release namespace.

## Common settings

| Value | Default | Description |
| --- | --- | --- |
| `image.repository` | `ghcr.io/jasperjumelet/kubepqc` | KubePQC container image repository. |
| `image.tag` | chart app version | Image tag to deploy. |
| `image.pullPolicy` | `IfNotPresent` | Use `Never` for preloaded local images. |
| `scanner.scanInterval` | `5m` | Interval between active scans. |
| `scanner.timeout` | `8s` | Timeout for each TLS handshake. |
| `scanner.maxConcurrency` | `8` | Concurrent network workers, from 1 to 128. |
| `scanner.retryAttempts` | `1` | Extra attempts on transient inspection failures, from 0 to 5. |
| `scanner.namespace` | empty | An explicit namespace overrides cluster-wide discovery. |
| `scanner.clusterDomain` | `cluster.local` | DNS suffix for Service probes. |
| `scanner.includeSecrets` | `false` | Enable TLS Secret inventory and its list permission. |
| `scanner.secretNamespaces` | `[]` | Limit Secret discovery to these existing namespaces during cluster-wide scans. |
| `scanner.allowClusterWideSecrets` | `false` | With Secret discovery enabled, explicitly grant access to all Secrets in the cluster. Incompatible with a namespace list. |
| `scanner.includePodEndpoints` | `false` | Opt in to TCP checks on ready EndpointSlice addresses. This can create substantial traffic. |
| `scanner.meshEvidenceConfigMap` | `""` | Mount the `routes.json` key of an existing release-namespace ConfigMap for [route evidence](../../docs/service-mesh.md) import. |
| `scanner.trustedCABundle` | empty | Additional PEM CA roots for private PKI. |
| `scanner.trustClusterCA` | `false` | Trust the mounted service account CA for all TLS probes. Requires that mount. Mutually exclusive with `trustedCABundle`. |
| `rbac.clusterWide` | `false` | With no explicit namespace, switch from release namespace to all namespaces. |
| `rbac.updatePolicyStatus` | `false` | Opt in to writing policy audit results. |
| `rbac.create` | `true` | Set false to provide your own RBAC for the scanner scope. |
| `admission.policies` | `[]` | Per-namespace Pod restrictions for approved TLS servers. See [policy requirements](../../docs/namespace-enforcement.md). |
| `networkPolicy.enabled` | `true` | Restrict inbound traffic to the dashboard and bundled PostgreSQL. Requires a CNI enforcing NetworkPolicy. |
| `networkPolicy.dashboardIngress` | `[]` | Explicit ingress rules for authorized HTTP proxies or metrics scrapers. |
| `service.type` | `ClusterIP` | Kubernetes service type for the dashboard. |
| `history.enabled` | `false` | Persist redacted snapshots in PostgreSQL. |
| `history.existingSecret` | empty | Name of a pre-existing Secret in the release namespace. |
| `history.external` | `false` | Use a supplied PostgreSQL URL instead of creating a database. |
| `history.scope` | release namespace/name | Unique per scanning installation. Scanner namespace and TLS Secret selection partition the history automatically. |
| `history.limit` | `100` | Keep this many snapshots per scope, from 1 to 10,000. |
| `history.postgres.size` | `5Gi` | Requested storage for the bundled PostgreSQL PVC. |
| `history.postgres.storageClass` | empty | Use the cluster default StorageClass unless specified. |

## RBAC

To collect Service, Pod and routing inventory across the cluster while
limiting TLS Secret reads to two application namespaces, use the following
values. Both namespaces must exist before installation.

```yaml
rbac:
  clusterWide: true
scanner:
  includeSecrets: true
  secretNamespaces: [payments, edge]
```

This creates a Role and RoleBinding in each listed namespace. The ClusterRole
has no Secret permissions. The scanner requests each namespace separately.
An empty list with Secret discovery enabled fails closed for cluster-wide
scans unless `scanner.allowClusterWideSecrets` is explicitly enabled.
For local CLI use, the equivalent list is `--secret-namespaces=payments,edge`
with `--include-secrets=true`. Inspect the scope in **Scan details**.

| API group | Resource | Verb | Purpose |
| --- | --- | --- | --- |
| core | `services` | list | Service inventory and TLS target selection |
| core | `pods` | list | Istio and Linkerd sidecar inventory |
| core | `secrets` | list | TLS Secret certificates, only when enabled |
| `networking.k8s.io` | `ingresses` | list | Ingress inventory and TLS target selection |
| `gateway.networking.k8s.io` | `gateways` | list | Gateway v1 listener inventory when installed |
| `cert-manager.io` | `certificates` | list | Certificate metadata when installed |
| `discovery.k8s.io` | `endpointslices` | list | Optional pod endpoint TCP checks |
| `security.kubepqc.io` | `pqctransportpolicies` | list | Opt-in policy evaluation |
| `security.kubepqc.io` | `pqctransportpolicies/status` | update | Opt-in audit status publication |

The scanner requests TLS Secrets with a type selector, but Kubernetes
`list` allows reading **all Secret contents in scope**. This includes database
credentials if the release namespace is in scope. Keep inventory disabled
where that access is inappropriate. The database pod mounts no API token.
The supplied audit CRD is a cluster-wide definition for namespaced policies.
The example skips its installation. Omit `--skip-crds` on a fresh install
when the installer should create that definition. For an existing release,
install or update it separately before enabling `rbac.updatePolicyStatus`.

The optional [admission profile](../../docs/namespace-enforcement.md)
requires Kubernetes 1.30+ and installer access to cluster-scoped
`admissionregistration.k8s.io/v1` ValidatingAdmissionPolicies and their
bindings. It adds no scanner permissions. It works independently of the
audit CRD and excludes sidecar-injected Pods in the selected namespaces.

## Optional PostgreSQL

Provision an Opaque Secret named `kubepqc-db` in the release namespace using
your secret manager. For the bundled database supply two distinct random
keys, `postgres-password` for initialization and `password` for the application.
Add these values to the local install command using a values file.

```yaml
history:
  enabled: true
  existingSecret: kubepqc-db
  limit: 100
```

The bundled PostgreSQL 17 instance uses a single PVC, SCRAM and an internal
headless Service. Its connection is unencrypted. For production, use
`history.external=true` and provide a Secret key `url` with
`sslmode=verify-full`. Set a unique `history.scope` when sharing a database.
See [storage and retention](../../docs/storage.md) for sizing, access,
rotation, backups and recovery.

## Dashboard and metrics

Keep the dashboard private by using a local port-forward:

```sh
test "$(kubectl config current-context)" = minikube || exit 1
kubectl --context=minikube -n kubepqc-system port-forward \
  service/kubepqc-kubepqc 8080:8080
```

Open `http://localhost:8080`. The application also serves `/api/report`,
`/api/history`, `/api/history/{id}`, `/metrics`, `/readyz` and `/healthz`.
No authentication is built in. Keep it private or use an authenticated proxy.
Review all policies selecting these pods because ingress grants are additive.

## Links and support

- Website: [kubepqc.com](https://www.kubepqc.com)
- Source and issues: [github.com/jasperjumelet/kubepqc](https://github.com/jasperjumelet/kubepqc)
- Support and bug reports: [GitHub Issues](https://github.com/jasperjumelet/kubepqc/issues)
- Security reports: [GitHub Security Policy](https://github.com/jasperjumelet/kubepqc/security/policy)
