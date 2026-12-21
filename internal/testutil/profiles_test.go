//go:build !functional && !integration

package testutil_test

import (
	"testing"

	"github.com/evcorehq/ocpp21j/internal/testutil"
	types "github.com/evcorehq/ocpp21types"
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
