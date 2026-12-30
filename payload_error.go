package ocpp21j

import (
	"errors"
	"strings"
)

// PayloadError describes one field of a Payload that breaks a rule of
// OCPP 2.1, as [DecodeRequest], [DecodeResponse], [EncodeRequest] and
// [EncodeResponse] find it. It names the ErrorCode of Table 9 that describes
// the fault, so that the receiver of a [Call] can answer with a correct
// [CallError]:
//
//	if payloadErr, ok := errors.AsType[*ocpp21j.PayloadError](err); ok {
//		callError, _ := ocpp21j.NewCallError(
//			call.MessageId(), payloadErr.ErrorCode, "",
//			json.RawMessage(`{}`),
//		)
//		// Send callError.
//	}
//
// The ErrorCode is one of five values of Table 9:
//   - [ErrorCodeFormatViolation]: the Payload is not valid JSON encoded
//     with UTF-8 (section 4.1.2), or not a JSON object or null (section
//     4.1.5). "Payload for Action is syntactically incorrect".
//   - [ErrorCodeProtocolError]: an object of the Payload has a field that
//     its JSON schema does not define. Section 9: "In the JSON schema files
//     all classes have the attribute additionalProperties set to false".
//     Only customData accepts other fields.
//   - [ErrorCodeOccurrenceConstraintViolation]: a required field is
//     missing, or a list has fewer or more items than its cardinality
//     allows.
//   - [ErrorCodeTypeConstraintViolation]: a field has the wrong JSON type,
//     for example a string where the field type is integer, or an optional
//     field is null, {} or [] (section 4.1.5).
//   - [ErrorCodePropertyConstraintViolation]: a field has a value that its
//     type or its message does not allow, for example a string[0..20] of 21
//     characters or a status that is not in its enumeration.
//
// The package only reports the fault. Whether to send a CallError is the
// decision of the application.
//
// The functions can return one error that joins several *PayloadError
// values, one for each field that breaks a rule. An error joins at most 100
// of them: a Payload of 1 MiB can break a rule hundreds of thousands of times.
// errors.AsType returns the first one.
//
// A *PayloadError wraps [ErrInvalidMessage], and also the
// *ocpp21types.ValidationError that reports the fault when ocpp21types or
// ocpp21messages found it.
//
// PayloadError is not an OCPP-J type: the spec defines no error type.
type PayloadError struct {
	// Field is the path of the field in the Payload, with the field names
	// of OCPP 2.1, for example "idTokenInfo.status" or
	// "meterValue[0].sampledValue[1].value". It is empty for a rule about
	// the whole Payload.
	Field string
	// Value is the rejected JSON value, exactly as received and with no
	// length limit. It is empty when the field is missing.
	//
	// Error does not include Value, for the reason given at
	// [ValidationError].
	Value string
	// ErrorCode is the value of Table 9 that describes the fault.
	ErrorCode ErrorCode
	// Rule is the exact spec text of the rule that the value breaks: the
	// field type, such as "string[0..20]" or "integer", for a wrong JSON
	// type; "Required" for a missing field; the cardinality, such as
	// "1..*", for a list with too few or too many items; the rule of
	// ocpp21types or ocpp21messages for a wrong value.
	Rule string
	// Section is the specification and section that state the rule, for
	// example "OCPP 2.1 Part 2 Messages 1.5.1" or "OCPP-J 2.1 section
	// 4.1.5".
	Section string
	// Err is [ErrInvalidMessage] when this package found the fault, or the
	// *ocpp21types.ValidationError of ocpp21types or ocpp21messages.
	Err error
}

// Error returns the error in the form
// "field: invalid OCPP-J payload (ErrorCode, N bytes): rule (section)". It
// leaves out the parts that are empty. It writes the rule as
// [ValidationError.Error] does. It gives the length of the rejected value,
// never the value itself.
func (e *PayloadError) Error() string {
	var text strings.Builder

	if e.Field != "" {
		text.WriteString(e.Field)
		text.WriteString(": ")
	}

	text.WriteString("invalid OCPP-J payload (")
	text.WriteString(e.ErrorCode.String())

	if e.Value != "" {
		text.WriteString(", " + byteCount(len(e.Value)))
	}

	text.WriteString(")")

	if rule := errorRule(e.Rule); rule != "" {
		text.WriteString(": ")
		text.WriteString(rule)
	}

	if e.Section != "" {
		text.WriteString(" (" + e.Section + ")")
	}

	return text.String()
}

// Unwrap returns [ErrInvalidMessage] and Err, so that [errors.Is] finds
// ErrInvalidMessage, and the error of ocpp21types when there is one.
func (e *PayloadError) Unwrap() []error {
	if e.Err == nil || errors.Is(e.Err, ErrInvalidMessage) {
		return []error{ErrInvalidMessage}
	}

	return []error{ErrInvalidMessage, e.Err}
}
