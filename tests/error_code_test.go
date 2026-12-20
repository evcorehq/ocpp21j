package ocpp21j_test

import (
	"testing"

	"github.com/evcorehq/ocpp21j"
)

// allErrorCodes returns the ErrorCodes of Table 9, in the order of the
// table.
func allErrorCodes() []ocpp21j.ErrorCode {
	return []ocpp21j.ErrorCode{
		ocpp21j.ErrorCodeFormatViolation,
		ocpp21j.ErrorCodeGenericError,
		ocpp21j.ErrorCodeInternalError,
		//nolint:staticcheck // Table 9 lists the deprecated code.
		ocpp21j.ErrorCodeMessageTypeNotSupported,
		ocpp21j.ErrorCodeNotImplemented,
		ocpp21j.ErrorCodeNotSupported,
		ocpp21j.ErrorCodeOccurrenceConstraintViolation,
		ocpp21j.ErrorCodePropertyConstraintViolation,
		ocpp21j.ErrorCodeProtocolError,
		ocpp21j.ErrorCodeRpcFrameworkError,
		ocpp21j.ErrorCodeSecurityError,
		ocpp21j.ErrorCodeTypeConstraintViolation,
	}
}

// tableNine returns the error codes of Table 9 as printed in the spec, in
// the order of the table.
func tableNine() []string {
	return []string{
		"FormatViolation",
		"GenericError",
		"InternalError",
		"MessageTypeNotSupported",
		"NotImplemented",
		"NotSupported",
		"OccurrenceConstraintViolation",
		"PropertyConstraintViolation",
		"ProtocolError",
		"RpcFrameworkError",
		"SecurityError",
		"TypeConstraintViolation",
	}
}

// errorCodeCount is the number of rows of Table 9.
const errorCodeCount = 12

func TestErrorCode_count(t *testing.T) {
	t.Parallel()

	if len(allErrorCodes()) != errorCodeCount {
		t.Fatalf(errFmtGotWant, len(allErrorCodes()), errorCodeCount)
	}
}

func TestErrorCode_wireValues(t *testing.T) {
	t.Parallel()

	wires := tableNine()

	for index, code := range allErrorCodes() {
		wire := wires[index]
		if code.String() != wire || !code.IsValid() {
			t.Errorf(
				"%q: String() = %q, IsValid() = %t",
				wire,
				code,
				code.IsValid(),
			)
		}
	}
}

func TestParseErrorCode_allValues(t *testing.T) {
	t.Parallel()

	wires := tableNine()

	for index, code := range allErrorCodes() {
		wire := wires[index]

		parsed, err := ocpp21j.ParseErrorCode(wire)
		if err != nil || parsed != code {
			t.Errorf("%q: got %q, %v", wire, parsed, err)
		}
	}
}

func TestParseErrorCode_oneSixSpelling(t *testing.T) {
	t.Parallel()

	// OCPP-J 1.6 spelled two codes differently; OCPP-J 2.1 does not accept
	// those spellings.
	for _, wire := range []string{
		"OccurenceConstraintViolation",
		"FormationViolation",
	} {
		_, err := ocpp21j.ParseErrorCode(wire)
		checkFieldSection(t, err, fieldErrorCode, section423)
	}
}

func TestParseErrorCode_caseSensitive(t *testing.T) {
	t.Parallel()

	_, err := ocpp21j.ParseErrorCode("notsupported")
	checkFieldSection(t, err, fieldErrorCode, section423)
}

func TestParseErrorCode_empty(t *testing.T) {
	t.Parallel()

	_, err := ocpp21j.ParseErrorCode("")
	checkFieldSection(t, err, fieldErrorCode, section423)
}

func TestErrorCode_IsValid_unknown(t *testing.T) {
	t.Parallel()

	if ocpp21j.ErrorCode("MadeUpError").IsValid() {
		t.Fatal(`"MadeUpError" must not be valid`)
	}
}
