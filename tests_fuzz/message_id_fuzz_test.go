//go:build fuzz

package fuzz

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/evcorehq/ocpp21j"
)

const (
	// maxMessageIdLength is the maximum length of a MessageId (Table 4).
	maxMessageIdLength = 36
	// oneCharacter is the shortest valid MessageId seed.
	oneCharacter = "a"
	// oneMore is the step from a length to the next length.
	oneMore = 1
	// nullSeed is the JSON literal null, used as a seed text.
	nullSeed = "null"
)

// FuzzNewMessageId feeds random strings to NewMessageId and
// verifies: never panics, accepts valid UTF-8 (section 4.1.2)
// of at most 36 characters (Table 4), and round-trips through
// String().
func FuzzNewMessageId(f *testing.F) {
	for _, seed := range messageIdSeeds() {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, input string) {
		messageId, err := ocpp21j.NewMessageId(input)

		shouldBeValid := utf8.ValidString(input) &&
			utf8.RuneCountInString(input) <= maxMessageIdLength

		if (err == nil) != shouldBeValid {
			t.Fatalf(
				"input %q (len=%d): valid=%t, err=%v",
				input, len(input), shouldBeValid, err,
			)
		}

		if err == nil && messageId.String() != input {
			t.Fatalf(
				"round-trip failed: %q vs %q",
				input, messageId.String(),
			)
		}
	})
}

// messageIdSeeds returns valid, boundary and special-character
// seeds for FuzzNewMessageId.
func messageIdSeeds() []string {
	return []string{
		"19223201",
		"550e8400-e29b-41d4-a716-446655440000",
		oneCharacter,
		strings.Repeat(oneCharacter, maxMessageIdLength),
		"",
		strings.Repeat(oneCharacter, maxMessageIdLength+oneMore),
		strings.Repeat(oneCharacter, maxMessageIdLength-oneMore),
		"id with spaces",
		"id\twith\ttabs",
		"id\nwith\nnewlines",
		"ñoño",
		"\xff\xfe invalid UTF-8",
		"\x00\x01\x02",
		nullSeed,
		"{}",
	}
}
