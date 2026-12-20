package ocpp21j_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/evcorehq/ocpp21j"
)

const (
	// resultErrorWire is a CALLRESULTERROR that answers the CALLRESULT of
	// the example of section 4.2.2.
	resultErrorWire = `[5,"19223201","FormatViolation","",{}]`
	// maxDescriptionLength is the maximum of the ErrorDescription, in
	// characters (Table 7: string[255]).
	maxDescriptionLength = 255
)

// newResultError returns the CALLRESULTERROR of resultErrorWire.
func newResultError(t *testing.T) ocpp21j.CallResultError {
	t.Helper()

	resultError, err := ocpp21j.NewCallResultError(
		mustMessageId(t, sampleId),
		ocpp21j.ErrorCodeFormatViolation,
		"",
		json.RawMessage(emptyObject),
	)
	if err != nil {
		t.Fatalf(errFmtUnexpected, err)
	}

	return resultError
}

func TestNewCallResultError_accessors(t *testing.T) {
	t.Parallel()

	resultError := newResultError(t)

	if resultError.MessageType() != ocpp21j.MessageTypeCallResultError ||
		resultError.MessageId().Value() != sampleId ||
		resultError.ErrorCode() != ocpp21j.ErrorCodeFormatViolation ||
		resultError.ErrorDescription() != "" ||
		string(resultError.ErrorDetails()) != emptyObject {
		t.Fatalf("unexpected CallResultError: %+v", resultError)
	}
}

func TestNewCallResultError_marshal(t *testing.T) {
	t.Parallel()

	if got := mustMarshal(t, newResultError(t)); got != resultErrorWire {
		t.Fatalf(errFmtGotWantQ, got, resultErrorWire)
	}
}

func TestNewCallResultError_unknownCode(t *testing.T) {
	t.Parallel()

	_, err := ocpp21j.NewCallResultError(
		mustMessageId(t, sampleId), "MadeUpError", "",
		json.RawMessage(emptyObject),
	)
	checkFieldSection(t, err, fieldErrorCode, section423)
}

func TestParse_callResultError(t *testing.T) {
	t.Parallel()

	message, err := ocpp21j.Parse([]byte(resultErrorWire))
	if err != nil {
		t.Fatalf(errFmtUnexpected, err)
	}

	resultError, isResultError := message.(ocpp21j.CallResultError)
	if !isResultError ||
		resultError.ErrorCode() != ocpp21j.ErrorCodeFormatViolation {
		t.Fatalf("got %#v, want a CallResultError", message)
	}

	if got := mustMarshal(t, message); got != resultErrorWire {
		t.Fatalf(errFmtGotWantQ, got, resultErrorWire)
	}
}

func TestParse_callResultErrorInvalid(t *testing.T) {
	t.Parallel()

	err := parseErr(t, `[5,"1","MadeUpError","",{}]`)
	checkFieldSection(t, err, fieldErrorCode, section423)
}

func TestErrorDescription_maximumLength(t *testing.T) {
	t.Parallel()

	_, err := ocpp21j.NewCallError(
		mustMessageId(t, sampleId), ocpp21j.ErrorCodeGenericError,
		strings.Repeat("é", maxDescriptionLength),
		json.RawMessage(emptyObject),
	)
	if err != nil {
		t.Fatalf(errFmtUnexpected, err)
	}
}

func TestErrorDescription_tooLong(t *testing.T) {
	t.Parallel()

	description := strings.Repeat("x", maxDescriptionLength+oneMore)

	_, err := ocpp21j.NewCallError(
		mustMessageId(t, sampleId), ocpp21j.ErrorCodeGenericError,
		description, json.RawMessage(emptyObject),
	)
	checkFieldSection(t, err, "ErrorDescription", section423)

	err = parseErr(t, `[4,"1","GenericError","`+description+`",{}]`)
	checkFieldSection(t, err, "ErrorDescription", section423)
}

func TestParse_deprecatedErrorCode(t *testing.T) {
	t.Parallel()

	// Errata 2026-09, item 4.3 deprecates MessageTypeNotSupported. A
	// CALLERROR that still carries it can be read.
	message, err := ocpp21j.Parse(
		[]byte(`[4,"-1","MessageTypeNotSupported","",{}]`),
	)
	if err != nil {
		t.Fatalf(errFmtUnexpected, err)
	}

	//nolint:staticcheck // The deprecated code is the subject of the test.
	deprecated := ocpp21j.ErrorCodeMessageTypeNotSupported

	callError, isCallError := message.(ocpp21j.CallError)
	if !isCallError || callError.ErrorCode() != deprecated {
		t.Fatalf("got %#v", message)
	}
}

func TestParse_unreadableMessageId(t *testing.T) {
	t.Parallel()

	// Section 4.2.3: "When also the MessageId cannot be read, the CALLERROR
	// SHALL contain "-1" as MessageId."
	message, err := ocpp21j.Parse(
		[]byte(`[4,"-1","RpcFrameworkError","",{}]`),
	)
	if err != nil {
		t.Fatalf(errFmtUnexpected, err)
	}

	if message.MessageId().Value() != "-1" {
		t.Fatalf(errFmtGotWantQ, message.MessageId().Value(), "-1")
	}
}
