#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "${BASH_SOURCE[0]}")/../../.."
fixture_generator=./test/integration/minikube/certfixtures
temporary_dir="$(mktemp -d)"
namespace="kubepqc-test-${RANDOM}-${RANDOM}"
created=false

require_minikube_context() {
  if [[ "$(kubectl config current-context)" != "minikube" ]]; then
    echo "Refusing Kubernetes action: current context is not minikube." >&2
    exit 1
  fi
}

kubectl_minikube() {
  require_minikube_context
  kubectl --context=minikube "$@"
}

cleanup() {
  rm -rf -- "${temporary_dir}"
  if [[ "${created}" == true ]]; then
    echo "Cleaning up fixture namespace ${namespace}"
    kubectl_minikube delete namespace "${namespace}" --wait=false >/dev/null
  fi
}
trap cleanup EXIT

require_minikube_context
go run "${fixture_generator}" --output-dir "${temporary_dir}"
# Build before the context check so it immediately precedes the scanner run.
go build -o "${temporary_dir}/kubepqc.exe" ./cmd/kubepqc

kubectl_minikube get --raw=/readyz >/dev/null
kubectl_minikube create namespace "${namespace}"
created=true
for cert in "${temporary_dir}"/*.crt; do
  fixture="$(basename "${cert}" .crt)"
  # Kubernetes requires both TLS data fields. This sentinel is not a key.
  kubectl_minikube -n "${namespace}" create secret generic "${fixture}" \
    --type=kubernetes.io/tls --from-file=tls.crt="${cert}" \
    --from-literal=tls.key=fixture-key-marker >/dev/null
done

require_minikube_context
"${temporary_dir}/kubepqc.exe" --context=minikube --discover --namespace "${namespace}" \
  --include-secrets=true --output json >"${temporary_dir}/report.json"
go run "${fixture_generator}" --namespace "${namespace}" --verify-report "${temporary_dir}/report.json"
echo "Minikube certificate inventory verified for all seven fixtures."
