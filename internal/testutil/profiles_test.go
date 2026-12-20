package testutil_test

import (
	"testing"

	types "github.com/aasanchez/ocpp21types"
	"github.com/evcorehq/ocpp21j/internal/testutil"
)

func TestTxProfile(t *testing.T) {
	t.Parallel()

	testutil.RequireEqual(
		t,
		"ChargingProfilePurpose",
		testutil.TxProfile().ChargingProfilePurpose(),
		types.ChargingProfilePurposeEnumTypeTxProfile,
	)
}
