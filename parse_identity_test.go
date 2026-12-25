//go:build !functional && !integration

package ocpp21j_test

import (
	"errors"
	"testing"

	"github.com/evcorehq/ocpp21j"
)

// messageId is the MessageId of the messages in the tests of this file.
const messageId = "19223201"

// identityOf returns the first *ValidationError of Parse(data), or fails the
// test if there is none.
func identityOf(t *testing.T, data string) *ocpp21j.ValidationError {
	t.Helper()

	err := parseErr(t, data)

	fault, isFault := errors.AsType[*ocpp21j.ValidationError](err)
	if !isFault {
		t.Fatalf("expected a *ValidationError, got %T", err)
	}

	return fault
}

// checkIdentity fails the test unless fault names the message messageId of
// the given type.
func checkIdentity(
	t *testing.T,
	fault *ocpp21j.ValidationError,
	messageType ocpp21j.MessageType,
) {
	t.Helper()

	if fault.MessageType != messageType {
		t.Errorf(errFmtGotWant, fault.MessageType, messageType)
	}

	if fault.MessageId == nil || fault.MessageId.Value() != messageId {
		t.Errorf("got MessageId %v, want %s", fault.MessageId, messageId)
	}
}

func TestParse_faultNamesTheMessage(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		data string
		want ocpp21j.MessageType
	}{
		"payload is not an object": {
			data: `[2,"19223201","Heartbeat",1]`,
			want: ocpp21j.MessageTypeCall,
		},
		"action is not a string": {
			data: `[2,"19223201",7,{}]`,
			want: ocpp21j.MessageTypeCall,
		},
		"call with three elements": {
			data: `[2,"19223201","Heartbeat"]`,
			want: ocpp21j.MessageTypeCall,
		},
		"result with four elements": {
			data: `[3,"19223201",{},{}]`,
			want: ocpp21j.MessageTypeCallResult,
		},
		"send with three elements": {
			data: `[6,"19223201","NotifyPeriodicEventStream"]`,
			want: ocpp21j.MessageTypeSend,
		},
		"result error with an unknown code": {
			data: `[5,"19223201","NoCode","",{}]`,
			want: ocpp21j.MessageTypeCallResultError,
		},
		"error with an unknown code": {
			data: `[4,"19223201","NoCode","",{}]`,
			want: ocpp21j.MessageTypeCallError,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			checkIdentity(t, identityOf(t, test.data), test.want)
		})
	}
}

func TestParse_everyFaultNamesTheMessage(t *testing.T) {
	t.Parallel()

	err := parseErr(t, `[2,"19223201",7,1]`)

	joined, isJoined := err.(interface{ Unwrap() []error })
	if !isJoined {
		t.Fatalf("expected joined errors, got %v", err)
	}

	for _, cause := range joined.Unwrap() {
		fault, isFault := errors.AsType[*ocpp21j.ValidationError](cause)
		if !isFault || fault.MessageId == nil ||
			fault.MessageId.Value() != messageId {
			t.Errorf("no MessageId in %#v", cause)
		}
	}
}

func TestParse_faultWithNoMessageId(t *testing.T) {
	t.Parallel()

	for name, data := range map[string]string{
		"MessageId is a number":  `[2,1,"Heartbeat",{}]`,
		"MessageId is missing":   `[2]`,
		"not a JSON array":       `{}`,
		"not JSON":               `[2,"19223201"`,
		"unknown message type":   `[9,"19223201","Heartbeat",{}]`,
		"no message type at all": `["19223201"]`,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			fault := identityOf(t, data)
			if fault.MessageId != nil {
				t.Errorf("got MessageId %v, want none", fault.MessageId)
			}
		})
	}
}
