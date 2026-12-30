//go:build !functional && !integration

package ocpp21j_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/evcorehq/ocpp21j"
)

// encodingSection is the section of the character encoding.
const encodingSection = "4.1.2"

// specCall is the BootNotification example of section 4.2.1, as printed.
const specCall = `[2,
  "19223201",
  "BootNotification",
  {
    "reason": "PowerUp",
    "chargingStation": {
      "model": "SingleSocketCharger",
      "vendorName": "VendorX"
    }
  }
]`

// specCallResult is the BootNotification example of section 4.2.2.
const specCallResult = `[3,
  "19223201",
  {"currentTime": "2013-02-01T20:53:32.486Z", "interval": 300, ` +
	`"status": "Accepted"}
]`

// specCallError is the CALLERROR example of section 4.2.3.
const specCallError = `[4,
  "162376037",
  "NotSupported",
  "SetDisplayMessageRequest not supported",
  {}
]`

// parseErr returns the error of Parse(data), or fails the test if there is
// none.
func parseErr(t *testing.T, data string) error {
	t.Helper()

	message, err := ocpp21j.Parse([]byte(data))
	if err == nil {
		t.Fatalf("expected an error, got %#v", message)
	}

	//nolint:wrapcheck // The tests inspect the error that Parse returns.
	return err
}

func TestParse_specCall(t *testing.T) {
	t.Parallel()

	message, err := ocpp21j.Parse([]byte(specCall))
	if err != nil {
		t.Fatalf(errFmtUnexpected, err)
	}

	call, isCall := message.(ocpp21j.Call)
	if !isCall {
		t.Fatalf("got %T, want ocpp21j.Call", message)
	}

	if call.MessageId().Value() != sampleId ||
		call.Action() != ocpp21j.ActionBootNotification {
		t.Fatalf("unexpected Call: %+v", call)
	}
}

func TestParse_specCallResult(t *testing.T) {
	t.Parallel()

	message, err := ocpp21j.Parse([]byte(specCallResult))
	if err != nil {
		t.Fatalf(errFmtUnexpected, err)
	}

	if _, isResult := message.(ocpp21j.CallResult); !isResult {
		t.Fatalf("got %T, want ocpp21j.CallResult", message)
	}
}

func TestParse_specCallError(t *testing.T) {
	t.Parallel()

	message, err := ocpp21j.Parse([]byte(specCallError))
	if err != nil {
		t.Fatalf(errFmtUnexpected, err)
	}

	callError, isError := message.(ocpp21j.CallError)
	if !isError || callError.ErrorCode() != ocpp21j.ErrorCodeNotSupported ||
		callError.ErrorDescription() != errataDescription {
		t.Fatalf("unexpected message: %+v", message)
	}
}

func TestParse_roundTrip(t *testing.T) {
	t.Parallel()

	message, err := ocpp21j.Parse([]byte(errataWire))
	if err != nil {
		t.Fatalf(errFmtUnexpected, err)
	}

	if got := mustMarshal(t, message); got != errataWire {
		t.Fatalf(errFmtGotWantQ, got, errataWire)
	}
}

func TestParse_unknownAction(t *testing.T) {
	t.Parallel()

	// Table 9: an unknown Action is answered with NotImplemented, so the
	// Call must be readable.
	message, err := ocpp21j.Parse([]byte(`[2,"1","Unknown",{}]`))
	if err != nil {
		t.Fatalf(errFmtUnexpected, err)
	}

	call, isCall := message.(ocpp21j.Call)
	if !isCall || call.Action().IsValid() {
		t.Fatal("an unknown Action must not be valid")
	}
}

func TestParse_emptyMessageId(t *testing.T) {
	t.Parallel()

	message, err := ocpp21j.Parse([]byte(`[3,"",{}]`))
	if err != nil {
		t.Fatalf(errFmtUnexpected, err)
	}

	if message.MessageId().Value() != "" {
		t.Fatal("want the empty MessageId")
	}
}

func TestParse_invalidJSON(t *testing.T) {
	t.Parallel()

	checkFieldSection(t, parseErr(t, `[2,"1"`), fieldMessage, encodingSection)
}

// Half of a surrogate pair is a fault of one element. The error names the
// message when its MessageId is correct, so that the application can answer it.
func TestParse_halfOfAPair(t *testing.T) {
	t.Parallel()

	for _, test := range []struct{ data, field string }{
		{`[2,"1","DataTransfer",{"data":"\ud83d"}]`, "Payload"},
		{`[3,"1",{"data":"\ud83d"}]`, "Payload"},
		{`[2,"1","\ud83d",{}]`, "Action"},
		{`[4,"1","GenericError","\ud83d",{}]`, "ErrorDescription"},
		{`[4,"1","GenericError","",{"data":"\ud83d"}]`, "ErrorDetails"},
	} {
		err := parseErr(t, test.data)
		checkFieldSection(t, err, test.field, encodingSection)

		id := validationError(t, err).MessageId
		if id == nil || id.String() != "1" {
			t.Errorf("%s: MessageId = %v, want 1", test.data, id)
		}
	}

	err := parseErr(t, `[2,"\ud83d","Heartbeat",{}]`)
	checkFieldSection(t, err, "MessageId", encodingSection)
}

func TestParse_notAnArray(t *testing.T) {
	t.Parallel()

	checkFieldSection(t, parseErr(t, `{"a":1}`), fieldMessage, "4.1")
}

func TestParse_emptyArray(t *testing.T) {
	t.Parallel()

	checkFieldSection(t, parseErr(t, `[]`), fieldMessage, "4.1")
}

func TestParse_unsupportedMessageType(t *testing.T) {
	t.Parallel()

	for _, data := range []string{
		`[7,"1",{}]`, `[1,"1",{}]`, `[0,"1",{}]`, `["2","1","Heartbeat",{}]`,
		`[2.0,"1","Heartbeat",{}]`, `[-2,"1",{}]`, `[300,"1",{}]`,
	} {
		err := parseErr(t, data)
		if !errors.Is(err, ocpp21j.ErrUnsupportedMessageType) ||
			validationError(t, err).Field != "MessageTypeId" {
			t.Errorf("%s: got %v", data, err)
		}
	}
}

func TestParse_wrongLength(t *testing.T) {
	t.Parallel()

	sections := map[string]string{
		`[2,"1","Heartbeat"]`:            section421,
		`[2,"1","Heartbeat",{},{}]`:      section421,
		`[3,"1"]`:                        "4.2.2",
		`[3,"1",{},{}]`:                  "4.2.2",
		`[4,"1","GenericError",""]`:      section423,
		`[4,"1","GenericError","",{},1]`: section423,
		`[5,"1","GenericError",""]`:      section423,
		`[6,"1","Heartbeat"]`:            "4.2.4",
		`[6,"1","Heartbeat",{},{}]`:      "4.2.4",
	}

	for data, section := range sections {
		checkFieldSection(t, parseErr(t, data), fieldMessage, section)
	}
}

// The error does not count the elements of a long array.
func TestParse_manyElements(t *testing.T) {
	t.Parallel()

	const count = 1000

	err := parseErr(t, "[2"+strings.Repeat(",0", count)+"]")
	checkFieldSection(t, err, fieldMessage, section421)

	const want = "more than 5 elements"
	if got := validationError(t, err).Value; got != want {
		t.Errorf("Value = %q, want %q", got, want)
	}
}

func TestParse_messageIdNotString(t *testing.T) {
	t.Parallel()

	checkFieldSection(
		t,
		parseErr(t, `[3,19223201,{}]`),
		fieldMessageId,
		section414,
	)
}

func TestParse_messageIdNull(t *testing.T) {
	t.Parallel()

	checkFieldSection(t, parseErr(t, `[3,null,{}]`), fieldMessageId, section414)
}

func TestParse_messageIdTooLong(t *testing.T) {
	t.Parallel()

	data := `[3,"` + strings.Repeat("x", maxMessageIdLength+oneMore) + `",{}]`
	checkFieldSection(t, parseErr(t, data), fieldMessageId, section414)
}

func TestParse_actionNotString(t *testing.T) {
	t.Parallel()

	checkFieldSection(t, parseErr(t, `[2,"1",7,{}]`), "Action", section421)
}

func TestParse_errorCodeUnknown(t *testing.T) {
	t.Parallel()

	err := parseErr(t, `[4,"1","MadeUpError","",{}]`)
	checkFieldSection(t, err, fieldErrorCode, section423)

	if validationError(t, err).Value != `"MadeUpError"` {
		t.Fatal("Value must hold the element as received")
	}
}

func TestParse_errorCodeNotString(t *testing.T) {
	t.Parallel()

	checkFieldSection(
		t,
		parseErr(t, `[4,"1",1,"",{}]`),
		fieldErrorCode,
		section423,
	)
}

func TestParse_errorDescriptionNotString(t *testing.T) {
	t.Parallel()

	err := parseErr(t, `[4,"1","GenericError",null,{}]`)
	checkFieldSection(t, err, "ErrorDescription", section423)
}

func TestParse_reportsEveryElement(t *testing.T) {
	t.Parallel()

	err := parseErr(t, `[4,1,"MadeUpError",2,{}]`)

	const threeErrors = 3

	joined, isJoined := err.(interface{ Unwrap() []error })
	if !isJoined || len(joined.Unwrap()) != threeErrors {
		t.Fatalf("expected three joined errors, got %v", err)
	}
}

func TestParse_callReportsMessageIdAndAction(t *testing.T) {
	t.Parallel()

	err := parseErr(t, `[2,1,2,{}]`)

	joined, isJoined := err.(interface{ Unwrap() []error })
	if !isJoined || len(joined.Unwrap()) != twoErrors {
		t.Fatalf("expected two joined errors, got %v", err)
	}
}
