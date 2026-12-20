//go:build race

package race

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/evcorehq/ocpp21j"
)

const (
	// fullDir holds a JSON text with every field set for each message.
	fullDir = "../tests/testdata/full"
	// workers is the number of goroutines that share one payload.
	workers = 8
)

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

// TestRace_Payloads decodes and encodes the full JSON text of each message
// from many goroutines at once. The codec shares no state between calls,
// so every goroutine gets the same JSON text.
func TestRace_Payloads(t *testing.T) {
	t.Parallel()

	codecs := payloadCodecs()

	files, err := filepath.Glob(filepath.Join(fullDir, "*.json"))
	if err != nil {
		t.Fatal(err)
	}

	for _, file := range files {
		name := strings.TrimSuffix(filepath.Base(file), ".json")
		message, _, _ := strings.Cut(name, ".")

		t.Run(name, func(t *testing.T) {
			t.Parallel()

			run(t, codecs[message], file)
		})
	}
}

// run decodes and encodes the JSON text in file from many goroutines.
func run(t *testing.T, payloadCodec codec, file string) {
	t.Helper()

	payload, err := os.ReadFile( //nolint:gosec // A file of testdata.
		file,
	)
	if err != nil {
		t.Fatal(err)
	}

	want, err := payloadCodec(payload)
	if err != nil {
		t.Fatal(err)
	}

	results := make([]json.RawMessage, workers)

	var group sync.WaitGroup

	for worker := range workers {
		group.Go(func() {
			results[worker], _ = payloadCodec(payload)
		})
	}

	group.Wait()

	for worker, got := range results {
		if !bytes.Equal(got, want) {
			t.Fatalf("worker %d: %s, want %s", worker, got, want)
		}
	}
}
