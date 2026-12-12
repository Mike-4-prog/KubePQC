# PQC certificate discovery and verification

## Supported certificate identifiers

The scanner follows the X.509 algorithm profiles below. All identifiers in
the table start with `2.16.840.1.101.3.4`.

| Profile | Suffix | Observation |
| --- | --- | --- |
| [ML-KEM, RFC 9935](https://www.rfc-editor.org/rfc/rfc9935.html#section-3) | `.4.1` through `.4.3` | ML-KEM-512, -768 or -1024 subject public key. CIRCL checks the encapsulation key length and encoding. |
| [ML-DSA, RFC 9881](https://www.rfc-editor.org/rfc/rfc9881.html#section-2) | `.3.17` through `.3.19` | ML-DSA-44, -65 or -87 public key or pure signature. HashML-DSA is excluded from PKIX. |
| [SLH-DSA, RFC 9909](https://www.rfc-editor.org/rfc/rfc9909.html#section-3) | `.3.20` through `.3.31` | Twelve pure SHA2 and SHAKE profiles, each using an empty context. |
| [HashSLH-DSA, RFC 9909](https://www.rfc-editor.org/rfc/rfc9909.html#section-4) | `.3.35` through `.3.46` | Twelve prehashed profiles with an empty context and OID-selected SHA-256, SHA-512, SHAKE128 or SHAKE256. |

The scanner reports separate public key, signature and key exchange fields.
For example, an ML-KEM-768 key in a certificate signed with ML-DSA-65
produces a discovered ML-KEM key and a separate signature check. A successful
signature check does not demonstrate a TLS handshake, possession of a
decapsulation key or use of ML-KEM by a workload.

## What the verifier can establish

KubePQC checks the supplied chain in leaf-first order. It retains OID evidence
when possible even on decoding errors. A signature check requires X.509
parsing, matching inner and outer signature identifiers, absent PQC algorithm
parameters and byte-aligned PQC keys and signatures. The verifier checks the
key and signature sizes for the selected parameter set. Input limits are
32 certificates per chain and 256 KiB DER per certificate.

CIRCL verifies the signature over the exact `TBSCertificate` bytes using the
next certificate's public key when the encoded issuer and subject names match
and the algorithm identifiers agree. This conservative comparison may skip
equivalent names with different encodings. An omitted or out-of-order issuer
can produce `unsupported`. A final self-issued certificate can be checked
against its own key. The optional `issuer` field identifies `next` or `self`.
An invalid signature with the supplied key is reported as `invalid`.

`verified` applies only to that signature. Trust still requires an appropriate
path to a configured anchor and the usual validity, identity, usage and
constraint checks. KubePQC does not check revocation. A TLS Secret alone
cannot establish trust. The scanner stores no DER, key or signature bytes.

Go may parse certificate metadata with an unknown key or signature algorithm
even when the active X.509 verifier cannot validate it. In particular,
SLH-DSA can be inventoried and its signature verified offline while live TLS
authentication remains unavailable with the bundled Go stack. Consult
`x509ValidationSupport` separately from `signatureVerification`. None of
these checks establish FIPS 140-3 module validation.

## Reproducing the checks

Run `go test ./internal/certinventory ./internal/assessment ./test/integration/minikube/certfixtures`
for offline parameter-set, signature, encoding and chain checks. The
[Minikube suite](../test/integration/minikube/README.md) additionally checks
the scanner's JSON contract against live Kubernetes TLS Secrets.
