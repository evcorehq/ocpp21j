package ocpp21j

import (
	"bytes"
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/asn1"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"strings"
)

// Sizes of RFC 7518 for the algorithms of section 7.3.
const (
	// minRSABits is the smallest RSA key: "A key of size 2048 bits or larger
	// MUST be used with these algorithms" (RFC 7518, section 3.3).
	minRSABits = 2048
	// es256Octets is the length of R and of S in an ES256 signature (RFC
	// 7518, section 3.4).
	es256Octets = 32
	// octetBits is the number of bits in an octet.
	octetBits = 8
	// positive is the result of big.Int.Sign for a positive number.
	positive = 1
	// rsaKeyRule is the key size rule of RFC 7518, section 3.3.
	rsaKeyRule = "A key of size 2048 bits or larger MUST be used with " +
		"these algorithms."
	// ecKeyRule is the curve of ES256 in RFC 7518, section 3.1.
	ecKeyRule = "ES256: ECDSA using P-256 and SHA-256"
)

// ErrInvalidSignature is the sentinel error for a signed message whose JWS
// Signature does not validate with the given key, or whose key does not fit
// its "alg" (sections 7.2 and 7.3). [Signature.Verify] returns it wrapped in
// a [*ValidationError]. Use [errors.Is] to check for it.
var ErrInvalidSignature = errors.New("invalid OCPP-J message signature")

// Signature is the digital signature of a signed message of section 7: the
// "alg" and "x5t#S256" Header Parameters of its JWS Protected Header, and
// the JWS Signature over the JWS Signing Input. [ExtractSigned] returns it
// next to the encapsulated message.
//
// Section 7.2 makes the check of the signature optional: the receiver "MAY
// perform additional actions that use the digital signature". Call
// [Signature.Verify] to check it.
//
// Spec: OCPP-J 2.1, sections 7.1 to 7.4.
type Signature struct {
	algorithm       SignatureAlgorithm
	certificateHash []byte
	signingInput    []byte
	value           []byte
}

// Algorithm returns the "alg" Header Parameter: one of the 3 values of
// section 7.3.
func (s Signature) Algorithm() SignatureAlgorithm {
	return s.algorithm
}

// CertificateHash returns the "x5t#S256" Header Parameter, decoded: the
// SHA-256 hash of the DER encoding of the signing certificate (section
// 7.4). It returns nil when the header has no "x5t#S256". Section 7.4
// leaves out how to find the certificate: "How stakeholders can look up the
// certificate based on the hash value is out of scope for this document."
func (s Signature) CertificateHash() []byte {
	return bytes.Clone(s.certificateHash)
}

// Verify checks the JWS Signature with key, the public key of the signer:
// an *ecdsa.PublicKey on P-256 for ES256, or an *rsa.PublicKey of 2048 bits
// or more for RS256 and RS384. It returns nil when the signature is valid.
// It returns a *ValidationError that wraps [ErrInvalidSignature] when key
// does not fit the algorithm or the signature does not validate (RFC 7515,
// section 5.2, step 8).
//
// The zero Signature has no algorithm, so Verify returns an error for it.
//
// Spec: OCPP-J 2.1, sections 7.2 and 7.3.
func (s Signature) Verify(key crypto.PublicKey) error {
	err := checkKey(s.algorithm, key, ErrInvalidSignature)
	if err != nil {
		return err
	}

	if !verifyInput(s.algorithm, key, s.signingInput, s.value) {
		return &ValidationError{
			Field:   fieldSignedPayload + "." + memberSignature,
			Value:   base64.RawURLEncoding.EncodeToString(s.value),
			Rule:    signatureRule,
			Section: section72,
			Err:     ErrInvalidSignature,

			MessageType: unknownMessageType,
			MessageId:   nil,
		}
	}

	return nil
}

// checkKey returns a *ValidationError that wraps sentinel when algorithm is
// not one of section 7.3, or when key does not fit it.
func checkKey(
	algorithm SignatureAlgorithm,
	key crypto.PublicKey,
	sentinel error,
) error {
	var rule string

	switch algorithm {
	case SignatureAlgorithmES256:
		if isP256(key) {
			return nil
		}

		rule = ecKeyRule
	case SignatureAlgorithmRS256, SignatureAlgorithmRS384:
		if isLargeRSA(key) {
			return nil
		}

		rule = rsaKeyRule
	default:
		rule = algorithmRule
	}

	keyErr := invalid(headerAlgorithm, algorithm.String(), rule, section73)
	keyErr.Err = sentinel

	return keyErr
}

// isP256 tells whether key is an EC key on the curve P-256, with a point.
// Package ecdsa panics for a key that has none.
func isP256(key crypto.PublicKey) bool {
	ecKey, isEC := key.(*ecdsa.PublicKey)

	return isEC && ecKey != nil && ecKey.Curve == elliptic.P256() &&
		ecKey.X != nil && ecKey.Y != nil //nolint:staticcheck // Bytes panics.
}

// isLargeRSA tells whether key is an RSA key of at least minRSABits.
func isLargeRSA(key crypto.PublicKey) bool {
	rsaKey, isRSA := key.(*rsa.PublicKey)

	return isRSA && rsaKey != nil && rsaKey.N != nil &&
		rsaKey.N.BitLen() >= minRSABits
}

// hashOf returns the hash function of algorithm, one of section 7.3.
func hashOf(algorithm SignatureAlgorithm) crypto.Hash {
	if algorithm == SignatureAlgorithmRS384 {
		return crypto.SHA384
	}

	return crypto.SHA256
}

// digest returns the hash of input with the hash function of algorithm.
func digest(algorithm SignatureAlgorithm, input []byte) []byte {
	if algorithm == SignatureAlgorithmRS384 {
		sum := sha512.Sum384(input)

		return sum[:]
	}

	sum := sha256.Sum256(input)

	return sum[:]
}

// signInput returns the JWS Signature of input with key. For ES256 it turns
// the ASN.1 signature of key.Sign into R and S, 32 octets each (RFC 7518,
// section 3.4).
func signInput(
	algorithm SignatureAlgorithm,
	key crypto.Signer,
	input []byte,
) ([]byte, error) {
	signature, err := key.Sign(
		rand.Reader, digest(algorithm, input), hashOf(algorithm),
	)
	if err != nil {
		return nil, fmt.Errorf("ocpp21j: sign: %w", err)
	}

	if algorithm != SignatureAlgorithmES256 {
		return signature, nil
	}

	var parts struct {
		R, S *big.Int
	}

	_, err = asn1.Unmarshal(signature, &parts)
	if err != nil {
		return nil, fmt.Errorf("ocpp21j: sign: %w", err)
	}

	if !fitsES256(parts.R) || !fitsES256(parts.S) {
		return nil, fmt.Errorf(
			"ocpp21j: sign: R or S of the signer: %w", ErrInvalidSignature,
		)
	}

	value := make([]byte, es256Octets+es256Octets)
	parts.R.FillBytes(value[:es256Octets])
	parts.S.FillBytes(value[es256Octets:])

	return value, nil
}

// fitsES256 reports whether number can be the R or S of ES256: positive and
// at most 32 octets.
func fitsES256(number *big.Int) bool {
	return number.Sign() == positive && number.BitLen() <= es256Octets*octetBits
}

// verifyInput reports whether signature is the JWS Signature of input with
// key, which fits algorithm.
func verifyInput(
	algorithm SignatureAlgorithm,
	key crypto.PublicKey,
	input, signature []byte,
) bool {
	hashed := digest(algorithm, input)

	if rsaKey, isRSA := key.(*rsa.PublicKey); isRSA {
		return rsa.VerifyPKCS1v15(
			rsaKey, hashOf(algorithm), hashed, signature,
		) == nil
	}

	ecKey, isEC := key.(*ecdsa.PublicKey)
	if !isEC || len(signature) != es256Octets+es256Octets {
		return false
	}

	r := new(big.Int).SetBytes(signature[:es256Octets])
	s := new(big.Int).SetBytes(signature[es256Octets:])

	return ecdsa.Verify(ecKey, hashed, r, s)
}

// readJWSMember returns the base64url-decoded value of the string member
// name of jws, with the text of the member.
func readJWSMember(
	jws map[string]json.RawMessage,
	name string,
) ([]byte, string, error) {
	field := fieldSignedPayload + "." + name

	raw, present := jws[name]
	if !present {
		return nil, "", invalid(field, "", signedPayloadRule, section71)
	}

	var text string

	// The value null is no string, but Unmarshal takes it for an empty one.
	err := json.Unmarshal(raw, &text)
	if err != nil || string(raw) == "null" {
		return nil, "", invalid(field, string(raw), signedPayloadRule,
			section71)
	}

	value, isValid := decodeBase64URL(text)
	if !isValid {
		return nil, "", invalid(field, text, signedPayloadRule, section71)
	}

	return value, text, nil
}

// decodeBase64URL returns the octets of text, in base64url without padding. It
// returns false for a text with a line break, which package base64 leaves out
// and RFC 7515, section 5.2, does not allow.
func decodeBase64URL(text string) ([]byte, bool) {
	value, err := base64.RawURLEncoding.DecodeString(text)

	return value, err == nil && !strings.ContainsAny(text, "\r\n")
}
