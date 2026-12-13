# KubePQC Helm chart

<!-- release-version: 0.2.0 -->

This chart runs the TLS scanner and dashboard in one Deployment. By default
it scans the release namespace, waits five minutes between scans and keeps
only the latest report in memory.

[Install the published chart](https://docs.kubepqc.com/#installation) ·
[Helm values](https://docs.kubepqc.com/#helm-values) ·
[Scan history](https://docs.kubepqc.com/#history)

## Install from a checkout

From the repository root, use Helm 3.8+ and kubectl in a namespace you
have permission to scan.

```sh
helm install kubepqc ./charts/kubepqc --wait
kubectl port-forward service/kubepqc-dashboard 8080:8080
```

Open [the dashboard](http://127.0.0.1:8080/). Keep it private. The dashboard,
reports and metrics share a Service without authentication. The default
ingress NetworkPolicy requires a network plugin that enforces it.

**Upgrading from 0.2.0 with bundled PostgreSQL?** Back up the database and
[check the upgrade steps](https://docs.kubepqc.com/#troubleshooting-upgrade-or-remove-the-release)
to keep the existing volume.

## RBAC

The scanner uses a read-only Role in the release namespace by default.
Set `scanner.namespace` to scan a different namespace. With no explicit
namespace, `rbac.clusterWide=true` grants a ClusterRole instead.

| API group | Resource | Verb | Used for |
| --- | --- | --- | --- |
| core | `services` | list | Service TLS targets |
| core | `pods` | list | Istio and Linkerd sidecars |
| `networking.k8s.io` | `ingresses` | list | Ingress TLS targets |
| `gateway.networking.k8s.io` | `gateways` | list | Gateway listeners |
| `cert-manager.io` | `certificates` | list | Certificate metadata |
| core | `secrets` | list | Optional TLS certificate inventory |
| `discovery.k8s.io` | `endpointslices` | list | Optional TCP checks |
| `security.kubepqc.io` | `pqctransportpolicies` | list | Optional policy audits |
| `security.kubepqc.io` | `pqctransportpolicies/status` | update | Optional audit results |

**Secret inventory is off by default.** Enabling `scanner.includeSecrets`
grants access to **all Secret contents** in scope, even with a TLS filter.
For cluster-wide scans, prefer `scanner.secretNamespaces` to grant access
only in named namespaces. An empty list requires explicit
`scanner.allowClusterWideSecrets=true` when Secret inventory is enabled.

For audits, have an administrator install the policy CRD before enabling
`rbac.updatePolicyStatus`. [Admission policies](https://docs.kubepqc.com/#policies)
require Kubernetes 1.30+ and cluster-level installer access to
`admissionregistration.k8s.io/v1` ValidatingAdmissionPolicies and their
bindings. They add no scanner permissions.
