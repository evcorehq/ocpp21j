package ocpp21j

import "fmt"

// Compile-time interface verification.
var (
	_ Message = (*Call)(nil)
	_ Message = (*CallResult)(nil)
	_ Message = (*CallError)(nil)
	_ Message = (*CallResultError)(nil)
	_ Message = (*Send)(nil)
)

// Names of the elements of a message, as section 4.2 writes them. They are
// the Field of a [ValidationError].
const (
	fieldMessage          = "message"
	fieldMessageTypeId    = "MessageTypeId"
	fieldMessageId        = "MessageId"
	fieldAction           = "Action"
	fieldPayload          = "Payload"
	fieldErrorCode        = "ErrorCode"
	fieldErrorDescription = "ErrorDescription"
	fieldErrorDetails     = "ErrorDetails"
)

// Sections of OCPP-J 2.1 that state the rules this package checks.
const (
	section41  = "4.1"
	section412 = "4.1.2"
	section413 = "4.1.3"
	section414 = "4.1.4"
	section415 = "4.1.5"
	section421 = "4.2.1"
	section422 = "4.2.2"
	section423 = "4.2.3"
	section424 = "4.2.4"
)

// MessageType is the message type of a message: the Message Type Number of
// Table 3, which the message structures of section 4.2 call MessageTypeId.
// "To identify the type of message one of the following Message Type
// Numbers MUST be used."
//
// Spec: OCPP-J 2.1, section 4.1.3, Table 3.
type MessageType uint8

// [MessageType] values, as defined in OCPP-J 2.1, section 4.1.3, Table 3.
// OCPP 2.1 adds CALLRESULTERROR and SEND.
const (
	// MessageTypeCall is 2, CALL: "Request message, i.e. messages ending in
	// "Request"".
	MessageTypeCall MessageType = 2
	// MessageTypeCallResult is 3, CALLRESULT: "Response message, i.e.
	// message ending in "Response"".
	MessageTypeCallResult MessageType = 3
	// MessageTypeCallError is 4, CALLERROR: "Error response to a request
	// message".
	MessageTypeCallError MessageType = 4
	// MessageTypeCallResultError is 5, CALLRESULTERROR: "Error response to a
	// response message". New in OCPP 2.1.
	MessageTypeCallResultError MessageType = 5
	// MessageTypeSend is 6, SEND: "Unconfirmed message without response,
	// i.e. messages not ending in "Request" or "Response"". New in OCPP 2.1.
	MessageTypeSend MessageType = 6
)

// IsValid reports whether the value is one of the Message Type Numbers of
// OCPP-J 2.1, Table 3.
func (m MessageType) IsValid() bool {
	switch m {
	case MessageTypeCall,
		MessageTypeCallResult,
		MessageTypeCallError,
		MessageTypeCallResultError,
		MessageTypeSend:
		return true
	default:
		return false
	}
}

// String returns the MessageType as the spec names it: "CALL",
// "CALLRESULT", "CALLERROR", "CALLRESULTERROR" or "SEND", or the number for
// any other value.
func (m MessageType) String() string {
	switch m {
	case MessageTypeCall:
		return "CALL"
	case MessageTypeCallResult:
		return "CALLRESULT"
	case MessageTypeCallError:
		return "CALLERROR"
	case MessageTypeCallResultError:
		return "CALLRESULTERROR"
	case MessageTypeSend:
		return "SEND"
	default:
		return fmt.Sprintf("MessageType(%d)", uint8(m))
	}
}

// Message is one OCPP-J message: a [Call], a [CallResult], a [CallError], a
// [CallResultError] or a [Send]. [Parse] returns a Message; use a type
// switch to get the concrete type:
//
//	switch message := message.(type) {
//	case ocpp21j.Call:
//		// a request: message.Action(), message.Payload()
//	case ocpp21j.CallResult:
//		// a response to the Call with the same MessageId
//	case ocpp21j.CallError:
//		// an error response to the Call with the same MessageId
//	case ocpp21j.CallResultError:
//		// an error response to the CallResult with the same MessageId
//	case ocpp21j.Send:
//		// an unconfirmed message: never answer it
//	}
//
// Only the five types of this package implement Message.
//
// Spec: OCPP-J 2.1, section 4.2.
type Message interface {
	// MessageType returns the MessageTypeId of the message.
	MessageType() MessageType
	// MessageId returns the message ID of the message.
	MessageId() MessageId
	// MarshalJSON returns the message as a JSON array, as section 4.2
	// shows it.
	MarshalJSON() ([]byte, error)

	// message keeps other types from implementing Message.
	message()
}
