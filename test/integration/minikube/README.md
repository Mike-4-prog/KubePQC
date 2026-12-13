# Minikube validation

Use an isolated, running [Minikube](https://minikube.sigs.k8s.io/docs/start/)
cluster. Run commands from the repository root. Installing a mesh or a CRD
can change cluster-wide behavior.

Before each cluster command, run `kubectl config current-context`. Stop
unless the output is exactly `minikube`. Pass `--context=minikube` to
kubectl and the scanner, or `--kube-context minikube` to Helm. The scripts
check the context themselves, including before cleanup.

| Test | What it exercises |
| --- | --- |
| [TLS tutorial](tutorial.md) | Three real Services, Helm installation, KEX audit before and after remediation. |
| [Istio and Linkerd](mesh.md) | One client, one HTTP server, proxy mTLS, selected group and unmeshed control per run. |
| [Namespace admission](#namespace-admission) | Server-side Pod admission and isolation of a second namespace. |
| [Certificate inventory](#certificate-inventory) | Seven public certificate fixtures, including an invalid signature. |

## Lab setup

For the TLS and mesh labs, use Git, [Docker](https://docs.docker.com/engine/install/)
with Linux containers, [kubectl and Helm 3.8+](https://docs.kubepqc.com/#platforms)
and the Minikube Docker driver. Keep Docker and Minikube on the same CPU
architecture. Use the default `minikube` profile.

- **TLS on Linux or macOS** requires Bash 3.2+, [jq 1.6+](https://jqlang.org/download/)
  and OpenSSL.
- **TLS on Windows** and **mesh tests on all platforms** require
  [PowerShell 7.4+](https://learn.microsoft.com/en-us/powershell/scripting/install/installing-powershell).
  Mesh tests also require Go 1.26+.

## TLS tutorial

Choose one command. The script builds the images, tests three HTTPS
Services, fixes two and deletes the temporary namespace.

Linux and macOS with Bash, jq and OpenSSL

```bash
bash test/integration/minikube/tutorial.sh run --build
```

Windows with PowerShell 7.4+

```powershell
./test/integration/minikube/tutorial.ps1 -Action Run -Build
```

For a manual walkthrough, use the [step-by-step lab](tutorial.md).
It keeps the namespace available so you can inspect both reports on port 18081.

## Certificate inventory

Use Bash, Go 1.26+ and kubectl. The script builds the CLI from this checkout.

```sh
bash test/integration/minikube/validate.sh
```

The script creates a fresh `kubepqc-test-<random>-<random>` namespace and
seven short-lived certificate fixtures. It uses the local CLI with Secret
discovery enabled, reads the JSON report and checks the following results.

| Secret | Expected observation |
| --- | --- |
| `classical-chain` | ECDSA leaf and issuer |
| `pqc-incomplete` | ML-DSA identifiers discovered, issuer missing |
| `ml-dsa` | ML-DSA-65 leaf signed by the supplied ML-DSA issuer |
| `slh-dsa` | SLH-DSA-SHA2-128f self-signature verified |
| `ml-kem` | ML-KEM-768 public key discovered, ML-DSA signature verified |
| `mixed-chain` | ML-DSA leaf signed by an intermediate issued by an ECDSA root |
| `invalid-signature` | Modified signature detected even with an intact issuer |

The generator keeps signing keys in memory and writes only public certificates
in a temporary directory. The required `tls.key` field contains a non-key
marker and must never appear in the report. Kubernetes may warn that this
marker cannot be parsed. The fixtures cannot serve TLS. No Secret is
considered a trusted chain or evidence of FIPS 140-3 module validation.

The test needs permission to create and delete its own namespace, create TLS
Secrets, and read the resources needed by the scanner. It does not install a
chart, grant a ClusterRole, start workloads or test network negotiation.
On exit, the script requests deletion of only the namespace it created.
If the current context has changed, cleanup stops and prints the namespace.

## Offline and optional tests

Run `go test ./test/integration/minikube/certfixtures` without any cluster
to check the generated certificate chains and signature results. The
standalone manifests in `fixtures/` are separate test resources for manual
experiments. They are outside the automated test and are never installed by
the chart. The TLS demo manifests require their own test credentials.

## Reopen the local console

For a repository chart release named `kubepqc` in `kubepqc-system`, start a
loopback-only tunnel. The [published chart](https://docs.kubepqc.com/#installation)
and the [tutorial](tutorial.md) use different Service names.

Linux and macOS in Bash

```bash
if current=$(kubectl config current-context) && [[ $current == minikube ]]; then
  kubectl --context=minikube -n kubepqc-system port-forward \
    --address=127.0.0.1 service/kubepqc-dashboard 18080:8080
else
  echo "Stopped. Only minikube is supported." >&2
fi
```

Windows in PowerShell from the repository root

```powershell
.\test\integration\minikube\open-dashboard.ps1
```

Open [the console](http://127.0.0.1:18080/) once kubectl reports that it
is forwarding. Keep the terminal open. Ctrl+C closes only the tunnel.
After the target Pod is replaced, run the command again. If port 18080
is busy, replace `18080:8080` with `18081:8080` in Bash or add `-Port 18081`
in PowerShell, then open the matching URL. No login page is built in.

## Namespace admission

From the repository root, use Bash with kubectl, Helm and a disposable
Minikube cluster running Kubernetes 1.30 or newer with
[ValidatingAdmissionPolicy](https://kubernetes.io/docs/reference/access-authn-authz/validating-admission-policy/)
enabled. The script checks the context before every cluster operation.

```bash
bash charts/kubepqc/tests/admission-minikube.sh
```

The script creates two temporary namespaces, one cluster-scoped policy and
one binding. It uses server-side dry runs with **fictitious digests** so no
image or TLS Secret is required. Expect both approved versions to pass.
Changing the arguments, entrypoint, environment, lifecycle, exec probe, image,
Secret or service links must fail. Classical arguments must still pass in
the control namespace. The script cleans up its own resources on exit.
This tests the API server's decisions. See the [namespace policy guide](../../../docs/namespace-enforcement.md).
For actual handshake and remediation
tests, use the [TLS tutorial](tutorial.md) in its own namespace.
