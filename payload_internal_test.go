//go:build !functional && !integration

package ocpp21j

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/evcorehq/ocpp21messages/bootnotification"
	"github.com/evcorehq/ocpp21messages/datatransfer"
	"github.com/evcorehq/ocpp21messages/heartbeat"
	"github.com/evcorehq/ocpp21messages/notifyevent"
	"github.com/evcorehq/ocpp21messages/sendlocallist"
	types "github.com/evcorehq/ocpp21types"
)

// Payloads and fields of the tests.
const (
	bootStation = `"chargingStation":{"model":"m","vendorName":"v"}`
	bootStart   = `{"reason":"PowerUp",`
	bootModem   = bootStart + `"chargingStation":{"model":"m",` +
		`"vendorName":"v","modem":`
	bootResponse = `{"currentTime":"2026-01-02T03:04:05Z",` +
		`"status":"Accepted","interval":`
	listStart = `{"versionNumber":1,"updateType":"Differential",` +
		`"localAuthorizationList":`
	//nolint:gosec // An idToken, not a credential.
	listToken = `{"idToken":{"idToken":"a","type":"Central"}}`
	fieldList = "localAuthorizationList"
	fieldItem = fieldList + "[0]"
	fieldIntv = "interval"
	fieldData = "data"
	textOpen  = `{`
	textClose = `}`
	vendor    = "v"
	thirty    = 30
	// onlyVendor is a DataTransferRequest with vendorId only.
	onlyVendor = `{"vendorId":"v"}`
	// errUnexpected is the message for an unexpected error.
	errUnexpected = "unexpected error: %v"
)

// Short names of the ErrorCode values that the tests expect.
const (
	codeFormat     = ErrorCodeFormatViolation
	codeOccurrence = ErrorCodeOccurrenceConstraintViolation
	codeProperty   = ErrorCodePropertyConstraintViolation
	codeProtocol   = ErrorCodeProtocolError
	codeType       = ErrorCodeTypeConstraintViolation
)

// fault is the ErrorCode and Field of a *PayloadError that a test expects.
type fault struct {
	code  ErrorCode
	field string
}

// faultTest is a Payload and the faults that decoding it must report.
type faultTest struct {
	name    string
	payload string
	want    []fault
}

// faultsOf returns the ErrorCode and Field of each *PayloadError in err.
func faultsOf(err error) []fault {
	joined, isJoined := err.(interface{ Unwrap() []error })
	if !isJoined {
		return nil
	}

	faults := make([]fault, noItems, len(joined.Unwrap()))

	for _, cause := range joined.Unwrap() {
		payloadErr, _ := errors.AsType[*PayloadError](cause)
		faults = append(faults, fault{payloadErr.ErrorCode, payloadErr.Field})
	}

	return faults
}

// requireFaults fails the test if err does not hold exactly want.
func requireFaults(t *testing.T, err error, want ...fault) {
	t.Helper()

	got := faultsOf(err)
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v (%v)", got, want, err)
	}

	for index := range want {
		if got[index] != want[index] {
			t.Fatalf("got %v, want %v (%v)", got, want, err)
		}
	}
}

// runFaultTests decodes each Payload of tests with decode.
func runFaultTests(
	t *testing.T,
	tests []faultTest,
	decode func(json.RawMessage) error,
) {
	t.Helper()

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			requireFaults(
				t,
				decode(json.RawMessage(test.payload)),
				test.want...)
		})
	}
}

// decodeBoot decodes a BootNotificationRequest.
func decodeBoot(payload json.RawMessage) error {
	_, err := DecodeRequest[bootnotification.Request](payload)

	return err
}

// decodeLocalList decodes a SendLocalListRequest.
func decodeLocalList(payload json.RawMessage) error {
	_, err := DecodeRequest[sendlocallist.Request](payload)

	return err
}

func TestDecodeRequest_payloadFaults(t *testing.T) {
	t.Parallel()

	format := []fault{{codeFormat, ""}}

	runFaultTests(t, []faultTest{
		{"invalid JSON", textOpen, format},
		{"invalid UTF-8", "{\"a\":\"\xff\"}", format},
		{"array", `[]`, format},
		{"number", ` 1 `, format},
		{"missing fields", `null`, []fault{
			{codeOccurrence, "reason"}, {codeOccurrence, "chargingStation"},
		}},
		{"extra fields", bootStart + bootStation + `,"b":1,"a":2}`, []fault{
			{codeProtocol, "a"}, {codeProtocol, "b"},
		}},
	}, decodeBoot)
}

func TestDecodeRequest_fieldFaults(t *testing.T) {
	t.Parallel()

	runFaultTests(t, []faultTest{
		{
			"enumeration", `{"reason":"Nope",` + bootStation + `}`,
			[]fault{{codeProperty, "reason"}},
		},
		{
			"class not object", bootStart + `"chargingStation":[]}`,
			[]fault{{codeType, "chargingStation"}},
		},
		{
			"empty optional null", bootModem + `null}}`,
			[]fault{{codeType, "chargingStation.modem"}},
		},
		{
			"empty optional object", bootModem + `{ }}}`,
			[]fault{{codeType, "chargingStation.modem"}},
		},
		{
			"customData without vendorId",
			bootStart + bootStation + `,"customData":{"x":1}}`,
			[]fault{{codeOccurrence, "customData.vendorId"}},
		},
		{
			"customData not object",
			bootStart + bootStation + `,"customData":"x"}`,
			[]fault{{codeType, "customData"}},
		},
	}, decodeBoot)
}

func TestDecodeRequest_listFaults(t *testing.T) {
	t.Parallel()

	runFaultTests(t, []faultTest{
		{
			"message rule",
			listStart + `[` + listToken + `,` + listToken + `]}`,
			[]fault{{codeProperty, fieldList + "[1].idToken"}},
		},
		{
			"class rule", listStart + `[{"idToken":{"idToken":"a",` +
				`"type":"Central"},"idTokenInfo":{"status":"Accepted",` +
				`"language1":"en","language2":"en"}}]}`,
			[]fault{{codeProperty, fieldItem + ".idTokenInfo.language2"}},
		},
		{"empty list", listStart + `[]}`, []fault{{codeType, fieldList}}},
		{"not array", listStart + `{"a":1}}`, []fault{{codeType, fieldList}}},
		{"item fault", listStart + `[1]}`, []fault{{codeType, fieldItem}}},
	}, decodeLocalList)
}

func TestDecodeRequest_noFields(t *testing.T) {
	t.Parallel()

	for _, payload := range []string{jsonNull, `{}`, " {\n} "} {
		_, err := DecodeRequest[heartbeat.Request](json.RawMessage(payload))
		if err != nil {
			t.Fatalf("%q: %v", payload, err)
		}
	}
}

func TestDecodeRequest_twoItems(t *testing.T) {
	t.Parallel()

	second := strings.ReplaceAll(listToken, `"a"`, `"b"`)
	payload := listStart + `[` + listToken + `,` + second + `]}`

	request, err := DecodeRequest[sendlocallist.Request](
		json.RawMessage(payload),
	)
	if err != nil {
		t.Fatalf(errUnexpected, err)
	}

	data, err := EncodeRequest(request)
	if err != nil || string(data) != payload {
		t.Fatalf("got %s, %v; want %s", data, err, payload)
	}
}

// A Payload of 1 MiB can have hundreds of thousands of faults. The error joins
// the first 100, in the lists and in the fields that no class has.
func TestDecodeRequest_joinsAtMost100Faults(t *testing.T) {
	t.Parallel()

	const (
		want = 100
		many = 150
	)

	items := strings.Repeat("{},", many) + `{}]}`

	var names strings.Builder
	for number := range many {
		_, _ = fmt.Fprintf(&names, `"x%d":1,`, number)
	}

	for name, payload := range map[string]string{
		"items":  `{"eventData":[` + items,
		"fields": textOpen + names.String() + `"y":1}`,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			_, err := DecodeRequest[notifyevent.Request](
				json.RawMessage(payload),
			)
			if got := len(faultsOf(err)); got != want {
				t.Errorf("the error joins %d faults, want %d", got, want)
			}
		})
	}
}

func TestDecodeResponse_integer(t *testing.T) {
	t.Parallel()

	for _, number := range []string{"30", "3.0e1", "300E-1", "30.000"} {
		response, err := DecodeResponse[bootnotification.Response](
			json.RawMessage(bootResponse + number + textClose),
		)
		if err != nil || response.Interval().Value() != thirty {
			t.Fatalf("%s: got %v, %v", number, response.Interval(), err)
		}
	}

	for _, number := range []string{
		"-0", "0e101", "2147483647", "-2147483648",
	} {
		_, err := DecodeResponse[bootnotification.Response](
			json.RawMessage(bootResponse + number + textClose),
		)
		if err != nil {
			t.Fatalf("%s: %v", number, err)
		}
	}
}

func TestDecodeResponse_integerFaults(t *testing.T) {
	t.Parallel()

	wrongType := []fault{{codeType, fieldIntv}}

	runFaultTests(t, []faultTest{
		{"too large", bootResponse + "2147483648}", []fault{
			{codeProperty, fieldIntv},
		}},
		{"fraction", bootResponse + "3.5}", wrongType},
		{"large exponent", bootResponse + "1e999}", []fault{
			{codeProperty, fieldIntv},
		}},
		{"string", bootResponse + `"30"}`, wrongType},
		{"boolean", bootResponse + "true}", wrongType},
	}, func(payload json.RawMessage) error {
		_, err := DecodeResponse[bootnotification.Response](payload)

		return err
	})
}

func TestDecodeRequest_anyType(t *testing.T) {
	t.Parallel()

	request, err := DecodeRequest[datatransfer.Request](
		json.RawMessage(`{"vendorId":"v","data":[1, "a"]}`),
	)
	if err != nil || string(request.Data()) != `[1, "a"]` {
		t.Fatalf("got %s, %v", request.Data(), err)
	}

	_, err = DecodeRequest[datatransfer.Request](
		json.RawMessage(`{"vendorId":"v","data":null}`),
	)
	requireFaults(t, err, fault{codeType, fieldData})
}

// dataTransfer returns a DataTransferRequest with data and customData.
func dataTransfer(
	data json.RawMessage,
	custom *types.CustomDataType,
) datatransfer.Request {
	vendorId, _ := types.NewString255(vendor)

	return datatransfer.NewRequest(datatransfer.RequestFields{
		MessageId: nil, Data: data, VendorId: vendorId, CustomData: custom,
	})
}

func TestEncodeRequest_anyType(t *testing.T) {
	t.Parallel()

	for _, test := range []struct{ data, want string }{
		{"", onlyVendor},
		{jsonNull, onlyVendor},
		{"{ }", onlyVendor},
		{"[]", onlyVendor},
		{" [1, {\"a\" : true}] ", `{"data":[1,{"a":true}],"vendorId":"v"}`},
	} {
		got, err := EncodeRequest(
			dataTransfer(json.RawMessage(test.data), nil),
		)
		if err != nil || string(got) != test.want {
			t.Fatalf("got %s, %v; want %s", got, err, test.want)
		}
	}

	_, err := EncodeRequest(dataTransfer(json.RawMessage(textOpen), nil))
	requireFaults(t, err, fault{codeFormat, fieldData})
}

func TestEncodeRequest_customData(t *testing.T) {
	t.Parallel()

	vendorId, _ := types.NewString255(vendor)
	custom := types.NewCustomDataType(types.CustomDataTypeFields{
		VendorId: vendorId,
		Properties: map[string]json.RawMessage{
			"vendorId": json.RawMessage(`"w"`),
			"b":        json.RawMessage(`"\u00e9"`),
			"a":        json.RawMessage(textOpen),
		},
	})

	_, err := EncodeRequest(dataTransfer(nil, &custom))
	requireFaults(t, err,
		fault{codeFormat, "customData.a"},
		fault{codeFormat, "customData.vendorId"},
	)
}

// A name that is not UTF-8 is refused. Written as U+FFFD, two names can become
// one.
func TestEncodeRequest_customDataNameNotUTF8(t *testing.T) {
	t.Parallel()

	vendorId, _ := types.NewString255(vendor)
	custom := types.NewCustomDataType(types.CustomDataTypeFields{
		VendorId:   vendorId,
		Properties: map[string]json.RawMessage{"a\xff": json.RawMessage("1")},
	})

	_, err := EncodeRequest(dataTransfer(nil, &custom))
	requireFaults(t, err, fault{codeFormat, "customData"})
}

func TestEncodeResponse_zeroValue(t *testing.T) {
	t.Parallel()

	_, err := EncodeResponse(bootnotification.Response{})
	requireFaults(t, err, fault{codeOccurrence, "status"})
}

func TestAppendString(t *testing.T) {
	t.Parallel()

	got := string(appendString(nil, "a\"\\\n\x01\xffé<"))
	if want := `"a\"\\\u000a\u0001\ufffdé<"`; got != want {
		t.Fatalf("got %s, want %s", got, want)
	}
}

// testObject returns an object with no fields and a new decoder.
func testObject() *object {
	return &object{
		dec: newDecoder(), path: "", section: "", fields: nil,
	}
}

func TestBoolean(t *testing.T) {
	t.Parallel()

	obj := testObject()

	for _, test := range []struct {
		raw       string
		value, ok bool
	}{
		{jsonTrue, true, true},
		{jsonFalse, false, true},
		{"1", false, false},
	} {
		value, ok := boolean(obj, "", json.RawMessage(test.raw))
		if value != test.value || ok != test.ok {
			t.Fatalf("%s: got %v %v", test.raw, value, ok)
		}
	}

	out := &jsonWriter{buf: nil, dec: *newDecoder()}
	writeBoolean(out, "", true)

	if string(out.buf) != jsonTrue {
		t.Fatalf("got %s", out.buf)
	}
}

func TestDecimal(t *testing.T) {
	t.Parallel()

	obj := testObject()

	for raw, want := range map[string]string{
		"1.5e1": "15",
		"-1.5":  "-1.5",
		`"1"`:   "",
		"1e999": "",
	} {
		value, ok := decimal(obj, "", json.RawMessage(raw))
		if ok != (want != "") || (ok && value.String() != want) {
			t.Fatalf("%s: got %v %v", raw, value, ok)
		}
	}
}

func TestDecimalNotation(t *testing.T) {
	t.Parallel()

	for input, want := range map[string]string{
		"5":         "5",
		"1.5e1":     "15",
		"15E-1":     "1.5",
		"-1.5e-2":   "-0.015",
		"1.5e3":     "1500",
		"2e0":       "2",
		"1e101":     "1e101",
		"0e500":     "0",
		"-0.0E-500": "0",
		"1e500":     "1e500",
		"1ex":       "1ex",
	} {
		if got := decimalNotation(input); got != want {
			t.Fatalf("%s: got %s, want %s", input, got, want)
		}
	}
}

func TestList_maxItems(t *testing.T) {
	t.Parallel()

	const (
		minItems = 1
		maxItems = 2
	)

	obj := testObject()
	parse := list(typeInteger, "1..2", minItems, maxItems, integer)

	if _, ok := parse(obj, fieldList, json.RawMessage(`[1,2,3]`)); ok {
		t.Fatal("expected a fault")
	}

	requireFaults(t, obj.dec.err(), fault{codeOccurrence, fieldList})
}

func TestBuildFault(t *testing.T) {
	t.Parallel()

	if buildFault(types.ErrEmptyValue) != codeOccurrence ||
		buildFault(types.ErrInvalidValue) != codeProperty {
		t.Fatal("wrong ErrorCode")
	}
}

func TestJoinPath(t *testing.T) {
	t.Parallel()

	const (
		path  = "p"
		field = "f"
	)

	for _, test := range []struct{ path, field, want string }{
		{path, "", path},
		{"", field, field},
		{path, "[0]", path + "[0]"},
		{path, field, path + "." + field},
	} {
		if got := joinPath(test.path, test.field); got != test.want {
			t.Fatalf("got %s, want %s", got, test.want)
		}
	}
}
