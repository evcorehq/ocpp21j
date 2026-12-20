package ocpp21j

import (
	"bytes"
	"encoding/json"
	"errors"
	"unicode/utf8"
)

const (
	// maxErrorDescriptionLength is the maximum length of an
	// ErrorDescription, in characters (Table 7: string[255]).
	maxErrorDescriptionLength = 255
	// errorDescriptionLengthRule is the datatype of ErrorDescription in
	// Table 7.
	errorDescriptionLengthRule = "string[255]"
)

// CallError is a CALLERROR message (MessageTypeId 4): the error response to
// a [Call]. Section 4.2.3: "A CALLERROR and CALLRESULTERROR always consist of
// 5 elements: The standard elements MessageTypeId and MessageId, an
// errorCode string, an errorDescription string and an errorDetails object."
//
//	[<MessageTypeId>, "<MessageId>", "<errorCode>", "<errorDescription>",
//	 {<errorDetails>}]
//
// Section 4.2.3: "A CALLERROR, rather than a CALLRESULT, is sent in response
// to a CALL message type, when it contains errors." It names two situations:
// "An error occurred during the transport of the message", and "The CALL or
// CALLRESULT is received but the content of the message does not meet the
// requirements for a proper message." When the MessageId of a corrupt
// message cannot be read, "the CALLERROR SHALL contain "-1" as MessageId".
// Whether and when to send a CallError is the decision of the application.
//
// A CallError is immutable: build it with [NewCallError] or [Parse], and
// read it with its methods. The zero value is not a valid CallError.
//
// Spec: OCPP-J 2.1, section 4.2.3, Tables 7 and 9.
type CallError struct {
	fields errorFields
}

// NewCallError returns the [CallError] with the given MessageId, ErrorCode,
// ErrorDescription and ErrorDetails. The MessageId must be the one of the
// Call it answers (Table 7). NewCallError keeps a copy of errorDetails.
//
// The ErrorDescription "Should be filled in if possible, otherwise a clear
// empty string """. The ErrorDetails "describes error details in an
// undefined way. If there are no error details you MUST fill in an empty
// object {}."
//
// It returns one error that joins a [*ValidationError] wrapping
// [ErrInvalidMessage] for each argument that breaks a rule:
//   - Field "ErrorCode" if errorCode is not one of the values of Table 9.
//   - Field "ErrorDescription" if errorDescription is not valid UTF-8
//     (section 4.1.2) or has more than 255 characters (Table 7).
//   - Field "ErrorDetails" if errorDetails is not valid JSON encoded with
//     UTF-8 (section 4.1.2), or is not a JSON object (Table 7). null is not
//     an object.
func NewCallError(
	messageId MessageId,
	errorCode ErrorCode,
	errorDescription string,
	errorDetails json.RawMessage,
) (CallError, error) {
	fields, err := newErrorFields(
		messageId, errorCode, errorDescription, errorDetails,
	)
	if err != nil {
		return CallError{}, err
	}

	return CallError{fields: fields}, nil
}

// MessageType returns [MessageTypeCallError].
func (CallError) MessageType() MessageType {
	return MessageTypeCallError
}

// MessageId returns the message ID of the CallError, the one of the Call it
// answers (section 4.1.4), or "-1" when that one could not be read (section
// 4.2.3).
func (c CallError) MessageId() MessageId {
	return c.fields.messageId
}

// ErrorCode returns the errorCode of the CallError, one of the values of
// Table 9.
func (c CallError) ErrorCode() ErrorCode {
	return c.fields.errorCode
}

// ErrorDescription returns the errorDescription of the CallError. It can be
// the empty string (Table 7).
func (c CallError) ErrorDescription() string {
	return c.fields.errorDescription
}

// ErrorDetails returns a copy of the errorDetails of the CallError: "This
// JSON object describes error details in an undefined way" (Table 7).
func (c CallError) ErrorDetails() json.RawMessage {
	return bytes.Clone(c.fields.errorDetails)
}

// MarshalJSON returns the CallError as a JSON array:
//
//	[4, "<MessageId>", "<errorCode>", "<errorDescription>", {<errorDetails>}]
func (c CallError) MarshalJSON() ([]byte, error) {
	return c.fields.marshal(MessageTypeCallError)
}

func (CallError) message() {}

// CallResultError is a CALLRESULTERROR message (MessageTypeId 5): the error
// response to a [CallResult]. New in OCPP 2.1. Section 4.2.3: "A
// CALLRESULTERROR is sent back on receipt of a CALLRESULT that contains
// errors to notify the sender that the response could not be processed." It
// has the same 5 elements as a [CallError]:
//
//	[<MessageTypeId>, "<MessageId>", "<errorCode>", "<errorDescription>",
//	 {<errorDetails>}]
//
// A CallResultError gets no answer. Whether and when to send one is the
// decision of the application.
//
// A CallResultError is immutable: build it with [NewCallResultError] or
// [Parse], and read it with its methods. The zero value is not a valid
// CallResultError.
//
// Spec: OCPP-J 2.1, section 4.2.3, Tables 7 and 9.
type CallResultError struct {
	fields errorFields
}

// NewCallResultError returns the [CallResultError] with the given
// MessageId, ErrorCode, ErrorDescription and ErrorDetails. "A message ID for
// a CALLRESULTERROR message MUST be equal to that of the CALLRESULT message
// that caused the CALLRESULTERROR message to be sent" (section 4.1.4).
// NewCallResultError keeps a copy of errorDetails.
//
// It checks the same rules as [NewCallError] and returns the same errors.
func NewCallResultError(
	messageId MessageId,
	errorCode ErrorCode,
	errorDescription string,
	errorDetails json.RawMessage,
) (CallResultError, error) {
	fields, err := newErrorFields(
		messageId, errorCode, errorDescription, errorDetails,
	)
	if err != nil {
		return CallResultError{}, err
	}

	return CallResultError{fields: fields}, nil
}

// MessageType returns [MessageTypeCallResultError].
func (CallResultError) MessageType() MessageType {
	return MessageTypeCallResultError
}

// MessageId returns the message ID of the CallResultError, the one of the
// CallResult it answers (section 4.1.4).
func (c CallResultError) MessageId() MessageId {
	return c.fields.messageId
}

// ErrorCode returns the errorCode of the CallResultError, one of the values
// of Table 9.
func (c CallResultError) ErrorCode() ErrorCode {
	return c.fields.errorCode
}

// ErrorDescription returns the errorDescription of the CallResultError. It
// can be the empty string (Table 7).
func (c CallResultError) ErrorDescription() string {
	return c.fields.errorDescription
}

// ErrorDetails returns a copy of the errorDetails of the CallResultError:
// "This JSON object describes error details in an undefined way" (Table 7).
func (c CallResultError) ErrorDetails() json.RawMessage {
	return bytes.Clone(c.fields.errorDetails)
}

// MarshalJSON returns the CallResultError as a JSON array:
//
//	[5, "<MessageId>", "<errorCode>", "<errorDescription>", {<errorDetails>}]
func (c CallResultError) MarshalJSON() ([]byte, error) {
	return c.fields.marshal(MessageTypeCallResultError)
}

func (CallResultError) message() {}

// errorFields holds the elements that a CALLERROR and a CALLRESULTERROR
// share (Table 7).
type errorFields struct {
	messageId        MessageId
	errorCode        ErrorCode
	errorDescription string
	errorDetails     json.RawMessage
}

// newErrorFields returns the errorFields with the given elements, or one
// error that joins a *ValidationError for each element that breaks a rule.
func newErrorFields(
	messageId MessageId,
	errorCode ErrorCode,
	errorDescription string,
	errorDetails json.RawMessage,
) (errorFields, error) {
	var codeErr error
	if !errorCode.IsValid() {
		codeErr = invalid(
			fieldErrorCode, errorCode.String(), errorCodeRule, section423,
		)
	}

	err := errors.Join(
		codeErr,
		checkErrorDescription(errorDescription),
		checkErrorDetails(errorDetails),
	)
	if err != nil {
		return errorFields{}, err
	}

	return errorFields{
		messageId:        messageId,
		errorCode:        errorCode,
		errorDescription: errorDescription,
		errorDetails:     bytes.Clone(errorDetails),
	}, nil
}

// marshal returns the elements as a JSON array with messageType first.
func (f errorFields) marshal(messageType MessageType) ([]byte, error) {
	return marshalArray(
		messageType,
		f.messageId.value,
		f.errorCode,
		f.errorDescription,
		f.errorDetails,
	)
}

// checkErrorDescription returns a *ValidationError for the ErrorDescription
// if description is not valid UTF-8 (section 4.1.2) or has more than 255
// characters (Table 7).
func checkErrorDescription(description string) error {
	textErr := checkText(fieldErrorDescription, description)
	if textErr != nil {
		return textErr
	}

	if utf8.RuneCountInString(description) > maxErrorDescriptionLength {
		return invalid(
			fieldErrorDescription,
			description,
			errorDescriptionLengthRule,
			section423,
		)
	}

	return nil
}
