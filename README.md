# KubePQC

<!-- release-version: 0.2.0-dev -->

KubePQC runs inside Kubernetes and tests TLS connections to Services and
Ingress hosts. It shows which endpoints support hybrid key exchange and
which still accept classical TLS 1.3 or TLS 1.2 clients.

## Get your first scan

1. [Preview the two-command Helm install](docs/operator-guide.md#install-with-helm)
   on macOS, Linux or Windows. The same commands work on an existing cluster
   without a source checkout or local build.
2. [Open the dashboard](docs/operator-guide.md#read-a-scan) and search for
   a Service. **Hybrid ready** means a hybrid connection works and classical
   fallback is still possible.
3. [Disable fallback on Traefik, HAProxy or NGINX](docs/operator-guide.md#remediate-and-enforce-hybrid-tls)
   and verify both rejection and successful hybrid connections.

The two-command install requires the upcoming 0.2.0 release. To install today,
follow the [0.1.1 instructions](docs/operator-guide.md#install-version-011).
The [published chart](https://artifacthub.io/packages/helm/kubepqc/kubepqc/0.1.1)
defaults to cluster-wide access. The guide scopes 0.1.1 to one namespace,
where it still needs permission to list all Secrets. Keep the dashboard
private. It has no built-in authentication.

[Compare example findings](docs/tutorial.md) without a cluster or open
`docs/index.html` to read the guides offline.

## Development reference

The rest of this README describes `main`. The new console, history API,
admission settings and updated permissions are features of the development
build. See [chart values](docs/operator-guide.md#helm-values) and
[site maintenance](site/README.md).

See the [development dashboard tour](docs/operator-guide.md#development-dashboard-preview)
to check coverage, interpret findings and investigate a namespace.

## Scope

- Services with likely TLS TCP ports and concrete Ingress hostnames receive
  active handshakes. Names, appProtocol, ports 443, 8443, 9443 and 10443 or
  the annotation `security.kubepqc.io/tls-ports: "8444,10443"` select Service
  ports. Service DNS uses the configurable cluster domain. Headless, external
  and skipped Services are listed as inventory. Ingress hostnames can resolve
  outside the cluster. Review DNS and egress before enabling broad discovery.
- TLS Secrets and live peers share the [certificate verifier](docs/slh-dsa-interoperability.md).
  The public key, issuer signature, path trust and key exchange are separate.
  The scanner never stores raw certificates, key bytes or Secret data.
- Gateway API v1 TLS/HTTPS listeners, cert-manager Certificates and Istio or
  Linkerd sidecars provide configuration evidence. Optional EndpointSlice TCP
  checks report open advertised ports. The scanner needs no node mounts, Pod
  exec or packet capture. See [mesh route evidence](docs/service-mesh.md)
  for CLI or dashboard import.
- One active sample does not cover every load-balanced backend. This is a
  TLS/PKI scanner. Cryptography inside arbitrary application code, images,
  databases and node filesystems remains outside its visibility.

## Build and preview

Use Go 1.26+ (1.27 for native ML-DSA TLS and standalone ML-KEM-1024),
Node.js 22 and npm. No JavaScript runtime or CDN is needed in the image.

```sh
npm --prefix web ci --ignore-scripts
npm --prefix web test
npm --prefix web run build
go vet ./...
go test ./...
go build -o bin/kubepqc ./cmd/kubepqc
```

For a local [synthetic preview](web/README.md), run `npm --prefix web run preview`
and visit [127.0.0.1:4187](http://127.0.0.1:4187). The sample data never ships
in the scanner. To inspect an authorized local TLS service without accessing
Kubernetes, use `bin/kubepqc --serve --endpoint localhost:8443`. The console
binds to [127.0.0.1:8080](http://127.0.0.1:8080). Supply `--ca-file` for
a private root. Do not pass passwords, raw IP addresses or URL paths.
Without `--serve`, output is JSON or `--output text`. A partial Kubernetes
scan still prints its report and exits nonzero. A negative finding alone does
not cause a nonzero exit. Unlike the chart, CLI discovery defaults to all
namespaces with Secret inventory enabled. Restrict its scope explicitly.

## Helm and PostgreSQL

The [development chart](charts/kubepqc/README.md) defaults to its release namespace,
read-only discovery, a private ClusterIP, inbound NetworkPolicy and
in-memory storage. NetworkPolicy requires support from your CNI. **There is
no built-in authentication.** Use port-forwarding or an authenticated reverse
proxy. A filter is never an authorization boundary.

The development chart uses system roots and disables Secret inventory by default.
Live TLS probes remain available.
To include certificates from selected namespaces only, set
`scanner.includeSecrets` to `true` and `scanner.secretNamespaces` to `[payments, edge]`
in the cluster-wide profile. Kubernetes allows reading **all Secrets** in
each selected namespace, even with a TLS-only selector. See the
[chart permissions](charts/kubepqc/README.md#rbac) before enabling it.

The bundled PostgreSQL 17 StatefulSet uses a PVC and a restricted login.
It is intended for isolated installations. Use a managed database with
verified TLS for production. See [storage, retention and recovery](docs/storage.md).
History is opt-in. The default retention when enabled is 100 snapshots.

## Operations

| Route | Purpose |
| --- | --- |
| `GET /healthz` | Process liveness, independent of scan duration |
| `GET /readyz` | First scan completed and configured database reachable |
| `GET /api/report` | Latest snapshot, 503 before the first result |
| `GET /api/history`, `GET /api/history/{id}` | Recent snapshots and individual historical reports in this scope |
| `GET /metrics` | Readiness, coverage, errors and persistence health |

The scanner publishes namespaced `PQCTransportPolicy` audit status with
`rbac.updatePolicyStatus=true` or `--update-policy-status`. Missing probe
results prevent a compliant verdict. The chart's separate
[`admission.policies`](docs/namespace-enforcement.md) can restrict Pods to
approved server images and startup settings. The TLS listener enforces key
exchange during each handshake. Review
[RBAC](charts/kubepqc/README.md), [scheduling](docs/scanner-scheduling.md),
[architecture](ARCHITECTURE.md), [review](docs/review.md) and
[roadmap](ROADMAP.md) before rollout.

For integration, follow the [isolated test instructions](test/integration/minikube/README.md)
and [repository rules](AGENTS.md). `docker build --target demo -t kubepqc:hybrid-demo .`
builds the separate TLS fixture. The default runtime contains only the scanner.

KubePQC uses [Apache 2.0](LICENSE). See [contributing](CONTRIBUTING.md),
[security reporting](SECURITY.md) and [release documentation](docs/publishing-helm-chart.md).
