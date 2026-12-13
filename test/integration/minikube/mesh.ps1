#requires -Version 7.4
# Integration only. Install one mesh first, see test/integration/minikube/mesh.md.
[CmdletBinding()]
param(
    [Parameter(Mandatory)][ValidateSet('istio','linkerd')][string]$Mesh,
    [switch]$Build,
    [switch]$RequireIstioPQC,
    [string]$EvidenceFile,
    [string]$Scanner = 'kubepqc'
)
$ErrorActionPreference = 'Stop'
$Mesh = $Mesh.ToLowerInvariant()
$istio = $Mesh -eq 'istio'
if ($RequireIstioPQC -and !$istio) { throw 'Use -RequireIstioPQC only with -Mesh istio.' }
$proxy = if ($istio) { 'istio-proxy' } else { 'linkerd-proxy' }
$ns = "kubepqc-$Mesh-" + [guid]::NewGuid().ToString('N').Substring(0,8)

function Assert-Minikube {
    $context = kubectl config current-context
    if ($LASTEXITCODE -ne 0 -or $context -cne 'minikube') { throw 'Expected the minikube context.' }
}
function Invoke-MeshKubectl {
    Assert-Minikube
    kubectl --context=minikube -n $ns @args
    if ($LASTEXITCODE) { throw "kubectl $($args[0]) failed in $ns" }
}
function New-MeshResource([hashtable]$Manifest) {
    Assert-Minikube
    $Manifest | ConvertTo-Json -Depth 20 -Compress | kubectl --context=minikube -n $ns create -f -
    if ($LASTEXITCODE) { throw "Failed to create $($Manifest.kind) in $ns." }
}

function New-MeshPod([string]$Name) {
    $injected = $Name -ne 'plain'
    $meta = @{name=$Name; labels=@{app=$Name}; annotations=@{}}
    if ($injected -and $istio) { $meta.labels['sidecar.istio.io/inject'] = 'true' }
    if ($injected -and !$istio) {
        $meta.annotations['linkerd.io/inject'] = 'enabled'
        $meta.annotations['config.linkerd.io/default-inbound-policy'] = 'all-authenticated'
    }
    $app = @{
        name='app'; image='kubepqc:mesh-lab'; imagePullPolicy='Never'
        resources=@{limits=@{cpu='1'; memory='256Mi'}}
        securityContext=@{
            runAsNonRoot=$true; runAsUser=65532; allowPrivilegeEscalation=$false
            readOnlyRootFilesystem=$true; capabilities=@{drop=@('ALL')}
            seccompProfile=@{type='RuntimeDefault'}
        }
        volumeMounts=@(@{name='temp'; mountPath='/tmp'})
    }
    if ($Name -eq 'client') {
        # Permit tcpdump to acquire its single file capability on exec.
        $app.securityContext.capabilities.add = @('NET_RAW')
        $app.securityContext.allowPrivilegeEscalation = $true
    }
    if ($Name -eq 'server') {
        $app.image = 'busybox:1.37.0'
        $app.imagePullPolicy = 'IfNotPresent'
        $app.ports = @(@{name='http'; containerPort=8080})
        $app.command = @('sh','-ec','echo kubepqc-mesh-ok > /tmp/index.html; exec httpd -f -p 8080 -h /tmp')
    }
    New-MeshResource @{
        apiVersion='v1'; kind='Pod'; metadata=$meta
        spec=@{
            automountServiceAccountToken=$false
            containers=@($app)
            volumes=@(@{name='temp'; emptyDir=@{medium='Memory'; sizeLimit='16Mi'}})
        }
    }
}

function Get-MeshPod([string]$Name) {
    $pod = Invoke-MeshKubectl get pod $Name -o json | ConvertFrom-Json
    $names = @($pod.spec.containers.name) + @($pod.spec.initContainers.name)
    $present = @($names | Where-Object { $_ -in 'istio-proxy','linkerd-proxy' })
    if ($Name -eq 'plain') {
        if ($present.Count) { throw 'Control is meshed.' }
    } elseif ($present.Count -ne 1 -or $present[0] -ne $proxy) { throw "Expected only $proxy on $Name." }
    elseif ($RequireIstioPQC) {
        $sidecar = @($pod.spec.containers) + @($pod.spec.initContainers) | Where-Object name -eq $proxy
        $setting = @($sidecar.env | Where-Object name -eq 'COMPLIANCE_POLICY')
        if ($setting.Count -ne 1 -or $setting[0].value -cne 'pqc') {
            throw "Expected a single COMPLIANCE_POLICY=pqc on $Name."
        }
    }
    return $pod
}

function Test-MeshRoute {
    $server = Get-MeshPod server
    $null = Get-MeshPod client
    $null = Get-MeshPod plain
    $port = if ($istio) { 8080 } else { 4143 }
    $result = @(Invoke-MeshKubectl exec client -c app '--' observe $server.status.podIP $port)
    if ($result.Count -ne 1 -or $result[0] -notmatch '^0x0304\s+([0-9]{1,5})$') {
        throw "Expected one TLS 1.3 ServerHello and group, got $($result.Count) rows."
    }
    $group = [int]$Matches[1]
    Write-Host "$Mesh selected TLS 1.3 group $group"
    $metrics = if ($istio) { 'http://127.0.0.1:15090/stats/prometheus' } else { 'http://127.0.0.1:4191/metrics' }
    $samples = Invoke-MeshKubectl exec server -c app '--' wget -qO- $metrics
    $matched = @($samples | Where-Object {
        $_ -match '\}\s+[1-9]\d*(\.0+)?$' -and (
            ($istio -and $_ -match '^istio_requests_total\{' -and $_ -match '\breporter="destination"' -and
                $_ -match '\bconnection_security_policy="mutual_tls"' -and $_ -match '\bresponse_code="200"') -or
            (!$istio -and $_ -match '^request_total\{' -and $_ -match '\bdirection="inbound"' -and
                $_ -match '\btls="true"')
        )
    })
    if (!$matched) { throw 'No authenticated inbound request in the server proxy metrics.' }
    $status = Invoke-MeshKubectl exec plain -c app '--' sh -c 'curl --noproxy "*" -so /dev/null -w "%{http_code}" --max-time 5 http://echo:8080/ || test "$?" = 56'
    if ($status -notin '000','403') { throw "Unexpected unmeshed HTTP result $status." }
    Write-Host "Server observed mTLS. Unmeshed HTTP result $status."
    return @{
        version='v1alpha1'; mesh=$Mesh; namespace=$ns; clientPod='client'; serverPod='server'
        observedAt=[DateTime]::UtcNow.ToString('o'); tlsVersion='1.3'; groupId=$group
        requestSucceeded=$true; mutualTLS=$true
    } | ConvertTo-Json -Compress
}

Assert-Minikube
if ($EvidenceFile -and (Test-Path -LiteralPath $EvidenceFile)) { throw 'Choose a new evidence filename.' }
if ($Build) {
    docker build -t kubepqc:mesh-lab "$PSScriptRoot/mesh"
    if ($LASTEXITCODE) { throw 'Cannot build test client.' }
    Assert-Minikube
    minikube --profile=minikube image load --daemon kubepqc:mesh-lab
    if ($LASTEXITCODE) { throw 'Cannot load test client.' }
}
$created = $false
try {
    Invoke-MeshKubectl create namespace $ns
    $created = $true
    if ($istio) {
        New-MeshResource @{
            apiVersion='security.istio.io/v1'; kind='PeerAuthentication'
            metadata=@{name='default'}; spec=@{mtls=@{mode='STRICT'}}
        }
    }
    New-MeshResource @{
        apiVersion='v1'; kind='Service'; metadata=@{name='echo'}
        spec=@{selector=@{app='server'}; ports=@(@{name='http'; port=8080; targetPort=8080})}
    }
    foreach ($pod in 'server','plain','client') { New-MeshPod $pod }
    Invoke-MeshKubectl wait --for=condition=Ready pod/server pod/plain pod/client --timeout=150s
    $record = Test-MeshRoute
    if ($EvidenceFile) { New-Item -ItemType File -Path $EvidenceFile -Value $record | Out-Null }
    Assert-Minikube
    $report = $record | & $Scanner --context=minikube --discover --namespace=$ns --include-secrets=false --mesh-evidence=- | ConvertFrom-Json
    if ($LASTEXITCODE) { throw 'Scanner failed.' }
    $proxies = @($report.findings | Where-Object { $_.source -eq 'service-mesh' -and $_.mesh -eq $Mesh })
    $route = $report.findings | Where-Object source -eq 'mesh-route'
    if ($proxies.Count -ne 2 -or $route.negotiatedGroup -ne 'X25519MLKEM768' -or
        $route.pqc.status -ne 'discovered' -or $null -ne $report.score -or
        $route.evidence[0].state -ne 'negotiated' -or $route.meshRoute.mutualTLS -ne $true) {
        throw "Expected two proxies and X25519MLKEM768 mTLS. Group reported $($route.negotiatedGroup)."
    }
    Write-Host "PASS $Mesh - $($route.target) $($route.negotiatedGroup)"
} finally {
    if ($created) { Invoke-MeshKubectl delete namespace $ns --wait=false }
}
