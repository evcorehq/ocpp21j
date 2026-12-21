//go:build !unit && !integration

package ocpp21j_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/evcorehq/ocpp21j"
)

// half divides a seed to cut it in two.
const half = 2

// payloadNullSeed is the JSON literal null, used as a seed payload.
const payloadNullSeed = "null"

// codec decodes the Payload of one message and encodes it again.
type codec func(payload json.RawMessage) (json.RawMessage, error)

// codecRequest decodes payload as P and encodes it again.
func codecRequest[P ocpp21j.RequestPayload](
	payload json.RawMessage,
) (json.RawMessage, error) {
	message, err := ocpp21j.DecodeRequest[P](payload)
	if err != nil {
		return nil, err
	}

	encoded, err := ocpp21j.EncodeRequest(message)
	if err != nil {
		return nil, fmt.Errorf("encode: %w", err)
	}

	return encoded, nil
}

// codecResponse decodes payload as P and encodes it again.
func codecResponse[P ocpp21j.ResponsePayload](
	payload json.RawMessage,
) (json.RawMessage, error) {
	message, err := ocpp21j.DecodeResponse[P](payload)
	if err != nil {
		return nil, err
	}

	encoded, err := ocpp21j.EncodeResponse(message)
	if err != nil {
		return nil, fmt.Errorf("encode: %w", err)
	}

	return encoded, nil
}

// FuzzPayloads decodes random JSON text as the Payload of a message. The
// decoder either returns a *PayloadError that wraps ErrInvalidMessage, or a
// message that encodes to JSON text that decodes and encodes to the same
// JSON text again.
func FuzzPayloads(f *testing.F) {
	codecs := payloadCodecs()
	names := slices.Sorted(maps.Keys(codecs))

	for index, name := range names {
		for _, seed := range payloadSeeds(f, name) {
			f.Add(uint8(index), seed)
		}
	}

	f.Fuzz(func(t *testing.T, index uint8, data []byte) {
		name := names[int(index)%len(names)]
		checkCodec(t, name, codecs[name], data)
	})
}

// checkCodec checks the codec of name with data.
func checkCodec(t *testing.T, name string, run codec, data []byte) {
	t.Helper()

	encoded, err := run(data)
	if err != nil {
		requirePayloadError(t, name, err)

		return
	}

	again, err := run(encoded)
	if err != nil {
		t.Fatalf("%s: decode of %s: %v", name, encoded, err)
	}

	if !bytes.Equal(encoded, again) {
		t.Fatalf("%s: %s encodes to %s", name, encoded, again)
	}
}

// payloadSeeds returns the full JSON text of name and a few broken ones.
func payloadSeeds(f *testing.F, name string) [][]byte {
	f.Helper()

	files, err := filepath.Glob(filepath.Join(fullDir, name+"*.json"))
	if err != nil {
		f.Fatal(err)
	}

	seeds := [][]byte{
		[]byte(`{}`),
		[]byte(payloadNullSeed),
		[]byte(`[]`),
		[]byte(`{"customData":{"vendorId":"v"}}`),
	}

	for _, file := range files {
		base := strings.TrimSuffix(filepath.Base(file), ".json")
		if base != name && !strings.HasPrefix(base, name+".") {
			continue
		}

		data, readErr := os.ReadFile( //nolint:gosec // A file of testdata.
			file,
		)
		if readErr != nil {
			f.Fatal(readErr)
		}

		seeds = append(seeds, data, data[:len(data)/half])
	}

	return seeds
}

// requirePayloadError fails t unless err is a *PayloadError that wraps
// ErrInvalidMessage.
func requirePayloadError(t *testing.T, name string, err error) {
	t.Helper()

	var payloadErr *ocpp21j.PayloadError
	if !errors.As(err, &payloadErr) {
		t.Fatalf("%s: %T is not a *PayloadError: %v", name, err, err)
	}

	if !errors.Is(err, ocpp21j.ErrInvalidMessage) {
		t.Fatalf("%s: %v does not wrap ErrInvalidMessage", name, err)
	}

	if payloadErr.ErrorCode.String() == "" {
		t.Fatalf("%s: %v has no ErrorCode", name, err)
	}
}
