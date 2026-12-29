//go:build !functional && !integration

package ocpp21j_test

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/evcorehq/ocpp21j"
	"github.com/evcorehq/ocpp21messages/bootnotification"
	"github.com/evcorehq/ocpp21messages/costupdated"
	types "github.com/evcorehq/ocpp21types"
)

func TestPayloadError_Error(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		err  ocpp21j.PayloadError
		want string
	}{
		{
			ocpp21j.PayloadError{
				Field:     "reason",
				Value:     `"Nope"`,
				ErrorCode: ocpp21j.ErrorCodePropertyConstraintViolation,
				Rule:      "Required. This contains the reason.",
				Section:   "OCPP 2.1 Part 2 Messages 1.5.1",
				Err:       nil,
			},
			"reason: invalid OCPP-J payload (PropertyConstraintViolation, " +
				"6 bytes): " +
				"required. This contains the reason " +
				"(OCPP 2.1 Part 2 Messages 1.5.1)",
		},
		{
			ocpp21j.PayloadError{
				Field:     "",
				Value:     "",
				ErrorCode: ocpp21j.ErrorCodeFormatViolation,
				Rule:      "",
				Section:   "",
				Err:       nil,
			},
			"invalid OCPP-J payload (FormatViolation)",
		},
	} {
		if got := test.err.Error(); got != test.want {
			t.Fatalf(errFmtGotWantQ, got, test.want)
		}
	}
}

func TestPayloadError_Unwrap(t *testing.T) {
	t.Parallel()

	_, err := ocpp21j.DecodeRequest[bootnotification.Request](
		json.RawMessage(`{"reason":"Nope","chargingStation":` +
			`{"model":"m","vendorName":"v"}}`),
	)
	if !errors.Is(err, ocpp21j.ErrInvalidMessage) ||
		!errors.Is(err, types.ErrInvalidValue) {
		t.Fatalf(errFmtUnexpected, err)
	}

	_, err = ocpp21j.DecodeRequest[bootnotification.Request](
		json.RawMessage(`{}`),
	)
	if !errors.Is(err, ocpp21j.ErrInvalidMessage) ||
		errors.Is(err, types.ErrEmptyValue) {
		t.Fatalf(errFmtUnexpected, err)
	}
}

// A decimal sent towards the Charging Station has at most six decimal places
// (Part 2, Generic, section 2.1.4).
func TestDecodeRequest_decimalPlaces(t *testing.T) {
	t.Parallel()

	_, err := ocpp21j.DecodeRequest[costupdated.Request](
		json.RawMessage(`{"totalCost":1.123456,"transactionId":"T1"}`),
	)
	if err != nil {
		t.Fatalf(errFmtUnexpected, err)
	}

	_, err = ocpp21j.DecodeRequest[costupdated.Request](
		json.RawMessage(`{"totalCost":1.1234567,"transactionId":"T1"}`),
	)

	var broken *ocpp21j.PayloadError
	if !errors.As(err, &broken) || broken.Field != "totalCost" ||
		broken.ErrorCode != ocpp21j.ErrorCodePropertyConstraintViolation {
		t.Fatalf(errFmtUnexpected, err)
	}
}
