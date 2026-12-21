//go:build !functional && !integration

package ocpp21j_test

import (
	"errors"
	"fmt"

	"github.com/evcorehq/ocpp21j"
)

// WebSocketSubprotocol is the value of the Sec-WebSocket-Protocol header
// with which a CSMS accepts OCPP 2.1 (OCPP-J 2.1, section 3.3).
func ExampleWebSocketSubprotocol() {
	fmt.Println("Sec-WebSocket-Protocol: " + ocpp21j.WebSocketSubprotocol)

	// Output:
	// Sec-WebSocket-Protocol: ocpp2.1
}

// The variables of OCPP-J 2.1 section 8 belong to the component
// OCPPCommCtrlr of the device model. A CSMS sets them with SetVariables.
func ExampleComponentOCPPCommCtrlr() {
	fmt.Printf(
		`{"component":{"name":%q},"variable":{"name":%q},`+
			`"attributeValue":"60"}`+"\n",
		ocpp21j.ComponentOCPPCommCtrlr,
		ocpp21j.KeyWebSocketPingInterval,
	)

	// Output:
	// {"component":{"name":"OCPPCommCtrlr"},"variable":{"name":"WebSocketPingInterval"},"attributeValue":"60"}
}

// The identity "RDAM|123" of the example of OCPP-J 2.1, section 3.1.1. In
// the connection URL it is percent-encoded as RDAM%7C123; the application
// decodes the path first. The colon is not allowed.
func ExampleNewChargingStationIdentity() {
	identity, err := ocpp21j.NewChargingStationIdentity("RDAM|123")
	fmt.Println(identity, err)

	_, err = ocpp21j.NewChargingStationIdentity("RDAM:123")
	fmt.Println(errors.Is(err, ocpp21j.ErrInvalidChargingStationIdentity))

	// Output:
	// RDAM|123 <nil>
	// true
}
