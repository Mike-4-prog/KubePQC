# Verify pod-to-pod encryption with Istio and Linkerd

A service mesh can encrypt traffic even when the application listens on
plain HTTP. Probing that HTTP port with a TLS client misses the connection
between the proxies. Use **Other inventory** to find enrolled Pods, then
measure a real request on the route you care about.

## What ran in Minikube

On 12 December 2026 the [integration test](../test/integration/minikube/mesh.ps1)
ran on single-node Minikube, Kubernetes 1.37.0, containerd 2.3.4. Both
control planes were installed. Each test created a different namespace,
with one sidecar implementation per meshed Pod and a separate plain client.
The client got the expected HTTP response in all three meshed runs.

| Run | Inbound policy | Server proxy evidence | Selected TLS 1.3 group | Plain client |
| --- | --- | --- | --- | --- |
| Istio 1.32.1, default KEX | PeerAuthentication STRICT | mutual_tls, HTTP 200 | X25519MLKEM768 | Connection reset |
| Linkerd edge-26.12.3 | all-authenticated | inbound TLS request | X25519MLKEM768 | HTTP 403 |
| Istio 1.32.1, COMPLIANCE_POLICY=pqc | PeerAuthentication STRICT | mutual_tls, HTTP 200 | X25519MLKEM768 | Connection reset |

See the [three recorded samples](mesh-samples.json), in table order.
[IANA group 4588](https://www.iana.org/assignments/tls-parameters/tls-parameters.xhtml#tls-parameters-8)
combines X25519 with ML-KEM-768. Only the key exchange was hybrid.
The unmeshed control checks plaintext access. It does **not** try a meshed
client with a classical-only TLS offer. These measurements do not establish
fallback rejection, PQ signatures, module validation, cross-node behavior,
ambient mesh coverage or the posture of any other version or workload.

## How to read the result

- **Configured** — `source: service-mesh` means a Pod specification has an
  `istio-proxy` or `linkerd-proxy` container or restartable init sidecar.
  Names can be misleading. A proxy may be unhealthy or bypassed.
- **Negotiated** — `source: mesh-route` means a local collector reported a
  successful request, authenticated transport and a selected TLS 1.3 group.
  Check `meshRoute.observedAt`, the Pod pair, `mesh` and `negotiatedGroup`.
  Confidence is medium because the scanner imports the observation. It
  does not authenticate the file, remeasure the session or check peer
  certificates itself.
- Both use `Mesh-Observed`. A recognized ML-KEM group gives a **Discovered**
  check. A recognized classical group yields **Not observed**, an
  unrecognized group **Unknown**. Neither source affects the endpoint score,
  coverage or `PQCTransportPolicy`. Missing route evidence is no assurance.

To inspect the stored examples **offline**, from the repository root with
Go 1.26+ installed, run the following. Omit `--output text` to see the JSON.

```sh
go run ./cmd/kubepqc --mesh-evidence docs/mesh-samples.json --output text
```

## Reproduce the test

Use an isolated Minikube with the active context already named `minikube`,
a Linux Docker engine, PowerShell 7.4+, kubectl, Go and Helm. Use a fresh
profile without injection by default. Allow time for pulls from the public
registries. Only the selected mesh needs to be installed. If you have it
already, skip its installation. **Do not run these installation commands
on an existing shared control plane.** They create cluster-wide CRDs, RBAC
and admission webhooks. Use the same PowerShell session for the steps below.

```powershell
$ErrorActionPreference = 'Stop'
function Assert-Minikube {
    $context = kubectl config current-context
    if ($LASTEXITCODE -ne 0 -or $context -cne 'minikube') { throw 'Expected minikube.' }
}
function Invoke-LabHelm {
    Assert-Minikube
    helm --kube-context minikube @args
    if ($LASTEXITCODE) { throw 'Helm failed.' }
}
function Invoke-LabKubectl {
    Assert-Minikube
    kubectl --context=minikube @args
    if ($LASTEXITCODE) { throw 'kubectl failed.' }
}
Invoke-LabKubectl get nodes
go build -o ./bin/kubepqc-mesh.exe ./cmd/kubepqc
if ($LASTEXITCODE) { throw 'Build failed.' }
$scanner = './bin/kubepqc-mesh.exe'
```

### Istio sidecars

Follow the [Istio Helm procedure](https://istio.io/latest/docs/setup/install/helm/).
The lab uses explicit injection on two Pods and a namespaced
[STRICT policy](https://istio.io/latest/docs/ops/configuration/traffic-management/tls-configuration/).
Strict mTLS requires authentication. The group is a separate observation.

```powershell
Invoke-LabHelm repo add istio https://blob.istio.io/istio-release/charts
Invoke-LabHelm install istio-base istio/base --version 1.32.1 -n istio-system --create-namespace --set defaultRevision=default
Invoke-LabHelm install istiod istio/istiod --version 1.32.1 -n istio-system --wait
./test/integration/minikube/mesh.ps1 -Mesh istio -Build -Scanner $scanner -EvidenceFile ./bin/istio.json
```

For the additional **isolated** experiment only, enable the experimental
[Istio PQC compliance policy](https://istio.io/latest/blog/2026/pqc-update/).
This setting affects the control plane and the proxies it configures,
including gateways. It can disconnect older peers. In this chart, istiod
passes the setting to injected proxies. The script checks both new sidecars.
Do not set the variable twice via proxy metadata. The commands below assume
the exact fresh install above, with no custom values.

```powershell
Invoke-LabHelm upgrade istiod istio/istiod --version 1.32.1 -n istio-system --set env.COMPLIANCE_POLICY=pqc --wait
./test/integration/minikube/mesh.ps1 -Mesh istio -RequireIstioPQC -Scanner $scanner -EvidenceFile ./bin/istio-pqc.json
```

To undo the experiment, roll back to the revision recorded before the
upgrade. For the fresh install above use
`Invoke-LabHelm rollback istiod 1 -n istio-system --wait`. Recreate test
Pods after changes to injection settings.

### Linkerd sidecars

Install the [Linkerd CLI for edge-26.12.3](https://github.com/linkerd/linkerd2/releases/tag/edge-26.12.3)
as `linkerd`. Verify its release checksum. The following example assumes
[Gateway API](https://linkerd.io/docs/features/gateway-api/) is absent.
Skip the first command if a compatible version is installed. Keep generated
identity material out of logs, files and Git. The helper pipes the rendered
control plane directly to the selected API server.

```powershell
Invoke-LabKubectl create -f https://github.com/kubernetes-sigs/gateway-api/releases/download/v1.5.1/standard-install.yaml
function Install-LabLinkerd {
    Assert-Minikube
    $manifest = linkerd --context=minikube install @args
    if ($LASTEXITCODE) { throw 'Linkerd rendering failed.' }
    Assert-Minikube
    $manifest | kubectl --context=minikube create -f - -o name
    if ($LASTEXITCODE) { throw 'Linkerd installation failed.' }
}
Install-LabLinkerd --crds
Install-LabLinkerd
Invoke-LabKubectl -n linkerd wait --for=condition=Available deployments --all --timeout=3m
./test/integration/minikube/mesh.ps1 -Mesh linkerd -Build -Scanner $scanner -EvidenceFile ./bin/linkerd.json
```

The test sets [all-authenticated](https://linkerd.io/2-edge/reference/authorization-policy/)
on the injected Pods. For namespace-wide rollout, review the same
`config.linkerd.io/default-inbound-policy` annotation on the namespace,
explicit Server policies, skipped ports and workload overrides. Recreate
Pods and repeat the control. [Linkerd mTLS](https://linkerd.io/docs/features/automatic-mtls/)
and [TLS metrics](https://linkerd.io/2-edge/reference/proxy-metrics/) describe
encryption and peer authentication. They do not prove a specific group
was required. If a strict KEX requirement cannot be enforced at the proxy,
require hybrid TLS in the application and test its listener with the
[separate TLS tutorial](tutorial.md).

## Collector permissions and failure modes

The test creates and deletes its own namespace. It creates a Service and
three Pods, gets and watches Pod readiness, uses `pods/exec` on those Pods,
and creates a PeerAuthentication for Istio. The scanner uses the operator's
read access to Pods, Services, Ingresses and optional Gateway and cert-manager
resources in that namespace. Secret inventory is off.

Only the **temporary test client** grants `NET_RAW` and allows its non-root
`tcpdump` executable to acquire that file capability. It has no host network,
host mount or Kubernetes API token. The [collector](../test/integration/minikube/mesh/observe.sh)
runs for ten seconds on that Pod's interface, filtering replies from the
specific server Pod IP and port (8080 for Istio, 4143 for Linkerd).
It streams packets to TShark inside the Pod without writing a capture file.
Only the TLS version and selected group fields go to the test process.
The echo body is checked in memory-backed temporary storage. The scanner
image and Helm release never need capture capabilities or exec permissions.

A run requires exactly one ServerHello with a key share, the expected
HTTP response, positive destination proxy metrics and a failed plain
control. An absent, reused or ambiguous connection cannot pass. Injection
errors, port changes, policy restrictions, missing metrics or dropped
packets can prevent a measurement. Check proxy readiness and retry with
fresh Pods. Do not relax production security controls for the lab.

`-Build` loads `kubepqc:mesh-lab` using the Minikube profile selector.
Omit it on repeats with the same image. Omit `-EvidenceFile` to avoid saving
a sample, or use a new filename on each run. The script deletes its
temporary namespace even on failure while the context remains correct.
The installed control planes, CRDs, local images and any explicitly saved
samples remain. Remove only your own lab installation following the
[Istio](https://istio.io/latest/docs/setup/install/helm/#uninstall) and
[Linkerd](https://linkerd.io/2-edge/tasks/uninstall/) uninstall guides.
Check for dependent resources before removing CRDs.

## Supply observations to the scanner

Use the [sample file](mesh-samples.json) as the exact `v1alpha1` contract.
Provide one object or an array of 1–512 records, at most 1 MiB. The collector
must associate a completed application request and proxy mTLS evidence
with the selected ServerHello group. A client offer alone is insufficient.
Use UTC RFC 3339 timestamps. The scanner rejects malformed, incomplete or
out-of-scope files as a whole and records an issue. It allows historical
samples and rejects timestamps more than one minute ahead.

With built [console assets](../README.md#build-and-preview), use
`go run ./cmd/kubepqc --serve --mesh-evidence docs/mesh-samples.json`
to explore an offline report. A file alone never enables Kubernetes access.
Use `--mesh-evidence=-` for one-shot stdin. The lab combines this with
explicit discovery so you can verify inventory and the measured path together.

For Helm, create a ConfigMap in the **release namespace** with a key named
`routes.json`. Set `scanner.meshEvidenceConfigMap` to its name in your
[values file](operator-guide.md#helm-values). The chart mounts the key
read-only and enables both discovery and import. Every record must match
the **scan namespace** unless cluster-wide scanning is already authorized.
An ephemeral lab namespace differs from a production scan namespace.
Inspect those samples offline. Never widen access just to import a file.

Restrict ConfigMap and file writes to trusted collectors. Each scan rereads
the file after discovery. Allow time for Kubernetes to refresh projected
files. An old sample can appear in many [history snapshots](storage.md).
Treat evidence as inventory data and control access to it accordingly.
