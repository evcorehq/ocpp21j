//go:build !functional && !integration

package ocpp21j_test

import (
	"encoding/json"
	"testing"

	"github.com/evcorehq/ocpp21j"
)

const (
	// streamPayload is the corrected example of section 4.2.4 (errata
	// 2026-09, item 4.2).
	streamPayload = `{"id":123,"pending":0,` +
		`"basetime":"2024-08-27T12:30:40Z",` +
		`"data":[{"t":0,"v":"230.4"},{"t":5,"v":"230.2"}]}`
	// sendWire is the SEND example of section 4.2.4, compact.
	sendWire = `[6,"19223201","NotifyPeriodicEventStream",` +
		streamPayload + `]`
	// section424 is the section of the SEND.
	section424 = "4.2.4"
)

// newStreamSend returns the SEND of sendWire.
func newStreamSend(t *testing.T) ocpp21j.Send {
	t.Helper()

	send, err := ocpp21j.NewSend(
		mustMessageId(t, sampleId),
		ocpp21j.ActionNotifyPeriodicEventStream,
		json.RawMessage(streamPayload),
	)
	if err != nil {
		t.Fatalf(errFmtUnexpected, err)
	}

	return send
}

func TestNewSend_accessors(t *testing.T) {
	t.Parallel()

	send := newStreamSend(t)

	if send.MessageType() != ocpp21j.MessageTypeSend ||
		send.MessageId().Value() != sampleId ||
		send.Action() != ocpp21j.ActionNotifyPeriodicEventStream ||
		string(send.Payload()) != streamPayload {
		t.Fatalf("unexpected Send: %+v", send)
	}
}

func TestNewSend_marshal(t *testing.T) {
	t.Parallel()

	if got := mustMarshal(t, newStreamSend(t)); got != sendWire {
		t.Fatalf(errFmtGotWantQ, got, sendWire)
	}
}

func TestNewSend_payloadIsCopied(t *testing.T) {
	t.Parallel()

	payload := json.RawMessage(`{"a":1}`)

	send, err := ocpp21j.NewSend(
		mustMessageId(t, sampleId), ocpp21j.ActionDataTransfer, payload,
	)
	if err != nil {
		t.Fatalf(errFmtUnexpected, err)
	}

	payload[digitIndex] = '2'
	got := send.Payload()
	got[digitIndex] = '3'

	if string(send.Payload()) != `{"a":1}` {
		t.Fatalf("the Send changed: %s", send.Payload())
	}
}

func TestNewSend_invalid(t *testing.T) {
	t.Parallel()

	_, err := ocpp21j.NewSend(
		mustMessageId(t, sampleId),
		ocpp21j.Action("\xff"),
		json.RawMessage(`[]`),
	)

	joined, isJoined := err.(interface{ Unwrap() []error })
	if !isJoined || len(joined.Unwrap()) != twoErrors {
		t.Fatalf("expected two joined errors, got %v", err)
	}
}

func TestParse_send(t *testing.T) {
	t.Parallel()

	message, err := ocpp21j.Parse([]byte(sendWire))
	if err != nil {
		t.Fatalf(errFmtUnexpected, err)
	}

	send, isSend := message.(ocpp21j.Send)
	if !isSend || send.Action() != ocpp21j.ActionNotifyPeriodicEventStream {
		t.Fatalf("got %#v, want a Send", message)
	}

	if got := mustMarshal(t, message); got != sendWire {
		t.Fatalf(errFmtGotWantQ, got, sendWire)
	}
}

func TestParse_sendActionNotString(t *testing.T) {
	t.Parallel()

	checkFieldSection(t, parseErr(t, `[6,"1",7,{}]`), "Action", section424)
}

func TestParse_sendPayloadNotObject(t *testing.T) {
	t.Parallel()

	err := parseErr(t, `[6,"1","NotifyPeriodicEventStream",[]]`)
	checkFieldSection(t, err, "Payload", section415)
}
