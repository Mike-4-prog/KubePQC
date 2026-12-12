# Scanner scheduling

KubePQC runs explicit endpoint tasks first. If Kubernetes discovery is
enabled, it then lists resources and schedules the discovered network work
on the same kind of bounded queue. `--max-concurrency` defaults to
8 and applies equally to explicit endpoints, Ingress and Service TLS probes,
and EndpointSlice tasks. One EndpointSlice task can check several addresses
and ports sequentially. Duplicate TLS tasks with the same target and source
are suppressed before a connection is opened.

Every probe receives the scan context. `SIGINT` and `SIGTERM` stop queueing
new work, interrupt context-aware TLS dials, and preserve only evidence that
completed before cancellation. The JSON report's `scan` object reports how
many operations were scheduled, completed, deduplicated, or left canceled;
it never fabricates endpoint evidence for work that did not run.

`--retry-attempts` defaults to one additional attempt. Retries are limited to
inspection timeouts and temporary network failures, use a short cancellation-aware
backoff, and never retry malformed targets, certificate parsing failures, or
TLS capability results. A timeout or connection failure during a restricted offer remains unknown.
Only specific peer rejection alerts count as negative capability evidence.

Probe failures retain their diagnostic reason and include a stable
`errorCategory` (`timeout`, `dns`, `connection-refused`, `tls-handshake`, `canceled` or
`network`). Categories make large reports sortable without adding raw traffic
or secret material.

The minimum interval is one second and runs from the end of one scan to the
start of the next. Concurrency is limited to 1–128 workers, transient retries
to 0–5, and individual handshake timeouts to one minute. Resource API lists
use pages of 100 where supported. TLS Secrets request the
[Kubernetes type selector](https://kubernetes.io/docs/concepts/overview/working-with-objects/field-selectors/).
This reduces data read during normal operation but cannot narrow RBAC.

The queue and latest JSON snapshot grow with the number of targets. Scan
issues flag partial discovery. No raw API errors or credential material are
copied into a report.
