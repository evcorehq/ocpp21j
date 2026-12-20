// Package ocpp21j implements OCPP-J 2.1, the JSON over WebSockets
// implementation guide of OCPP 2.1 Edition 2 (Part 4), with the errata sheet
// 2026-09.
//
// # Message structures
//
// OCPP-J 2.1 wraps each OCPP message in a JSON array. The first element is
// the Message Type Number of Table 3:
//
//	CALL:            [2, "<MessageId>", "<Action>", {<Payload>}]
//	CALLRESULT:      [3, "<MessageId>", {<Payload>}]
//	CALLERROR:       [4, "<MessageId>", "<errorCode>", "<errorDescription>",
//	                  {<errorDetails>}]
//	CALLRESULTERROR: [5, "<MessageId>", "<errorCode>", "<errorDescription>",
//	                  {<errorDetails>}]
//	SEND:            [6, "<MessageId>", "<Action>", {<Payload>}]
//
// [Parse] reads a message and returns a [Message]; a type switch gives the
// [Call], [CallResult], [CallError], [CallResultError] or [Send]. The
// constructors [NewCall], [NewCallResult], [NewCallError],
// [NewCallResultError] and [NewSend] build a message, and json.Marshal
// writes it. A Message Type Number outside Table 3 makes Parse return
// [ErrUnsupportedMessageType]: the application ignores the whole message
// (errata 2026-09, item 4.1). Every other broken rule is a
// [*ValidationError] that wraps [ErrInvalidMessage].
//
// # Payloads
//
// [DecodeRequest] reads the Payload of a [Call] or a [Send] into the Request
// of a package of github.com/aasanchez/ocpp21messages, and [DecodeResponse]
// reads the Payload of a [CallResult] into a Response. The application picks
// the message type from the Action. Both check the JSON schema of the
// message (Part 3) and the rules of Part 2, and return one [*PayloadError]
// for each field that breaks a rule. Each one names the ErrorCode of Table 9
// for a [CallError]. [EncodeRequest] and [EncodeResponse] write the JSON
// text of a message, with the fields in the order of Part 2.
//
// [RequestPayload] and [ResponsePayload] list the messages that the
// functions accept, so the compiler rejects any other type.
//
// # Connection
//
// [ChargingStationIdentity] checks the identity that a Charging Station
// appends to the connection URL (section 3.1.1). [WebSocketSubprotocol] is
// the subprotocol name "ocpp2.1" (section 3.1.2), and
// [ComponentOCPPCommCtrlr] with the Key constants names the configuration
// variables of section 8.
//
// # Scope
//
// The package holds the rules of Part 4 only. The datatypes and their rules
// belong to github.com/aasanchez/ocpp21types, and the messages and the rules
// of their fields to github.com/aasanchez/ocpp21messages. WebSocket
// connections, timeouts and matching a response to its request belong to
// the application.
//
// The package uses only the Go standard library, ocpp21types and
// ocpp21messages. It never panics, logs or exits: every broken rule is a
// returned error.
package ocpp21j
