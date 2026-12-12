package assessment

import (
	"testing"

	"github.com/jasperjumelet/kubepqc/internal/certinventory"
)

func TestAssessCertificateChainPostures(t *testing.T) {
	pqc := certinventory.Algorithm{Family: "ml-dsa", Recognition: certinventory.Recognized, Status: certinventory.Unsupported}
	verified := certinventory.ChainEntry{Signature: pqc, SignatureVerification: certinventory.Verification{Status: certinventory.VerificationVerified}}
	classical := certinventory.Algorithm{Family: "rsa", Recognition: certinventory.Recognized, Status: certinventory.Classical}
	tests := []struct {
		name    string
		input   CertificateChainInput
		posture CertificateChainPosture
	}{
		{"classical leaf and intermediate", CertificateChainInput{Certificates: []certinventory.ChainEntry{{Signature: classical}, {Signature: classical}}, Complete: true, TrustAnchor: TrustAnchor{Configured: true}}, CertificateChainClassical},
		{"complete PQC chain", CertificateChainInput{Certificates: []certinventory.ChainEntry{verified, verified}, Complete: true, TrustAnchor: TrustAnchor{Configured: true}}, CertificateChainFullyPQC},
		{"unverified PQC signature", CertificateChainInput{Certificates: []certinventory.ChainEntry{verified, {Signature: pqc}}, Complete: true, TrustAnchor: TrustAnchor{Configured: true}}, CertificateChainUnknown},
		{"mixed PQC and classical chain", CertificateChainInput{Certificates: []certinventory.ChainEntry{{Signature: pqc}, {Signature: classical}}, Complete: true, TrustAnchor: TrustAnchor{Configured: true}}, CertificateChainMixed},
		{"incomplete PQC chain", CertificateChainInput{Certificates: []certinventory.ChainEntry{{Signature: pqc}}, Complete: false}, CertificateChainUnknown},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := AssessCertificateChain(test.input)
			if got.Posture != test.posture {
				t.Fatalf("posture = %q, want %q", got.Posture, test.posture)
			}
			if got.TrustValidation != TrustNotAssessed {
				t.Fatalf("trust validation = %q, want not assessed", got.TrustValidation)
			}
		})
	}
}

func TestValidatedPathStillRequiresPQCSignatures(t *testing.T) {
	sig := certinventory.Algorithm{Family: "ml-dsa", Recognition: certinventory.Recognized, Status: certinventory.PostQuantum}
	input := CertificateChainInput{Certificates: []certinventory.ChainEntry{{Signature: sig}}, Complete: true, TrustValidation: TrustValidated, TrustAnchor: TrustAnchor{Configured: true}}
	if got := AssessCertificateChain(input); got.Posture != CertificateChainFullyPQC {
		t.Fatalf("validated ML-DSA path: %v", got.Posture)
	}
	input.Certificates[0].Signature.Family = "ml-kem"
	if got := AssessCertificateChain(input); got.Posture != CertificateChainUnknown {
		t.Fatalf("ML-KEM is not a signature: %v", got.Posture)
	}
	input.Certificates[0].Signature = sig
	input.Certificates[0].SignatureVerification.Status = certinventory.VerificationInvalid
	if got := AssessCertificateChain(input); got.Posture != CertificateChainUnknown {
		t.Fatalf("conflicting verification result: %v", got.Posture)
	}
}
