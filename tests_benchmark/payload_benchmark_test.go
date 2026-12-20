//go:build bench

package benchmark

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/aasanchez/ocpp21messages/authorize"
	"github.com/aasanchez/ocpp21messages/bootnotification"
	"github.com/aasanchez/ocpp21messages/notifyreport"
	"github.com/aasanchez/ocpp21messages/setchargingprofile"
	"github.com/aasanchez/ocpp21messages/transactionevent"
	"github.com/evcorehq/ocpp21j"
)

// fullDir holds a JSON text with every field set for each message.
const fullDir = "../tests/testdata/full"

// fullPayload returns the JSON text in fullDir of name.
func fullPayload(b *testing.B, name string) json.RawMessage {
	b.Helper()

	payload, err := os.ReadFile( //nolint:gosec // A file of testdata.
		filepath.Join(fullDir, name+".json"),
	)
	if err != nil {
		b.Fatal(err)
	}

	return payload
}

// benchmarkRequest measures DecodeRequest and EncodeRequest of P with the
// full JSON text of name.
func benchmarkRequest[P ocpp21j.RequestPayload](b *testing.B, name string) {
	b.Helper()

	payload := fullPayload(b, name)

	message, err := ocpp21j.DecodeRequest[P](payload)
	if err != nil {
		b.Fatal(err)
	}

	b.Run(name+"/Decode", func(b *testing.B) {
		b.SetBytes(int64(len(payload)))

		for b.Loop() {
			_, _ = ocpp21j.DecodeRequest[P](payload)
		}
	})

	b.Run(name+"/Encode", func(b *testing.B) {
		for b.Loop() {
			_, _ = ocpp21j.EncodeRequest(message)
		}
	})
}

// benchmarkResponse measures DecodeResponse and EncodeResponse of P with
// the full JSON text of name.
func benchmarkResponse[P ocpp21j.ResponsePayload](
	b *testing.B,
	name string,
) {
	b.Helper()

	payload := fullPayload(b, name)

	message, err := ocpp21j.DecodeResponse[P](payload)
	if err != nil {
		b.Fatal(err)
	}

	b.Run(name+"/Decode", func(b *testing.B) {
		b.SetBytes(int64(len(payload)))

		for b.Loop() {
			_, _ = ocpp21j.DecodeResponse[P](payload)
		}
	})

	b.Run(name+"/Encode", func(b *testing.B) {
		for b.Loop() {
			_, _ = ocpp21j.EncodeResponse(message)
		}
	})
}

// BenchmarkPayloads measures the codec with frequent messages
// (BootNotification, Authorize, TransactionEvent) and large ones
// (NotifyReport, SetChargingProfile).
func BenchmarkPayloads(b *testing.B) {
	benchmarkRequest[bootnotification.Request](b, "BootNotificationRequest")
	benchmarkResponse[authorize.Response](b, "AuthorizeResponse")
	benchmarkRequest[transactionevent.Request](b, "TransactionEventRequest")
	benchmarkRequest[notifyreport.Request](b, "NotifyReportRequest")
	benchmarkRequest[setchargingprofile.Request](
		b,
		"SetChargingProfileRequest",
	)
}

// BenchmarkParse measures Parse with a CALL that carries a
// BootNotification.
func BenchmarkParse(b *testing.B) {
	message := []byte(`[2,"19223201","BootNotification",` +
		string(fullPayload(b, "BootNotificationRequest")) + `]`)

	b.SetBytes(int64(len(message)))

	for b.Loop() {
		_, _ = ocpp21j.Parse(message)
	}
}
