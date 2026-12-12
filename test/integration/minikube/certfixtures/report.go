package main

import (
	"bytes"
	"encoding/json"
	"fmt"

	"github.com/jasperjumelet/kubepqc/internal/evidence"
)

type result struct {
	Key, Signature, Verification, Posture, Status string
}

var expectations = map[string]result{
	"classical-chain":   {"ecdsa", "ecdsa", "not-attempted", "classical", "not-observed"},
	"pqc-incomplete":    {"ml-dsa", "ml-dsa", "unsupported", "unknown-or-not-assessed", "discovered"},
	"ml-dsa":            {"ml-dsa", "ml-dsa", "verified", "unknown-or-not-assessed", "validated"},
	"slh-dsa":           {"slh-dsa", "slh-dsa", "verified", "unknown-or-not-assessed", "validated"},
	"ml-kem":            {"ml-kem", "ml-dsa", "verified", "unknown-or-not-assessed", "validated"},
	"mixed-chain":       {"ml-dsa", "ml-dsa", "verified", "hybrid-or-mixed", "validated"},
	"invalid-signature": {"ml-dsa", "ml-dsa", "invalid", "unknown-or-not-assessed", "invalid"},
}

// Assert the public JSON contract, including what the scanner must never claim
// after only reading a certificate from a Secret.
func verifyReport(raw []byte, namespace string) error {
	var report struct {
		Findings []struct {
			Resource                                               evidence.Asset
			CertificatePublicKeyFamily, CertificateSignatureFamily string
			CertificateSignatureVerification                       struct{ Status string }
			CertificateChainAssessment                             struct{ Posture, TrustValidation string }
			PQC                                                    struct {
				Status, ModuleValidation string
				Checks                   []struct{ Family, Status string }
				Actions                  []string
			}
		}
	}
	if bytes.Contains(raw, []byte("fixture-key-marker")) || bytes.Contains(raw, []byte("BEGIN CERTIFICATE")) {
		return fmt.Errorf("report contains raw fixture data")
	}
	if err := json.Unmarshal(raw, &report); err != nil {
		return err
	}
	seen := map[string]bool{}
	for _, f := range report.Findings {
		name := f.Resource.Name
		want, ok := expectations[name]
		if f.Resource.Kind != "secret" || !ok {
			continue
		}
		got := result{f.CertificatePublicKeyFamily, f.CertificateSignatureFamily, f.CertificateSignatureVerification.Status, f.CertificateChainAssessment.Posture, f.PQC.Status}
		if seen[name] || f.Resource.Namespace != namespace || got != want {
			return fmt.Errorf("unexpected or duplicated fixture %s: got %+v, want %+v", name, got, want)
		}
		seen[name] = true
		if f.CertificateChainAssessment.TrustValidation != "not-assessed" || f.PQC.ModuleValidation != "unknown" || len(f.PQC.Actions) == 0 {
			return fmt.Errorf("incorrect trust, module validation or missing next action for %s", name)
		}
		if name == "ml-kem" {
			discovered := false
			for _, check := range f.PQC.Checks {
				if check.Family == "ml-kem" {
					if check.Status != "discovered" {
						return fmt.Errorf("ML-KEM SPKI mistaken for live key exchange")
					}
					discovered = true
				}
			}
			if !discovered {
				return fmt.Errorf("missing ML-KEM public key observation")
			}
		}
	}
	if len(seen) != len(expectations) {
		return fmt.Errorf("found %d/%d fixture Secrets", len(seen), len(expectations))
	}
	return nil
}
