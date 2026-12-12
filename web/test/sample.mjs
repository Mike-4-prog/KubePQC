// Synthetic inventory for the development preview and frontend tests only.
const generatedAt = '2026-12-12T13:32:18Z'
const rows = [
  ['payments-api', 'payments', 'service', 'ml-kem', 'validated'],
  ['gateway-tls', 'ingress-nginx', 'secret', 'ml-dsa', 'discovered'],
  ['audit-signing', 'security', 'secret', 'slh-dsa', 'validated'],
  ['checkout', 'commerce', 'ingress', 'ml-kem', 'discovered'],
  ['ledger-store', 'payments', 'service', '', 'not-observed'],
  ['identity-tls', 'security', 'secret', 'ml-dsa', 'validated'],
  ['catalog-api', 'commerce', 'service', 'ml-kem', 'validated'],
  ['alerts', 'monitoring', 'service', '', 'unknown'],
  ['orders-api', 'commerce', 'service', 'ml-kem', 'validated'],
  ['telemetry', 'monitoring', 'service', 'ml-kem', 'discovered'],
  ['internal-ca', 'security', 'secret', 'ml-dsa', 'validated'],
  ['auth-service', 'security', 'service', 'ml-kem', 'validated'],
  ['metrics', 'monitoring', 'ingress', 'ml-kem', 'discovered'],
  ['cert-issuer', 'cert-manager', 'secret', 'ml-dsa', 'discovered'],
  ['cert-approver', 'cert-manager', 'service', 'ml-kem', 'validated'],
  ['webhook', 'ingress-nginx', 'service', 'ml-kem', 'validated'],
  ['checkout-tls', 'commerce', 'secret', 'ml-dsa', 'invalid'],
  ['payment-receipts', 'payments', 'secret', 'slh-dsa', 'discovered'],
  ['monitor-tls', 'monitoring', 'secret', 'ml-dsa', 'validated'],
  ['invoice-api', 'payments', 'service', 'ml-kem', 'validated'],
  ['orders-tls', 'commerce', 'secret', 'ml-dsa', 'discovered'],
  ['cert-verifier', 'cert-manager', 'secret', 'slh-dsa', 'validated'],
  ['reports', 'monitoring', 'service', 'ml-kem', 'validated'],
  ['refunds-api', 'payments', 'service', 'ml-kem', 'validated']
]
const findings = rows.map(([name,namespace,kind,family,status]) => {
  const valid = status === 'validated'
  const algorithm = {'ml-kem':'X25519MLKEM768','ml-dsa':'ML-DSA-65','slh-dsa':'SLH-DSA-SHA2-128s'}[family]
  const secret = kind === 'secret'
  const ref = [kind,namespace,name].join('/')
  const tls = status !== 'unknown'
  const source = secret ? 'tls-secret' : ref
  const actions = valid ? (secret ? ['Validate the served chain and hostname at the consuming TLS endpoint'] : []) : [secret ? 'Check the certificate issuer and verify the signature.' : 'Review the TLS configuration and repeat the scan.']
  const checks = family ? [{ family, algorithm, status, location: secret ? 'leaf' : 'transport',
    method: secret ? 'certificate-signature' : valid ? 'negotiated' : 'forced-handshake' }] : []
  const resource = {kind,name,namespace}
  return {
    resource, source, target: secret ? ref : name + '.' + namespace + '.svc:443',
    classification: secret || !tls ? 'Unknown' : valid ? 'Hybrid-Required' : family ? 'Hybrid-Ready' : 'Quantum-Vulnerable',
    pqc: { status, actions, checks, moduleValidation:'unknown' },
    evidence: [{asset:resource, source, state:secret ? 'inventory-only' : tls ? 'negotiated' : 'unknown', observedAt:generatedAt}],
    ...secret ? { certificateSignatureAlgorithm:algorithm, certificateSignatureVerification:{status: valid ? 'verified' : status === 'invalid' ? 'invalid' : 'not-attempted'} }
      : tls ? { tlsVersion:'TLS 1.3', negotiatedGroup:valid ? algorithm : 'X25519', hybridKexSupported:!!family,
        hybridKexRequired:valid, hybridProbeGroup:algorithm, classicalKexFallback:!valid, tls12Fallback:false, certTrusted:true,
        certificateSignatureAlgorithm:'ECDSA-SHA256', certificatePublicKeyAlgorithm:'ECDSA' }
        : {errorCategory:'timeout'}
  }
})
export const report = {
  generatedAt, findings, schemaVersion:'v1alpha1', evidenceVersion:'v1alpha1', assessmentVersion:'tls-pki/v2', score:86,
  scope:{ namespace:'', includeSecrets:true, includePodEndpoints:false, kubernetes:true },
  namespaceReadiness: {
    'payments':card(75,4,4,3), 'ingress-nginx':card(100,1,1,1), 'security':card(100,1,1,1),
    'monitoring':card(83,4,3,1), 'commerce':card(91,3,3,2), 'cert-manager':card(100,1,1,1)
  },
  readiness:{ eligiblePaths:14, assessedPaths:13, unassessedPaths:1, hybridRequiredPaths:9,
    hybridAvailablePaths:3, hybridNotObservedPaths:1, coveragePercent:92 },
  scan:{scheduled:14, completed:14, canceled:0, deduped:0}
}
function card(score,eligiblePaths,assessedPaths,hybridRequiredPaths) {
  return { score, readiness:{eligiblePaths,assessedPaths,hybridRequiredPaths,unassessedPaths:eligiblePaths-assessedPaths} }
}
