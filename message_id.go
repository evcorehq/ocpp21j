package ocpp21j

import (
	"fmt"
	"unicode/utf8"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*MessageId)(nil)

const (
	// maxMessageIdLength is the maximum length of a message ID, in
	// characters (Table 4).
	maxMessageIdLength = 36
	// messageIdRule is the restriction of Table 4.
	messageIdRule = "Unique message ID, maximum length of 36 characters, to " +
		"allow for UUIDs/GUIDs"
)

// MessageId is the message ID of a message: "The message ID serves to
// identify a request."
//
// Table 4 gives its datatype, string[36], and one restriction: "Unique
// message ID, maximum length of 36 characters, to allow for UUIDs/GUIDs".
// The spec states no minimum, so the empty string is a valid MessageId, and
// so is the zero value MessageId{}. Section 4.2.3 uses "-1" as the MessageId
// of a CALLERROR that answers a message whose MessageId cannot be read.
//
// Section 4.1.4 also states rules that need the history of a connection, so
// this package does not check them; the application does:
//   - "A message ID for any CALL or SEND message MUST be different from all
//     message IDs previously used by the same sender for any other CALL or
//     SEND message on any WebSocket connection using the same unique
//     Charging Station identifier."
//   - "A message ID for a CALLRESULT or CALLERROR message MUST be equal to
//     that of the CALL message that the CALLRESULT or CALLERROR message is a
//     response to."
//   - "A message ID for a CALLRESULTERROR message MUST be equal to that of
//     the CALLRESULT message that caused the CALLRESULTERROR message to be
//     sent."
//
// MessageId values are comparable with ==.
//
// Spec: OCPP-J 2.1, section 4.1.4, Table 4.
type MessageId struct {
	value string
}

// NewMessageId returns the [MessageId] with the given value. It counts the
// length in characters (Unicode code points), not in bytes.
//
// It returns a [*ValidationError] with Field "MessageId" that wraps
// [ErrInvalidMessage] if value is not valid UTF-8 (section 4.1.2) or has
// more than 36 characters (Table 4).
func NewMessageId(value string) (MessageId, error) {
	textErr := checkText(fieldMessageId, value)
	if textErr != nil {
		return MessageId{}, textErr
	}

	if utf8.RuneCountInString(value) > maxMessageIdLength {
		return MessageId{}, invalid(
			fieldMessageId, value, messageIdRule, section414,
		)
	}

	return MessageId{value: value}, nil
}

// Value returns the message ID as a string.
func (m MessageId) Value() string {
	return m.value
}

// String returns the message ID as a string.
func (m MessageId) String() string {
	return m.value
}
