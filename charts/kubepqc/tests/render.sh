#!/usr/bin/env bash
# Offline CI only. No cluster discovery, server-side dry run or lookup.
set -euo pipefail

chart=$(cd "$(dirname "$0")/.." && pwd)
render() {
  helm template smoke "$chart" --namespace inspection "$@"
}
contains() {
  grep -Fq -- "$1" <<<"$output" || { echo "Missing template marker: $1" >&2; exit 1; }
}
absent() {
  if grep -Fq -- "$1" <<<"$output"; then
    echo "Unexpected template marker: $1" >&2
    exit 1
  fi
}

output=$(render)
contains 'kind: Role'
contains '--namespace=inspection'
contains 'path: /readyz'
contains 'kind: NetworkPolicy'
contains 'gateway.networking.k8s.io'
contains 'resources: ["gateways"]'
absent 'kind: ClusterRole'
absent 'kind: StatefulSet'
absent 'wait-for-postgres'
absent 'KUBEPQC_HISTORY_'
absent 'endpointslices'
absent 'pqctransportpolicies/status'
absent '"watch"'
absent '--ca-file='
absent 'resources: ["secrets"]'
absent 'kind: ValidatingAdmissionPolicy'
absent '--mesh-evidence'
absent 'NET_RAW'

output=$(render --set scanner.meshEvidenceConfigMap=lab-routes,scanner.trustedCABundle=ca)
contains '--discover'
contains '--mesh-evidence=/var/run/mesh-evidence/routes.json'
contains 'name: "lab-routes"'
contains 'key: routes.json'
contains 'mountPath: /var/run/kubepqc'
absent 'resources: ["configmaps"]'
absent 'NET_RAW'

admission="$chart/tests/admission-values.yaml"
output=$(render --kube-version 1.30.0 -f "$admission")
contains 'kind: ValidatingAdmissionPolicyBinding'
contains 'kubernetes.io/metadata.name: "pqc-enforced"'
contains 'validationActions: [Deny]'
contains 'failurePolicy: Fail'
contains 'resources: ["pods", "pods/ephemeralcontainers"]'
contains 'variables.app.args == ["--hybrid-required"]'
contains 'secret.secretName == "tutorial-tls"'
absent 'resources: ["secrets"]'
absent 'pqctransportpolicies/status'
absent 'kind: ClusterRole'
if render --kube-version 1.29.4 -f "$admission" >/dev/null 2>&1; then
  echo 'Expected rejection of admission policies on Kubernetes < 1.30' >&2
  exit 1
fi

for invalid in 's/pqc-enforced/default/' 's/pqc-enforced/kube-system/' 's/pqc-enforced/inspection/' \
    's/@sha256:.*/:latest/' 's/sha256:aaa/sha256:zz/' '/tlsSecret:/d' 's/--hybrid-required/$(OVERRIDE)/'; do
  if sed "$invalid" "$admission" | render --kube-version 1.30.0 -f - >/dev/null 2>&1; then
    echo "Expected validation to reject $invalid" >&2
    exit 1
  fi
done

two_namespaces() {
  cat "$admission"
  printf '\n'
  sed -n '/^    - namespace:/,$p' "$admission" | sed -e "s/pqc-enforced/$1/" -e '/args:/d'
}
output=$(two_namespaces pqc-second | render --kube-version 1.30.0 -f -)
[[ $(grep -Fc 'kind: ValidatingAdmissionPolicyBinding' <<<"$output") -eq 2 ]]
contains 'kubernetes.io/metadata.name: "pqc-second"'
contains '!has(variables.app.args)'
if two_namespaces pqc-enforced | render --kube-version 1.30.0 -f - >/dev/null 2>&1; then
  echo 'Expected rejection of duplicate policy namespace' >&2
  exit 1
fi

output=$(render --set scanner.includeSecrets=true,scanner.trustClusterCA=true)
contains '--ca-file=/var/run/secrets/kubernetes.io/serviceaccount/ca.crt'
contains 'resources: ["secrets"]'
absent 'kind: ClusterRole'

scoped='rbac.clusterWide=true,scanner.includeSecrets=true,scanner.secretNamespaces={shop,ops}'
output=$(render --set "$scoped")
contains '--secret-namespaces=shop,ops'
contains 'kind: ClusterRole'
contains 'kind: RoleBinding'
contains 'namespace: "shop"'
contains 'namespace: "ops"'
[[ $(grep -Fc 'resources: ["secrets"]' <<<"$output") -eq 2 ]]
output=$(render --set "$scoped" --show-only templates/rbac.yaml)
absent 'resources: ["secrets"]'
output=$(render --set rbac.clusterWide=true,scanner.includeSecrets=true,scanner.allowClusterWideSecrets=true)
contains 'kind: ClusterRole'
contains 'resources: ["secrets"]'
absent '--secret-namespaces='

output=$(render --set rbac.clusterWide=true,scanner.includeSecrets=false,scanner.includePodEndpoints=true,rbac.updatePolicyStatus=true)
contains 'kind: ClusterRole'
contains 'kind: ClusterRoleBinding'
contains '--include-secrets=false'
contains 'endpointslices'
contains 'pqctransportpolicies/status'
absent 'resources: ["secrets"]'
absent '--namespace='

output=$(render --set history.enabled=true,history.existingSecret=db,scanner.namespace=payments,history.postgres.storageClass=fast)
contains 'kind: StatefulSet'
contains 'name: wait-for-postgres'
contains 'pg_isready -q -h "$PGHOST"'
contains 'name: no-api-token'
contains 'volumeClaimTemplates:'
contains 'storageClassName: "fast"'
contains 'KUBEPQC_POSTGRES_HOST'
contains 'automountServiceAccountToken: false'
contains 'namespace: "payments"'
contains '--namespace=payments'
contains 'key: postgres-password'
absent 'kind: Secret'
absent 'KUBEPQC_DATABASE_URL'

output=$(render --set history.enabled=true,history.external=true,history.existingSecret=db)
contains 'KUBEPQC_DATABASE_URL'
contains 'key: url'
absent 'kind: StatefulSet'
absent 'wait-for-postgres'
absent 'KUBEPQC_POSTGRES_'
absent 'kind: Secret'

for invalid in scanner.trustClusterCA=true,scanner.trustedCABundle=x history.enabled=true history.limit=0 history.limit=10001 \
    'rbac.clusterWide=true,scanner.includeSecrets=true' \
    'scanner.secretNamespaces={shop}' \
    'rbac.clusterWide=true,scanner.includeSecrets=true,scanner.secretNamespaces={Shop}' \
    'rbac.clusterWide=true,scanner.includeSecrets=true,scanner.secretNamespaces={ops,ops}' \
    "$scoped,scanner.allowClusterWideSecrets=true" "$scoped,scanner.namespace=ops"; do
  if render --set "$invalid" >/dev/null 2>&1; then
    echo "Expected validation to reject $invalid" >&2
    exit 1
  fi
done
