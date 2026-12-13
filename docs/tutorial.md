# Compare three TLS findings

Two servers can negotiate the same hybrid group and still treat older clients
differently. These sample results use the development dashboard. You can
compare them without installing anything.

## Before the change

| Service | Reported posture | Negotiated group | Hybrid accepted | Classical TLS 1.3 fallback | TLS 1.2 fallback |
|---|---|---|---|---|---|
| `legacy` | `Quantum-Vulnerable` | `X25519` | No | Yes | Yes |
| `transition` | `Hybrid-Ready` | `X25519MLKEM768` | Yes | Yes | No |
| `strict` | `Hybrid-Required` | `X25519MLKEM768` | Yes | No | No |

The key difference is between **transition** and **strict**. Both negotiated
hybrid key exchange with the scanner. Only **transition** also accepted a
classical TLS 1.3 client. Disabling TLS 1.2 alone left that path open.

## After the change

Enable hybrid support on **legacy** first. Then [require hybrid key exchange](operator-guide.md#remediate-and-enforce-hybrid-tls)
on both **legacy** and **transition**. Once all three behave like **strict**,
each accepts the hybrid offer and rejects both fallback offers. Their
certificate keys, signatures and trust can still differ.

In your own [report](operator-guide.md#read-a-scan), compare the same host
and port before and after the rollout. A timeout leaves the result unresolved.
