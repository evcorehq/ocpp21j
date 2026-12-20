//go:build !unit && !integration

package ocpp21j_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

const (
	// workers is the number of goroutines that share one payload.
	workers = 8
)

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
