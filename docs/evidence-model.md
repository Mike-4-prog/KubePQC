# Cryptographic evidence model

Use the [operator guide](operator-guide.md#development-dashboard-preview) for a dashboard
walkthrough and [the comparison](tutorial.md) for sample results. This page
describes the JSON returned by the development scanner.

KubePQC separates endpoint capability evidence from certificate trust evidence.
Reports carry `schemaVersion` and `evidenceVersion`. The normalized evidence
record identifies the asset, discovery source, observation time, confidence,
and state (`configured`, `advertised`, `negotiated`, `inventory-only`, or
`unknown`). Assessment conclusions remain separate from those raw observations.

## Finding contract

The additive fields keep the `v1alpha1` report and evidence envelopes.
`assessmentVersion: tls-pki/v2` identifies the rule set. `resource` records
kind, namespace and name without parsing DNS names in the UI. Multiple
listeners or ports can create separate findings for one resource.

- `pqc.checks[]` holds family, exact algorithm, method, location, status and
  standard references. Public-key identifiers are discoveries. A verified
  ML-DSA or SLH-DSA signature validates that signature alone, possibly a
  self-signature or an issuer signature. A selected ML-KEM group applies to
  the specific handshake described by the check.
- `pqc.status` summarizes individual checks in the order invalid, validated,
  discovered. With no PQC check, use `not-observed` for conclusive material,
  `unknown` for missing evidence or `inventory-only` for untested configuration.
  Never interpret a status as a conclusion about the whole resource.
- `pqc.actions` can remain nonempty regardless of status. Check missing
  issuers, invalid signatures, trust, classical fallback, expired certificates
  and renewals within 30 days. `pqc.moduleValidation` stays unknown.
- `scan.issues` records API gaps separately from `scan.listed` object counts.
  `scope` records the namespace and enabled adapters. `namespaceReadiness`
  uses the same scoring function as the full scan. The reserved `_unscoped` key
  identifies findings without a namespace, including explicit endpoints.

The legacy `classification` field has different meanings by source.
For example, a TLS Secret can be `Quantum-Vulnerable` because its certificate
uses classical cryptography. A live endpoint serving that same certificate
can be `Hybrid-Required`. Use `source`, `resource` and the individual checks
before comparing rows. Never aggregate `summary.quantumVulnerable` as a
count of vulnerable network paths.

## Hybrid KEX readiness score

The readiness score is a **Hybrid KEX readiness** measure for live TLS paths
that KubePQC was able to assess. It is not a general security score, a
post-quantum certification, or proof that ordinary client traffic negotiated
hybrid KEX.

Only explicitly requested endpoints, Ingress termination points, and Service
paths are eligible. TLS Secrets, cert-manager Certificates, Gateway listeners,
mesh enrollment, imported mesh routes and open-port inventory are excluded.
API failures can hide eligible paths entirely. Always inspect `scan.issues`
alongside the counts.

Eligible TCP Service ports include `443`, `8443`, `9443` and `10443`.
The scanner also matches `https`, `tls` and `grpcs` in the port name or
`appProtocol`, plus `ssl`, `amqps`, `mqtts`, `ldaps`, `imaps` and `pop3s`
in the name. Matching ignores case and uses substrings. To opt in another
port, annotate the Service with the numbers from `spec.ports[].port`.

```yaml
metadata:
  annotations:
    security.kubepqc.io/tls-ports: "8444,10443"
```

Headless, ExternalName and excluded cluster DNS Services stay in inventory.
Services without TLS candidates also stay in inventory. Only the optional
EndpointSlice adapter checks advertised TCP ports for reachability.
An inconclusive inspection on an eligible path reduces coverage. Inspect
`errorCategory` and `pqc.actions`. An explicit TLS alert rejecting a
restricted offer can be a conclusive result.

Assessment requires all three booleans, `hybridKexSupported`,
`classicalKexFallback` and `tls12Fallback`. A missing value is inconclusive.
The scanner gives each assessed path equal weight.

| Observed KEX posture | Points |
| --- | ---: |
| Hybrid KEX required | 100 |
| Hybrid KEX available with fallback | 75 |
| Hybrid KEX not observed | 0 |

The score is the average over assessed paths rounded down. Coverage is
`floor(100 × assessed / eligible)`. With one path of each kind and one
unreachable path, `score` is 58 and `readiness.coveragePercent` is 75.
When no paths were assessed, `score` is `null` and coverage is zero.
No business impact is inferred from names, ports or namespaces.

Certificate trust and certificate signature algorithms remain separate from
this score. A classical certificate does not erase observed hybrid KEX
capability, while hybrid KEX does not establish PQC certificate authentication.

## Certificate signature inventory

KubePQC reads the chain presented by the inspection peer or stored in
`tls.crt` in an in-scope TLS Secret. The first entry supplies the leaf fields.
Reports, metrics and logs exclude PEM/DER bytes, private keys and raw traffic.

Certificate findings can include these independent JSON fields.

| Field group | Meaning |
| --- | --- |
| `certificatePublicKey*` | Subject public-key algorithm, family, OID, legacy status, explicit recognition, and Go X.509 validation support. |
| `certificateSignature*` | Certificate signature algorithm, family, OID, legacy status, explicit recognition, and Go X.509 validation support. |
| `certificateSignatureVerification` | ML-DSA or SLH-DSA signature-check result, distinct from algorithm recognition and certificate trust. |
| `certificateChain` | Algorithm and signature checks in supplied order. The issuer or root may be missing. |
| `certificateChainAssessment` | Signature posture, completeness, trust check and trust anchor information. |
| `certTrusted` | Result of verifying the live peer for the inspected DNS name. Absent for stored Secrets. |
| `certificateIncomplete` | One or more entries could not be decoded fully. |
| `certificateIssuer`, `certificateSubject` | X.509 distinguished names. |
| `certificateNotBefore`, `certificateExpiresAt` | Certificate validity bounds in UTC. |

The older `certificateAlgorithm` and `certificateBits` fields are preserved for
report consumers. They mirror signature name and public-key size where available.
New consumers should use the independent field groups above.

On a trusted live connection the path assessment uses the path chosen by
the verifier and excludes the trust anchor's self-signature. A stored
Secret has `trustValidation: not-assessed`. An untrusted live path has
`trustValidation: failed`. In either case the supplied material may still
show classical or mixed signatures. The `fully-pqc-signed` posture requires
a complete path with verified PQC signatures. It describes path signatures
only. Inspect the leaf public key and transport separately.

`classical` identifies conventional algorithms such as RSA, ECDSA and Ed25519.
`post-quantum` is reserved for recognized PQC algorithms supported
by the active Go X.509 parser. `unsupported` means the OID is a standardized
post-quantum algorithm that KubePQC recognizes but the active Go X.509 parser
does not fully implement. See the [complete identifier table](slh-dsa-interoperability.md)
for ML-KEM, ML-DSA, SLH-DSA and HashSLH-DSA. `unknown` is an
unrecognized OID and is never treated as either classical or post-quantum.

To avoid overloading that legacy status, every public-key and signature
algorithm also includes `recognition` (`recognized` or `unknown`) and
`x509ValidationSupport` (`supported`, `unsupported`, or `unknown`). For
example, an ML-DSA-65 OID is `recognized` even when its Go X.509 validation
support is `unsupported`. Authentication still depends on a compatible
TLS implementation and a trusted path.

Recognized ML-KEM, ML-DSA and SLH-DSA families carry NIST algorithm references
to FIPS 203, 204 and 205 respectively. The report records `nistCatalogVersion`.
See [NIST alignment](nist-alignment.md) for the limits of these mappings.

### ML-DSA verification and X.509 compatibility

KubePQC verifies pure ML-DSA-44, ML-DSA-65, and ML-DSA-87 certificate
signatures with the matching issuer public key, using the FIPS 204 parameter
set named by the certificate signature OID. `verified` means that signature
math succeeded for the supplied certificate bytes. This cannot establish
chain trust, certificate validity, name constraints, or FIPS 140-3 module
validation. `invalid` means the bytes failed that check. `unsupported` means
the algorithm was recognized but its issuer key, chain material, or encoding
did not permit the ML-DSA check. Classical signatures remain verified only by
the Go X.509 path validator.

The bundled Go 1.27 build can negotiate ML-DSA TLS and validate ML-DSA
paths when supported by its selected crypto module. Older builds can lack
that capability. CIRCL checks individual signatures independently. A peer
that fails during TLS negotiation may expose no certificate at all. The
[certificate profiles](slh-dsa-interoperability.md) include ML-KEM public
keys, pure ML-DSA, pure SLH-DSA and HashSLH-DSA.

## Live TLS probes

Services are inspected at their fully qualified Service DNS name and port.
Ingress rule and TLS hostnames are inspected on port 443. Empty names,
wildcards and raw IP addresses are skipped. The result describes the
termination point reached through that hostname. Check the backend Service
and any proxy-to-proxy connection independently.

Each path starts with an inspection. If that succeeds, three additional
handshakes test capability.

1. The default TLS client supplies the negotiated version, cipher, certificate
   material and [selected key exchange](https://go.dev/doc/go1.25#cryptotls).
2. A TLS 1.3 offer restricted to X25519MLKEM768, SecP256r1MLKEM768 and
   SecP384r1MLKEM1024 measures hybrid support. It records the group selected,
   without claiming that every offered group is supported.
3. A TLS 1.3 offer of X25519, P-256, P-384 and P-521 measures classical fallback.
4. A TLS 1.2-only offer measures pre-hybrid protocol fallback.

After an explicit rejection of the **default** handshake, a Go 1.27 build
can separately try a restricted standalone MLKEM1024 offer. A success is
capability evidence only. No default group, trusted path or readiness score
is inferred. Timeouts, disconnects, generic network errors and inconsistent
samples leave affected probes inconclusive. Explicit TLS alerts rejecting an
offer are scoped to that client and sample.

The normal inspection handshake is `negotiated` evidence for that probe. A
successful forced-hybrid handshake is separately recorded as `advertised`
capability evidence. It does not establish that ordinary traffic negotiated
hybrid KEX.

| Result | Meaning |
| --- | --- |
| `Hybrid-Required` | Hybrid probe succeeds, while the peer explicitly rejects both the classical-only TLS 1.3 and TLS 1.2 offers. |
| `Hybrid-Ready` | Hybrid probe succeeds and classical fallback remains possible. |
| `Quantum-Vulnerable` | TLS 1.3 hybrid capability was not observed, or the endpoint only supports TLS 1.2. |
| `Unknown` | No conclusion could be reached for the finding. For an eligible live TLS path, this reduces readiness evidence coverage. |

Certificate validation is reported separately. The scanner can observe
hybrid capability even when the certificate chains to an untrusted private
CA. A server can also require the ML-KEM hybrid group while presenting an
RSA or ECDSA certificate. Check the serving identity and chain independently.

## Gateway API

The optional gateway.networking.k8s.io/v1 list records configured HTTPS/TLS
listener names, ports and direct Secret references. It reads no Secret via
a reference, including cross-namespace references. A passthrough listener
is not evidence of termination. No Gateway address is probed.

## Istio and Linkerd

Check `source` to distinguish two kinds of `Mesh-Observed` finding.

- `service-mesh` records an `istio-proxy` or `linkerd-proxy` container,
  including a restartable init sidecar. The `mesh` field identifies the
  detected proxy. A name match cannot prove interception, encryption,
  peer identity or use of a particular key exchange.
- `mesh-route` imports a route sample with `--mesh-evidence` or
  `scanner.meshEvidenceConfigMap`. Read `meshRoute`, `tlsVersion` and
  `negotiatedGroup` for that sample. An imported ML-KEM group is
  `discovered`. This is a supplied observation, so the scanner cannot
  independently validate it or infer fallback behavior. Check the sample
  timestamp separately. A new dashboard scan can reread an old file.

Neither source contributes to endpoint readiness or the audit policy.
See the [mesh procedure](service-mesh.md) for sampling scope and limitations.

## Namespace controls

The [audit policy and admission rules](namespace-enforcement.md) answer
different questions. A `PQCTransportPolicy` evaluates discovered Service
and Ingress TLS offers in its namespace. Admission checks Pod specifications
against an approved deployment profile. Neither supplies missing handshake
evidence. Only the configured TLS server controls negotiation at runtime.

## cert-manager

When the optional `cert-manager.io/v1` API is installed, KubePQC records
Certificate resources, Ready conditions and target Secret names. This is
configured evidence. It does not establish which certificate a peer served.
