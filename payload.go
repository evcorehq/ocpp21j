package ocpp21j

import "encoding/json"

// DecodeRequest returns the OCPP 2.1 message P in payload, the JSON text of
// the Payload of a [Call] or a [Send]. The application chooses P from the
// Action: the Request of the package of ocpp21messages that the Action
// names.
//
//	call, _ := message.(ocpp21j.Call)
//	if call.Action() == ocpp21j.ActionBootNotification {
//		request, err := ocpp21j.DecodeRequest[bootnotification.Request](
//			call.Payload(),
//		)
//		// ...
//	}
//
// DecodeRequest checks the Payload against the JSON schema of the message
// (Part 3) and the rules of Part 2:
//   - The Payload is valid JSON encoded with UTF-8 (section 4.1.2), and a
//     JSON object or null (section 4.1.5). null is a Payload with no
//     fields.
//   - It has every required field, and no field that the schema does not
//     define, also in nested objects (section 9). customData can hold any
//     field next to vendorId.
//   - An optional field is not null, {} or [] (section 4.1.5).
//   - A list has as many items as its cardinality allows.
//   - Each field has the JSON type of its field type: a string for a
//     string[0..n], an identifierString[0..n], a dateTime or an
//     enumeration; a number with a zero fractional part for an integer; a
//     number for a decimal; true or false for a boolean; an object for a
//     class; an array for a list.
//   - A decimal with an exponent, such as 1.5e1, is read in decimal
//     notation, 15, because JSON allows an exponent and decimal notation
//     does not.
//   - Each value meets the rules of ocpp21types and ocpp21messages.
//
// It returns one error that joins a [*PayloadError] for each field that
// breaks a rule, up to 100 of them. Each one names the ErrorCode of Table 9 for
// the fault and wraps [ErrInvalidMessage].
//
//nolint:ireturn // P is a message type.
func DecodeRequest[P RequestPayload](payload json.RawMessage) (P, error) {
	var result P

	err := decodeRequestTarget(&result, payload)

	return result, err
}

// DecodeResponse returns the OCPP 2.1 message P in payload, the JSON text
// of the Payload of a [CallResult]. The application chooses P from the
// Action of the Call that the CallResult answers: the Response of the
// package of ocpp21messages that the Action names. It checks the same rules
// as [DecodeRequest].
//
//nolint:ireturn // P is a message type.
func DecodeResponse[P ResponsePayload](payload json.RawMessage) (P, error) {
	var result P

	err := decodeResponseTarget(&result, payload)

	return result, err
}

// EncodeRequest returns the JSON text of the OCPP 2.1 message payload, to
// use as the Payload of [NewCall] or [NewSend]. It writes the fields in the
// order of the tables of Part 2. It leaves out each optional field that is
// not set, each optional list that is empty, and each optional field whose
// JSON value would be null, {} or [], such as a class with no field set:
// section 4.1.5 allows only one way to leave a field empty, "Do no put the
// field in the payload". It writes
// "{}" for a message with no fields, the notation that section 4.1.5
// prefers. It writes the custom properties of customData after vendorId,
// in the order of their names.
//
// A message built with its constructor always encodes. EncodeRequest
// returns an error that joins a [*PayloadError] for each rule that payload
// breaks only for a value that no constructor returns, such as the zero
// value of a Request with a required enumeration, or for custom JSON that
// is not valid: data of DataTransfer or a property of customData.
func EncodeRequest[P RequestPayload](payload P) (json.RawMessage, error) {
	return encodeRequestValue(payload)
}

// EncodeResponse returns the JSON text of the OCPP 2.1 message payload, to
// use as the Payload of [NewCallResult]. It writes the JSON text as
// [EncodeRequest] does.
func EncodeResponse[P ResponsePayload](payload P) (json.RawMessage, error) {
	return encodeResponseValue(payload)
}
