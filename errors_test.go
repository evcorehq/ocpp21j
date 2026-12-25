//go:build !functional && !integration

package ocpp21j_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/evcorehq/ocpp21j"
)

// noMessageType is the MessageType of an error with no message.
const noMessageType = 0

func TestValidationError_Error(t *testing.T) {
	t.Parallel()

	err := &ocpp21j.ValidationError{
		Field:   "MessageId",
		Value:   "secret",
		Rule:    "Unique message ID, maximum length of 36 characters.",
		Section: "4.1.4",
		Err:     ocpp21j.ErrInvalidMessage,

		MessageType: noMessageType,
		MessageId:   nil,
	}

	want := "MessageId: invalid OCPP-J message (6 bytes): unique message " +
		"ID, maximum length of 36 characters (OCPP-J 2.1 section 4.1.4)"
	if err.Error() != want {
		t.Fatalf(errFmtGotWantQ, err.Error(), want)
	}
}

func TestValidationError_Error_capitalWord(t *testing.T) {
	t.Parallel()

	err := &ocpp21j.ValidationError{
		Field:   "",
		Value:   "x",
		Rule:    "MUST be valid.",
		Section: "",
		Err:     ocpp21j.ErrInvalidMessage,

		MessageType: noMessageType,
		MessageId:   nil,
	}

	want := "invalid OCPP-J message (1 byte): MUST be valid"
	if err.Error() != want {
		t.Fatalf(errFmtGotWantQ, err.Error(), want)
	}
}

func TestValidationError_Error_empty(t *testing.T) {
	t.Parallel()

	err := &ocpp21j.ValidationError{
		Field: "", Value: "", Rule: "", Section: "", Err: nil,

		MessageType: noMessageType,
		MessageId:   nil,
	}

	if want := " (0 bytes)"; err.Error() != want {
		t.Fatalf(errFmtGotWantQ, err.Error(), want)
	}
}

func TestValidationError_Error_oneLetterWord(t *testing.T) {
	t.Parallel()

	err := &ocpp21j.ValidationError{
		Field: "", Value: "", Rule: "A rule.", Section: "", Err: nil,

		MessageType: noMessageType,
		MessageId:   nil,
	}

	if want := " (0 bytes): a rule"; err.Error() != want {
		t.Fatalf(errFmtGotWantQ, err.Error(), want)
	}
}

func TestValidationError_Unwrap(t *testing.T) {
	t.Parallel()

	err := &ocpp21j.ValidationError{
		Field: "", Value: "", Rule: "", Section: "",
		Err: ocpp21j.ErrUnsupportedMessageType,

		MessageType: noMessageType,
		MessageId:   nil,
	}

	if !errors.Is(err, ocpp21j.ErrUnsupportedMessageType) {
		t.Fatal("errors.Is must find the sentinel error")
	}
}

func TestValidationError_Error_doesNotPrintValue(t *testing.T) {
	t.Parallel()

	_, err := ocpp21j.ParseErrorCode("RFID-SECRET-TOKEN")
	if err == nil {
		t.Fatal(errNoError)
	}

	if got := err.Error(); strings.Contains(got, "RFID-SECRET-TOKEN") {
		t.Fatalf("Error() must not print the value: %q", got)
	}
}
