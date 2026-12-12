# Minikube lab · detect and remove TLS fallback

Two servers can negotiate the same hybrid group with KubePQC while only
one refuses a classical client. In this optional lab you deploy three HTTPS
Services, compare the handshakes, change two Deployments and repeat the scan.
Everything runs in one disposable namespace. These are **application TLS**
connections. For sidecar-to-sidecar encryption, use the [mesh lab](service-mesh.md).

**Minikube verification.** The integration run with auditing enabled
assessed all three paths. Before remediation, the scanner reported one
Service in each posture shown below, a score of **58/100** and policy phase
`NonCompliant`. After the two rollouts, all three paths were
`Hybrid-Required`, the score was **100/100** and the phase was `Compliant`.
These results apply to the demo server profiles in this checkout.

## What you need

Check the [installation prerequisites](operator-guide.md#1-check-prerequisites).
The lab installs its own scanner. Skip the regular Helm installation.

- Use an isolated Minikube cluster with the `minikube` context active,
  the default `cluster.local` DNS suffix and no automatic mesh injection in
  the lab namespace. Keep sensitive workloads out of this cluster. One
  Service deliberately accepts classical TLS 1.2.
- Install PowerShell 7.4 or newer (`pwsh`) even when running from Bash.
  The build also needs Docker with Linux containers, Minikube on `PATH`
  and access to the build dependencies.
- You need permission to create, read and delete a fresh namespace, install a
  namespace-scoped Helm release, create a TLS Secret and demo workloads,
  patch and watch Deployments, forward ports and read the
  [Service proxy](https://kubernetes.io/docs/tasks/access-application-cluster/access-cluster-services/).
  The scanner uses the [chart Role](../charts/kubepqc/README.md)
  without Secret discovery, cluster-wide permissions or persistent history.

Open two terminals. In **terminal 1**, clone the repository if needed.
Run all script commands from the repository root.

```bash
git clone https://github.com/jasperjumelet/KubePQC.git
cd KubePQC
```
```powershell
git clone https://github.com/jasperjumelet/KubePQC.git
Set-Location KubePQC
```

## 1. Keep the lab open for inspection

In **terminal 1**, use `Deploy`. It creates `kubepqc-tutorial` and refuses
to reuse an existing namespace. Wait for the table of three Services and
the message **Hybrid KEX readiness 58/100**.

```bash
pwsh -NoProfile -File ./test/integration/minikube/tutorial.ps1 -Action Deploy -Build
```
```powershell
./test/integration/minikube/tutorial.ps1 -Action Deploy -Build
```

The [script](../test/integration/minikube/tutorial.ps1) checks the active
context before every cluster command. If the context changes it stops,
including during cleanup. It never switches contexts.

`-Build` builds the [demo and scanner images](../Dockerfile) locally and
[loads them into Minikube](https://minikube.sigs.k8s.io/docs/commands/image/)
under `kubepqc:tutorial-demo` and `kubepqc:tutorial-scanner`. Omit `-Build` if
both images from this checkout are already loaded. The Pods use `Never` as
their pull policy. The script leaves these images available for the next run.

If the [PQCTransportPolicy CRD](../charts/kubepqc/crds/security.kubepqc.io_pqctransportpolicies.yaml)
is already installed, you can append `-AuditPolicy` to `Deploy` or `Run`.
This additionally checks the CRD, creates the namespaced `strict`
audit policy and grants the scanner `list` on policies and `update` on their
status. Helm skips CRD installation in this lab. The audit should read
`NonCompliant` before remediation and `Compliant` afterwards.

Helm installs release `lab` with a five-second interval between scans.
Each server uses the same one-day ECDSA test certificate with all three
Service DNS names. The script generates a temporary CA in memory and passes
only its public certificate to the scanner. The server private key goes to
the namespace's `tutorial-tls` Secret. Never reuse these credentials.

In **terminal 2**, start the tunnel and leave it running.

```bash
if [[ "$(kubectl config current-context)" == minikube ]]; then
  kubectl --context=minikube -n kubepqc-tutorial port-forward \
    --address=127.0.0.1 service/lab-kubepqc 18081:8080
else
  echo "Minikube only" >&2
fi
```
```powershell
$context = kubectl config current-context
if ($LASTEXITCODE -ne 0 -or $context -cne 'minikube') { throw 'Minikube only' }
kubectl --context=minikube -n kubepqc-tutorial port-forward --address=127.0.0.1 service/lab-kubepqc 18081:8080
```

## 2. Compare the three Services

Open the [local dashboard](http://127.0.0.1:18081/). In **Cluster overview**
look for **3 of 3 paths assessed** and a **Hybrid KEX readiness** score of
**58/100**. The three paths contribute 0, 75 and 100 points, averaged and
rounded down. The scanner's own HTTP Service may also appear in inventory.
It contributes no TLS path.

Select **In-cluster TLS**. Use **TLS posture** to isolate a classification,
then click the Service name and read **TLS inspection**.

| Service | Reported posture | Negotiated group | Hybrid accepted | Classical TLS 1.3 fallback | TLS 1.2 fallback |
|---|---|---|---|---|---|
| `legacy` | `Quantum-Vulnerable` | `X25519` | No | Yes | Yes |
| `transition` | `Hybrid-Ready` | `X25519MLKEM768` | Yes | Yes | No |
| `strict` | `Hybrid-Required` | `X25519MLKEM768` | Yes | No | No |

- **Legacy** completes a TLS 1.3 handshake with classical key exchange.
  The restricted hybrid probe fails because the server offers no matching group.
- **Transition** negotiates hybrid with the inspection client. A separate
  classical-only TLS 1.3 probe also succeeds. A validated ML-KEM check can
  therefore appear alongside a fallback warning.
- **Strict** accepts the hybrid offer and explicitly rejects both fallback
  offers. This is the target for this sample. The certificate key and
  signature remain classical, so **Needs action** may still list the server.

Use **Export JSON** before remediation if you want to compare snapshots. In
the [live report](http://127.0.0.1:18081/api/report), match each
`findings[].source` to `service/kubepqc-tutorial/<name>`. Compare
`negotiatedGroup` with `hybridProbeGroup`, then check `hybridKexSupported`,
`classicalKexFallback`, `tls12Fallback` and `certTrusted`. A missing field
is inconclusive. A timeout does not establish rejection.

## 3. Require hybrid key exchange and verify again

In **terminal 1**, apply the fix and wait for the updated results.

```bash
pwsh -NoProfile -File ./test/integration/minikube/tutorial.ps1 -Action Remediate
```
```powershell
./test/integration/minikube/tutorial.ps1 -Action Remediate
```

This replaces the arguments on `legacy` and `transition` with
`["--hybrid-required"]`. In the [demo server](../cmd/kubepqc-tls-demo/main.go)
this sets the TLS minimum to 1.3 and permits only `X25519MLKEM768`. The
script waits for both rollouts and polls the scanner until all three Services
have the strict profile, trusted certificates and complete probe results.
If you enabled auditing, it verifies the policy status again.

Choose **Refresh report**, clear filters and reopen the details panel. Expect
**100/100**, **3 of 3 paths assessed**, three `Hybrid-Required` rows and
no accepted fallback. The score concerns tested key exchange. Production
clients, authentication and module validation need separate evidence.

For a real migration, identify the actual TLS terminator, test client
compatibility with the hybrid group, upgrade classical-only clients, then
disable fallback in the terminator configuration. Roll out to a canary
first and check failed handshakes and application availability. Repeat
the scan for each route and backend. See the [operator guide](operator-guide.md),
[namespace policies](namespace-enforcement.md) and [evidence model](evidence-model.md).
The chart's optional admission rules belong in a separate workload namespace.
They would also apply to the scanner if installed across this mixed lab.

## 4. Clean up

Stop the tunnel in **terminal 2** with Ctrl+C. In **terminal 1**, run
`Cleanup`. This deletes the entire labeled
tutorial namespace, including the Helm release, test Secret and optional
audit object. Keep unrelated workloads out of this namespace.

```bash
pwsh -NoProfile -File ./test/integration/minikube/tutorial.ps1 -Action Cleanup
```
```powershell
./test/integration/minikube/tutorial.ps1 -Action Cleanup
```

If `Deploy` fails after namespace creation, use `Cleanup` before retrying.
For image errors, rebuild both images. For missing observations, inspect
**Scan details**, Service DNS, network reachability and `scan.issues`.
If the report proxy fails, check `services/proxy` access and the cluster's
network policy implementation. Keep the dashboard bound to loopback.

### Quick automated check

For a separate run without dashboard inspection, `Run` chooses a fresh
`kubepqc-tutorial-<random>` namespace, prints and verifies both sets of
results and deletes that namespace on exit.

```bash
pwsh -NoProfile -File ./test/integration/minikube/tutorial.ps1 -Action Run -Build
```
```powershell
./test/integration/minikube/tutorial.ps1 -Action Run -Build
```

If interrupted, add `-Namespace` with the exact generated name printed at
startup to the `Cleanup` command. It checks the name prefix and ownership label.
