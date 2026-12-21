//go:build !functional && !integration

package ocpp21j_test

import (
	"errors"
	"fmt"

	"github.com/evcorehq/ocpp21j"
)

// Parse reads the BootNotification example of OCPP-J 2.1, section 4.2.1. A
// type switch finds the kind of message.
func ExampleParse() {
	data := []byte(`[2, "19223201", "BootNotification",` +
		` {"reason": "PowerUp", "chargingStation":` +
		` {"model": "SingleSocketCharger", "vendorName": "VendorX"}}]`)

	message, err := ocpp21j.Parse(data)
	if err != nil {
		fmt.Println(err)

		return
	}

	switch message := message.(type) {
	case ocpp21j.Call:
		fmt.Println("Call", message.MessageId(), message.Action())
		fmt.Println(string(message.Payload()))
	case ocpp21j.CallResult:
		fmt.Println("CallResult", message.MessageId())
	case ocpp21j.CallError:
		fmt.Println("CallError", message.MessageId(), message.ErrorCode())
	case ocpp21j.CallResultError:
		fmt.Println("CallResultError", message.MessageId())
	case ocpp21j.Send:
		fmt.Println("Send", message.MessageId(), message.Action())
	default:
		fmt.Println("no other message type exists")
	}

	// Output:
	// Call 19223201 BootNotification
	// {"reason": "PowerUp", "chargingStation": {"model": "SingleSocketCharger", "vendorName": "VendorX"}}
}

// A CallResult does not carry the Action: the receiver finds it from the Call
// with the same MessageId.
func ExampleParse_callResult() {
	data := []byte(`[3, "19223201", {"currentTime":"2013-02-01T20:53:32.486Z",
		"interval":300, "status":"Accepted"}]`)

	message, err := ocpp21j.Parse(data)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(message.MessageType(), message.MessageId())

	// Output:
	// CALLRESULT 19223201
}

// The CALLERROR example of OCPP-J 2.1, section 4.2.3.
func ExampleParse_callError() {
	data := []byte(`[4, "162376037", "NotSupported",
		"SetDisplayMessageRequest not supported", {}]`)

	message, err := ocpp21j.Parse(data)
	if err != nil {
		fmt.Println(err)

		return
	}

	callError, isCallError := message.(ocpp21j.CallError)
	if !isCallError {
		return
	}

	fmt.Println(callError.ErrorCode())
	fmt.Println(callError.ErrorDescription())
	fmt.Println(string(callError.ErrorDetails()))

	// Output:
	// NotSupported
	// SetDisplayMessageRequest not supported
	// {}
}

// Section 4.1.3, as errata 2026-09 item 4.1 corrects it: "When a system
// receives a message with a Message Type Number not in this list, it SHALL
// ignore the message." Parse reports it with ErrUnsupportedMessageType, so
// the application can ignore the whole message.
func ExampleParse_unsupportedMessageType() {
	_, err := ocpp21j.Parse([]byte(`[7, "19223201", {}]`))

	fmt.Println(errors.Is(err, ocpp21j.ErrUnsupportedMessageType))
	fmt.Println(err)

	// Output:
	// true
	// MessageTypeId: unsupported OCPP-J message type (1 byte): when a system receives a message with a Message Type Number not in this list, it SHALL ignore the message (OCPP-J 2.1 section 4.1.3)
}

// Table 9 answers an unknown Action with NotImplemented. Parse keeps the
// Action, and Action.IsValid tells whether it is one of the 91 actions of
// OCPP 2.1.
func ExampleParse_unknownAction() {
	message, err := ocpp21j.Parse([]byte(`[2, "42", "Unknown", {}]`))
	if err != nil {
		fmt.Println(err)

		return
	}

	call, isCall := message.(ocpp21j.Call)
	if !isCall {
		return
	}

	fmt.Println(call.Action(), call.Action().IsValid())

	// Output:
	// Unknown false
}

// Every element that breaks a rule is reported as a *ValidationError, with
// the element, the spec text of the rule and its section.
func ExampleValidationError() {
	_, err := ocpp21j.Parse([]byte(`[4, "1", "FormationViolation", "", {}]`))

	validationErr, found := errors.AsType[*ocpp21j.ValidationError](err)
	if !found {
		return
	}

	fmt.Println(validationErr.Field)
	fmt.Println(validationErr.Rule)
	fmt.Println(validationErr.Section)

	// Output:
	// ErrorCode
	// This field MUST contain a string from the RPC Framework Error Codes table.
	// 4.2.3
}
