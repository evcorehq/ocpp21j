package ocpp21j

import (
	"bytes"
	"encoding/json"
)

// CallResult is a CALLRESULT message (MessageTypeId 3): the response to a
// [Call]. Section 4.2.2: "A CALLRESULT always consists of 3 elements: The
// standard elements MessageTypeId and MessageId and a payload, containing
// the response to the Action in the original Call."
//
//	[<MessageTypeId>, "<MessageId>", {<Payload>}]
//
// A CallResult does not carry the Action: "A client can match the Response
// (CALLRESULT) with the Request (CALL) via the MessageId field" (section
// 4.1.6).
//
// A CallResult is immutable: build it with [NewCallResult] or [Parse], and
// read it with its methods. The zero value is not a valid CallResult.
//
// Spec: OCPP-J 2.1, section 4.2.2, Table 6.
type CallResult struct {
	messageId MessageId
	payload   json.RawMessage
}

// NewCallResult returns the [CallResult] with the given MessageId and
// Payload. The MessageId must be the one of the Call it answers (Table 6).
// NewCallResult keeps a copy of payload.
//
// It returns a [*ValidationError] with Field "Payload" that wraps
// [ErrInvalidMessage] if payload is not valid JSON encoded with UTF-8
// (section 4.1.2), or is not a JSON object or null (section 4.1.5).
func NewCallResult(
	messageId MessageId,
	payload json.RawMessage,
) (CallResult, error) {
	err := checkPayload(payload)
	if err != nil {
		return CallResult{}, err
	}

	return CallResult{
		messageId: messageId,
		payload:   bytes.Clone(payload),
	}, nil
}

// MessageType returns [MessageTypeCallResult].
func (CallResult) MessageType() MessageType {
	return MessageTypeCallResult
}

// MessageId returns the message ID of the CallResult, the one of the Call
// it answers (section 4.1.4).
func (c CallResult) MessageId() MessageId {
	return c.messageId
}

// Payload returns a copy of the Payload of the CallResult: "JSON Payload of
// the action" (Table 6).
func (c CallResult) Payload() json.RawMessage {
	return bytes.Clone(c.payload)
}

// MarshalJSON returns the CallResult as a JSON array:
//
//	[3, "<MessageId>", {<Payload>}]
func (c CallResult) MarshalJSON() ([]byte, error) {
	return marshalArray(MessageTypeCallResult, c.messageId.value, c.payload)
}

func (CallResult) message() {}
