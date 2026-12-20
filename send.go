package ocpp21j

import (
	"bytes"
	"encoding/json"
)

// Send is a SEND message (MessageTypeId 6): an unconfirmed message. New in
// OCPP 2.1. Section 4.2.4: "A SEND always consists of the same 4 elements as
// a CALL message: The standard elements MessageTypeId and MessageId, a
// specific Action that is required on the other side and a payload, the
// arguments to the Action."
//
//	[<MessageTypeId>, "<MessageId>", "<Action>", {<Payload>}]
//
// Section 4.2.4 also states two rules for the application: "The receiver
// SHALL NOT respond to a SEND message with a CALLRESULT or CALLERROR
// message", and "The sender MAY send a SEND message at any time, i.e. there
// is no need to wait for the CALLRESULT of the previous CALL message before
// sending it."
//
// A Send is immutable: build it with [NewSend] or [Parse], and read it with
// its methods. The zero value is not a valid Send.
//
// Spec: OCPP-J 2.1, section 4.2.4, Table 8.
type Send struct {
	fields requestFields
}

// NewSend returns the [Send] with the given MessageId, Action and Payload.
// NewSend keeps a copy of payload.
//
// It returns one error that joins a [*ValidationError] wrapping
// [ErrInvalidMessage] for each argument that breaks a rule:
//   - Field "Action" if action is not valid UTF-8 (section 4.1.2).
//   - Field "Payload" if payload is not valid JSON encoded with UTF-8
//     (section 4.1.2), or is not a JSON object or null (section 4.1.5).
//
// NewSend accepts any Action: see [Action.IsValid].
func NewSend(
	messageId MessageId,
	action Action,
	payload json.RawMessage,
) (Send, error) {
	fields, err := newRequestFields(messageId, action, payload)
	if err != nil {
		return Send{}, err
	}

	return Send{fields: fields}, nil
}

// MessageType returns [MessageTypeSend].
func (Send) MessageType() MessageType {
	return MessageTypeSend
}

// MessageId returns the message ID of the Send. It must differ from the
// message IDs of every earlier CALL and SEND of the sender (section 4.1.4).
func (s Send) MessageId() MessageId {
	return s.fields.messageId
}

// Action returns the Action of the Send: "The field SHALL contain the OCPP
// Message name" (Table 8).
func (s Send) Action() Action {
	return s.fields.action
}

// Payload returns a copy of the Payload of the Send: "JSON Payload of the
// action" (Table 8).
func (s Send) Payload() json.RawMessage {
	return bytes.Clone(s.fields.payload)
}

// MarshalJSON returns the Send as a JSON array:
//
//	[6, "<MessageId>", "<Action>", {<Payload>}]
func (s Send) MarshalJSON() ([]byte, error) {
	return s.fields.marshal(MessageTypeSend)
}

func (Send) message() {}
