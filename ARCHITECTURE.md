# Architecture

One Go process serves the CLI and the periodic scanner. The React bundle is
embedded at build time. The server requires no JS runtime, CDN or outbound
telemetry. Scanner network activity consists of Kubernetes API calls,
configured probes, DNS and optional PostgreSQL. The CLI and dashboard can
also import local [mesh route samples](docs/service-mesh.md).

```text
CLI or periodic timer
  -> runScan -> paged discovery -> bounded tasks -> TLS and certificate inventory
  -> buildReport -> per-finding evidence, actions and namespace scores
  -> immutable JSON snapshot -> optional scoped PostgreSQL transaction
                             -> read-only HTTP API -> React
```

| Boundary | Responsibility |
| --- | --- |
| `cmd/kubepqc/main.go` | Validate input, load roots once and handle shutdown. |
| `discovery.go`, `gateway.go`, `scheduler.go` | Read Kubernetes resources, record API gaps, identify eligible paths and deduplicate work. |
| `probe.go`, `internal/tlsprobe` | Measure the inspection handshake, restricted offers and inconclusive results. |
| `certificates.go`, `internal/certinventory` | Decode bounded inputs and check individual signatures in memory. |
| `internal/assessment`, `internal/standards` | Interpret transport and path composition separately. Maintain the standards vocabulary. |
| `model.go`, `evidence.go`, `assessment.go`, `report.go` | Project non-secret evidence into the versioned report and derive actions and scores. |
| `policy.go` | Optional namespace-scoped audit status for live Service and Ingress probes. |
| `charts/kubepqc/templates/admission.yaml` | Optional API server admission checks for reviewed TLS server Pods in designated namespaces. |
| `dashboard.go`, `internal/history` | Atomic latest snapshot, private HTTP routes, scoped SQL storage, migration and retention. |
| `web/` | Local React assets, filtering, details, theme preference, synthetic preview and tests. |

## Trust boundaries

The scanner inventories Istio and Linkerd sidecars with its existing Pod
list permission. The [Minikube mesh test](test/integration/minikube/mesh.md) collects
route evidence separately. A sampled route and a Service TLS probe describe
different connections. Only the latter enters endpoint readiness and policy
status.

The [admission profile](docs/namespace-enforcement.md) runs in the Kubernetes
API server. It checks Pod requests independently of scanner availability and
the latest audit result. An administrator reviews the allowed images and
startup settings. The TLS listener in the approved image must reject unwanted
handshakes. Existing Pods and outside endpoints require separate checks.

## Failure boundaries

Discovery APIs fail independently. A missing optional CRD is skipped.
An access failure creates a scan issue. Endpoint reachability failures are
findings with low confidence. A failed capability probe does not establish
strict enforcement unless the peer explicitly rejects that offer. A TLS
sample can cover different replicas, so conflicting outcomes stay unassessed.

The HTTP server starts before the first scan. Readers see a complete prior
snapshot or a new one. On startup, an invalid configured history store is
fatal. A later write failure preserves the latest in-memory report and raises
a storage warning. The next scan retries storage. No background scan overlaps
the previous scan within one process. Use a single replica per scope.

## Data handling

The Kubernetes API supplies whole Secret objects, even for a type-filtered
list. Only certificate bytes are inspected and only projected metadata reaches
reports. Certificates in the supplied order and the actual path chosen by
the trust validator can differ. The former supplies independent signature
checks and the latter drives trusted-path composition. The API and database
contain sensitive infrastructure identifiers. See [storage](docs/storage.md),
[evidence](docs/evidence-model.md) and [release gates](ROADMAP.md).
