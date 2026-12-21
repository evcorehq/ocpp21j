//go:build !functional && !integration

package ocpp21j_test

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"encoding/json"
	"fmt"

	"github.com/evcorehq/ocpp21j"
)

// Sign wraps a BootNotification in a signed CALL. The signed message has the
// Action "BootNotification-Signed" and a JWS as its Payload. ExtractSigned
// returns the normal message, and Signature.Verify checks the signature
// with the public key of the signer.
func ExampleSign() {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		fmt.Println(err)

		return
	}

	messageId, err := ocpp21j.NewMessageId("19223201")
	if err != nil {
		fmt.Println(err)

		return
	}

	call, err := ocpp21j.NewCall(
		messageId,
		ocpp21j.ActionBootNotification,
		json.RawMessage(`{"reason":"PowerUp","chargingStation":`+
			`{"model":"SingleSocketCharger","vendorName":"VendorX"}}`),
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	signed, err := ocpp21j.Sign(
		call, ocpp21j.SignatureAlgorithmES256, key, nil,
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	signedCall, isCall := signed.(ocpp21j.Call)
	if !isCall {
		return
	}

	fmt.Println(signedCall.Action(), signedCall.Action().IsSigned())

	normal, signature, err := ocpp21j.ExtractSigned(signed)
	if err != nil {
		fmt.Println(err)

		return
	}

	normalCall, isCall := normal.(ocpp21j.Call)
	if !isCall {
		return
	}

	fmt.Println(normalCall.Action(), string(normalCall.Payload()))
	fmt.Println(signature.Algorithm(), signature.Verify(&key.PublicKey))

	// Output:
	// BootNotification-Signed true
	// BootNotification {"reason":"PowerUp","chargingStation":{"model":"SingleSocketCharger","vendorName":"VendorX"}}
	// ES256 <nil>
}
