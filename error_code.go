package ocpp21j

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = ErrorCode("")

// errorCodeRule is the rule of Table 7 for the ErrorCode element.
const errorCodeRule = "This field MUST contain a string from the RPC " +
	"Framework Error Codes table."

// ErrorCode is the errorCode of a [CallError] or a [CallResultError]: "This
// field MUST contain a string from the RPC Framework Error Codes table." The
// table is Table 9, Valid Error Codes.
//
// IsValid reports whether a value is one of the values below. Any other value
// is not allowed by the spec.
//
// Spec: OCPP-J 2.1, section 4.3, Tables 7 and 9.
type ErrorCode string

// [ErrorCode] values, as defined in OCPP-J 2.1, section 4.3, Table 9. The
// values are the wire format.
const (
	// ErrorCodeFormatViolation is "FormatViolation": "Payload for Action is
	// syntactically incorrect".
	ErrorCodeFormatViolation ErrorCode = "FormatViolation"
	// ErrorCodeGenericError is "GenericError": "Any other error not covered
	// by the more specific error codes in this table".
	ErrorCodeGenericError ErrorCode = "GenericError"
	// ErrorCodeInternalError is "InternalError": "An internal error occurred
	// and the receiver was not able to process the requested Action
	// successfully".
	ErrorCodeInternalError ErrorCode = "InternalError"
	// ErrorCodeMessageTypeNotSupported is "MessageTypeNotSupported": "A
	// message with an Message Type Number received that is not supported by
	// this implementation."
	//
	// Deprecated: Errata 2026-09, item 4.3: "As of OCPP 2.1 a message type
	// number that is not supported is silently ignored [...]. This is
	// therefore no longer a valid error code." Do not send it: ignore a
	// message that [Parse] rejects with [ErrUnsupportedMessageType]. The
	// value stays valid, so that a CALLERROR from an implementation that
	// still sends it can be read.
	ErrorCodeMessageTypeNotSupported ErrorCode = "MessageTypeNotSupported"
	// ErrorCodeNotImplemented is "NotImplemented": "Requested Action is not
	// known by receiver".
	ErrorCodeNotImplemented ErrorCode = "NotImplemented"
	// ErrorCodeNotSupported is "NotSupported": "Requested Action is
	// recognized but not supported by the receiver".
	ErrorCodeNotSupported ErrorCode = "NotSupported"
	// ErrorCodeOccurrenceConstraintViolation is
	// "OccurrenceConstraintViolation": "Payload for Action is syntactically
	// correct but at least one of the fields violates occurrence
	// constraints".
	ErrorCodeOccurrenceConstraintViolation ErrorCode = "OccurrenceConstraintViolation"
	// ErrorCodePropertyConstraintViolation is "PropertyConstraintViolation":
	// "Payload is syntactically correct but at least one field contains an
	// invalid value".
	ErrorCodePropertyConstraintViolation ErrorCode = "PropertyConstraintViolation"
	// ErrorCodeProtocolError is "ProtocolError": "Payload for Action is not
	// conform the PDU structure".
	ErrorCodeProtocolError ErrorCode = "ProtocolError"
	// ErrorCodeRpcFrameworkError is "RpcFrameworkError": "Content of the call
	// is not a valid RPC Request, for example: MessageId could not be read."
	ErrorCodeRpcFrameworkError ErrorCode = "RpcFrameworkError"
	// ErrorCodeSecurityError is "SecurityError": "During the processing of
	// Action a security issue occurred preventing receiver from completing
	// the Action successfully".
	ErrorCodeSecurityError ErrorCode = "SecurityError"
	// ErrorCodeTypeConstraintViolation is "TypeConstraintViolation": "Payload
	// for Action is syntactically correct but at least one of the fields
	// violates data type constraints (e.g. "somestring": 12)".
	ErrorCodeTypeConstraintViolation ErrorCode = "TypeConstraintViolation"
)

// IsValid reports whether the value is one of the [ErrorCode] values in
// OCPP-J 2.1, Table 9, including the deprecated
// [ErrorCodeMessageTypeNotSupported].
func (e ErrorCode) IsValid() bool {
	switch e {
	case ErrorCodeFormatViolation,
		ErrorCodeGenericError,
		ErrorCodeInternalError,
		ErrorCodeMessageTypeNotSupported,
		ErrorCodeNotImplemented,
		ErrorCodeNotSupported,
		ErrorCodeOccurrenceConstraintViolation,
		ErrorCodePropertyConstraintViolation,
		ErrorCodeProtocolError,
		ErrorCodeRpcFrameworkError,
		ErrorCodeSecurityError,
		ErrorCodeTypeConstraintViolation:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (e ErrorCode) String() string {
	return string(e)
}

// ParseErrorCode returns the [ErrorCode] whose value is exactly input, as
// spelled in OCPP-J 2.1, Table 9. The match is case-sensitive and input is
// not trimmed. For example, ParseErrorCode("NotSupported") returns
// ErrorCodeNotSupported, but ParseErrorCode("notSupported") returns an error.
//
// It returns a [*ValidationError] with Field "ErrorCode" that wraps
// [ErrInvalidMessage] if input is not one of the ErrorCode values.
func ParseErrorCode(input string) (ErrorCode, error) {
	code := ErrorCode(input)
	if !code.IsValid() {
		return "", invalid(fieldErrorCode, input, errorCodeRule, section423)
	}

	return code, nil
}
