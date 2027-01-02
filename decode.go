package ocpp21j

import (
	"bytes"
	"encoding/json"
	"errors"
	"maps"
	"slices"
	"strconv"
	"strings"

	types "github.com/evcorehq/ocpp21types"
)

// References and rules that [PayloadError] cites for the faults that this
// package finds itself.
const (
	// ocppSection is the prefix of a section of OCPP 2.1 Part 2. The
	// sections of ocpp21types and ocpp21messages start with the name of the
	// part of Part 2, such as "Messages 1.5.1" or "Datatypes 2.55".
	ocppSection = "OCPP 2.1 Part 2 "
	// section9 is the section of the CustomData extension, which states
	// that a class has no other fields.
	section9 = "9"
	// extraFieldRule is the rule of section 9 against fields that a class
	// does not define.
	extraFieldRule = "In the JSON schema files all classes have the " +
		"attribute additionalProperties set to false, such that a JSON " +
		"parser will not accept any other properties in the message."
	// emptyFieldRule is the rule of section 4.1.5 for an optional field
	// that is left empty.
	emptyFieldRule = "OCPP only allows 1 option: Do no put the field in " +
		"the payload (so null, {} or [] are not allowed for an empty field)."
	// requiredRule is the first word of the description of a field with
	// cardinality 1..1 in the tables of Part 2.
	requiredRule = "Required"
)

// Field types of OCPP 2.1, as the tables of Part 2 write them. A field with
// the wrong JSON type cites its field type as the rule.
const (
	typeInteger  = "integer"
	typeDecimal  = "decimal"
	typeBoolean  = "boolean"
	typeDateTime = "dateTime"
)

// integerBits makes strconv.ParseInt return a number in the range of
// [types.Integer], a signed 32-bit integer, on every platform.
const integerBits = 32

// integerRule is the Rule of ocpp21types for a value out of the range of
// [types.Integer]. strconv.ParseInt rejects such a value before
// types.NewInteger sees it, also on a 32-bit platform, where int cannot
// hold it. The decoder then reports the fault itself, with the same Rule
// and Section.
const integerRule = "32 bit (31 bit resolution, 1 sign bit)"

// integerSection is the section of Part 2 that defines integer.
const integerSection = "Generic 2.1.4"

// Bytes that start a JSON value.
const (
	quote      = '"'
	arrayStart = '['
	minus      = '-'
)

// Counts of faults, items and digits.
const (
	noFaults = 0
	noItems  = 0
	noDigits = 0
)

// maxFaults is the largest number of faults that an error for one Payload
// joins. A Payload of 1 MiB can hold 300,000 empty items, and an error for each
// of them would take hundreds of MiB.
const maxFaults = 100

// decoder collects the faults of one Payload, up to maxFaults.
type decoder struct {
	errs []error
	// faults is the number of all faults, also of those that errs leaves
	// out.
	faults int
}

// newDecoder returns a decoder without a fault.
func newDecoder() *decoder {
	return &decoder{errs: nil, faults: noFaults}
}

// add records a fault.
func (d *decoder) add(err *PayloadError) {
	d.faults++

	if len(d.errs) < maxFaults {
		d.errs = append(d.errs, err)
	}
}

// count returns the number of faults so far.
func (d *decoder) count() int {
	return d.faults
}

// isFull tells that the error has room for no other fault, so the rest of a
// list does not need to be read.
func (d *decoder) isFull() bool {
	return d.faults >= maxFaults
}

// err returns the faults joined, or nil.
func (d *decoder) err() error {
	return errors.Join(d.errs...)
}

// fault records a fault that this package found.
func (d *decoder) fault(
	code ErrorCode,
	field, value, rule, section string,
) {
	d.add(&PayloadError{
		Field:     field,
		Value:     value,
		ErrorCode: code,
		Rule:      rule,
		Section:   section,
		Err:       ErrInvalidMessage,
	})
}

// typeFault records a field with the wrong JSON type.
func (d *decoder) typeFault(field, value, fieldType, section string) {
	d.fault(
		ErrorCodeTypeConstraintViolation, field, value, fieldType, section,
	)
}

// valueFaults records each *ocpp21types.ValidationError in err as a
// PropertyConstraintViolation of the field at path. value is the JSON
// value as received.
func (d *decoder) valueFaults(path, value, section string, err error) {
	d.typesFaults(path, value, section, err, propertyFault)
}

// buildFaults records the errors of a constructor of a class or a message.
// Such a constructor returns ErrEmptyValue for a value that is missing,
// such as a field that its message requires in some cases, an
// OccurrenceConstraintViolation; any other error is a
// PropertyConstraintViolation.
func (d *decoder) buildFaults(path, section string, err error) {
	d.typesFaults(path, "", section, err, buildFault)
}

// propertyFault returns the ErrorCode of a value that a value constructor
// of ocpp21types rejects.
func propertyFault(error) ErrorCode {
	return ErrorCodePropertyConstraintViolation
}

// buildFault returns the ErrorCode of an error of a constructor of a class
// or a message.
func buildFault(cause error) ErrorCode {
	if errors.Is(cause, types.ErrEmptyValue) {
		return ErrorCodeOccurrenceConstraintViolation
	}

	return ErrorCodePropertyConstraintViolation
}

// typesFaults records each *ocpp21types.ValidationError in err, with the
// ErrorCode that codeOf returns for it.
func (d *decoder) typesFaults(
	path, value, section string,
	err error,
	codeOf func(error) ErrorCode,
) {
	for _, cause := range types.ValidationErrors(err) {
		causeSection := section
		if cause.Section != "" {
			causeSection = ocppSection + cause.Section
		}

		causeValue := value
		if causeValue == "" {
			causeValue = cause.Value
		}

		d.add(&PayloadError{
			Field:     joinPath(path, cause.Field),
			Value:     causeValue,
			ErrorCode: codeOf(cause),
			Rule:      cause.Rule,
			Section:   causeSection,
			Err:       cause,
		})
	}
}

// joinPath returns the path of field inside the object at path.
func joinPath(path, field string) string {
	switch {
	case field == "":
		return path
	case path == "":
		return field
	case field[firstByte] == arrayStart:
		return path + field
	default:
		return path + "." + field
	}
}

// indexPath returns the path of item index of the list at path.
func indexPath(path string, index int) string {
	return path + "[" + strconv.Itoa(index) + "]"
}

// object reads the fields of one JSON object of a Payload.
type object struct {
	dec     *decoder
	path    string
	section string
	fields  map[string]json.RawMessage
}

// openPayload reads payload as the Payload of a message whose fields
// section states. It returns the object of the Payload, or false after it
// records a FormatViolation if payload is not valid JSON (section 4.1.2), or
// not a JSON object and not null (section 4.1.5). A null Payload has no
// fields.
func openPayload(
	dec *decoder,
	payload json.RawMessage,
	section string,
) (*object, bool) {
	if !isJSON(payload) {
		dec.fault(
			ErrorCodeFormatViolation, "", string(payload),
			jsonRule, specName+section412,
		)

		return nil, false
	}

	fields := map[string]json.RawMessage{}

	value := bytes.Trim(payload, jsonWhitespace)
	if value[firstByte] != objectStart && string(value) != jsonNull ||
		json.Unmarshal(value, &fields) != nil {
		dec.fault(
			ErrorCodeFormatViolation, "", string(payload),
			payloadRule, specName+section415,
		)

		return nil, false
	}

	if fields == nil {
		fields = map[string]json.RawMessage{}
	}

	return &object{
		dec:     dec,
		path:    "",
		section: ocppSection + section,
		fields:  fields,
	}, true
}

// child reads raw, the value of the field at path, as a JSON object whose
// fields section states. It records a TypeConstraintViolation with the
// field type ocppType and returns false if raw is not a JSON object.
func (obj *object) child(
	path string,
	raw json.RawMessage,
	ocppType, section string,
) (*object, bool) {
	var fields map[string]json.RawMessage

	if raw[firstByte] != objectStart ||
		json.Unmarshal(raw, &fields) != nil {
		obj.dec.typeFault(path, string(raw), ocppType, obj.section)

		return nil, false
	}

	return &object{
		dec:     obj.dec,
		path:    path,
		section: ocppSection + section,
		fields:  fields,
	}, true
}

// take returns the value of the field name and removes it from the fields
// that are left. It returns false if the field is missing.
func (obj *object) take(name string) (json.RawMessage, bool) {
	raw, found := obj.fields[name]
	if found {
		delete(obj.fields, name)
	}

	return raw, found
}

// finish records a ProtocolError for each field that the class does not
// define (section 9), in the order of their names.
func (obj *object) finish() {
	for _, name := range slices.Sorted(maps.Keys(obj.fields)) {
		if obj.dec.isFull() {
			return
		}

		obj.dec.fault(
			ErrorCodeProtocolError,
			joinPath(obj.path, name),
			string(obj.fields[name]),
			extraFieldRule,
			specName+section9,
		)
	}
}

// valueParser reads raw, the JSON value of the field at path of the object
// obj, as a value of type T. It records the faults it finds and returns
// false if there is one.
type valueParser[T any] func(
	obj *object,
	path string,
	raw json.RawMessage,
) (T, bool)

// required returns the value of the field name of obj, read with parse. It
// records an OccurrenceConstraintViolation if the field is missing.
//
//nolint:ireturn // T is the type of the field.
func required[T any](obj *object, name string, parse valueParser[T]) T {
	raw, found := obj.take(name)
	if !found {
		obj.dec.fault(
			ErrorCodeOccurrenceConstraintViolation,
			joinPath(obj.path, name), "", requiredRule, obj.section,
		)

		var zero T

		return zero
	}

	value, _ := parse(obj, joinPath(obj.path, name), raw)

	return value
}

// present returns the value of the optional field name of obj, or false if
// the field is missing or empty. It records a TypeConstraintViolation for
// an empty field: null, {} or [] (section 4.1.5).
func present(obj *object, name string) (json.RawMessage, bool) {
	raw, found := obj.take(name)
	if !found {
		return nil, false
	}

	if isEmptyJSON(raw) {
		obj.dec.typeFault(
			joinPath(obj.path, name), string(raw),
			emptyFieldRule, specName+section415,
		)

		return nil, false
	}

	return raw, true
}

// isEmptyJSON reports whether raw is null, {} or [].
func isEmptyJSON(raw json.RawMessage) bool {
	switch raw[firstByte] {
	case objectStart:
		var fields map[string]json.RawMessage

		return json.Unmarshal(raw, &fields) == nil && len(fields) == noItems
	case arrayStart:
		var items []json.RawMessage

		return json.Unmarshal(raw, &items) == nil && len(items) == noItems
	default:
		return string(raw) == jsonNull
	}
}

// optional returns the value of the optional field name of obj, read with
// parse, or nil if the field is missing or has a fault.
func optional[T any](obj *object, name string, parse valueParser[T]) *T {
	raw, found := present(obj, name)
	if !found {
		return nil
	}

	value, ok := parse(obj, joinPath(obj.path, name), raw)
	if !ok {
		return nil
	}

	return &value
}

// optionalList returns the list in the optional field name of obj, read
// with parse, or nil if the field is missing or has a fault.
func optionalList[T any](
	obj *object,
	name string,
	parse valueParser[[]T],
) []T {
	raw, found := present(obj, name)
	if !found {
		return nil
	}

	values, ok := parse(obj, joinPath(obj.path, name), raw)
	if !ok {
		return nil
	}

	return values
}

// jsonText returns the JSON string in raw. It records a
// TypeConstraintViolation with the field type ocppType if raw is not a
// JSON string.
func jsonText(
	obj *object,
	path string,
	raw json.RawMessage,
	ocppType string,
) (string, bool) {
	var value string

	if raw[firstByte] != quote || json.Unmarshal(raw, &value) != nil {
		obj.dec.typeFault(path, string(raw), ocppType, obj.section)

		return "", false
	}

	return value, true
}

// fromText returns a valueParser for a field whose JSON value is a string
// that build turns into a value of OCPP 2.1, such as a string[0..20], a
// dateTime or an enumeration. A string that build rejects is a
// PropertyConstraintViolation.
func fromText[T any](
	ocppType string,
	build func(string) (T, error),
) valueParser[T] {
	return func(obj *object, path string, raw json.RawMessage) (T, bool) {
		value, isText := jsonText(obj, path, raw, ocppType)
		if !isText {
			var zero T

			return zero, false
		}

		result, err := build(value)
		if err != nil {
			obj.dec.valueFaults(path, string(raw), obj.section, err)

			return result, false
		}

		return result, true
	}
}

// useLocalTime is the field of a ChargingScheduleType that makes its dateTime
// fields local times of the Charging Station.
const useLocalTime = "useLocalTime"

// dateTime reads a field of type dateTime.
func dateTime() valueParser[types.DateTime] {
	return func(
		obj *object, path string, raw json.RawMessage,
	) (types.DateTime, bool) {
		build := types.NewDateTime
		if string(obj.fields[useLocalTime]) == "true" {
			build = newLocalDateTime
		}

		return fromText(typeDateTime, build)(obj, path, raw)
	}
}

// newLocalDateTime returns the local time in value. A DateTime is in UTC, so
// it keeps the hour of value and not its offset: "When true, disregard time
// zone offset in dateTime fields of ChargingScheduleType" (section 2.19).
func newLocalDateTime(value string) (types.DateTime, error) {
	moment, err := types.NewDateTime(value)
	if err == nil {
		moment, err = types.NewDateTime(withoutOffset(value))
	}

	return moment, err
}

// withoutOffset returns value, a valid dateTime, with the designator Z in
// place of its offset. Second 60 is a leap second of UTC, which a local time
// has at another hour. It becomes second 59, because DateTime takes second 60
// only at the end of a month.
func withoutOffset(value string) string {
	const (
		secondsEnd = len("2006-01-02T15:04:05")
		leapSecond = ":60"
		lastSecond = ":59"
	)

	seconds, rest := value[:secondsEnd], value[secondsEnd:]
	fraction := rest[:strings.IndexAny(rest, "Zz+-")]

	before, isLeap := strings.CutSuffix(seconds, leapSecond)
	if isLeap {
		seconds = before + lastSecond
	}

	return seconds + fraction + "Z"
}

// integer reads a field of type integer: a JSON number with no fraction.
// The JSON schemas of Part 3 type such a field "integer", which JSON Schema
// defines as a number with a zero fractional part, so 5, 5.0 and 5e0 are
// all the integer 5. A number out of the range of [types.Integer] is a
// PropertyConstraintViolation.
func integer(
	obj *object,
	path string,
	raw json.RawMessage,
) (types.Integer, bool) {
	digits, isInteger := "", isJSONNumber(raw)
	if isInteger {
		digits, isInteger = integerText(string(raw))
	}

	if !isInteger {
		obj.dec.typeFault(path, string(raw), typeInteger, obj.section)

		return types.Integer{}, false
	}

	number, parseErr := strconv.ParseInt(digits, decimalBase, integerBits)
	if parseErr != nil {
		obj.dec.valueFaults(path, string(raw), obj.section,
			&types.ValidationError{
				Field:   "",
				Type:    typeInteger,
				Value:   string(raw),
				Rule:    integerRule,
				Section: integerSection,
				Err:     types.ErrInvalidValue,
			},
		)

		return types.Integer{}, false
	}

	// number is in the range of a signed 32-bit integer, so NewInteger
	// returns no error.
	value, _ := types.NewInteger(int(number))

	return value, true
}

// isJSONNumber reports whether raw is a JSON number.
func isJSONNumber(raw json.RawMessage) bool {
	var number json.Number

	first := raw[firstByte]
	isNumber := first == minus || (first >= '0' && first <= '9')

	return isNumber && json.Unmarshal(raw, &number) == nil
}

// boolean reads a field of type boolean: the JSON literal true or false.
//
//nolint:revive // The results follow valueParser: the value, then ok.
func boolean(obj *object, path string, raw json.RawMessage) (bool, bool) {
	switch string(raw) {
	case jsonTrue:
		return true, true
	case jsonFalse:
		return false, true
	default:
		obj.dec.typeFault(path, string(raw), typeBoolean, obj.section)

		return false, false
	}
}

// anyJSON reads a field of type anyType, such as data of DataTransfer: any
// JSON value, kept as received.
func anyJSON(
	_ *object,
	_ string,
	raw json.RawMessage,
) (json.RawMessage, bool) {
	return bytes.Clone(raw), true
}

// decimal reads a field of type decimal: a JSON number. It writes a number
// with an exponent, such as 1.5e1, in decimal notation before it builds the
// [types.Decimal], because JSON allows an exponent and decimal notation does
// not.
func decimal(
	obj *object,
	path string,
	raw json.RawMessage,
) (types.Decimal, bool) {
	if !isJSONNumber(raw) {
		obj.dec.typeFault(path, string(raw), typeDecimal, obj.section)

		return types.Decimal{}, false
	}

	value, err := types.NewDecimal(decimalNotation(string(raw)))
	if err != nil {
		obj.dec.valueFaults(path, string(raw), obj.section, err)

		return value, false
	}

	return value, true
}

// list returns a valueParser for a field that is a JSON array of values
// that item reads. ocppType is the field type of the items. card is the
// cardinality of the field, such as "1..*" or "0..10", with minItems and
// maxItems of its JSON schema; maxItems is 0 when the schema sets none. A
// list with fewer or more items is an OccurrenceConstraintViolation.
func list[T any](
	ocppType, card string,
	minItems, maxItems int,
	item valueParser[T],
) valueParser[[]T] {
	return func(obj *object, path string, raw json.RawMessage) ([]T, bool) {
		var items []json.RawMessage

		if raw[firstByte] != arrayStart ||
			json.Unmarshal(raw, &items) != nil {
			obj.dec.typeFault(path, string(raw), ocppType, obj.section)

			return nil, false
		}

		if !inRange(len(items), minItems, maxItems) {
			obj.dec.fault(
				ErrorCodeOccurrenceConstraintViolation,
				path, string(raw), card, obj.section,
			)

			return nil, false
		}

		return listItems(obj, path, items, item)
	}
}

// listItems reads the items of the list at path of obj with item. It stops when
// the error has room for no other fault.
func listItems[T any](
	obj *object,
	path string,
	items []json.RawMessage,
	item valueParser[T],
) ([]T, bool) {
	before := obj.dec.count()
	// The values take much more memory than their JSON text, so a long list
	// of empty items gets no room before its items are read.
	values := make([]T, noItems, min(len(items), maxFaults))

	for index, raw := range items {
		if obj.dec.isFull() {
			return nil, false
		}

		value, _ := item(obj, indexPath(path, index), raw)
		values = append(values, value)
	}

	return values, obj.dec.count() == before
}

// inRange reports whether count is at least minItems and, if maxItems is
// not 0, at most maxItems.
func inRange(count, minItems, maxItems int) bool {
	return count >= minItems && (maxItems == noItems || count <= maxItems)
}

// buildClass returns the class that build makes from fields, the fields of
// obj. It calls build only when no field of obj has a fault since before,
// and records the errors of build at the path of obj.
//
//nolint:ireturn // C is the type of the class.
func buildClass[F, C any](
	obj *object,
	before int,
	fields F,
	build func(F) (C, error),
) (C, bool) {
	if obj.dec.count() != before {
		var zero C

		return zero, false
	}

	value, err := build(fields)
	if err != nil {
		obj.dec.buildFaults(obj.path, obj.section, err)

		return value, false
	}

	return value, true
}

// alwaysValid adapts a constructor of ocpp21types or ocpp21messages that
// returns no error to buildClass and decodeInto.
func alwaysValid[F, P any](build func(F) P) func(F) (P, error) {
	return func(fields F) (P, error) {
		return build(fields), nil
	}
}

// customDataSection is the part of Part 2 that introduces CustomDataType.
const customDataSection = "DataTransfer 1"

// customData reads a field of type CustomDataType (section 9): vendorId,
// a string[0..255], and any other field, which it keeps as received.
func customData(
	parent *object,
	path string,
	raw json.RawMessage,
) (types.CustomDataType, bool) {
	obj, isObject := parent.child(
		path, raw, "CustomDataType", customDataSection,
	)
	if !isObject {
		return types.CustomDataType{}, false
	}

	before := obj.dec.count()
	vendorId := required(
		obj, "vendorId", fromText("string[0..255]", types.NewString255),
	)

	var properties map[string]json.RawMessage
	if len(obj.fields) != noItems {
		properties = obj.fields
	}

	return buildClass(
		obj, before,
		types.CustomDataTypeFields{VendorId: vendorId, Properties: properties},
		alwaysValid(types.NewCustomDataType),
	)
}

// decodeInto decodes payload, the Payload of the message defined in
// section of Part 2, into target. read reads the fields of the message, and
// build is the constructor of ocpp21messages. decodeInto calls build only
// when every field is correct.
func decodeInto[F, P any](
	target *P,
	payload json.RawMessage,
	section string,
	read func(obj *object) F,
	build func(F) (P, error),
) error {
	dec := newDecoder()

	obj, isObject := openPayload(dec, payload, section)
	if !isObject {
		return dec.err()
	}

	fields := read(obj)
	obj.finish()

	if dec.count() != noFaults {
		return dec.err()
	}

	value, err := build(fields)
	if err != nil {
		dec.buildFaults("", obj.section, err)

		return dec.err()
	}

	*target = value

	return nil
}

// maxExponent is the largest exponent, positive or negative, that
// decimalNotation writes out. A larger exponent would take more memory than
// any decimal of OCPP 2.1 needs; decimalNotation returns such a number
// unchanged, and NewDecimal rejects it.
const maxExponent = 100

// Parts of a JSON number and of decimal notation.
const (
	exponentMark = "e"
	minusSign    = "-"
	decimalPoint = "."
	zeroDigit    = "0"
)

// The JSON literals of a boolean.
const (
	jsonTrue  = "true"
	jsonFalse = "false"
)

// decimalNotation returns number, a JSON number, in decimal notation, with
// no exponent. It returns number unchanged if it has no exponent or an
// exponent beyond maxExponent.
func decimalNotation(number string) string {
	mantissa, exponentText, found := strings.Cut(
		strings.ToLower(number), exponentMark,
	)
	if !found {
		return number
	}

	// Zero is zero with every exponent.
	if strings.Trim(mantissa, "-.0") == "" {
		return zeroDigit
	}

	exponent, err := strconv.Atoi(exponentText)
	if err != nil || exponent > maxExponent || exponent < -maxExponent {
		return number
	}

	unsigned, negative := strings.CutPrefix(mantissa, minusSign)

	sign := ""
	if negative {
		sign = minusSign
	}

	integerPart, fractionPart, _ := strings.Cut(unsigned, decimalPoint)
	digits := integerPart + fractionPart
	point := len(integerPart) + exponent

	switch {
	case point <= noDigits:
		return sign + zeroDigit + decimalPoint +
			strings.Repeat(zeroDigit, -point) + digits
	case point >= len(digits):
		return sign + digits + strings.Repeat(zeroDigit, point-len(digits))
	default:
		return sign + digits[:point] + decimalPoint + digits[point:]
	}
}

// optionalJSON returns the value of the optional field name of obj, of type
// anyType, or nil if the field is missing or empty.
func optionalJSON(obj *object, name string) json.RawMessage {
	raw, found := present(obj, name)
	if !found {
		return nil
	}

	value, _ := anyJSON(obj, joinPath(obj.path, name), raw)

	return value
}

// typeString is the field type of a plain string, such as startTimeOfDay
// of TariffConditionsType, whose class checks its format.
const typeString = "string"

// text reads a field whose JSON value is any string.
func text(obj *object, path string, raw json.RawMessage) (string, bool) {
	return jsonText(obj, path, raw, typeString)
}
