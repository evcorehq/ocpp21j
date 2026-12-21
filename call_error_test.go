//go:build !functional && !integration

package ocpp21j_test

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/evcorehq/ocpp21j"
)

const (
	// errataId is the MessageId of the CALLERROR example of section 4.2.3.
	errataId = "162376037"
	// errataDescription is the errorDescription of that example.
	errataDescription = "SetDisplayMessageRequest not supported"
	// errataWire is the CALLERROR example of section 4.2.3, compact.
	errataWire = `[4,"162376037","NotSupported",` +
		`"SetDisplayMessageRequest not supported",{}]`
	// twoErrors is the number of errors of a call with two wrong arguments.
	twoErrors = 2
)

// newErrataCallError returns the CALLERROR example of section 4.2.3.
func newErrataCallError(t *testing.T) ocpp21j.CallError {
	t.Helper()

	callError, err := ocpp21j.NewCallError(
		mustMessageId(t, errataId),
		ocpp21j.ErrorCodeNotSupported,
		errataDescription,
		json.RawMessage(emptyObject),
	)
	if err != nil {
		t.Fatalf(errFmtUnexpected, err)
	}

	return callError
}

func TestNewCallError_accessors(t *testing.T) {
	t.Parallel()

	callError := newErrataCallError(t)

	if callError.MessageType() != ocpp21j.MessageTypeCallError ||
		callError.MessageId().Value() != errataId ||
		callError.ErrorCode() != ocpp21j.ErrorCodeNotSupported ||
		callError.ErrorDescription() != errataDescription ||
		string(callError.ErrorDetails()) != emptyObject {
		t.Fatalf("unexpected CallError: %+v", callError)
	}
}

func TestNewCallError_marshal(t *testing.T) {
	t.Parallel()

	if got := mustMarshal(t, newErrataCallError(t)); got != errataWire {
		t.Fatalf(errFmtGotWantQ, got, errataWire)
	}
}

func TestNewCallError_emptyDescription(t *testing.T) {
	t.Parallel()

	// Table 7: "otherwise a clear empty string".
	_, err := ocpp21j.NewCallError(
		mustMessageId(t, errataId),
		ocpp21j.ErrorCodeGenericError,
		"",
		json.RawMessage(emptyObject),
	)
	if err != nil {
		t.Fatalf(errFmtUnexpected, err)
	}
}

func TestNewCallError_unknownErrorCode(t *testing.T) {
	t.Parallel()

	_, err := ocpp21j.NewCallError(
		mustMessageId(t, errataId), "MadeUpError", "",
		json.RawMessage(emptyObject),
	)
	checkFieldSection(t, err, fieldErrorCode, section423)
}

func TestNewCallError_invalidDetails(t *testing.T) {
	t.Parallel()

	_, err := ocpp21j.NewCallError(
		mustMessageId(t, errataId), ocpp21j.ErrorCodeGenericError, "",
		json.RawMessage(`{`),
	)
	checkFieldSection(t, err, "ErrorDetails", "4.1.2")
}

func TestNewCallError_reportsEveryError(t *testing.T) {
	t.Parallel()

	_, err := ocpp21j.NewCallError(
		mustMessageId(t, errataId), "MadeUpError", "", json.RawMessage(`{`),
	)

	joined, isJoined := err.(interface{ Unwrap() []error })
	if !isJoined || len(joined.Unwrap()) != twoErrors {
		t.Fatalf("expected two joined errors, got %v", err)
	}

	if !errors.Is(err, ocpp21j.ErrInvalidMessage) {
		t.Fatal("every error must wrap ErrInvalidMessage")
	}
}

func TestCallError_ErrorDetails_returnsCopy(t *testing.T) {
	t.Parallel()

	callError := newErrataCallError(t)
	callError.ErrorDetails()[firstByte] = '['

	if string(callError.ErrorDetails()) != emptyObject {
		t.Fatal("ErrorDetails must return a copy")
	}
}
