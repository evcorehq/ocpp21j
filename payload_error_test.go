//go:build !functional && !integration

package ocpp21j_test

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/evcorehq/ocpp21j"
	"github.com/evcorehq/ocpp21messages/bootnotification"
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
