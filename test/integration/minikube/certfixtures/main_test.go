package main

import (
	"crypto/x509"
	"testing"

	"github.com/jasperjumelet/kubepqc/internal/assessment"
	"github.com/jasperjumelet/kubepqc/internal/certinventory"
)

// These are offline checks. The cluster test is opt-in via validate.sh.
func TestCertificateFixtures(t *testing.T) {
	chains := fixtures()
	for name, want := range expectations {
		t.Run(name, func(t *testing.T) {
			chain := chains[name]
			m, err := certinventory.InspectChainDER(chain)
			if err != nil {
				t.Fatal(err)
			}
			a := assessment.AssessCertificateChain(assessment.CertificateChainInput{Certificates: m.Chain})
			if m.PublicKey.Family != want.Key || m.Signature.Family != want.Signature || string(m.SignatureVerification.Status) != want.Verification || string(a.Posture) != want.Posture || a.TrustValidation != assessment.TrustNotAssessed {
				t.Fatalf("unexpected inventory: %s %s %+v %+v", m.PublicKey.Name, m.Signature.Name, m.SignatureVerification, a)
			}
			// Check every supported link with the independent Go verifier.
			for i, raw := range chain {
				child, err := x509.ParseCertificate(raw)
				if err != nil {
					t.Fatal(err)
				}
				if child.SignatureAlgorithm == x509.UnknownSignatureAlgorithm || i+1 == len(chain) {
					continue
				}
				issuer, err := x509.ParseCertificate(chain[i+1])
				if err != nil {
					t.Fatal(err)
				}
				err = child.CheckSignatureFrom(issuer)
				if (err != nil) != (name == "invalid-signature" && i == 0) {
					t.Fatalf("issuer check for certificate %d: %v", i, err)
				}
			}
		})
	}
}
