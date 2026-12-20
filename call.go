package ocpp21j

import (
	"bytes"
	"encoding/json"
	"errors"
)

// Call is a CALL message (MessageTypeId 2): a request. Section 4.2.1: "A
// CALL always consists of 4 elements: The standard elements MessageTypeId
// and MessageId, a specific Action that is required on the other side and a
// payload, the arguments to the Action."
//
//	[<MessageTypeId>, "<MessageId>", "<Action>", {<Payload>}]
//
// Section 4.1.1 allows one CALL at a time on a connection: "A Charging
// Station or CSMS SHALL NOT send a CALL message to the other party unless
// the CALL message it sent before has been responded to or has timed out."
// The application enforces it.
//
// A Call is immutable: build it with [NewCall] or [Parse], and read it with
// its methods. The zero value is not a valid Call.
//
// Spec: OCPP-J 2.1, section 4.2.1, Table 5.
type Call struct {
	fields requestFields
}

// NewCall returns the [Call] with the given MessageId, Action and Payload.
// NewCall keeps a copy of payload.
//
// It returns one error that joins a [*ValidationError] wrapping
// [ErrInvalidMessage] for each argument that breaks a rule:
//   - Field "Action" if action is not valid UTF-8 (section 4.1.2).
//   - Field "Payload" if payload is not valid JSON encoded with UTF-8
//     (section 4.1.2), or is not a JSON object or null (section 4.1.5).
//
// Section 4.1.5 calls the empty object {} good practice for a message
// without a payload: "Null usually represents something undefined, which is
// not the same as empty, and also {} is shorter."
//
// NewCall accepts any Action, also one that is not one of the actions of
// OCPP 2.1: see [Action.IsValid].
func NewCall(
	messageId MessageId,
	action Action,
	payload json.RawMessage,
) (Call, error) {
	fields, err := newRequestFields(messageId, action, payload)
	if err != nil {
		return Call{}, err
	}

	return Call{fields: fields}, nil
}

// MessageType returns [MessageTypeCall].
func (Call) MessageType() MessageType {
	return MessageTypeCall
}

// MessageId returns the message ID of the Call. A CallResult or CallError
// that answers this Call carries the same MessageId (section 4.1.4).
func (c Call) MessageId() MessageId {
	return c.fields.messageId
}

// Action returns the Action of the Call: "The name of the remote procedure
// or action" (Table 5).
func (c Call) Action() Action {
	return c.fields.action
}

// Payload returns a copy of the Payload of the Call: "JSON Payload of the
// action" (Table 5).
func (c Call) Payload() json.RawMessage {
	return bytes.Clone(c.fields.payload)
}

// MarshalJSON returns the Call as a JSON array:
//
//	[2, "<MessageId>", "<Action>", {<Payload>}]
func (c Call) MarshalJSON() ([]byte, error) {
	return c.fields.marshal(MessageTypeCall)
}

func (Call) message() {}

// requestFields holds the elements that a CALL and a SEND share (Tables 5
// and 8).
type requestFields struct {
	messageId MessageId
	action    Action
	payload   json.RawMessage
}

// newRequestFields returns the requestFields with the given elements, or one
// error that joins a *ValidationError for each element that breaks a rule.
func newRequestFields(
	messageId MessageId,
	action Action,
	payload json.RawMessage,
) (requestFields, error) {
	err := errors.Join(
		checkText(fieldAction, string(action)),
		checkPayload(payload),
	)
	if err != nil {
		return requestFields{}, err
	}

	return requestFields{
		messageId: messageId,
		action:    action,
		payload:   bytes.Clone(payload),
	}, nil
}

// marshal returns the elements as a JSON array with messageType first.
func (f requestFields) marshal(messageType MessageType) ([]byte, error) {
	return marshalArray(messageType, f.messageId.value, f.action, f.payload)
}
