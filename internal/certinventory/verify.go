package certinventory

import (
	"crypto"
	"encoding/asn1"
	"fmt"

	"github.com/cloudflare/circl/sign/slhdsa"
	"github.com/cloudflare/circl/xof"
)

// VerifyMLDSA uses the RFC 9881 pure signature profile with an empty context.
// The verifier and public key decoder must use the exact same parameter set.
func VerifyMLDSA(oid asn1.ObjectIdentifier, publicKey, message, signature []byte) Verification {
	scheme := mlDSA[oid.String()]
	if scheme == nil {
		return Verification{Status: VerificationUnsupported, Detail: "not an ML-DSA algorithm identifier"}
	}
	if len(publicKey) != scheme.PublicKeySize() || len(signature) != scheme.SignatureSize() {
		return Verification{Status: VerificationInvalid, Detail: "ML-DSA key or signature has an invalid length"}
	}
	key, err := scheme.UnmarshalBinaryPublicKey(publicKey)
	if err != nil || !scheme.Verify(key, message, signature, nil) {
		return Verification{Status: VerificationInvalid, Detail: "ML-DSA signature did not verify"}
	}
	return Verification{Status: VerificationVerified}
}

// VerifySLHDSA verifies an RFC 9909 signature with an empty context. Only the
// OID selects the mode. Never fall back to another prehash or pure mode.
func VerifySLHDSA(oid asn1.ObjectIdentifier, publicKey, message, signature []byte) Verification {
	profile, ok := slhDSA[oid.String()]
	if !ok {
		return Verification{Status: VerificationUnsupported, Detail: "not an SLH-DSA algorithm identifier"}
	}
	scheme := profile.id.Scheme()
	if len(publicKey) != scheme.PublicKeySize() || len(signature) != scheme.SignatureSize() {
		return Verification{Status: VerificationInvalid, Detail: "SLH-DSA key or signature has an invalid length"}
	}
	key := slhdsa.PublicKey{ID: profile.id}
	if err := key.UnmarshalBinary(publicKey); err != nil {
		return Verification{Status: VerificationInvalid, Detail: "invalid SLH-DSA public key"}
	}
	msg, err := profile.message(message)
	if err != nil {
		return Verification{Status: VerificationUnsupported, Detail: "unavailable SLH-DSA prehash"}
	}
	if !slhdsa.Verify(&key, msg, signature, nil) {
		return Verification{Status: VerificationInvalid, Detail: "SLH-DSA signature did not verify"}
	}
	return Verification{Status: VerificationVerified}
}

func (p slhProfile) message(raw []byte) (*slhdsa.Message, error) {
	var h *slhdsa.PreHash
	var err error
	switch p.prehash {
	case "":
		return slhdsa.NewMessage(raw), nil
	case "SHA256":
		h, err = slhdsa.NewPreHashWithHash(crypto.SHA256)
	case "SHA512":
		h, err = slhdsa.NewPreHashWithHash(crypto.SHA512)
	case "SHAKE128":
		h, err = slhdsa.NewPreHashWithXof(xof.SHAKE128)
	case "SHAKE256":
		h, err = slhdsa.NewPreHashWithXof(xof.SHAKE256)
	default:
		return nil, fmt.Errorf("unknown SLH-DSA prehash")
	}
	if err != nil {
		return nil, err
	}
	if _, err = h.Write(raw); err != nil {
		return nil, err
	}
	return h.BuildMessage()
}
