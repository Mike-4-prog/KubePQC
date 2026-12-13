# Istio and Linkerd integration tests

## What ran in Minikube

On 12 December 2026 the [integration test](mesh.ps1)
ran on single-node Minikube, Kubernetes 1.37.0, containerd 2.3.4. Both
control planes were installed. Each test created a different namespace,
with one sidecar implementation per meshed Pod and a separate plain client.
The client got the expected HTTP response in all three meshed runs.

| Run | Inbound policy | Server proxy evidence | Selected TLS 1.3 group | Plain client |
| --- | --- | --- | --- | --- |
| Istio 1.32.1, default KEX | PeerAuthentication STRICT | mutual_tls, HTTP 200 | X25519MLKEM768 | Connection reset |
| Linkerd edge-26.12.3 | all-authenticated | inbound TLS request | X25519MLKEM768 | HTTP 403 |
| Istio 1.32.1, COMPLIANCE_POLICY=pqc | PeerAuthentication STRICT | mutual_tls, HTTP 200 | X25519MLKEM768 | Connection reset |

See the [three recorded samples](../../../docs/mesh-samples.json), in table order.
[IANA group 4588](https://www.iana.org/assignments/tls-parameters/tls-parameters.xhtml#tls-parameters-8)
combines X25519 with ML-KEM-768. Only the key exchange was hybrid.
The unmeshed control checks plaintext access. It does **not** try a meshed
client with a classical-only TLS offer. These measurements do not establish
fallback rejection, PQ signatures, module validation, cross-node behavior,
ambient mesh coverage or the posture of any other version or workload.

## Reproduce the test

The **live mesh test** runs `mesh.ps1` to create disposable Pods, collect
evidence and check the result. It requires PowerShell 7.4 or newer even
when launched from Bash. Install `pwsh` for your host using Microsoft's
[Ubuntu](https://learn.microsoft.com/en-us/powershell/scripting/install/install-ubuntu),
[other Linux](https://learn.microsoft.com/en-us/powershell/scripting/install/installing-powershell-on-linux),
[macOS](https://learn.microsoft.com/en-us/powershell/scripting/install/installing-powershell-on-macos)
or [Windows](https://learn.microsoft.com/en-us/powershell/scripting/install/installing-powershell-on-windows)
instructions. The CLI and the Helm chart work independently of this runner.

Start with the [installation prerequisites](platforms.md)
and Go 1.26+. Use a fresh, isolated Minikube profile and active context
both named `minikube`, with default injection off. Docker must build Linux
containers for the same architecture as the Minikube node. The image build
and initial pulls require registry access.

Run commands from the repository root in one terminal. Choose **Bash**
on Linux and macOS (type `bash` first if using zsh) or **PowerShell** in
`pwsh`. Start with the matching helpers below. Stop on any error. Install
only the mesh you intend to test. If already installed, skip its install
commands and run just the test. **Use a dedicated lab cluster.** The
installation creates cluster-wide CRDs, RBAC and admission webhooks.

```bash
check_minikube() {
  local current
  current="$(kubectl config current-context </dev/null)" || return 1
  test "$current" = minikube || {
    echo 'Expected minikube.' >&2
    return 1
  }
}
lab_helm() { check_minikube && helm --kube-context minikube "$@"; }
lab_kubectl() { check_minikube && kubectl --context=minikube "$@"; }
lab_mesh() {
  pwsh -NoProfile -File ./test/integration/minikube/mesh.ps1 \
    -Scanner ./bin/kubepqc-mesh "$@"
}
pwsh -NoProfile -Command 'if ($PSVersionTable.PSVersion -lt [version]"7.4") { exit 1 }' &&
  lab_kubectl get nodes &&
  mkdir -p ./bin &&
  go build -o ./bin/kubepqc-mesh ./cmd/kubepqc
```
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
$scanner = if ($IsWindows) { './bin/kubepqc-mesh.exe' } else { './bin/kubepqc-mesh' }
New-Item -ItemType Directory -Force ./bin | Out-Null
go build -o $scanner ./cmd/kubepqc
if ($LASTEXITCODE) { throw 'Build failed.' }
```

### Istio sidecars

Follow the [Istio Helm procedure](https://istio.io/latest/docs/setup/install/helm/).
The lab uses explicit injection on two Pods and a namespaced
[STRICT policy](https://istio.io/latest/docs/ops/configuration/traffic-management/tls-configuration/).
Strict mTLS requires authentication. The group is a separate observation.

```bash
lab_helm repo add istio https://blob.istio.io/istio-release/charts &&
  lab_helm install istio-base istio/base --version 1.32.1 \
    -n istio-system --create-namespace --set defaultRevision=default &&
  lab_helm install istiod istio/istiod --version 1.32.1 -n istio-system --wait
```
```powershell
Invoke-LabHelm repo add istio https://blob.istio.io/istio-release/charts
Invoke-LabHelm install istio-base istio/base --version 1.32.1 -n istio-system --create-namespace --set defaultRevision=default
Invoke-LabHelm install istiod istio/istiod --version 1.32.1 -n istio-system --wait
```

Run the test and save the observed route for offline review.

```bash
lab_mesh -Mesh istio -Build -EvidenceFile ./bin/istio.json
```
```powershell
./test/integration/minikube/mesh.ps1 -Mesh istio -Build -Scanner $scanner -EvidenceFile ./bin/istio.json
```

For the additional **isolated** experiment only, enable the experimental
[Istio PQC compliance policy](https://istio.io/latest/blog/2026/pqc-update/).
This setting affects the control plane and the proxies it configures,
including gateways. It can disconnect older peers. In this chart, istiod
passes the setting to injected proxies. The script checks both new sidecars.
Do not set the variable twice via proxy metadata. The commands below assume
the exact fresh install above, with no custom values.

```bash
lab_helm upgrade istiod istio/istiod --version 1.32.1 -n istio-system \
  --set env.COMPLIANCE_POLICY=pqc --wait &&
  lab_mesh -Mesh istio -RequireIstioPQC -EvidenceFile ./bin/istio-pqc.json
```
```powershell
Invoke-LabHelm upgrade istiod istio/istiod --version 1.32.1 -n istio-system --set env.COMPLIANCE_POLICY=pqc --wait
./test/integration/minikube/mesh.ps1 -Mesh istio -RequireIstioPQC -Scanner $scanner -EvidenceFile ./bin/istio-pqc.json
```

To undo the experiment, roll back to the revision recorded before the
upgrade. Revision 1 applies only to the fresh install above. Recreate test
Pods after changes to injection settings.

```bash
lab_helm rollback istiod 1 -n istio-system --wait
```
```powershell
Invoke-LabHelm rollback istiod 1 -n istio-system --wait
```

### Linkerd sidecars

Install the [Linkerd CLI for edge-26.12.3](https://github.com/linkerd/linkerd2/releases/tag/edge-26.12.3)
as `linkerd`. Verify its release checksum. The following example assumes
[Gateway API](https://linkerd.io/docs/features/gateway-api/) is absent.
Skip this step if a compatible version is installed.

```bash
lab_kubectl create -f https://github.com/kubernetes-sigs/gateway-api/releases/download/v1.5.1/standard-install.yaml
```
```powershell
Invoke-LabKubectl create -f https://github.com/kubernetes-sigs/gateway-api/releases/download/v1.5.1/standard-install.yaml
```

Keep generated identity material out of logs, files and Git. The helper
pipes the rendered control plane directly to the selected API server.

```bash
install_lab_linkerd() (
  set -o pipefail
  check_minikube || return 1
  linkerd --context=minikube install "$@" | lab_kubectl create -f - -o name
)
install_lab_linkerd --crds &&
  install_lab_linkerd &&
  lab_kubectl -n linkerd wait --for=condition=Available deployments --all --timeout=3m
```
```powershell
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
```

Run the test with the Linkerd sidecars.

```bash
lab_mesh -Mesh linkerd -Build -EvidenceFile ./bin/linkerd.json
```
```powershell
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
host mount or Kubernetes API token. The [collector](mesh/observe.sh)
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
