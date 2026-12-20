package ocpp21j

// WebSocketSubprotocol is the WebSocket subprotocol name of OCPP 2.1. "The
// OCPP version(s) MUST be specified in the Sec-Websocket-Protocol field."
// A Charging Station lists it to ask for OCPP 2.1, and the CSMS gives it
// back to accept OCPP 2.1:
//
//	Sec-WebSocket-Protocol: ocpp2.1
//
// "If the CSMS does not agree to using one of the subprotocols offered by
// the client, it MUST complete the WebSocket handshake with a response
// without a Sec-WebSocket-Protocol header and then immediately close the
// WebSocket connection" (section 3.3). The package does not open
// connections; the constant is for the WebSocket library of the
// application.
//
// Spec: OCPP-J 2.1, sections 3.1.2 and 3.3, Table 1.
const WebSocketSubprotocol = "ocpp2.1"

// ComponentOCPPCommCtrlr is "OCPPCommCtrlr", the component of the
// configuration variables that OCPP-J 2.1 section 8 adds "to control
// JSON/WebSockets behaviour": [KeyRetryBackOffRepeatTimes],
// [KeyRetryBackOffRandomRange], [KeyRetryBackOffWaitMinimum] and
// [KeyWebSocketPingInterval]. A CSMS reads and sets them with GetVariables
// and SetVariables, as any other variable of the device model.
//
// Spec: OCPP-J 2.1, section 8.
const ComponentOCPPCommCtrlr = "OCPPCommCtrlr"

// The variables of component [ComponentOCPPCommCtrlr] that OCPP-J 2.1
// section 8 adds. Each one is required, ReadWrite and an integer. The
// package does not check their values; the rules below are for the
// application.
//
// Spec: OCPP-J 2.1, section 8.
const (
	// KeyRetryBackOffRepeatTimes is "RetryBackOffRepeatTimes": "When the
	// Charging Station is reconnecting, after a connection loss, it will
	// use this variable for the amount of times it will double the
	// previous back-off time." (section 8.1).
	KeyRetryBackOffRepeatTimes = "RetryBackOffRepeatTimes"
	// KeyRetryBackOffRandomRange is "RetryBackOffRandomRange", in seconds:
	// the Charging Station "will use this variable as the maximum value for
	// the random part of the back-off time." (section 8.2).
	KeyRetryBackOffRandomRange = "RetryBackOffRandomRange"
	// KeyRetryBackOffWaitMinimum is "RetryBackOffWaitMinimum", in seconds:
	// the Charging Station "will use this variable as the minimum back-off
	// time, the first time it tries to reconnect." (section 8.3).
	KeyRetryBackOffWaitMinimum = "RetryBackOffWaitMinimum"
	// KeyWebSocketPingInterval is "WebSocketPingInterval", in seconds. "A
	// value of 0 disables client side websocket Ping / Pong." "Positive
	// values are interpreted as number of seconds between pings. Negative
	// values are not allowed, SetConfiguration is then expected to return a
	// Rejected result." (section 8.4).
	KeyWebSocketPingInterval = "WebSocketPingInterval"
)
