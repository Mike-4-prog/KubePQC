#requires -Version 7.4
using namespace System.Security.Cryptography
using namespace System.Security.Cryptography.X509Certificates

# Integration lab only. See test/integration/minikube/tutorial.md.
[CmdletBinding()]
param(
    [ValidateSet('Deploy', 'Remediate', 'Cleanup', 'Run')]
    [string]$Action = 'Run',
    [ValidatePattern('^kubepqc-tutorial(-[a-z0-9]{1,16})?$')]
    [string]$Namespace = 'kubepqc-tutorial',
    [switch]$Build,
    [switch]$AuditPolicy
)
$ErrorActionPreference = 'Stop'
$root = Resolve-Path "$PSScriptRoot/../../.."
$services = [ordered]@{
    legacy = @('--classical-only')
    transition = @()
    strict = @('--hybrid-required')
}
if ($Action -eq 'Run' -and !$PSBoundParameters.ContainsKey('Namespace')) {
    $Namespace += '-' + [guid]::NewGuid().ToString('N').Substring(0, 8)
}

function Assert-Minikube {
    $context = kubectl config current-context
    if ($LASTEXITCODE -ne 0 -or $context -cne 'minikube') {
        throw 'Refusing to continue. Only the minikube context is supported.'
    }
}

function Invoke-LabKubectl {
    Assert-Minikube
    kubectl --context=minikube --namespace=$Namespace @args
    if ($LASTEXITCODE -ne 0) { throw "kubectl $($args[0]) failed in $Namespace." }
}

function New-LabResource([hashtable]$Manifest) {
    Assert-Minikube
    # Create only. Do not copy the TLS key into last-applied annotations or diagnostics.
    $json = ConvertTo-Json $Manifest -Depth 20 -Compress
    if ($Manifest.kind -eq 'Secret') {
        $json | kubectl --context=minikube --namespace=$Namespace create -f - 2>$null | Out-Null
    } else {
        $json | kubectl --context=minikube --namespace=$Namespace create -f - | Out-Null
    }
    if ($LASTEXITCODE -ne 0) { throw "Could not create $($Manifest.kind) $($Manifest.metadata.name)." }
}

function Build-LabImages {
    Assert-Minikube
    docker build --target demo -t kubepqc:tutorial-demo "$root"
    if ($LASTEXITCODE -ne 0) { throw 'Demo build failed.' }
    docker build -t kubepqc:tutorial-scanner "$root"
    if ($LASTEXITCODE -ne 0) { throw 'Scanner build failed.' }
    foreach ($image in 'kubepqc:tutorial-demo', 'kubepqc:tutorial-scanner') {
        Assert-Minikube
        # minikube image load takes --profile instead of --context.
        minikube --profile=minikube image load --daemon $image
        if ($LASTEXITCODE -ne 0) { throw "Could not load $image into minikube." }
    }
}

function New-LabCertificate {
    # A disposable issuer and a shared SAN leaf for these three fixtures only.
    $issuerKey = [ECDsa]::Create([ECCurve+NamedCurves]::nistP256)
    $key = [ECDsa]::Create([ECCurve+NamedCurves]::nistP256)
    try {
        $now = [DateTimeOffset]::UtcNow
        $request = [CertificateRequest]::new('CN=Tutorial CA', $issuerKey, [HashAlgorithmName]::SHA256)
        $request.CertificateExtensions.Add([X509BasicConstraintsExtension]::new($true, $true, 0, $true))
        $issuer = $request.CreateSelfSigned($now.AddMinutes(-5), $now.AddDays(2))
        $request = [CertificateRequest]::new('CN=Tutorial server', $key, [HashAlgorithmName]::SHA256)
        $san = [SubjectAlternativeNameBuilder]::new()
        foreach ($name in $services.Keys) { $san.AddDnsName("$name.$Namespace.svc.cluster.local") }
        $request.CertificateExtensions.Add($san.Build())
        $leaf = $request.Create($issuer, $now.AddMinutes(-5), $now.AddDays(1), [RandomNumberGenerator]::GetBytes(16))
        New-LabResource @{
            apiVersion = 'v1'; kind = 'Secret'; metadata = @{name = 'tutorial-tls'}
            type = 'kubernetes.io/tls'
            stringData = @{'tls.crt' = $leaf.ExportCertificatePem(); 'tls.key' = $key.ExportPkcs8PrivateKeyPem()}
        }
        return $issuer.ExportCertificatePem()
    } finally {
        if ($leaf) { $leaf.Dispose() }
        if ($issuer) { $issuer.Dispose() }
        $key.Dispose()
        $issuerKey.Dispose()
    }
}

function New-LabService([string]$Name) {
    $labels = @{app = $Name}
    $server = @{
        name = 'server'; image = 'kubepqc:tutorial-demo'; imagePullPolicy = 'Never'
        args = $services[$Name]
        ports = @(@{name = 'https'; containerPort = 8443})
        readinessProbe = @{tcpSocket = @{port = 'https'}; periodSeconds = 2}
        resources = @{requests = @{cpu = '10m'; memory = '16Mi'}; limits = @{cpu = '200m'; memory = '64Mi'}}
        volumeMounts = @(@{name = 'tls'; mountPath = '/etc/tls'; readOnly = $true})
        securityContext = @{
            runAsNonRoot = $true; readOnlyRootFilesystem = $true; allowPrivilegeEscalation = $false
            capabilities = @{drop = @('ALL')}
        }
    }
    New-LabResource @{
        apiVersion = 'apps/v1'; kind = 'Deployment'; metadata = @{name = $Name}
        spec = @{
            replicas = 1; selector = @{matchLabels = $labels}
            template = @{
                metadata = @{labels = $labels}
                spec = @{
                    automountServiceAccountToken = $false; enableServiceLinks = $false
                    securityContext = @{seccompProfile = @{type = 'RuntimeDefault'}}
                    containers = @($server)
                    volumes = @(@{name = 'tls'; secret = @{secretName = 'tutorial-tls'}})
                }
            }
        }
    }
    New-LabResource @{
        apiVersion = 'v1'; kind = 'Service'; metadata = @{name = $Name}
        spec = @{selector = $labels; ports = @(@{name = 'https'; port = 443; targetPort = 'https'})}
    }
}

function Install-LabScanner([string]$Issuer) {
    if ($AuditPolicy) {
        New-LabResource @{
            apiVersion = 'security.kubepqc.io/v1alpha1'; kind = 'PQCTransportPolicy'
            metadata = @{name = 'strict'}; spec = @{
                requireHybridMLKEM = $true; rejectClassicalTLS13Fallback = $true; rejectTLS12Fallback = $true
            }
        }
    }
    $values = @{
        fullnameOverride = 'lab-dashboard'
        image = @{repository = 'kubepqc'; tag = 'tutorial-scanner'; pullPolicy = 'Never'}
        scanner = @{scanInterval = '5s'; trustedCABundle = $Issuer; includeSecrets = $false}
        rbac = @{clusterWide = $false; updatePolicyStatus = [bool]$AuditPolicy}
    }
    Assert-Minikube
    $values | ConvertTo-Json | helm install lab "$root/charts/kubepqc" --kube-context=minikube --namespace=$Namespace --skip-crds --wait --timeout 2m -f -
    if ($LASTEXITCODE -ne 0) { throw 'Helm installation failed.' }
}

function Wait-LabReport([bool]$Remediated, [bool]$CheckPolicy) {
    $path = "/api/v1/namespaces/$Namespace/services/http:lab-dashboard:http/proxy/api/report"
    $deadline = [DateTime]::UtcNow.AddSeconds(90)
    do {
        $report = Invoke-LabKubectl get --raw=$path | ConvertFrom-Json
        $valid = !$report.scan.issues -and !$report.scan.canceled -and
            $report.readiness.eligiblePaths -eq 3 -and $report.readiness.assessedPaths -eq 3
        $rows = foreach ($name in $services.Keys) {
            $matching = @($report.findings | Where-Object source -eq "service/$Namespace/$name")
            $f = $matching[0]
            $legacy = !$Remediated -and $name -eq 'legacy'
            $strict = $Remediated -or $name -eq 'strict'
            $expected = if ($strict) { 'Hybrid-Required' } elseif ($legacy) { 'Quantum-Vulnerable' } else { 'Hybrid-Ready' }
            $group = if ($legacy) { 'X25519' } else { 'X25519MLKEM768' }
            if ($matching.Count -ne 1 -or $f.classification -ne $expected -or $f.negotiatedGroup -ne $group -or
                $f.tlsVersion -ne 'TLS 1.3' -or $f.hybridKexRequired -ne $strict -or
                (!$legacy -and $f.hybridProbeGroup -ne 'X25519MLKEM768') -or
                $f.hybridKexSupported -ne (!$legacy) -or $f.classicalKexFallback -ne (!$strict) -or
                $f.tls12Fallback -ne $legacy -or $f.certTrusted -ne $true) {
                $valid = $false
            }
            [pscustomobject]@{
                Service = $name; Classification = $f.classification; Group = $f.negotiatedGroup
                Hybrid = $f.hybridKexSupported; Classical = $f.classicalKexFallback
                TLS12 = $f.tls12Fallback; Trusted = $f.certTrusted
            }
        }
        if ($CheckPolicy) {
            $policy = Invoke-LabKubectl get pqctransportpolicy strict -o json | ConvertFrom-Json
            $phase = if ($Remediated) { 'Compliant' } else { 'NonCompliant' }
            $valid = $valid -and $policy.status.phase -eq $phase -and $policy.status.checkedTargets -eq 3 -and
                $policy.status.observedGeneration -eq $policy.metadata.generation
        }
        if ($valid) { break }
        Start-Sleep -Seconds 3
    } while ([DateTime]::UtcNow -lt $deadline)
    $rows | Format-Table | Out-Host
    if ($CheckPolicy) { Write-Host "PQCTransportPolicy strict = $($policy.status.phase)" }
    if (!$valid) { throw 'The scan did not confirm the expected profiles. Inspect /api/report and scan.issues.' }
    Write-Host "Hybrid KEX readiness $($report.score)/100. All three Service paths assessed."
}

function Get-LabNamespace {
    $ns = Invoke-LabKubectl get namespace $Namespace -o json | ConvertFrom-Json
    if ($ns.metadata.labels.'security.kubepqc.io/tutorial' -cne 'v1') {
        throw "Refusing to change $Namespace. The tutorial ownership label is missing."
    }
    return $ns
}

function Remove-LabNamespace {
    $null = Get-LabNamespace
    Invoke-LabKubectl delete namespace $Namespace --timeout=2m
}

function Set-LabStrict {
    $ns = Get-LabNamespace
    $auditEnabled = $ns.metadata.labels.'security.kubepqc.io/tutorial-audit' -eq 'true'
    $patch = '{"spec":{"template":{"spec":{"containers":[{"name":"server","args":["--hybrid-required"]}]}}}}'
    foreach ($name in 'legacy', 'transition') {
        Invoke-LabKubectl patch "deployment/$name" --type=strategic --patch=$patch
        Invoke-LabKubectl rollout status "deployment/$name" --timeout=2m
    }
    Wait-LabReport $true $auditEnabled
}

Write-Host "Minikube tutorial namespace $Namespace"
if ($Action -eq 'Cleanup') { Remove-LabNamespace; return }
if ($Action -eq 'Remediate') { Set-LabStrict; return }
if ($Build) { Build-LabImages }
if ($AuditPolicy) {
    Invoke-LabKubectl get crd pqctransportpolicies.security.kubepqc.io -o name
}
$created = $false
try {
    New-LabResource @{
        apiVersion = 'v1'; kind = 'Namespace'
        metadata = @{name = $Namespace; labels = @{
            'security.kubepqc.io/tutorial' = 'v1'
            'security.kubepqc.io/tutorial-audit' = ([bool]$AuditPolicy).ToString().ToLowerInvariant()
        }}
    }
    $created = $true
    $ca = New-LabCertificate
    foreach ($name in $services.Keys) { New-LabService $name }
    foreach ($name in $services.Keys) { Invoke-LabKubectl rollout status "deployment/$name" --timeout=2m }
    Install-LabScanner $ca
    Wait-LabReport $false $AuditPolicy
    if ($Action -eq 'Run') { Set-LabStrict }
} finally {
    if ($created -and $Action -eq 'Run') { Remove-LabNamespace }
}
