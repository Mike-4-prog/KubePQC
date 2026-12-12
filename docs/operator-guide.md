# KubePQC operator guide

Use KubePQC to find out which TLS endpoints accept hybrid key exchange (KEX),
which also accept classical clients and which still need investigation.
Start with one namespace. Use the [optional lab](tutorial.md) for a controlled
before-and-after comparison or the [Istio and Linkerd guide](service-mesh.md)
to investigate the connection between proxies.

- [Install the local Helm chart](#install-the-local-helm-chart)
- [Read a scan](#read-a-scan)
- [Remediate and enforce hybrid TLS](#remediate-and-enforce-hybrid-tls)
- [Helm values](#helm-values)
- [Operate and troubleshoot](#operate-and-troubleshoot)

## Install the local Helm chart

Install a scanner in `pqc-guide`, inspect the `default` namespace and open
the dashboard on your computer. For three predictable TLS examples, the
[guided lab](tutorial.md) installs its own scanner. You can start there
after the prerequisites.

### 1. Check prerequisites

- Follow [Platform setup](platforms.md) for [Ubuntu and Debian](platforms.md#ubuntu-and-debian),
  [other Linux distributions](platforms.md#other-linux-distributions),
  [macOS](platforms.md#macos), [other Unix systems](platforms.md#other-unix-systems)
  or [Windows](platforms.md#windows).
- Install [Git](https://git-scm.com/downloads/), [Docker](https://docs.docker.com/get-docker/)
  with Linux containers, [Helm](https://helm.sh/docs/intro/install/) 3.8+ or 4,
  [kubectl](https://kubernetes.io/docs/tasks/tools/) and
  [Minikube](https://minikube.sigs.k8s.io/docs/start/). Start Docker.
- Choose **Bash** for Linux and macOS or **PowerShell 7.4+** for Windows.
  Run `bash` first if your shell is zsh or sh. Run one command block per
  step, in the same terminal, so the guard functions remain available.
  Stop on any error.
- Use an isolated, running Minikube cluster. The profile and active
  Kubernetes context must both be named `minikube`. Review
  [permissions](../charts/kubepqc/README.md#rbac) and scan only authorized
  targets. Ingress hostnames can resolve outside the cluster.

### 2. Get the source

Skip cloning if you already have this checkout. Run all remaining commands
from the repository root. Docker builds the console and Go binary from the
same revision as the chart. Older 0.1.x images lack required flags and routes.

```bash
git clone https://github.com/jasperjumelet/KubePQC.git
cd KubePQC
```
```powershell
git clone https://github.com/jasperjumelet/KubePQC.git
Set-Location KubePQC
```

### 3. Verify the cluster

These helpers check the active context before each cluster operation,
as required by the [repository rules](../AGENTS.md). Expect `default`
to be `Active`. If the context check fails, stop here.

```bash
check_minikube() {
  local current
  current="$(kubectl config current-context)" || return 1
  test "$current" = minikube || {
    echo "Stopped. This guide requires minikube." >&2
    return 1
  }
}
kubectl_minikube() { check_minikube && kubectl --context=minikube "$@"; }
helm_minikube() { check_minikube && helm --kube-context=minikube "$@"; }

kubectl_minikube get namespace default
```
```powershell
function Assert-Minikube {
    $context = kubectl config current-context
    if ($LASTEXITCODE -ne 0 -or $context -cne 'minikube') {
        throw 'Stopped. This guide requires minikube.'
    }
}
function Invoke-GuideKubectl {
    Assert-Minikube
    kubectl --context=minikube @args
    if ($LASTEXITCODE) { throw 'kubectl failed.' }
}
function Invoke-GuideHelm {
    Assert-Minikube
    helm --kube-context=minikube @args
    if ($LASTEXITCODE) { throw 'Helm failed.' }
}

Invoke-GuideKubectl get namespace default
```

### 4. Build and load the scanner image

The first build downloads base images and dependencies. The
[Minikube image command](https://minikube.sigs.k8s.io/docs/commands/image/)
uses a profile selector. Load the image on each node that can run the scanner.

```bash
docker build -t kubepqc:local-0.2.0-dev . &&
  check_minikube &&
  minikube --profile=minikube image load --daemon kubepqc:local-0.2.0-dev
```
```powershell
docker build -t kubepqc:local-0.2.0-dev .
if ($LASTEXITCODE) { throw 'Docker build failed.' }
Assert-Minikube
minikube --profile=minikube image load --daemon kubepqc:local-0.2.0-dev
if ($LASTEXITCODE) { throw 'Image load failed.' }
```

### 5. Choose the scan namespace

Save the YAML below as `pqc-guide.yaml` in the repository root. On Linux
or macOS, use a text editor such as `nano pqc-guide.yaml`. Keep the local file
out of version control. The image tag must match the one you loaded.
`Never` tells Kubernetes to use the local copy.

```yaml
image:
  repository: kubepqc
  tag: local-0.2.0-dev
  pullPolicy: Never
scanner:
  namespace: default
  includeSecrets: false
  scanInterval: 1m
```

Minikube normally exposes the Kubernetes API Service on port 443 in
`default`. You can choose another existing namespace with TLS Services.
Omitting `scanner.namespace` here would scan the release namespace,
which might have no TLS targets. See [all Helm values](#helm-values).

### 6. Install and verify the release

Check the rendered resources before installing. The installer needs
permission to create the `pqc-guide` namespace and its scanner resources,
plus a Role and RoleBinding in `default`. Secret discovery stays off.

```bash
helm lint ./charts/kubepqc -f pqc-guide.yaml
helm template guide ./charts/kubepqc -n pqc-guide -f pqc-guide.yaml
```
```powershell
helm lint ./charts/kubepqc -f pqc-guide.yaml
helm template guide ./charts/kubepqc -n pqc-guide -f pqc-guide.yaml
```

If lint succeeds and the permissions match the intended scope, install the release.

```bash
helm_minikube install guide ./charts/kubepqc -n pqc-guide --create-namespace \
  -f pqc-guide.yaml --skip-crds --wait --timeout 5m
kubectl_minikube -n pqc-guide get deployment,service
```
```powershell
Invoke-GuideHelm install guide ./charts/kubepqc -n pqc-guide --create-namespace `
    -f pqc-guide.yaml --skip-crds --wait --timeout 5m
Invoke-GuideKubectl -n pqc-guide get 'deployment,service'
```

Look for `guide-kubepqc` with **1/1** ready and a **ClusterIP** Service
on port 8080. This example skips the cluster-wide audit CRD. To publish
policy status, follow [namespace enforcement](namespace-enforcement.md)
and review [Helm's CRD lifecycle](https://helm.sh/docs/chart_best_practices/custom_resource_definitions/).

### 7. Open the dashboard

```bash
kubectl_minikube -n pqc-guide port-forward --address=127.0.0.1 service/guide-kubepqc 8080:8080
```
```powershell
Invoke-GuideKubectl -n pqc-guide port-forward --address=127.0.0.1 service/guide-kubepqc 8080:8080
```

Keep the tunnel open and visit [http://127.0.0.1:8080/](http://127.0.0.1:8080/).
Ctrl+C stops the tunnel. The scanner continues running in Minikube.
For a remote development VM, use [SSH forwarding](platforms.md#other-unix-systems).

**The dashboard has no login.** Anyone with access can read the entire
scan and available history. Keep it private, restrict access to exports
and use separate installations for different trust boundaries.

## Read a scan

### Check coverage first

Start at **Cluster overview** and open **Scan details**. Check **Discovery
scope**, the timestamp, **Objects listed**, **Network tasks** and any
**Coverage gaps**. Missing API permissions can hide targets before the
scanner calculates coverage. This panel always covers the entire report.

![Sample Cluster overview with 24 findings, 86 out of 100 readiness and one unassessed TLS path](assets/dashboard.png)

This illustrative scan includes multiple namespaces and TLS Secrets.
Your first installation scans only `default`. Read the cards in this order.

1. **Hybrid KEX readiness** shows **86/100** for the **13 of 14** eligible
   TLS paths assessed. Nine required hybrid exchange in the sample.
   Investigate the unassessed path separately. Even **100/100** can mean
   one strict path and one timeout if only **1 of 2** was assessed.
   A dash means no score.
2. **Algorithm evidence** counts each finding once per algorithm family.
   Select **ML-KEM** to focus the table and badges on key exchange.
   **ML-DSA** and **SLH-DSA** concern signatures.
3. **Findings** includes 24 entries here. A resource can have several
   paths, and inventory entries do not contribute to the [score](evidence-model.md#hybrid-kex-readiness-score).
   Selecting a namespace updates the cards. Table filters leave them unchanged.

### Investigate a TLS finding

For the local install, choose **In-cluster TLS** and search for
`kubernetes.default.svc`. Open the Service to inspect its handshake and
certificate. An untrusted cluster CA can explain a [trust warning](#operate-and-troubleshoot).

In the sample, clear the search and algorithm filters to see all checks.
Select **Edge & ingress**, then open **checkout** in
`commerce`. Compare **Reported posture** with **TLS inspection**.

![Checkout Ingress showing Hybrid-Ready, negotiated X25519 and a separate successful X25519MLKEM768 probe](assets/finding.png)

| Field | Observation | Meaning |
| --- | --- | --- |
| Negotiated group | `X25519` | The ordinary TLS 1.3 inspection used classical key exchange. |
| Restricted group | `X25519MLKEM768` | A separate hybrid-only offer succeeded. This explains the **Discovered** badge. |
| Classical TLS 1.3 fallback | Yes | A classical-only client could connect. |
| TLS 1.2 fallback | No | The server rejected the TLS 1.2 offer. |

The result is `Hybrid-Ready`. Review the Ingress TLS settings and client
compatibility before [removing classical fallback](#remediate-and-enforce-hybrid-tls).

### Prioritize follow-up

Open **Needs action** to find failed checks, expired certificates and
unexpected fallback. Read **Follow-up**, **Post-quantum checks**,
**Certificate trust** and **Scanner notes** where present. Check **Other
inventory** for skipped Services, Gateway configuration and mesh enrollment.

**Refresh report** retrieves the latest result without starting a new scan.
The latest view also polls every 15 seconds. With [history](storage.md)
enabled, use **Latest scan** to compare saved snapshots. **Export JSON**
includes findings hidden by the current filters.

### Interpret the evidence

| What you see | What to check next |
| --- | --- |
| **Validated** | Identify the check. A group selected by the inspection client and a verified certificate signature make different claims. A self-signature can verify on an untrusted root. |
| **Discovered** | Inspect the identifier or restricted offer. Check whether the normal inspection selected the group and whether a matching issuer was available. |
| **Invalid** | A supplied signature failed its check. Confirm the issuer, replace invalid material and inspect the live path again. |
| **Not observed** | The assessed material yielded no recognized PQC check. Inspect transport and certificate algorithms independently. |
| **Unknown** | Resolve missing information or inconsistent observations before making a decision. |
| **Inventory only** | Verify a live path separately. An open TCP port, a Gateway listener or a sidecar does not establish encryption. |

For example, `negotiatedGroup: X25519MLKEM768` together with
`classicalKexFallback: true` means the inspection used hybrid KEX **and**
a separate classical client succeeded. Expect a validated ML-KEM check
alongside `Hybrid-Ready`. A group only in `hybridProbeGroup` proves
capability. Neither sample describes every application connection.

Check `certTrusted` for the scanner's view of hostname and path trust.
Check the leaf key, each issuer signature and the chosen path separately.
A classical certificate can coexist with strict hybrid KEX. Coordinate
signature migration with the issuer and relying clients. See the
[certificate profiles](slh-dsa-interoperability.md) and
[NIST claim boundaries](nist-alignment.md).

For `Mesh-Observed`, inspect the source. `service-mesh` means an Istio or
Linkerd sidecar was found. `mesh-route` is an imported path sample. Verify
the route, observation time and provenance before acting on the reported
group. An imported ML-KEM group counts as **Discovered**. A new dashboard
scan can still reference an old sample. Repeat the [mesh test](service-mesh.md)
after each change.

## Remediate and enforce hybrid TLS

Identify where each connection terminates. An Ingress, backend Service
and mesh hop may use three separate TLS configurations. Fixing the public
listener can leave an internal connection unchanged.

| Live TLS posture | Operator action |
| --- | --- |
| `Quantum-Vulnerable` | Upgrade both client and terminator to support a common TLS 1.3 hybrid group. Enable it on a canary and verify the selected group. |
| `Hybrid-Ready` | Identify clients using classical TLS 1.3 or TLS 1.2. Upgrade them, then remove those fallback options from every terminating replica. |
| `Hybrid-Required` | Confirm a hybrid client succeeds, both restricted fallback offers are rejected, and hostname and path trust succeed. Repeat after rotations and rollouts. |
| `Unknown` | Inspect DNS, ports, network policy, client certificate requirements, timeouts and mixed backend versions. A dropped connection cannot demonstrate rejection. |

For a Go TLS server using [`crypto/tls`](https://pkg.go.dev/crypto/tls#Config),
one strict option is to set these fields **before** starting the listener.
Keep the server's certificate, authentication and trust configuration in place.

```go
cfg.MinVersion = tls.VersionTLS13
cfg.CurvePreferences = []tls.CurveID{tls.X25519MLKEM768}
```

This excludes classical-only clients. Test a representative set of callers,
including health checks and gateways, on the canary before rolling out.
Review any per-host configuration overrides. Wait for a new scan with the
same namespace, Service, port and hostname. Require a selected hybrid group,
`hybridKexSupported=true`, `classicalKexFallback=false` and
`tls12Fallback=false`. Missing fields mean insufficient evidence. Validate
identity separately and retest every backend through controlled routing.

For Kubernetes, use a namespaced `PQCTransportPolicy` to **audit**
discovered TLS paths. Use optional [admission rules](namespace-enforcement.md)
in a dedicated namespace to restrict Pods to reviewed image digests and
startup settings. The approved server enforces the handshake. Admission
cannot inspect live TLS or retrofit existing Pods. Do not combine the
single-container admission profile with sidecar injection. For mesh traffic,
verify the [proxy-to-proxy path](service-mesh.md) separately.

## Helm values

Use `helm show values ./charts/kubepqc` for the [defaults](../charts/kubepqc/values.yaml).
Keep a reviewed values file per release. Helm accepts nested YAML. Use
`--set-string` for tag strings and `--set-file scanner.trustedCABundle=ca.crt`
for a public CA bundle. Never include a private key or credentials in values.

### Image, identity and scope

| Key | Default | Effect |
| --- | --- | --- |
| `image.repository` | `ghcr.io/jasperjumelet/kubepqc` | Scanner repository, without a tag. |
| `image.tag` | `""` | Empty uses the chart app version. Use a fresh tag for each local rebuild. |
| `image.pullPolicy` | `IfNotPresent` | Use `Never` for a preloaded local image or `Always` for a registry lookup on each start. |
| `image.pullSecrets` | `[]` | Registry Secret references such as `[{name: registry-auth}]` for scanner and bundled database Pods. |
| `replicaCount` | `1` | Each replica scans independently and keeps its own latest result. Use one per scope. |
| `nameOverride` | chart name | Optional helper override for the short name and selector labels. Avoid changing selectors on upgrade. |
| `fullnameOverride` | release name + `-kubepqc` | Optional resource name override. The normal suffix follows `nameOverride`. Update port-forward commands accordingly. |
| `serviceAccount.create` | `true` | Create the scanner identity in the release namespace. |
| `serviceAccount.name` | `""` | Defaults to the full name when creating. Required for an existing account with API credentials. |
| `rbac.create` | `true` | Create the required roles and bindings. If disabled, provide [equivalent permissions](../charts/kubepqc/README.md#rbac). |
| `rbac.clusterWide` | `false` | Scan all namespaces when `scanner.namespace` is empty. Requires cluster-wide permissions. |
| `rbac.updatePolicyStatus` | `false` | List audit policies and update their status in scan scope. Requires the CRD. |
| `scanner.namespace` | `""` | Normally the release namespace. A specific existing namespace overrides `rbac.clusterWide`. |
| `scanner.clusterDomain` | `cluster.local` | Kubernetes DNS suffix used to construct the Service address and verify its name. |
| `scanner.includeSecrets` | `false` | Enable TLS Secret inventory. Kubernetes list permission exposes **all Secret contents** in the permitted namespaces. |
| `scanner.secretNamespaces` | `[]` | Restrict Secret reads to distinct existing namespaces during a cluster-wide scan with Secrets enabled. |
| `scanner.allowClusterWideSecrets` | `false` | Explicitly authorize cluster-wide Secret access in place of a namespace list. Requires cluster-wide discovery and Secret inventory. |

With cluster-wide discovery and Secret inventory enabled, choose exactly one
of a namespace list or blanket Secret access. Prefer the list. The standalone
CLI differs from Helm. With `--discover`, it defaults to all namespaces and
Secret inventory on. Specify `--namespace` and `--include-secrets=false`
for an equivalent limited scan.

### Probing and admission

| Key | Default | Effect |
| --- | --- | --- |
| `scanner.scanInterval` | `5m` | Delay after a scan finishes, minimum 1s. |
| `scanner.timeout` | `8s` | Per TLS handshake, positive and at most 1m. A path can need several handshakes. |
| `scanner.maxConcurrency` | `8` | 1–128 network workers. Lower for sensitive workloads. |
| `scanner.retryAttempts` | `1` | 0–5 additional attempts for transient inspection failures. |
| `scanner.includePodEndpoints` | `false` | List EndpointSlices and attempt TCP connections on advertised ports. Review destination scope and traffic first. |
| `scanner.meshEvidenceConfigMap` | `""` | Name of an existing release-namespace ConfigMap. Its `routes.json` key supplies one [mesh route sample](service-mesh.md) or an array. Restrict write access. |
| `scanner.trustedCABundle` | `""` | Additional public PEM roots in a ConfigMap for all scanner TLS probes. |
| `scanner.trustClusterCA` | `false` | Add the mounted ServiceAccount CA to all probe roots. Requires the mount. Choose this or a custom bundle. Restart after CA rotation. |
| `admission.policies` | `[]` | Optional list of [Kubernetes admission policies](https://kubernetes.io/docs/reference/access-authn-authz/validating-admission-policy/). Requires Kubernetes 1.30+ and cluster-level installer rights. |
| `admission.policies[].namespace` | required per entry | One dedicated namespace per entry. Excludes `default`, `kube-*` and the release namespace. |
| `admission.policies[].images` | required per entry | Allowlist of verified hybrid-only server images pinned by SHA-256 digest. |
| `admission.policies[].args` | `[]` | Exact approved argument sequence for each image. |
| `admission.policies[].tlsSecret` | required per entry | Approved Secret name for the read-only TLS mount. |

### Network, placement and storage

| Key | Default | Effect |
| --- | --- | --- |
| `service.type` | `ClusterIP` | Keep the unauthenticated console internal. |
| `service.port` | `8080` | Service port. The scanner container still listens on TCP 8080. |
| `networkPolicy.enabled` | `true` | Add ingress rules for scanner and bundled PostgreSQL. Requires a CNI enforcing [NetworkPolicy](https://kubernetes.io/docs/concepts/services-networking/network-policies/). Other grants are additive. No egress restriction. |
| `networkPolicy.dashboardIngress` | `[]` | Kubernetes ingress rules for authorized proxies or scrapers. Empty grants no direct Pod ingress through this policy. |
| `podAnnotations` | `{}` | Scanner Pod annotations. Reserve `checksum/trusted-ca` for the chart. |
| `resources` | requests `100m/128Mi`, limits `500m/256Mi` | Scanner CPU and memory. Size for peak concurrent probes and report volume. |
| `nodeSelector`, `affinity`, `tolerations` | `{}`, `{}`, `[]` | Scanner scheduling constraints and taint exceptions. |
| `history.enabled` | `false` | Store reports in PostgreSQL. Otherwise only the latest in-memory report is available. |
| `history.existingSecret` | `""` | Required when enabled. Pre-create it in the release namespace with `password` and `postgres-password` for bundled PostgreSQL or `url` for external. |
| `history.external` | `false` | Use external PostgreSQL with `sslmode=verify-full`. The bundled database connection is plaintext and intended for isolated use. |
| `history.scope` | `""` | Defaults to release namespace/name. Use a distinct identifier per installation sharing a database. |
| `history.limit` | `100` | Retain 1–10,000 snapshots per scope. This is a count, not a disk quota. |
| `history.postgres.image` | `postgres:17.12-alpine3.24` | Bundled server and readiness init image. Check UID and storage compatibility before changing. |
| `history.postgres.storageClass` | `""` | Cluster default StorageClass unless specified. |
| `history.postgres.size` | `5Gi` | Initial ReadWriteOnce claim size. Plan volume expansion separately. |
| `history.postgres.resources` | requests `100m/128Mi`, limits `1 CPU/512Mi` | Bundled database CPU and memory. |

## Operate and troubleshoot

Use a second terminal to check the local API and look for gaps without
printing the full report. The Bash example needs `curl` and `jq`.

```bash
curl -fsS http://127.0.0.1:8080/readyz
curl -fsS http://127.0.0.1:8080/api/report |
  jq '{generatedAt,scope,scan,readiness,score}'
```
```powershell
Invoke-RestMethod http://127.0.0.1:8080/readyz
Invoke-RestMethod http://127.0.0.1:8080/api/report |
    Select-Object generatedAt,scope,scan,readiness,score |
    ConvertTo-Json -Depth 10
```

- **No score or missing Service**. Check the scan namespace and
  [TLS port selection](evidence-model.md#hybrid-kex-readiness-score).
  Check **Other inventory** for skipped resources. Confirm Service DNS and
  port mappings, then verify the next scan includes the path.
- **Untrusted API certificate**. Check the actual DNS name, clock and issued
  chain first. If you intend to trust this Minikube root for every probe,
  add `trustClusterCA: true` under the existing `scanner` section. Restart
  after a mounted CA change.
- **Release not ready**. Check `kubectl_minikube -n pqc-guide get pods`
  (PowerShell `Invoke-GuideKubectl -n pqc-guide get pods`) for image or
  scheduling errors. `/healthz` checks the HTTP process. `/readyz` also needs
  the first report and any configured database. Monitor `/metrics` for
  `kubepqc_scan_issues`, eligible versus assessed paths and
  `kubepqc_history_write_success` when history is enabled.

After editing the values file, stop the port-forward with Ctrl+C and run
the upgrade in the shell with the guard functions. Include all values files
for this release. Omitting admission or history overrides can disable them.
Reconnect and verify a fresh timestamp, intended scope and expected evidence.

```bash
helm_minikube upgrade guide ./charts/kubepqc -n pqc-guide -f pqc-guide.yaml --wait
helm_minikube history guide -n pqc-guide
```
```powershell
Invoke-GuideHelm upgrade guide ./charts/kubepqc -n pqc-guide -f pqc-guide.yaml --wait
Invoke-GuideHelm history guide -n pqc-guide
```

For this example, if revision 1 was healthy, restore it with
`helm_minikube rollback guide 1 -n pqc-guide --wait`. To remove only this
example release, run `helm_minikube uninstall guide -n pqc-guide`. In
PowerShell use `Invoke-GuideHelm` in place of `helm_minikube`. The namespace remains.
Before removing a policy-enabled or persistent installation, review
[enforcement rollback](namespace-enforcement.md) and
[backup and retained claims](storage.md).
