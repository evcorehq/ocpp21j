package ocpp21j

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"unicode/utf8"

	types "github.com/evcorehq/ocpp21types"
)

// The compact JSON text of an empty object and of an empty array.
const (
	emptyObject = "{}"
	emptyArray  = "[]"
)

// vendorIdName is the name of the one field of CustomDataType that the
// JSON schemas define.
const vendorIdName = "vendorId"

// duplicateNameRule is the rule of RFC 8259 section 4 that a custom
// property named vendorId would break.
const duplicateNameRule = "The names within an object SHOULD be unique."

// rfc8259Section4 is the section of RFC 8259 on objects.
const rfc8259Section4 = "RFC 8259 section 4"

// jsonWriter writes the JSON text of a Payload, and collects the faults of
// the values that are not valid JSON.
type jsonWriter struct {
	buf []byte
	dec decoder
}

// objectWriter writes the fields of one JSON object.
type objectWriter struct {
	out   *jsonWriter
	path  string
	count int
}

// writeFunc writes value, the value of the field at path, to out.
type writeFunc[T any] func(out *jsonWriter, path string, value T)

// object starts the JSON object at path.
func (w *jsonWriter) object(path string) *objectWriter {
	w.buf = append(w.buf, objectStart)

	return &objectWriter{out: w, path: path, count: noItems}
}

// key writes the name of the next field and returns its path.
func (o *objectWriter) key(name string) string {
	if o.count != noItems {
		o.out.buf = append(o.out.buf, ',')
	}

	o.count++
	o.out.buf = appendString(o.out.buf, name)
	o.out.buf = append(o.out.buf, ':')

	return joinPath(o.path, name)
}

// end closes the JSON object.
func (o *objectWriter) end() {
	o.out.buf = append(o.out.buf, '}')
}

// writeField writes the field name with value.
func writeField[T any](
	obj *objectWriter,
	name string,
	value T,
	write writeFunc[T],
) {
	path := obj.key(name)
	write(obj.out, path, value)
}

// writeOptional writes the field name with value. It leaves the field out
// if value is nil, or if its JSON value is null, {} or [], as section 4.1.5
// requires for an empty field: "Do no put the field in the payload".
func writeOptional[T any](
	obj *objectWriter,
	name string,
	value *T,
	write writeFunc[T],
) {
	if value == nil {
		return
	}

	start, count := len(obj.out.buf), obj.count
	path := obj.key(name)
	valueStart := len(obj.out.buf)

	write(obj.out, path, *value)

	if isEmptyValue(obj.out.buf[valueStart:]) {
		obj.out.buf = obj.out.buf[:start]
		obj.count = count
	}
}

// isEmptyValue reports whether value, compact JSON text, is null, {} or [].
func isEmptyValue(value []byte) bool {
	switch string(value) {
	case jsonNull, emptyObject, emptyArray:
		return true
	default:
		return false
	}
}

// writeList writes the field name with the JSON array of values.
func writeList[T any](
	obj *objectWriter,
	name string,
	values []T,
	write writeFunc[T],
) {
	path := obj.key(name)
	out := obj.out
	out.buf = append(out.buf, arrayStart)

	for index, value := range values {
		if index != noItems {
			out.buf = append(out.buf, ',')
		}

		write(out, indexPath(path, index), value)
	}

	out.buf = append(out.buf, ']')
}

// writeOptionalList writes the field name with the JSON array of values,
// or leaves the field out if values is empty (section 4.1.5).
func writeOptionalList[T any](
	obj *objectWriter,
	name string,
	values []T,
	write writeFunc[T],
) {
	if len(values) == noItems {
		return
	}

	writeList(obj, name, values, write)
}

// writeString writes value as a JSON string: a string[0..n], an
// identifierString[0..n] or a dateTime.
func writeString[T fmt.Stringer](out *jsonWriter, _ string, value T) {
	out.buf = appendString(out.buf, value.String())
}

// writeEnum writes value, a value of an enumeration, as a JSON string.
func writeEnum[E ~string](out *jsonWriter, _ string, value E) {
	out.buf = appendString(out.buf, string(value))
}

// writeInteger writes value as a JSON number.
func writeInteger(out *jsonWriter, _ string, value types.Integer) {
	out.buf = strconv.AppendInt(out.buf, int64(value.Value()), decimalBase)
}

// writeDecimal writes value as a JSON number, in decimal notation.
func writeDecimal(out *jsonWriter, _ string, value types.Decimal) {
	out.buf = append(out.buf, value.String()...)
}

// writeBoolean writes value as the JSON literal true or false.
func writeBoolean(out *jsonWriter, _ string, value bool) {
	out.buf = strconv.AppendBool(out.buf, value)
}

// writeAnyJSON writes value, the JSON text of a field of type anyType or of
// a custom property of customData, with no insignificant whitespace. It
// records a FormatViolation if value is not valid JSON encoded
// with UTF-8 (section 4.1.2), and writes null in its place.
func writeAnyJSON(out *jsonWriter, path string, value json.RawMessage) {
	if !isJSON(value) {
		out.dec.fault(
			ErrorCodeFormatViolation, path, string(value),
			jsonRule, specName+section412,
		)
		out.buf = append(out.buf, jsonNull...)

		return
	}

	compact := bytes.NewBuffer(out.buf)
	_ = json.Compact(compact, value) // value is valid JSON.
	out.buf = compact.Bytes()
}

// writeCustomData writes value, a CustomDataType: vendorId, then the
// custom properties in the order of their names.
func writeCustomData(out *jsonWriter, path string, value types.CustomDataType) {
	obj := out.object(path)
	writeField(obj, vendorIdName, value.VendorId(), writeString)

	properties := value.Properties()
	for _, name := range slices.Sorted(maps.Keys(properties)) {
		switch {
		case name == vendorIdName:
			out.dec.fault(
				ErrorCodeFormatViolation, joinPath(path, name),
				string(properties[name]), duplicateNameRule, rfc8259Section4,
			)
		case !utf8.ValidString(name):
			out.dec.fault(
				ErrorCodeFormatViolation, path, name,
				jsonRule, specName+section412,
			)
		default:
			writeField(obj, name, properties[name], writeAnyJSON)
		}
	}

	obj.end()
}

// encodeMessage returns the JSON text of value, a message of the section of
// Part 2. fields returns the fields of value, and build, the constructor of
// ocpp21messages, checks them again: a message built with its constructor
// always passes, but a zero value can break a rule. write writes the JSON
// object of value.
func encodeMessage[F, P any](
	value P,
	section string,
	fields func(P) F,
	build func(F) (P, error),
	write writeFunc[P],
) (json.RawMessage, error) {
	out := &jsonWriter{buf: nil, dec: *newDecoder()}

	_, err := build(fields(value))
	if err != nil {
		out.dec.buildFaults("", ocppSection+section, err)

		return nil, out.dec.err()
	}

	write(out, "", value)

	if out.dec.count() != noFaults {
		return nil, out.dec.err()
	}

	return out.buf, nil
}

// hexDigits are the digits of a \u escape.
const hexDigits = "0123456789abcdef"

// Shifts and masks of the \u00XX escape of a control character.
const (
	highNibbleShift = 4
	nibbleMask      = 0x0f
	firstPrintable  = 0x20
	// invalidByteSize is the size that utf8.DecodeRuneInString returns
	// with utf8.RuneError for a byte that is not valid UTF-8.
	invalidByteSize = 1
)

// appendString appends text to buf as a JSON string (RFC 8259 section 7).
// It escapes the quotation mark, the reverse solidus and the control
// characters, and writes U+FFFD for each byte that is not valid UTF-8, as
// encoding/json does.
func appendString(buf []byte, text string) []byte {
	buf = append(buf, quote)

	for index := firstByte; index < len(text); {
		char, size := utf8.DecodeRuneInString(text[index:])

		switch {
		case char == utf8.RuneError && size == invalidByteSize:
			buf = append(buf, `\ufffd`...)
		case char == quote || char == '\\':
			buf = append(buf, '\\', byte(char))
		case char < firstPrintable:
			buf = append(buf, '\\', 'u', '0', '0',
				hexDigits[char>>highNibbleShift], hexDigits[char&nibbleMask])
		default:
			buf = append(buf, text[index:index+size]...)
		}

		index += size
	}

	return append(buf, quote)
}

// writeOptionalJSON writes the field name of type anyType with value, or
// leaves the field out if value is empty, null, {} or [] (section 4.1.5).
func writeOptionalJSON(obj *objectWriter, name string, value json.RawMessage) {
	if len(value) == noItems {
		return
	}

	writeOptional(obj, name, &value, writeAnyJSON)
}

// writeText writes value as a JSON string.
func writeText(out *jsonWriter, _ string, value string) {
	out.buf = appendString(out.buf, value)
}
