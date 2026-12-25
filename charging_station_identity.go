package ocpp21j

import (
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"
)

// Compile-time interface verification.
var _ fmt.Stringer = (*ChargingStationIdentity)(nil)

// ErrInvalidChargingStationIdentity is the sentinel error for a Charging
// Station identity that breaks a rule of OCPP-J 2.1 section 3.1.1.
// [NewChargingStationIdentity] returns it wrapped in a [*ValidationError].
// Use [errors.Is] to check for it.
var ErrInvalidChargingStationIdentity = errors.New(
	"invalid OCPP-J Charging Station identity",
)

const (
	// fieldChargingStationIdentity is the Field of a [ValidationError] for
	// the identity.
	fieldChargingStationIdentity = "ChargingStationIdentity"
	// section311 is the section of the connection URL.
	section311 = "3.1.1"
	// maxIdentityLength is the maximum length of the identity, in
	// characters (section 3.1.1).
	maxIdentityLength = 48
	// identitySymbols are the symbols of the identifierString character set
	// (Part 2, section 2.1.4) without ':', which section 3.1.1 forbids.
	identitySymbols = "*-_=+|@."
	// identityTypeRule is the datatype rule of section 3.1.1. Part 2,
	// section 2.1.4 defines the character set of identifierString.
	identityTypeRule = "The Charging Station identity datatype is " +
		"identifierString"
	// identityColonRule is the colon rule of section 3.1.1.
	identityColonRule = "In addition, the colon \":\" character SHALL NOT be " +
		"used, because the unique identifier is also used for the basic " +
		"authentication username."
	// identityLengthRule is the length rule of section 3.1.1.
	identityLengthRule = "The maximum length of the Charging Station " +
		"identity is: 48 characters."
)

// ChargingStationIdentity is the identity of a Charging Station: the
// "string uniquely identifying the Charging Station" that the Charging
// Station appends, after a '/', to the path of the OCPP-J endpoint URL of
// the CSMS to make its connection URL. It is also the username of HTTP
// Basic authentication.
//
// Section 3.1.1 gives its rules: "The Charging Station identity datatype is
// identifierString", which "can only contain characters from the following
// character set: a-z, A-Z, 0-9, '*', '-', '_', '=', ':', '+', '|', '@', '.'"
// (Part 2, section 2.1.4). "In addition, the colon ":" character SHALL NOT
// be used", and "The maximum length of the Charging Station identity is: 48
// characters." The spec states no minimum, so the empty string is a valid
// identity, and so is the zero value ChargingStationIdentity{}.
//
// The identity is the decoded value, as the Charging Station gives it, for
// example "RDAM|123". In the connection URL it is percent-encoded, as in
// "wss://csms.example.com/ocppj/RDAM%7C123"; the application decodes the
// URL path before it calls [NewChargingStationIdentity].
//
// identifierString is case-insensitive: use [ChargingStationIdentity.Equal]
// to compare two identities as the spec does. The == operator compares
// case-sensitively.
//
// Spec: OCPP-J 2.1, section 3.1.1; OCPP 2.1 Edition 2, Part 2, section
// 2.1.4.
type ChargingStationIdentity struct {
	value string
}

// NewChargingStationIdentity returns the [ChargingStationIdentity] with the
// given value. It counts the length in characters (Unicode code points).
//
// It returns one error that joins a [*ValidationError] with Field
// "ChargingStationIdentity" that wraps [ErrInvalidChargingStationIdentity]
// for each rule of section 3.1.1 that value breaks:
//   - value holds a character outside the identifierString character set,
//     or is not valid UTF-8.
//   - value holds the colon ":".
//   - value has more than 48 characters.
func NewChargingStationIdentity(
	value string,
) (ChargingStationIdentity, error) {
	var errs []error

	withoutColon := strings.ReplaceAll(value, ":", "")
	if strings.ContainsFunc(withoutColon, isNotIdentityChar) ||
		!utf8.ValidString(value) {
		errs = append(errs, invalidIdentity(value, identityTypeRule))
	}

	if strings.Contains(value, ":") {
		errs = append(errs, invalidIdentity(value, identityColonRule))
	}

	if utf8.RuneCountInString(value) > maxIdentityLength {
		errs = append(errs, invalidIdentity(value, identityLengthRule))
	}

	err := errors.Join(errs...)
	if err != nil {
		return ChargingStationIdentity{}, err
	}

	return ChargingStationIdentity{value: value}, nil
}

// Value returns the identity as a string.
func (c ChargingStationIdentity) Value() string {
	return c.value
}

// String returns the identity as a string.
func (c ChargingStationIdentity) String() string {
	return c.value
}

// Equal reports whether c and other are the same identity, ignoring case.
// Part 2, section 2.1.4 says identifierString "is a case-insensitive
// dataType", so "CS001" and "cs001" are equal. A map key compares the same
// way as ==, so for a key that ignores case use strings.ToLower(c.String()).
func (c ChargingStationIdentity) Equal(other ChargingStationIdentity) bool {
	return strings.EqualFold(c.value, other.value)
}

// isNotIdentityChar reports whether char is outside the identifierString
// character set without ':'.
func isNotIdentityChar(char rune) bool {
	isLetter := char >= 'a' && char <= 'z' || char >= 'A' && char <= 'Z'
	isDigit := char >= '0' && char <= '9'

	return !isLetter && !isDigit && !strings.ContainsRune(identitySymbols, char)
}

// invalidIdentity returns a *ValidationError for the identity that wraps
// [ErrInvalidChargingStationIdentity].
func invalidIdentity(value, rule string) *ValidationError {
	return &ValidationError{
		Field:   fieldChargingStationIdentity,
		Value:   value,
		Rule:    rule,
		Section: section311,
		Err:     ErrInvalidChargingStationIdentity,

		MessageType: unknownMessageType,
		MessageId:   nil,
	}
}
