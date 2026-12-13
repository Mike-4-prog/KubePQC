# Minikube validation

Run only in an isolated Minikube environment. The tests have separate
prerequisites and clean up their own workloads. Installing a mesh or a CRD
is a separate action that can change cluster-wide behavior.

| Test | What it exercises |
| --- | --- |
| [TLS tutorial](tutorial.md) | Three real Services, Helm installation, KEX audit before and after remediation. |
| [Istio and Linkerd](mesh.md) | One client, one HTTP server, proxy mTLS, selected group and unmeshed control per run. |
| [Namespace admission](#namespace-admission) | Server-side Pod admission and isolation of a second namespace. |
| [Certificate inventory](#certificate-inventory) | Seven public certificate fixtures, including an invalid signature. |

## TLS tutorial

See [Platform setup](platforms.md) for dependencies. Use just
one of these commands from the repository root for the automated run.
This builds the demo and scanner images, tests three HTTPS Services,
remediates two and cleans up its own namespace.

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

This integration test requires Bash, Go and kubectl. Run it from a checkout
with the dashboard built as described in the [project README](../../../README.md).
The active Kubernetes context must already be exactly `minikube`. The script
checks that condition before each Kubernetes action, passes
`--context=minikube` explicitly and never changes the current context.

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

For an existing Helm release named `kubepqc` in `kubepqc-system`, start a
loopback-only tunnel. For the standard install, use the [operator guide](../../../docs/operator-guide.md#install-with-helm).
The [tutorial](tutorial.md) uses its own release and namespace.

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
