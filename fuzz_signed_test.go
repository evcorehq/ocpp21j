//go:build !functional && !integration

package ocpp21j_test

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/evcorehq/ocpp21j"
)

// signedSeeds returns <SignedPayload> values for FuzzExtractSigned.
func signedSeeds() []string {
	return []string{
		`{"protected":"eyJhbGciOiJFUzI1NiIsIk9DUFBBY3Rpb24iOiJIZWFydGJlYXQi` +
			`LCJPQ1BQTWVzc2FnZVR5cGVkSWQiOjJ9","payload":"e30",` +
			`"signature":"c2ln"}`,
		`{"protected":"e30","payload":"e30","signature":""}`,
		`{"signatures":[]}`,
		`{}`,
		nullSeed,
		`[]`,
	}
}

// FuzzExtractSigned reads random Payloads of a signed Heartbeat CALL.
// ExtractSigned either returns a *ValidationError that wraps
// ErrInvalidMessage, or a Heartbeat CALL with the same MessageId.
func FuzzExtractSigned(f *testing.F) {
	for _, seed := range signedSeeds() {
		f.Add([]byte(seed))
	}

	messageId, err := ocpp21j.NewMessageId("1")
	if err != nil {
		f.Fatal(err)
	}

	f.Fuzz(func(t *testing.T, payload []byte) {
		checkExtract(t, messageId, payload)
	})
}

// checkExtract checks ExtractSigned with a signed Heartbeat CALL that has
// payload as its Payload.
func checkExtract(t *testing.T, messageId ocpp21j.MessageId, payload []byte) {
	t.Helper()

	call, err := ocpp21j.NewCall(
		messageId, "Heartbeat-Signed", json.RawMessage(payload),
	)
	if err != nil {
		return
	}

	normal, _, err := ocpp21j.ExtractSigned(call)
	if err != nil {
		if !errors.Is(err, ocpp21j.ErrInvalidMessage) {
			t.Fatalf("%v does not wrap ErrInvalidMessage", err)
		}

		return
	}

	normalCall, isCall := normal.(ocpp21j.Call)
	if !isCall || normalCall.Action() != ocpp21j.ActionHeartbeat ||
		normalCall.MessageId() != messageId {
		t.Fatalf("got %v", normal)
	}
}
