#!/usr/bin/env bash
# Isolated Minikube integration lab. See test/integration/minikube/tutorial.md.
set +x
set -euo pipefail
export LC_ALL=C
umask 077

die() { echo "$*" >&2; exit 1; }
usage() {
  echo "Usage: bash tutorial.sh {deploy|run|remediate|cleanup} [--namespace kubepqc-tutorial[-suffix]] [--build] [--audit-policy]"
}

action=${1:-run}
case "$action" in
  deploy|run|remediate|cleanup) if (( $# )); then shift; fi ;;
  -h|--help) usage; exit 0 ;;
  *) usage >&2; exit 2 ;;
esac
build=false
audit=false
namespace=kubepqc-tutorial
custom=false
while (( $# )); do
  case "$1" in
    --build) build=true ;;
    --audit-policy) audit=true ;;
    --namespace) [[ -n ${2:-} ]] || die 'Missing namespace'; namespace=$2; custom=true; shift ;;
    *) usage >&2; exit 2 ;;
  esac
  shift
done
if [[ $action == remediate || $action == cleanup ]]; then
  [[ $build == false && $audit == false ]] || die '--build and --audit-policy apply to deploy and run only.'
fi
command -v jq >/dev/null || die 'Install jq to check the namespace and scanner results.'
if [[ $action == run && $custom == false ]]; then
  namespace="kubepqc-tutorial-$(openssl rand -hex 4)"
fi
[[ $namespace =~ ^kubepqc-tutorial(-[a-z0-9]{1,16})?$ ]] || die 'Invalid tutorial namespace.'
echo "Minikube tutorial namespace $namespace"
cd "$(dirname "${BASH_SOURCE[0]}")/../../.."

check_context() {
  local current
  current=$(kubectl config current-context) || die 'Unable to check the active context.'
  [[ $current == minikube ]] || die 'Refusing to continue. Only the minikube context is supported.'
}
lab_kubectl() {
  check_context
  kubectl --context=minikube --namespace="$namespace" "$@"
}
check_ownership() {
  local labels
  labels=$(lab_kubectl get namespace "$namespace" -o json | jq -c '.metadata.labels')
  jq -e '.["security.kubepqc.io/tutorial"] == "v1"' <<<"$labels" >/dev/null ||
    die "Refusing to change $namespace. The tutorial ownership label is missing."
  audit=$(jq -r '.["security.kubepqc.io/tutorial-audit"] == "true"' <<<"$labels")
}
remove_namespace() {
  check_ownership
  lab_kubectl delete namespace "$namespace" --timeout=2m
}

created=false
tmp=
discard_files() {
  if [[ -n $tmp ]]; then
    rm -f -- "$tmp"/{ca.key,ca.crt,leaf.key,leaf.csr,leaf.crt,openssl.cnf}
    rmdir "$tmp"
    tmp=
  fi
}
finish() {
  discard_files
  if [[ $action == run && $created == true ]]; then remove_namespace; fi
}
trap finish EXIT
trap 'exit 130' INT
trap 'exit 143' TERM

create_certificate() {
  tmp=$(mktemp -d "${TMPDIR:-/tmp}/kubepqc-lab.XXXXXXXX")
  cat >"$tmp/openssl.cnf" <<EOF
[req]
distinguished_name = dn
[dn]
[issuer]
basicConstraints = critical,CA:TRUE,pathlen:0
keyUsage = critical,keyCertSign,cRLSign
[server]
basicConstraints = critical,CA:FALSE
extendedKeyUsage = serverAuth
subjectAltName = DNS:legacy.$namespace.svc.cluster.local,DNS:transition.$namespace.svc.cluster.local,DNS:strict.$namespace.svc.cluster.local
EOF
  openssl ecparam -name prime256v1 -genkey -noout -out "$tmp/ca.key"
  openssl req -new -x509 -sha256 -days 2 -config "$tmp/openssl.cnf" -extensions issuer \
    -key "$tmp/ca.key" -subj '/CN=Tutorial CA' -out "$tmp/ca.crt"
  openssl ecparam -name prime256v1 -genkey -noout -out "$tmp/leaf.key"
  openssl req -new -sha256 -config "$tmp/openssl.cnf" -key "$tmp/leaf.key" \
    -subj '/CN=Tutorial server' -out "$tmp/leaf.csr"
  openssl x509 -req -sha256 -days 1 -in "$tmp/leaf.csr" -CA "$tmp/ca.crt" -CAkey "$tmp/ca.key" \
    -set_serial 2 -extfile "$tmp/openssl.cnf" -extensions server -out "$tmp/leaf.crt"
  # No inline Secret values, last-applied annotation or key material in diagnostics.
  check_context
  kubectl --context=minikube --namespace="$namespace" create secret tls tutorial-tls \
    --cert="$tmp/leaf.crt" --key="$tmp/leaf.key" >/dev/null 2>&1 || die 'Could not create tutorial-tls.'
  rm -f -- "$tmp/ca.key" "$tmp/leaf.key"
}

create_service() {
  local name=$1 args=$2
  lab_kubectl create -f - <<EOF
apiVersion: apps/v1
kind: Deployment
metadata: {name: $name}
spec:
  replicas: 1
  selector: {matchLabels: {app: $name}}
  template:
    metadata: {labels: {app: $name}}
    spec:
      automountServiceAccountToken: false
      enableServiceLinks: false
      securityContext: {seccompProfile: {type: RuntimeDefault}}
      containers:
      - name: server
        image: kubepqc:tutorial-demo
        imagePullPolicy: Never
        args: $args
        ports: [{name: https, containerPort: 8443}]
        readinessProbe: {tcpSocket: {port: https}, periodSeconds: 2}
        resources:
          requests: {cpu: 10m, memory: 16Mi}
          limits: {cpu: 200m, memory: 64Mi}
        volumeMounts: [{name: tls, mountPath: /etc/tls, readOnly: true}]
        securityContext:
          runAsNonRoot: true
          readOnlyRootFilesystem: true
          allowPrivilegeEscalation: false
          capabilities: {drop: ["ALL"]}
      volumes: [{name: tls, secret: {secretName: tutorial-tls}}]
---
apiVersion: v1
kind: Service
metadata: {name: $name}
spec:
  selector: {app: $name}
  ports: [{name: https, port: 443, targetPort: https}]
EOF
}

install_scanner() {
  if [[ $audit == true ]]; then
    lab_kubectl create -f - <<'EOF'
apiVersion: security.kubepqc.io/v1alpha1
kind: PQCTransportPolicy
metadata: {name: strict}
spec:
  requireHybridMLKEM: true
  rejectClassicalTLS13Fallback: true
  rejectTLS12Fallback: true
EOF
  fi
  check_context
  helm install lab ./charts/kubepqc --kube-context=minikube --namespace="$namespace" --skip-crds \
    --wait --timeout 2m --set image.repository=kubepqc,image.tag=tutorial-scanner,image.pullPolicy=Never \
    --set fullnameOverride=lab-dashboard,rbac.clusterWide=false \
    --set scanner.scanInterval=5s,scanner.includeSecrets=false,rbac.updatePolicyStatus="$audit" \
    --set-file scanner.trustedCABundle="$tmp/ca.crt"
  discard_files
}

wait_report() {
  local fixed=$1 score=58 phase=NonCompliant deadline=$((SECONDS + 90)) report rows policy
  local path="/api/v1/namespaces/$namespace/services/http:lab-dashboard:http/proxy/api/report"
  if [[ $fixed == true ]]; then score=100; phase=Compliant; fi
  while (( SECONDS < deadline )); do
    report=$(lab_kubectl get --raw="$path")
    if [[ $audit == true ]]; then
      policy=$(lab_kubectl get pqctransportpolicy strict -o json)
      if ! jq -e --arg phase "$phase" '
        .status.phase == $phase and .status.checkedTargets == 3 and
        .metadata.generation != null and .status.observedGeneration == .metadata.generation
      ' <<<"$policy" >/dev/null; then sleep 3; continue; fi
    fi
    # Match the entire profile; missing booleans must never count as a rejection.
    if rows=$(jq -er --arg ns "$namespace" --argjson fixed "$fixed" --argjson score "$score" '
      select((.scan.issues | length) == 0 and .scan.canceled == 0 and .score == $score and
             .readiness.eligiblePaths == 3 and .readiness.assessedPaths == 3) |
      [("legacy","transition","strict") as $name |
        ($fixed or $name == "strict") as $strict |
        (($fixed | not) and $name == "legacy") as $legacy |
        [.findings[]? | select(.source == "service/\($ns)/\($name)")] |
        select(length == 1) | .[0] |
        select(.tlsVersion == "TLS 1.3" and .certTrusted == true and
          .classification == (if $strict then "Hybrid-Required" elif $legacy then "Quantum-Vulnerable" else "Hybrid-Ready" end) and
          .negotiatedGroup == (if $legacy then "X25519" else "X25519MLKEM768" end) and
          ($legacy or .hybridProbeGroup == "X25519MLKEM768") and
          .hybridKexRequired == $strict and .hybridKexSupported == ($legacy | not) and
          .classicalKexFallback == ($strict | not) and .tls12Fallback == $legacy) |
        [$name,.classification,.negotiatedGroup,.hybridKexSupported,.classicalKexFallback,.tls12Fallback,.certTrusted]
      ] | select(length == 3) | .[] | @tsv
    ' <<<"$report"); then
      printf 'Service\tClassification\tGroup\tHybrid\tClassical\tTLS12\tTrusted\n%s\n' "$rows"
      if [[ $audit == true ]]; then echo "PQCTransportPolicy strict = $phase"; fi
      echo "Hybrid KEX readiness $score/100. All three Service paths assessed."
      return
    fi
    sleep 3
  done
  die 'The scan did not confirm the expected profiles. Inspect /api/report and scan.issues.'
}

remediate() {
  local name patch='{"spec":{"template":{"spec":{"containers":[{"name":"server","args":["--hybrid-required"]}]}}}}'
  check_ownership
  for name in legacy transition; do
    lab_kubectl patch "deployment/$name" --type=strategic --patch="$patch"
    lab_kubectl rollout status "deployment/$name" --timeout=2m
  done
  wait_report true
}

case "$action" in
  cleanup) remove_namespace; exit ;;
  remediate) remediate; exit ;;
esac
command -v openssl >/dev/null || die 'Install the OpenSSL command-line tools.'
if [[ $build == true ]]; then
  check_context
  docker build --target demo -t kubepqc:tutorial-demo .
  docker build -t kubepqc:tutorial-scanner .
  for image in kubepqc:tutorial-demo kubepqc:tutorial-scanner; do
    check_context
    minikube --profile=minikube image load --daemon "$image"
  done
fi
if [[ $audit == true ]]; then
  lab_kubectl get crd pqctransportpolicies.security.kubepqc.io -o name
fi
lab_kubectl create -f - <<EOF
apiVersion: v1
kind: Namespace
metadata:
  name: $namespace
  labels:
    security.kubepqc.io/tutorial: v1
    security.kubepqc.io/tutorial-audit: "$audit"
EOF
created=true
create_certificate
create_service legacy '["--classical-only"]'
create_service transition '[]'
create_service strict '["--hybrid-required"]'
for service in legacy transition strict; do
  lab_kubectl rollout status "deployment/$service" --timeout=2m
done
install_scanner
wait_report false
if [[ $action == run ]]; then remediate; fi
