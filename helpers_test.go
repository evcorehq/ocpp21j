//go:build !functional && !integration

package ocpp21j_test

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/evcorehq/ocpp21j"
)

const (
	// sampleId is the MessageId of the BootNotification example of 4.2.1.
	sampleId = "19223201"
	// emptyObject is the Payload or ErrorDetails with no content.
	emptyObject = `{}`
	// bootPayload is the Payload of the example of section 4.2.1.
	bootPayload = `{"reason":"PowerUp","chargingStation":` +
		`{"model":"SingleSocketCharger","vendorName":"VendorX"}}`
	// errFmtUnexpected is the message for an unexpected error.
	errFmtUnexpected = "unexpected error: %v"
	// errFmtGotWant is the message for a value that differs.
	errFmtGotWant = "got %v, want %v"
	// errFmtGotWantQ is the message for a text that differs.
	errFmtGotWantQ = "got %q, want %q"
	// Fields and sections that the tests expect in a *ValidationError.
	fieldMessage   = "message"
	fieldMessageId = "MessageId"
	fieldErrorCode = "ErrorCode"
	section415     = "4.1.5"
	section421     = "4.2.1"
	section423     = "4.2.3"
	section414     = "4.1.4"
	// firstByte is the index of the first byte of a JSON text.
	firstByte = 0
	// errNoError is the message for a missing error.
	errNoError = "expected an error, got nil"
)

// mustMessageId returns the MessageId of value or fails the test.
func mustMessageId(t *testing.T, value string) ocpp21j.MessageId {
	t.Helper()

	messageId, err := ocpp21j.NewMessageId(value)
	if err != nil {
		t.Fatalf(errFmtUnexpected, err)
	}

	return messageId
}

// mustMarshal returns message as JSON or fails the test.
func mustMarshal(t *testing.T, message any) string {
	t.Helper()

	data, err := json.Marshal(message)
	if err != nil {
		t.Fatalf(errFmtUnexpected, err)
	}

	return string(data)
}

// validationError returns the first *ValidationError in err, or fails the
// test.
func validationError(t *testing.T, err error) *ocpp21j.ValidationError {
	t.Helper()

	validationErr, found := errors.AsType[*ocpp21j.ValidationError](err)
	if !found {
		t.Fatalf("expected a *ValidationError, got %v", err)
	}

	return validationErr
}

// checkFieldSection fails the test unless err is a *ValidationError for
// field and section that wraps ErrInvalidMessage.
func checkFieldSection(t *testing.T, err error, field, section string) {
	t.Helper()

	if !errors.Is(err, ocpp21j.ErrInvalidMessage) {
		t.Fatalf("expected ErrInvalidMessage, got %v", err)
	}

	validationErr := validationError(t, err)
	if validationErr.Field != field || validationErr.Section != section {
		t.Fatalf(
			"got field %q section %q, want %q %q",
			validationErr.Field, validationErr.Section, field, section,
		)
	}
}
