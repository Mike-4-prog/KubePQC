// Command certfixtures generates short-lived, public certificate chains for
// Minikube's inventory tests. No signing key leaves this process.
package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/asn1"
	"encoding/pem"
	"flag"
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"time"

	"github.com/cloudflare/circl/kem/mlkem/mlkem768"
	"github.com/cloudflare/circl/sign"
	"github.com/cloudflare/circl/sign/mldsa/mldsa65"
	"github.com/cloudflare/circl/sign/slhdsa"
)

func main() {
	outputDir := flag.String("output-dir", "", "temporary directory for public test fixtures")
	reportPath := flag.String("verify-report", "", "verify the scanner's fixture report")
	namespace := flag.String("namespace", "", "expected fixture namespace")
	flag.Parse()
	if *reportPath != "" && *namespace != "" {
		if err := verifyReport(must(os.ReadFile(*reportPath)), *namespace); err != nil {
			fail(err)
		}
		return
	}
	if *outputDir == "" {
		flag.Usage()
		os.Exit(2)
	}
	if err := os.MkdirAll(*outputDir, 0o700); err != nil {
		fail(err)
	}
	for name, chain := range fixtures() {
		var encoded []byte
		for _, raw := range chain {
			encoded = append(encoded, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: raw})...)
		}
		if err := os.WriteFile(filepath.Join(*outputDir, name+".crt"), encoded, 0o600); err != nil {
			fail(err)
		}
	}
}

func fixtures() map[string][][]byte {
	root := classical("classical root")
	classicalLeaf := classical("classical.fixture")
	mldsa := signer("ML-DSA issuer", 18, mldsa65.Scheme())
	leaf := signer("ml-dsa.fixture", 18, mldsa65.Scheme())
	slh := signer("slh-dsa.fixture", 21, slhdsa.SHA2_128f.Scheme())
	kemKey, _, err := mlkem768.GenerateKeyPair(rand.Reader)
	if err != nil {
		fail(err)
	}
	kem := identity{name: "ml-kem.fixture", public: spki(asn1.ObjectIdentifier{2, 16, 840, 1, 101, 3, 4, 4, 2}, must(kemKey.MarshalBinary()))}

	rootCert := issue(root, root, true)
	pqcRoot := issue(mldsa, mldsa, true)
	pqcLeaf := issue(leaf, mldsa, false)
	invalid := append([]byte(nil), pqcLeaf...)
	invalid[len(invalid)-1] ^= 1
	return map[string][][]byte{
		"classical-chain":   {issue(classicalLeaf, root, false), rootCert},
		"pqc-incomplete":    {pqcLeaf},
		"ml-dsa":            {pqcLeaf, pqcRoot},
		"slh-dsa":           {issue(slh, slh, false)},
		"ml-kem":            {issue(kem, mldsa, false), pqcRoot},
		"mixed-chain":       {pqcLeaf, issue(mldsa, root, true), rootCert},
		"invalid-signature": {invalid, pqcRoot},
	}
}

type identity struct {
	name      string
	public    publicKeyInfo
	signature pkix.AlgorithmIdentifier
	sign      func([]byte) []byte
}

type publicKeyInfo struct {
	Algorithm pkix.AlgorithmIdentifier
	Key       asn1.BitString
}

func spki(oid asn1.ObjectIdentifier, key []byte) publicKeyInfo {
	return publicKeyInfo{pkix.AlgorithmIdentifier{Algorithm: oid}, bitString(key)}
}

func classical(name string) identity {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		fail(err)
	}
	var public publicKeyInfo
	if _, err := asn1.Unmarshal(must(x509.MarshalPKIXPublicKey(&key.PublicKey)), &public); err != nil {
		fail(err)
	}
	return identity{
		name: name, public: public,
		signature: pkix.AlgorithmIdentifier{Algorithm: asn1.ObjectIdentifier{1, 2, 840, 10045, 4, 3, 2}},
		sign: func(raw []byte) []byte {
			digest := sha256.Sum256(raw)
			return must(ecdsa.SignASN1(rand.Reader, key, digest[:]))
		},
	}
}

func signer(name string, suffix int, scheme sign.Scheme) identity {
	pk, sk, err := scheme.GenerateKey()
	if err != nil {
		fail(err)
	}
	oid := asn1.ObjectIdentifier{2, 16, 840, 1, 101, 3, 4, 3, suffix}
	return identity{
		name: name, public: spki(oid, must(pk.MarshalBinary())),
		signature: pkix.AlgorithmIdentifier{Algorithm: oid},
		sign:      func(raw []byte) []byte { return scheme.Sign(sk, raw, nil) },
	}
}

// Encode X.509 directly so these fixtures work on Go versions without
// support for creating ML-DSA, SLH-DSA or ML-KEM certificates.
func issue(subject, issuer identity, ca bool) []byte {
	now := time.Now().UTC()
	serial, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))
	if err != nil {
		fail(err)
	}
	subjectID := sha256.Sum256(subject.public.Key.Bytes)
	issuerID := sha256.Sum256(issuer.public.Key.Bytes)
	extensions := []pkix.Extension{
		{Id: asn1.ObjectIdentifier{2, 5, 29, 14}, Value: must(asn1.Marshal(subjectID[:20]))},
		{Id: asn1.ObjectIdentifier{2, 5, 29, 35}, Value: must(asn1.Marshal(struct {
			ID []byte `asn1:"tag:0"`
		}{issuerID[:20]}))},
	}
	if ca {
		extensions = append(extensions, pkix.Extension{Id: asn1.ObjectIdentifier{2, 5, 29, 19}, Critical: true, Value: must(asn1.Marshal(struct{ CA bool }{true}))},
			pkix.Extension{Id: asn1.ObjectIdentifier{2, 5, 29, 15}, Critical: true, Value: must(asn1.Marshal(asn1.BitString{Bytes: []byte{0x04}, BitLength: 6}))})
	}
	tbs := must(asn1.Marshal(struct {
		Version      int `asn1:"explicit,tag:0"`
		SerialNumber *big.Int
		Signature    pkix.AlgorithmIdentifier
		Issuer       pkix.RDNSequence
		Validity     struct{ Start, End time.Time }
		Subject      pkix.RDNSequence
		PublicKey    publicKeyInfo
		Extensions   []pkix.Extension `asn1:"explicit,tag:3"`
	}{
		Version: 2, SerialNumber: serial, Signature: issuer.signature,
		Issuer:    pkix.Name{CommonName: issuer.name}.ToRDNSequence(),
		Validity:  struct{ Start, End time.Time }{now.Add(-time.Hour), now.Add(24 * time.Hour)},
		Subject:   pkix.Name{CommonName: subject.name}.ToRDNSequence(),
		PublicKey: subject.public, Extensions: extensions,
	}))
	return must(asn1.Marshal(struct {
		TBS       asn1.RawValue
		Algorithm pkix.AlgorithmIdentifier
		Signature asn1.BitString
	}{asn1.RawValue{FullBytes: tbs}, issuer.signature, bitString(issuer.sign(tbs))}))
}

func bitString(b []byte) asn1.BitString {
	return asn1.BitString{Bytes: b, BitLength: len(b) * 8}
}

func must(b []byte, err error) []byte {
	if err != nil {
		fail(err)
	}
	return b
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
