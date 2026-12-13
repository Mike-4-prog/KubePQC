# Contributor guide

Welcome. KubePQC is deliberately small today: it is a local, in-cluster TLS
and post-quantum readiness scanner. It is not yet a Kubernetes controller.
This guide explains where changes belong, how to choose a first contribution,
and the boundaries that keep the project trustworthy.

## Start here

1. Read the [evidence model](evidence-model.md) before changing a finding,
   classification, or claim.
2. Read [CONTRIBUTING.md](../CONTRIBUTING.md) for the development and review
   process, including the Minikube-only integration boundary.
3. Run the unit checks locally:

   ```sh
   make test
   go vet ./...
   helm lint charts/kubepqc
   bash charts/kubepqc/tests/render.sh
   ```

No Kubernetes cluster is required for those checks. Integration validation is
optional and is restricted to the `minikube` context; follow
[AGENTS.md](../AGENTS.md) exactly before running it.

## Run the CLI locally

After `make build`, inspect an authorized local TLS service without
Kubernetes access and open [the dashboard](http://127.0.0.1:8080/).

```sh
bin/kubepqc --serve --endpoint localhost:8443
```

Supply `--ca-file` for a private root. Do not pass passwords, raw IP addresses
or URL paths. Omit `--serve` for JSON or add `--output text` for a summary.
Partial Kubernetes scans print the report and exit nonzero. A negative
finding alone does not cause a nonzero exit. CLI discovery defaults to all
namespaces with Secret inventory enabled. Restrict its scope explicitly.

## Repository map

| Area | Responsibility |
| --- | --- |
| `cmd/kubepqc` | CLI entry point, current scan orchestration, dashboard, and report types. |
| `web/` | Browser-only React console, build script, synthetic preview and UI tests. |
| `internal/history` | Optional PostgreSQL archive with retention and scope checks. |
| `internal/certinventory` | Bounded certificate decoding and separate signature verification. |
| `internal/tlsprobe` | Isolated TLS handshake capability probes. |
| `internal/mesh` | Sidecar detection, bounded route import and TLS group mapping. |
| `charts/kubepqc` | Helm installation, security context, RBAC, audit CRD and optional admission policies. |
| `docs` | Evidence semantics, architecture decisions, publishing, and contributor guidance. |
| `test/integration/minikube` | [Certificate fixtures](../test/integration/minikube/README.md), [mesh validation](../test/integration/minikube/mesh.md) and [TLS tutorial](../test/integration/minikube/tutorial.md). |

## Design guardrails

- Keep evidence local to the scanner or the explicitly selected local CLI.
  Keep privileged integration setup separate from scanner RBAC.
- Never log or export private keys, Secret values, raw traffic, tokens,
  kubeconfig contents, or real customer endpoint details.
- A forced-hybrid handshake proves only that the endpoint accepts hybrid key
  exchange. It does not prove the default connection used it.
- Keep API permissions narrowly scoped and document every added resource and
  verb in the chart's RBAC template and user-facing docs.
- New probe or inventory adapters need unit tests and an explicit statement of
  what they observe versus what they infer.

## First contributions

The best first changes are bounded and independently testable:

1. **Test scoped installation and upgrade.** Check release and separate scan
   namespaces, optional Secrets and a retained PostgreSQL volume in Minikube.
2. **Extract discovery adapters.** Move one discovery concern at a time from
   `cmd/kubepqc/discovery.go` into an `internal` package with fake-client unit
   tests. Preserve output and evidence wording before making behavioural
   changes.
3. **Add test fixtures.** Cover timeout/error classification, certificate
   trust, and policy status transitions without a live cluster.
4. **Improve charts and docs.** Add example values, explain RBAC trade-offs,
   or improve upgrade/rollback documentation.

Please open an issue before beginning a new evidence claim, CRD field, API
permission, or external integration. State the user problem, the proposed
evidence, privacy impact, RBAC impact, and test plan.

## Target shape, incrementally

Do not start by adopting a large controller framework or moving every file.
The next refactors should make one-way dependencies clear:

```text
cmd/kubepqc
  -> internal/scan        orchestration, limits, cancellation
  -> internal/discovery   Kubernetes resource adapters
  -> internal/tlsprobe    TLS capability evidence
  -> internal/evidence    normalized, versioned non-secret observations
  -> internal/assessment  pure policy-independent interpretation
  -> internal/report      finding model, scoring, API rendering
  -> internal/policy      audit-policy evaluation and status updates
```

`internal/evidence`, `internal/assessment`, and `internal/report` are the
first established boundaries. Keep new work moving dependencies in this
direction; do not add a new discovery domain directly to `cmd/kubepqc`.

Network work already uses a bounded, cancellable queue. Propose a separate
design before replacing periodic discovery with informers or adding a
durable report CRD. The current scanner periodically evaluates audit status.
The Kubernetes API server evaluates [admission policies](namespace-enforcement.md).
