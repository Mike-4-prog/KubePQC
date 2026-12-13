# NIST alignment

Use this guide when changing a finding, score or report. Keep four questions
separate so readers can trace each conclusion back to its evidence.

| Question | What the report can say |
| --- | --- |
| Is the algorithm standardized? | A recognized algorithm maps to a published standard. This says nothing about implementation quality or approval for a particular use. |
| What does the implementation support? | State what was configured, offered or negotiated, and by which client. |
| Has the cryptographic module been validated? | KubePQC currently has no authoritative module records. Report `unknown`. |
| What does the assessment mean? | Explain which tested paths met the stated policy and what remains unknown. A score cannot certify security or compliance. |

## Standards catalog

Use [internal/standards](../internal/standards/) as the sole source of
NIST identifiers. The [NIST PQC standards](https://csrc.nist.gov/projects/post-quantum-cryptography)
map ML-KEM to FIPS 203, ML-DSA to FIPS 204 and SLH-DSA to FIPS 205.
Map only recognized algorithms. Keep guidance on key management (SP 800-57),
transitions (SP 800-131A), stateful signatures (SP 800-208) and migration
(SP 1800-38) separate from those mappings.

Each catalog change needs a reviewed authoritative source, effective date,
compatibility note, version bump and tests. A FIPS 140-3 validation claim
requires an authoritative record identifying the module, version, operating
environment, provider, source and validation identifier.

## Evidence and assessment

Record the asset, location, source, observation time, confidence, algorithm,
parameters, protocol and applicable standard. Preserve these states in the
[evidence model](evidence-model.md).

| State | Example |
| --- | --- |
| Configured | A Pod declares a mesh sidecar. |
| Advertised | A hybrid-only offer succeeded. Ordinary clients may negotiate another group. |
| Negotiated | The inspection handshake selected a group. For an imported mesh sample, identify the collector and observation time. |
| Inventory only | A stored certificate identifies a key without showing its use on a live connection. |
| Unknown | A timeout left a probe inconclusive. |

Keep key exchange, certificate public key, signature verification, path trust
and module validation independent. A recognized [certificate identifier](evidence-model.md#supported-certificate-identifiers)
alone cannot establish trusted authentication.

Report evidence coverage separately from the [readiness score](evidence-model.md#hybrid-kex-readiness-score).
Preserve the policy and catalog versions with each report and export.
Document risk inputs, weights and gaps, including exposure, confidentiality
lifetime, key lifetime, migration effort and evidence confidence. Leave
ownership and business criticality unknown unless explicitly supplied.
Never include private keys, full certificates, Secret values, raw traffic,
tokens or kubeconfig contents.
