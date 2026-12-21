//go:build !functional && !integration

package ocpp21j_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/evcorehq/ocpp21j"
)

const (
	// maxIdentityLength is the maximum of section 3.1.1, in characters.
	maxIdentityLength = 48
	// section311 is the section of the connection URL.
	section311 = "3.1.1"
	// fieldIdentity is the Field of an identity error.
	fieldIdentity = "ChargingStationIdentity"
	// identityChar is a valid identity character.
	identityChar = "x"
	// oneError is the number of errors of a value that breaks one rule.
	oneError = 1
)

// checkIdentityErr fails the test unless err holds an identity error.
func checkIdentityErr(t *testing.T, err error) {
	t.Helper()

	if !errors.Is(err, ocpp21j.ErrInvalidChargingStationIdentity) {
		t.Fatalf("expected ErrInvalidChargingStationIdentity, got %v", err)
	}

	validationErr := validationError(t, err)
	if validationErr.Field != fieldIdentity ||
		validationErr.Section != section311 {
		t.Fatalf("unexpected error: %+v", validationErr)
	}
}

func TestNewChargingStationIdentity_specExamples(t *testing.T) {
	t.Parallel()

	for _, value := range []string{"CS001", "RDAM|123"} {
		identity, err := ocpp21j.NewChargingStationIdentity(value)
		if err != nil {
			t.Fatalf(errFmtUnexpected, err)
		}

		if identity.Value() != value || identity.String() != value {
			t.Fatalf(errFmtGotWantQ, identity.Value(), value)
		}
	}
}

func TestNewChargingStationIdentity_characterSet(t *testing.T) {
	t.Parallel()

	value := "azAZ09*-_=+|@."

	_, err := ocpp21j.NewChargingStationIdentity(value)
	if err != nil {
		t.Fatalf(errFmtUnexpected, err)
	}
}

func TestNewChargingStationIdentity_empty(t *testing.T) {
	t.Parallel()

	// identifierString states no minimum length.
	identity, err := ocpp21j.NewChargingStationIdentity("")
	if err != nil || identity.Value() != "" {
		t.Fatalf(errFmtUnexpected, err)
	}
}

func TestNewChargingStationIdentity_maximumLength(t *testing.T) {
	t.Parallel()

	_, err := ocpp21j.NewChargingStationIdentity(
		strings.Repeat(identityChar, maxIdentityLength),
	)
	if err != nil {
		t.Fatalf(errFmtUnexpected, err)
	}
}

func TestNewChargingStationIdentity_tooLong(t *testing.T) {
	t.Parallel()

	_, err := ocpp21j.NewChargingStationIdentity(
		strings.Repeat(identityChar, maxIdentityLength+oneMore),
	)
	checkIdentityErr(t, err)
}

func TestNewChargingStationIdentity_colon(t *testing.T) {
	t.Parallel()

	_, err := ocpp21j.NewChargingStationIdentity("CS:001")
	checkIdentityErr(t, err)

	// The colon is in the identifierString set, so it breaks the colon
	// rule only.
	if validationError(t, err).Rule == "" {
		t.Fatal("want the rule text")
	}

	joined, isJoined := err.(interface{ Unwrap() []error })
	if !isJoined || len(joined.Unwrap()) != oneError {
		t.Fatalf("expected one error, got %v", err)
	}
}

func TestNewChargingStationIdentity_outsideCharacterSet(t *testing.T) {
	t.Parallel()

	for _, value := range []string{
		"CS 001", "CS/001", "CS%7C001", "CSé", "CS\x00", "CS\xff", "#",
	} {
		_, err := ocpp21j.NewChargingStationIdentity(value)
		checkIdentityErr(t, err)
	}
}

func TestNewChargingStationIdentity_reportsEveryRule(t *testing.T) {
	t.Parallel()

	_, err := ocpp21j.NewChargingStationIdentity(
		"/:" + strings.Repeat(identityChar, maxIdentityLength),
	)

	joined, isJoined := err.(interface{ Unwrap() []error })
	if !isJoined || len(joined.Unwrap()) != threeErrors {
		t.Fatalf("expected three joined errors, got %v", err)
	}
}

func TestChargingStationIdentity_Equal(t *testing.T) {
	t.Parallel()

	upper, upperErr := ocpp21j.NewChargingStationIdentity("CS001")
	lower, lowerErr := ocpp21j.NewChargingStationIdentity("cs001")
	other, otherErr := ocpp21j.NewChargingStationIdentity("CS002")

	err := errors.Join(upperErr, lowerErr, otherErr)
	if err != nil {
		t.Fatalf(errFmtUnexpected, err)
	}

	if !upper.Equal(lower) || upper.Equal(other) {
		t.Fatal("Equal must ignore case and nothing else")
	}
}
