//go:build !unit && !integration

package ocpp21j_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/evcorehq/ocpp21j"
)

// roundTrip is a test case that encodes and decodes one message.
type roundTrip struct {
	name string
	run  func(t *testing.T)
}

// noError adapts a constructor that returns no error.
func noError[F, M any](build func(F) M) func(F) (M, error) {
	return func(fields F) (M, error) {
		return build(fields), nil
	}
}

// requestRoundTrip returns a test that builds the Request with every field
// set, encodes it, decodes the JSON text and encodes the result again. The
// two JSON texts must be the same.
func requestRoundTrip[F any, P ocpp21j.RequestPayload](
	fields func() F,
	build func(F) (P, error),
) func(t *testing.T) {
	return func(t *testing.T) {
		t.Helper()

		message := mustBuild(t, fields, build)
		first := mustEncode(t, ocpp21j.EncodeRequest[P], message)

		decoded, err := ocpp21j.DecodeRequest[P](first)
		if err != nil {
			t.Fatalf("decode %s: %v", first, err)
		}

		second := mustEncode(t, ocpp21j.EncodeRequest[P], decoded)
		if string(first) != string(second) {
			t.Fatalf(fnErrFmtGotWantQ, second, first)
		}
	}
}

// responseRoundTrip is requestRoundTrip for a Response.
func responseRoundTrip[F any, P ocpp21j.ResponsePayload](
	fields func() F,
	build func(F) (P, error),
) func(t *testing.T) {
	return func(t *testing.T) {
		t.Helper()

		message := mustBuild(t, fields, build)
		first := mustEncode(t, ocpp21j.EncodeResponse[P], message)

		decoded, err := ocpp21j.DecodeResponse[P](first)
		if err != nil {
			t.Fatalf("decode %s: %v", first, err)
		}

		second := mustEncode(t, ocpp21j.EncodeResponse[P], decoded)
		if string(first) != string(second) {
			t.Fatalf(fnErrFmtGotWantQ, second, first)
		}
	}
}

// mustBuild returns the message that build makes from fields, or fails the
// test.
//
//nolint:ireturn // P is a message type.
func mustBuild[F, P any](
	t *testing.T,
	fields func() F,
	build func(F) (P, error),
) P {
	t.Helper()

	message, err := build(fields())
	if err != nil {
		t.Fatalf(fnErrFmtUnexpected, err)
	}

	return message
}

// mustEncode returns the JSON text of message, or fails the test.
func mustEncode[P any](
	t *testing.T,
	encode func(P) (json.RawMessage, error),
	message P,
) json.RawMessage {
	t.Helper()

	data, err := encode(message)
	if err != nil {
		t.Fatalf(fnErrFmtUnexpected, err)
	}

	return data
}

// fullRequest is a test that decodes the JSON text of the Request in
// testdata/full, with every field set, and encodes it again. The JSON text
// must not change.
func fullRequest[P ocpp21j.RequestPayload](t *testing.T) {
	t.Helper()

	data := readFull(t)

	message, err := ocpp21j.DecodeRequest[P](data)
	if err != nil {
		t.Fatalf(fnErrFmtUnexpected, err)
	}

	sameJSON(t, mustEncode(t, ocpp21j.EncodeRequest[P], message), data)
}

// fullResponse is fullRequest for a Response.
func fullResponse[P ocpp21j.ResponsePayload](t *testing.T) {
	t.Helper()

	data := readFull(t)

	message, err := ocpp21j.DecodeResponse[P](data)
	if err != nil {
		t.Fatalf(fnErrFmtUnexpected, err)
	}

	sameJSON(t, mustEncode(t, ocpp21j.EncodeResponse[P], message), data)
}

// readFull returns the JSON text in testdata/full for the test, named by
// its message.
func readFull(t *testing.T) json.RawMessage {
	t.Helper()

	data, err := os.ReadFile(
		filepath.Join("testdata", "full", filepath.Base(t.Name())+".json"),
	)
	if err != nil {
		t.Fatalf(fnErrFmtUnexpected, err)
	}

	return bytes.TrimSpace(data)
}

// sameJSON fails the test if got is not want.
func sameJSON(t *testing.T, got, want json.RawMessage) {
	t.Helper()

	if !bytes.Equal(got, want) {
		t.Fatalf(fnErrFmtGotWantQ, got, want)
	}
}

// decoderRequest returns the error of DecodeRequest for P.
func decoderRequest[P ocpp21j.RequestPayload](payload json.RawMessage) error {
	_, err := ocpp21j.DecodeRequest[P](payload)

	return err
}

// decoderResponse returns the error of DecodeResponse for P.
func decoderResponse[P ocpp21j.ResponsePayload](
	payload json.RawMessage,
) error {
	_, err := ocpp21j.DecodeResponse[P](payload)

	return err
}
