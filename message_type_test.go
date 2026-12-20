//go:build !functional && !integration

package ocpp21j_test

import (
	"testing"

	"github.com/evcorehq/ocpp21j"
)

const (
	// Message Type Numbers of Table 3.
	callNumber            = 2
	callResultNumber      = 3
	callErrorNumber       = 4
	callResultErrorNumber = 5
	sendNumber            = 6
	// unknownNumber is not a Message Type Number.
	unknownNumber = 7
)

func TestMessageType_numbers(t *testing.T) {
	t.Parallel()

	if ocpp21j.MessageTypeCall != callNumber ||
		ocpp21j.MessageTypeCallResult != callResultNumber ||
		ocpp21j.MessageTypeCallError != callErrorNumber ||
		ocpp21j.MessageTypeCallResultError != callResultErrorNumber ||
		ocpp21j.MessageTypeSend != sendNumber {
		t.Fatal("MessageType values must be 2 to 6 (Table 3)")
	}
}

func TestMessageType_IsValid(t *testing.T) {
	t.Parallel()

	for _, messageType := range []ocpp21j.MessageType{
		ocpp21j.MessageTypeCall,
		ocpp21j.MessageTypeCallResult,
		ocpp21j.MessageTypeCallError,
		ocpp21j.MessageTypeCallResultError,
		ocpp21j.MessageTypeSend,
	} {
		if !messageType.IsValid() {
			t.Errorf("%v: IsValid() = false", messageType)
		}
	}
}

func TestMessageType_IsValid_unknown(t *testing.T) {
	t.Parallel()

	if ocpp21j.MessageType(unknownNumber).IsValid() {
		t.Fatal("7 must not be valid")
	}
}

func TestMessageType_String(t *testing.T) {
	t.Parallel()

	want := map[ocpp21j.MessageType]string{
		ocpp21j.MessageTypeCall:            "CALL",
		ocpp21j.MessageTypeCallResult:      "CALLRESULT",
		ocpp21j.MessageTypeCallError:       "CALLERROR",
		ocpp21j.MessageTypeCallResultError: "CALLRESULTERROR",
		ocpp21j.MessageTypeSend:            "SEND",
		ocpp21j.MessageType(unknownNumber): "MessageType(7)",
	}

	for messageType, text := range want {
		if messageType.String() != text {
			t.Errorf(errFmtGotWantQ, messageType.String(), text)
		}
	}
}
