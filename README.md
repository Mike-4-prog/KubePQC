[![Artifact Hub](https://img.shields.io/endpoint?url=https://artifacthub.io/badge/repository/kubepqc)](https://artifacthub.io/packages/search?repo=kubepqc)
# KubePQC

KubePQC checks which Kubernetes Services and Ingress hosts support
**hybrid post-quantum key exchange** in TLS. The dashboard shows which
endpoints still accept classical connections and which certificates need attention.

[Documentation](https://docs.kubepqc.com/) ·
[Installation options](https://docs.kubepqc.com/#installation) ·
[Helm settings](https://docs.kubepqc.com/#helm-values)

<details>
<summary>Preview the dashboard with sample data</summary>

[![Sample dashboard showing 13 of 14 TLS paths assessed](docs/assets/dashboard.png)](https://docs.kubepqc.com/#preview)

</details>

## Quick start

Use Helm 3.8+ and kubectl with permission to scan **all namespaces**.
The scanner has read-only access. Secret inventory and PostgreSQL history
are off. Ingress hosts can resolve outside the cluster. KubePQC never
exports private keys, raw traffic or Secret values.

The [repository chart](charts/kubepqc/README.md) scans all namespaces by
default. Chart 0.3.0 requires `rbac.clusterWide=true` for the same scope.

```sh
helm install kubepqc oci://ghcr.io/jasperjumelet/charts/kubepqc --version 0.3.0 --set rbac.clusterWide=true --wait
kubectl port-forward service/kubepqc-dashboard 8080:8080
```

Leave the terminal open and visit [the dashboard](http://127.0.0.1:8080/).
**Keep it private.** The dashboard has no built-in authentication.

Select a Service and open **TLS inspection**. **Negotiated group** shows
what the scanner used in its default handshake. A successful hybrid-only
test shows what the server supports. Other clients may negotiate differently.

[Contributing](CONTRIBUTING.md) · [Security](SECURITY.md) · [Apache 2.0](LICENSE)
