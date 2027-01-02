//go:build !unit && !integration

package ocpp21j_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/evcorehq/ocpp21j"
	"github.com/evcorehq/ocpp21messages/setchargingprofile"
)

// localProfile is a SetChargingProfileRequest. It needs the startSchedule, and
// the JSON of more fields of the chargingSchedule.
const localProfile = `{"evseId":1,"chargingProfile":{"id":1,"stackLevel":0,` +
	`"chargingProfilePurpose":"TxDefaultProfile",` +
	`"chargingProfileKind":"Absolute",` +
	`"validFrom":"2026-07-01T00:00:00+02:00",` +
	`"chargingSchedule":[{"id":1,"chargingRateUnit":"W",` +
	`"startSchedule":"%s"%s,` +
	`"priceLevelSchedule":{"timeAnchor":"2026-07-25T12:00:00+02:00",` +
	`"priceScheduleId":1,"numberOfPriceLevels":1,` +
	`"priceLevelScheduleEntries":[{"duration":60,"priceLevel":1}]},` +
	`"chargingSchedulePeriod":[{"startPeriod":0,"limit":1000}]}]}}`

// TestDecodeRequest_useLocalTime covers section 2.19: when useLocalTime is
// true, "disregard time zone offset in dateTime fields of
// ChargingScheduleType". So the hour of the text stays.
func TestDecodeRequest_useLocalTime(t *testing.T) {
	t.Parallel()

	const (
		local = `,"useLocalTime":true`
		utc   = "2026-07-25T08:00:00Z"
		text  = "2026-07-25T10:00:00+02:00"
	)

	tests := map[string]struct{ start, more, want string }{
		"local time":     {text, local, "2026-07-25T10:00:00Z"},
		"no offset":      {utc, local, utc},
		"small letters":  {"2026-07-25t08:00:00z", local, utc},
		"not local time": {text, `,"useLocalTime":false`, utc},
		"without field":  {text, "", utc},
		"negative offset": {
			"2026-07-25T10:00:00.5-05:30", local, "2026-07-25T10:00:00.5Z",
		},
		"another day in UTC": {
			"2026-07-25T00:30:00+02:00", local, "2026-07-25T00:30:00Z",
		},
		"leap second": {
			"2017-01-01T00:59:60+01:00", local, "2017-01-01T00:59:59Z",
		},
		"leap second of UTC": {
			"2016-12-31T23:59:60Z", local, "2016-12-31T23:59:60Z",
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			// validFrom and timeAnchor are no fields of the schedule itself,
			// so they have no local time.
			wantInProfile(t, test.start, test.more,
				`"validFrom":"2026-06-30T22:00:00Z"`,
				`"timeAnchor":"2026-07-25T10:00:00Z"`,
				`"startSchedule":"`+test.want+`"`)
		})
	}
}

// wantInProfile decodes localProfile, encodes it again, and checks that the
// Payload has the texts.
func wantInProfile(t *testing.T, start, more string, texts ...string) {
	t.Helper()

	request, err := ocpp21j.DecodeRequest[setchargingprofile.Request](
		json.RawMessage(fmt.Sprintf(localProfile, start, more)),
	)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}

	payload, err := ocpp21j.EncodeRequest(request)
	if err != nil {
		t.Fatalf("encode: %v", err)
	}

	for _, want := range texts {
		if !strings.Contains(string(payload), want) {
			t.Errorf("got %s, want %s", payload, want)
		}
	}
}

// TestDecodeRequest_wrongLocalTime covers an offset out of its range. It is
// wrong in local time too (section 3.1).
func TestDecodeRequest_wrongLocalTime(t *testing.T) {
	t.Parallel()

	payload := json.RawMessage(fmt.Sprintf(
		localProfile, "2026-07-25T10:00:00+25:00", `,"useLocalTime":true`,
	))

	_, err := ocpp21j.DecodeRequest[setchargingprofile.Request](payload)
	if err == nil {
		t.Fatal("got no error, want one for the offset +25:00")
	}
}
