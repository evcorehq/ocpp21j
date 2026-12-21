//go:build !functional && !integration

package ocpp21j_test

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/evcorehq/ocpp21j"
	"github.com/evcorehq/ocpp21messages/bootnotification"
	"github.com/evcorehq/ocpp21messages/notifyperiodiceventstream"
	types "github.com/evcorehq/ocpp21types"
)

// DecodeRequest reads the Payload of the BootNotification example of
// OCPP-J 2.1 section 4.2.1.
func ExampleDecodeRequest() {
	message, err := ocpp21j.Parse([]byte(`[2,"19223201","BootNotification",` +
		`{"reason":"PowerUp","chargingStation":` +
		`{"model":"SingleSocketCharger","vendorName":"VendorX"}}]`))
	if err != nil {
		fmt.Println(err)

		return
	}

	call, isCall := message.(ocpp21j.Call)
	if !isCall || call.Action() != ocpp21j.ActionBootNotification {
		return
	}

	request, err := ocpp21j.DecodeRequest[bootnotification.Request](
		call.Payload(),
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(request.Reason(), request.ChargingStation().Model())

	// Output:
	// PowerUp SingleSocketCharger
}

// DecodeRequest also reads the Payload of a SEND: here the corrected
// example of section 4.2.4 (errata 2026-09, item 4.2).
func ExampleDecodeRequest_send() {
	message, err := ocpp21j.Parse([]byte(`[6,"19223201",` +
		`"NotifyPeriodicEventStream",{"id":123,"pending":0,` +
		`"basetime":"2024-08-27T12:30:40Z",` +
		`"data":[{"t":0,"v":"230.4"},{"t":5,"v":"230.2"}]}]`))
	if err != nil {
		fmt.Println(err)

		return
	}

	send, isSend := message.(ocpp21j.Send)
	if !isSend {
		return
	}

	request, err := ocpp21j.DecodeRequest[notifyperiodiceventstream.Request](
		send.Payload(),
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	for _, element := range request.Data() {
		fmt.Println(element.T(), element.V())
	}

	// Output:
	// 0 230.4
	// 5 230.2
}

// A Payload that breaks a rule gives a *PayloadError for each field, with
// the ErrorCode of Table 9 for the CALLERROR.
func ExampleDecodeRequest_error() {
	_, err := ocpp21j.DecodeRequest[bootnotification.Request](
		json.RawMessage(`{"reason":"PowerUp","chargingStation":` +
			`{"model":"SingleSocketCharger","vendorName":42}}`),
	)

	payloadErr, isPayloadErr := errors.AsType[*ocpp21j.PayloadError](err)
	if !isPayloadErr {
		return
	}

	fmt.Println(payloadErr.Field, payloadErr.ErrorCode)
	fmt.Println(errors.Is(err, ocpp21j.ErrInvalidMessage))

	// Output:
	// chargingStation.vendorName TypeConstraintViolation
	// true
}

// DecodeResponse reads the Payload of a CALLRESULT. The application picks
// the Response from the Action of the CALL that it answers.
func ExampleDecodeResponse() {
	response, err := ocpp21j.DecodeResponse[bootnotification.Response](
		json.RawMessage(`{"currentTime":"2026-01-02T03:04:05Z",` +
			`"interval":300,"status":"Accepted"}`),
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(response.Status(), response.Interval())

	// Output:
	// Accepted 300
}

// EncodeResponse writes the BootNotificationResponse of a CSMS, with the
// fields in the order of Part 2.
func ExampleEncodeResponse() {
	currentTime, err := types.NewDateTime("2026-01-02T03:04:05Z")
	if err != nil {
		fmt.Println(err)

		return
	}

	const heartbeatInterval = 300

	interval, err := types.NewInteger(heartbeatInterval)
	if err != nil {
		fmt.Println(err)

		return
	}

	response, err := bootnotification.NewResponse(
		bootnotification.ResponseFields{
			CurrentTime: currentTime,
			Interval:    interval,
			Status:      types.RegistrationStatusEnumTypeAccepted,
			StatusInfo:  nil,
			CustomData:  nil,
		},
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	payload, err := ocpp21j.EncodeResponse(response)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(string(payload))

	// Output:
	// {"currentTime":"2026-01-02T03:04:05Z","interval":300,"status":"Accepted"}
}

// EncodeRequest writes a Request, here one that DecodeRequest read, with the
// fields in the order of Part 2.
func ExampleEncodeRequest() {
	request, err := ocpp21j.DecodeRequest[bootnotification.Request](
		json.RawMessage(`{"reason":"PowerUp","chargingStation":` +
			`{"model":"SingleSocketCharger","vendorName":"VendorX"}}`),
	)
	if err != nil {
		fmt.Println(err)

		return
	}

	payload, err := ocpp21j.EncodeRequest(request)
	if err != nil {
		fmt.Println(err)

		return
	}

	fmt.Println(string(payload))

	// Output:
	// {"reason":"PowerUp","chargingStation":{"model":"SingleSocketCharger","vendorName":"VendorX"}}
}
