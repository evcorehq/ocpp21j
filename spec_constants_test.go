//go:build !functional && !integration

package ocpp21j_test

import (
	"testing"

	"github.com/evcorehq/ocpp21j"
)

func TestSpecConstants_values(t *testing.T) {
	t.Parallel()

	want := map[string]string{
		ocpp21j.WebSocketSubprotocol:       "ocpp2.1",
		ocpp21j.ComponentOCPPCommCtrlr:     "OCPPCommCtrlr",
		ocpp21j.KeyRetryBackOffRepeatTimes: "RetryBackOffRepeatTimes",
		ocpp21j.KeyRetryBackOffRandomRange: "RetryBackOffRandomRange",
		ocpp21j.KeyRetryBackOffWaitMinimum: "RetryBackOffWaitMinimum",
		ocpp21j.KeyWebSocketPingInterval:   "WebSocketPingInterval",
	}

	for got, wire := range want {
		if got != wire {
			t.Errorf(errFmtGotWantQ, got, wire)
		}
	}
}
