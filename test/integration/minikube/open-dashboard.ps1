# Run in a PowerShell window. Ctrl+C closes the local tunnel.
[CmdletBinding()]
param([ValidateRange(1024, 65535)][int]$Port = 18080)
$ErrorActionPreference = 'Stop'
Write-Output "KubePQC local dashboard: http://127.0.0.1:$Port/"
$current = kubectl config current-context
if ($LASTEXITCODE -ne 0 -or $current -cne 'minikube') {
    throw 'Only the minikube context is supported. No connection opened.'
}
kubectl --context=minikube --namespace=kubepqc-system port-forward --address=127.0.0.1 service/kubepqc-dashboard "${Port}:8080"
if ($LASTEXITCODE -ne 0) { throw 'The dashboard tunnel is closed. Check the release and local port.' }
