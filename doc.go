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
