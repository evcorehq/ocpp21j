//go:build !functional && !integration

package ocpp21j_test

import (
	"encoding/json"
	"fmt"

	"github.com/evcorehq/ocpp21j"
)

// NewCall builds the Heartbeat request of a Charging Station.
// HeartbeatRequest has no required fields, so its Payload is the empty
// object, which OCPP-J 2.1 section 4.1.5 calls good practice.
func ExampleNewCall() {
	messageId, err := ocpp21j.NewMessageId("19223201")
	if err != nil {
		fmt.Println(err)

		return
	}

	call, err := ocpp21j.NewCall(
		messageId, ocpp21j.ActionHeartbeat, json.RawMessage(`{}`),
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	data, err := json.Marshal(call)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(string(data))

	// Output:
	// [2,"19223201","Heartbeat",{}]
}

// NewCallResult answers the Call with the same MessageId.
func ExampleNewCallResult() {
	messageId, err := ocpp21j.NewMessageId("19223201")
	if err != nil {
		fmt.Println(err)

		return
	}

	callResult, err := ocpp21j.NewCallResult(
		messageId,
		json.RawMessage(`{"currentTime":"2013-02-01T20:53:32.486Z"}`),
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	data, err := json.Marshal(callResult)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(string(data))

	// Output:
	// [3,"19223201",{"currentTime":"2013-02-01T20:53:32.486Z"}]
}

// NewCallError builds the CALLERROR example of OCPP-J 2.1, section 4.2.3.
// With no error details, ErrorDetails MUST be the empty object.
func ExampleNewCallError() {
	messageId, err := ocpp21j.NewMessageId("162376037")
	if err != nil {
		fmt.Println(err)

		return
	}

	callError, err := ocpp21j.NewCallError(
		messageId,
		ocpp21j.ErrorCodeNotSupported,
		"SetDisplayMessageRequest not supported",
		json.RawMessage(`{}`),
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	data, err := json.Marshal(callError)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(string(data))

	// Output:
	// [4,"162376037","NotSupported","SetDisplayMessageRequest not supported",{}]
}

// NewCallResultError tells the sender of a CALLRESULT that its response
// could not be processed. It carries the MessageId of that CALLRESULT.
func ExampleNewCallResultError() {
	messageId, err := ocpp21j.NewMessageId("19223201")
	if err != nil {
		fmt.Println(err)

		return
	}

	callResultError, err := ocpp21j.NewCallResultError(
		messageId,
		ocpp21j.ErrorCodeFormatViolation,
		"",
		json.RawMessage(`{}`),
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	data, err := json.Marshal(callResultError)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(string(data))

	// Output:
	// [5,"19223201","FormatViolation","",{}]
}

// NewSend builds an unconfirmed message, which gets no answer. The Payload
// is the corrected example of OCPP-J 2.1, section 4.2.4 (errata 2026-09,
// item 4.2).
func ExampleNewSend() {
	messageId, err := ocpp21j.NewMessageId("19223201")
	if err != nil {
		fmt.Println(err)

		return
	}

	send, err := ocpp21j.NewSend(
		messageId,
		ocpp21j.ActionNotifyPeriodicEventStream,
		json.RawMessage(`{"id":123,"pending":0,`+
			`"basetime":"2024-08-27T12:30:40Z",`+
			`"data":[{"t":0,"v":"230.4"},{"t":5,"v":"230.2"}]}`),
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(send.MessageType(), send.Action())

	// Output:
	// SEND NotifyPeriodicEventStream
}

// A message ID has at most 36 characters, "to allow for UUIDs/GUIDs"
// (OCPP-J 2.1, Table 4).
func ExampleNewMessageId() {
	uuid := "550e8400-e29b-41d4-a716-446655440000"

	messageId, err := ocpp21j.NewMessageId(uuid)
	fmt.Println(messageId, err)

	_, err = ocpp21j.NewMessageId(uuid + "-1")
	fmt.Println(err)

	// Output:
	// 550e8400-e29b-41d4-a716-446655440000 <nil>
	// MessageId: invalid OCPP-J message (38 bytes): unique message ID, maximum length of 36 characters, to allow for UUIDs/GUIDs (OCPP-J 2.1 section 4.1.4)
}

// ParseErrorCode accepts only the values of Table 9, case-sensitive. The
// OCPP-J 1.6 value FormationViolation is not one of them: OCPP-J 2.1 calls
// it FormatViolation.
func ExampleParseErrorCode() {
	code, err := ocpp21j.ParseErrorCode("OccurrenceConstraintViolation")
	fmt.Println(code, err)

	_, err = ocpp21j.ParseErrorCode("FormationViolation")
	fmt.Println(err != nil)

	// Output:
	// OccurrenceConstraintViolation <nil>
	// true
}
