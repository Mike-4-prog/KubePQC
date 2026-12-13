# KubePQC

<!-- release-version: 0.2.0 -->

KubePQC runs inside Kubernetes and tests TLS connections to Services and
Ingress hosts. The dashboard shows which endpoints support hybrid
post-quantum key exchange, which still accept classical clients, and which
certificates need attention. Scans stay local. KubePQC never exports
private keys, raw traffic or Secret values.

## Install with Helm

Use [Helm 3.8+ and kubectl](docs/platforms.md) in a namespace you have
permission to scan. Choose one installation method.

### Install from GHCR using OCI

Helm pulls the chart directly from GitHub Container Registry (GHCR).
You can skip the source checkout, `helm repo add` and Artifact Hub.

```sh
helm install kubepqc oci://ghcr.io/jasperjumelet/charts/kubepqc --version 0.2.0 --skip-crds
```

Once the dashboard Pod is running, forward the 0.2.0 Service to localhost.

```sh
kubectl port-forward service/kubepqc-kubepqc 8080:8080
```

### Install from this repository

From the repository root, install with the defaults.

```sh
helm install kubepqc ./charts/kubepqc
```

Once the Pod is running, forward the new dashboard Service.

```sh
kubectl port-forward service/kubepqc-dashboard 8080:8080
```

## Dashboard

Open [the dashboard](http://127.0.0.1:8080/) and keep the terminal open.
**Keep access private.** The dashboard has no built-in authentication.
Press Ctrl+C to stop forwarding. The scanner keeps running.

[![KubePQC dashboard showing TLS findings, algorithm evidence and hybrid key exchange readiness for sample workloads](docs/assets/dashboard.png)](docs/operator-guide.md#development-dashboard-preview)

The screenshot uses sample data across several namespaces. In your own scan,
open **Scan details** to check coverage, then select a Service to see the
negotiated group and fallback tests. A successful hybrid-only probe shows
what the endpoint supports. Ordinary clients may negotiate a different group.

## What the chart installs

- **Dashboard and scanner** run together in one Deployment.
  An internal Service exposes the dashboard, [JSON report](http://127.0.0.1:8080/api/report)
  and metrics on port 8080. An ingress NetworkPolicy limits access where
  the cluster enforces it.
- **Read-only discovery** uses a ServiceAccount, Role and RoleBinding in the
  release namespace. Scans start automatically, with five minutes between
  scans. Secret inventory and cluster-wide discovery are off by default.
  Ingress hostnames can resolve outside the cluster.
- **PostgreSQL** is optional. Only the latest report stays in memory by
  default. Enabling [bundled history](docs/storage.md) adds a StatefulSet
  and Service named `kubepqc-postgres` in the repository chart.

[Chart settings and permissions](charts/kubepqc/README.md) ·
[Upgrade or uninstall](docs/operator-guide.md#upgrade-or-remove-the-release) ·
[Compare sample findings](docs/tutorial.md)

## Build and preview

For local development, use Go 1.26+ (1.27 for the full TLS feature set),
Node.js 22 and npm. Run `make build` to build the console and [CLI](docs/CONTRIBUTOR-GUIDE.md#run-the-cli-locally),
or follow the [console guide](web/README.md) to preview sample data.
See [contributing](CONTRIBUTING.md) for tests and the
[Minikube guide](test/integration/minikube/README.md) for integration checks.

[Operator guide](docs/operator-guide.md) · [Architecture](ARCHITECTURE.md) ·
[Roadmap](ROADMAP.md) · [Security](SECURITY.md) · [Apache 2.0](LICENSE)
