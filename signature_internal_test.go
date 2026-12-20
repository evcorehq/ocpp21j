//go:build !functional && !integration

package ocpp21j

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"encoding/base64"
	"testing"
)

// TestVerifyInput_rfc7515 checks the ES256 example of RFC 7515, Appendix
// A.3, so that the R and S form of the signature matches other JWS
// implementations.
func TestVerifyInput_rfc7515(t *testing.T) {
	t.Parallel()

	const (
		keyX = "f83OJ3D2xF1Bg8vub9tLe1gHMzV76e8Tus9uPHvRVEU"
		keyY = "x_FEzRu9m36HLN_tue659LNpXW6pCyStikYjKIWI5a0"
		// input is the JWS Signing Input of Appendix A.3.1.
		input = "eyJhbGciOiJFUzI1NiJ9." +
			"eyJpc3MiOiJqb2UiLA0KICJleHAiOjEzMDA4MTkzODAsDQogImh0dHA6Ly9leGFt" +
			"cGxlLmNvbS9pc19yb290Ijp0cnVlfQ"
		// signature is the JWS Signature of Appendix A.3.1.
		signature = "DtEhU3ljbEg8L38VWAfUAqOyKAM6-Xx-F4GawxaepmXFCgfTjDxw" +
			"5djxLa8ISlSApmWQxfKTUJqPP3-Kg6NU1Q"
	)

	// uncompressed starts the uncompressed form of a point (SEC 1, section
	// 2.3.3).
	const uncompressed = 4

	point := append([]byte{uncompressed}, mustDecode(t, keyX)...)

	key, err := ecdsa.ParseUncompressedPublicKey(
		elliptic.P256(), append(point, mustDecode(t, keyY)...),
	)
	if err != nil {
		t.Fatal(err)
	}

	if !verifyInput(
		SignatureAlgorithmES256, key, []byte(input), mustDecode(t, signature),
	) {
		t.Fatal("the signature of RFC 7515, Appendix A.3 does not validate")
	}
}

// mustDecode returns the base64url-decoded text, or fails the test.
func mustDecode(t *testing.T, text string) []byte {
	t.Helper()

	value, err := base64.RawURLEncoding.DecodeString(text)
	if err != nil {
		t.Fatal(err)
	}

	return value
}
