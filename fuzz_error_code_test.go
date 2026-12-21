//go:build !functional && !integration

package ocpp21j_test

import (
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/evcorehq/ocpp21j"
)

// longGarbageLength is the length of a long garbage seed.
const longGarbageLength = 1000

// validCodes returns the 12 valid ErrorCode values from
// spec Table 9.
func validCodes() map[string]bool {
	return map[string]bool{
		"FormatViolation":               true,
		"GenericError":                  true,
		"InternalError":                 true,
		"MessageTypeNotSupported":       true,
		"NotImplemented":                true,
		"NotSupported":                  true,
		"OccurrenceConstraintViolation": true,
		"PropertyConstraintViolation":   true,
		"ProtocolError":                 true,
		"RpcFrameworkError":             true,
		"SecurityError":                 true,
		"TypeConstraintViolation":       true,
	}
}

// errorCodeSeeds returns the valid codes plus case variations,
// near-misses and garbage for FuzzParseErrorCode.
func errorCodeSeeds() []string {
	return slices.AppendSeq([]string{
		"notimplemented",
		"NOTIMPLEMENTED",
		"notImplemented",
		"genericerror",
		"GENERICERROR",
		"NotImplemente",
		"NotImplementedd",
		"OccurenceConstraintViolation",
		"FormationViolation",
		"Generic Error",
		"Generic_Error",
		"",
		" ",
		"MadeUpError",
		nullSeed,
		"{}",
		strings.Repeat("x", longGarbageLength),
	}, maps.Keys(validCodes()))
}

// FuzzParseErrorCode feeds random strings to ParseErrorCode
// and verifies: never panics, accepts only Table 9 values,
// rejects everything else, round-trips through String().
func FuzzParseErrorCode(f *testing.F) {
	for _, seed := range errorCodeSeeds() {
		f.Add(seed)
	}

	valid := validCodes()

	f.Fuzz(func(t *testing.T, input string) {
		code, err := ocpp21j.ParseErrorCode(input)

		if (err == nil) != valid[input] {
			t.Fatalf(
				"input %q: valid=%t, err=%v",
				input, valid[input], err,
			)
		}

		if err == nil && code.String() != input {
			t.Fatalf(
				"round-trip failed: %q vs %q",
				input, code.String(),
			)
		}
	})
}
