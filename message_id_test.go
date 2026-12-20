//go:build !functional && !integration

package ocpp21j_test

import (
	"strings"
	"testing"

	"github.com/evcorehq/ocpp21j"
)

const (
	// maxMessageIdLength is the maximum of Table 4, in characters.
	maxMessageIdLength = 36
	// sampleGUID is a GUID, the reason for the maximum of Table 4.
	sampleGUID = "550e8400-e29b-41d4-a716-446655440000"
	// oneMore is the step from the maximum to a length that is too long.
	oneMore = 1
	// twoByteCharacter is a character of two bytes in UTF-8.
	twoByteCharacter = "é"
)

func TestNewMessageId_guid(t *testing.T) {
	t.Parallel()

	messageId := mustMessageId(t, sampleGUID)
	if messageId.Value() != sampleGUID {
		t.Fatalf(errFmtGotWantQ, messageId.Value(), sampleGUID)
	}
}

func TestNewMessageId_empty(t *testing.T) {
	t.Parallel()

	// Table 4 states a maximum and no minimum.
	messageId := mustMessageId(t, "")
	if messageId != (ocpp21j.MessageId{}) {
		t.Fatalf("got %q, want the zero value", messageId)
	}
}

func TestNewMessageId_maximum(t *testing.T) {
	t.Parallel()

	mustMessageId(t, strings.Repeat("x", maxMessageIdLength))
}

func TestNewMessageId_tooLong(t *testing.T) {
	t.Parallel()

	value := strings.Repeat("x", maxMessageIdLength+oneMore)

	_, err := ocpp21j.NewMessageId(value)
	checkFieldSection(t, err, fieldMessageId, section414)

	if validationError(t, err).Value != value {
		t.Fatal("Value must hold the rejected input")
	}
}

func TestNewMessageId_countsCharacters(t *testing.T) {
	t.Parallel()

	// 36 characters of 2 bytes each: 72 bytes, but 36 characters.
	mustMessageId(t, strings.Repeat(twoByteCharacter, maxMessageIdLength))
}

func TestNewMessageId_tooManyCharacters(t *testing.T) {
	t.Parallel()

	value := strings.Repeat(twoByteCharacter, maxMessageIdLength+oneMore)

	_, err := ocpp21j.NewMessageId(value)
	checkFieldSection(t, err, fieldMessageId, section414)
}

func TestMessageId_String(t *testing.T) {
	t.Parallel()

	if got := mustMessageId(t, sampleId).String(); got != sampleId {
		t.Fatalf(errFmtGotWantQ, got, sampleId)
	}
}

func TestMessageId_comparable(t *testing.T) {
	t.Parallel()

	first := mustMessageId(t, sampleId)
	second := mustMessageId(t, sampleId)

	if first != second {
		t.Fatal("two MessageIds with the same value must be equal")
	}
}
