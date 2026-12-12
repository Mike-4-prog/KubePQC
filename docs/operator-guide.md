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

Use a checkout containing these changes. The development chart and scanner
must come from the same revision. Older 0.1.x images lack required flags
and routes. The Dockerfile builds the console and Go binary for you.

The examples use Bash from the repository root, Docker with Linux containers,
Helm 3.8+ or 4, kubectl and a running Minikube profile named `minikube`.
Use an isolated cluster. Review the [permissions](../charts/kubepqc/README.md#rbac)
and destinations first. Ingress hostnames can resolve outside the cluster.
The [repository rules](../AGENTS.md) require checking the current context
before **every** cluster operation. Keep these functions in the same shell.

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
docker build -t kubepqc:local-0.2.0-dev .
check_minikube && minikube --profile=minikube image load kubepqc:local-0.2.0-dev
```

Stop on any error. The [Minikube image command](https://minikube.sigs.k8s.io/docs/commands/image/)
uses a profile selector. Load the image into each node that can run the
scanner. Save the following as `pqc-guide.yaml` outside version control.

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

The release lives in `pqc-guide`. The scanner reads `default`, where
Minikube normally exposes the Kubernetes API Service on port 443. Pick
another **existing** namespace if necessary. Omitting `scanner.namespace`
would scan the release namespace, which might have no TLS targets.

```bash
helm lint ./charts/kubepqc -f pqc-guide.yaml
helm template guide ./charts/kubepqc -n pqc-guide -f pqc-guide.yaml
helm_minikube install guide ./charts/kubepqc -n pqc-guide --create-namespace \
  -f pqc-guide.yaml --skip-crds --wait --timeout 5m
kubectl_minikube -n pqc-guide get deployment,service
kubectl_minikube -n pqc-guide port-forward --address 127.0.0.1 service/guide-kubepqc 8080:8080
```

This example skips installation of the cluster-wide audit CRD. The release
creates a scanner ServiceAccount in `pqc-guide` and a Role and RoleBinding
in `default`. The installer needs access to both. For policy status reporting
follow [namespace enforcement](namespace-enforcement.md) before enabling writes.
[Helm's CRD lifecycle](https://helm.sh/docs/chart_best_practices/custom_resource_definitions/)
requires managing existing CRD upgrades separately.

Open [the console](http://127.0.0.1:8080/) and keep the port-forward running.
**The HTTP service has no login.** Anyone with access can read the entire
scan and available history. Keep it private and use separate installations
for different trust boundaries. Restrict access to exported reports and backups.

## Read a scan

1. Open **Scan details**. Check the timestamp, namespace, enabled collectors,
   listed resources, API issues and canceled work. Missing permissions can
   remove targets before coverage is calculated. A ready Pod can still have
   an incomplete scan.
2. Select the namespace. Compare **Hybrid KEX readiness** with the fraction
   of paths assessed. One strict endpoint plus one timeout can produce
   **100/100 with only 1 of 2 paths assessed**. A dash means no score.
   The [score](evidence-model.md#hybrid-kex-readiness-score) applies to that
   scope even when you narrow the table.
3. Use **In-cluster TLS** for Service DNS or **Edge & ingress** for an
   Ingress hostname. Search for `kubernetes.default.svc` in the example.
   One resource can have several findings. **Other inventory** includes
   skipped Services, Gateway configuration and mesh enrollment.
4. Open a row. Check **Reported posture**, **TLS inspection**, the exact
   algorithm, method and location under **Post-quantum checks**, then
   **Certificate trust**, **Follow-up** and **Scanner notes** where present.
   A TLS 1.3 cipher suite alone does not identify the key exchange.
5. In **Needs action**, prioritize failed checks, expired certificates and
   unexpected fallback. A validated check can still require action. Selecting
   an algorithm bar filters the displayed badge to that family. Clear
   the filter to see failures in other families.
6. With [history](storage.md) enabled, switch between **Latest scan** and
   saved snapshots. Refresh retrieves a report. It does not start a scan.
   **Export JSON** includes rows hidden by any filter.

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

Use a second terminal for the local API. With `jq` installed, check gaps
without printing the full report.

```bash
curl -fsS http://127.0.0.1:8080/readyz
curl -fsS http://127.0.0.1:8080/api/report |
  jq '{generatedAt,scope,scan,readiness,score}'
```

- **No score or missing Service**. Check the scan namespace and
  [TLS port selection](evidence-model.md#hybrid-kex-readiness-score).
  Check **Other inventory** for skipped resources. Confirm Service DNS and
  port mappings, then verify the next scan includes the path.
- **Untrusted API certificate**. Check the actual DNS name, clock and issued
  chain first. If you intend to trust this Minikube root for every probe,
  add `trustClusterCA: true` under the existing `scanner` section. Restart
  after a mounted CA change.
- **Release not ready**. Check `kubectl_minikube -n pqc-guide get pods` for image or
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

For this example, if revision 1 was healthy, restore it with
`helm_minikube rollback guide 1 -n pqc-guide --wait`. To remove only this
example release, run `helm_minikube uninstall guide -n pqc-guide`. The namespace remains.
Before removing a policy-enabled or persistent installation, review
[enforcement rollback](namespace-enforcement.md) and
[backup and retained claims](storage.md).
