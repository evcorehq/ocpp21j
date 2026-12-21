//go:build !unit && !integration

package ocpp21j_test

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/evcorehq/ocpp21j"
)

const (
	// fullDir is the folder of the JSON text of each message with every
	// field set.
	fullDir = "testdata/full"
	// extraField is the name of the field that TestPayloads_extraField adds.
	extraField = "extraField"
	// wrongNumber replaces a JSON string.
	wrongNumber = 1
	// wrongText replaces any JSON value that is not a string.
	wrongText = "text"
	// customDataName is the name of the customData field.
	customDataName = "customData"
)

// node is one value of a Payload and its path.
type node struct {
	path   string
	parent string
	value  any
}

// TestPayloads_wrongType replaces each value of each full Payload with a
// value of another JSON type. The decoder must report a
// TypeConstraintViolation at its path. A value of type anyType and a custom
// property of customData take any JSON value.
func TestPayloads_wrongType(t *testing.T) {
	t.Parallel()

	for name, decode := range payloadDecoders() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			root := readTree(t, name)
			for _, item := range walk("", "", root) {
				checkWrongType(t, name, root, item, decode)
			}
		})
	}
}

// checkWrongType replaces the value at item in root with a value of another
// JSON type and checks the fault that decode reports.
func checkWrongType(
	t *testing.T,
	name string,
	root any,
	item node,
	decode func(json.RawMessage) error,
) {
	t.Helper()

	if item.path == "" || takesAnyValue(name, item) {
		return
	}

	mutated := replaceAt(t, root, item.path, wrongType(item.value))
	requireFault(
		t, decode(mustJSON(t, mutated)), item.path,
		ocpp21j.ErrorCodeTypeConstraintViolation,
	)
}

// TestPayloads_extraField adds a field to each object of each full Payload.
// The decoder must report a ProtocolError at its path (section 9), except
// in customData, which takes any field.
func TestPayloads_extraField(t *testing.T) {
	t.Parallel()

	for name, decode := range payloadDecoders() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			root := readTree(t, name)
			for _, item := range walk("", "", root) {
				checkExtraField(t, name, root, item, decode)
			}
		})
	}
}

// checkExtraField adds a field to the object at item in root, and checks
// the fault that decode reports.
func checkExtraField(
	t *testing.T,
	name string,
	root any,
	item node,
	decode func(json.RawMessage) error,
) {
	t.Helper()

	fields, isObject := item.value.(map[string]any)
	if !isObject || takesAnyValue(name, item) {
		return
	}

	fields[extraField] = true
	data := mustJSON(t, root)

	delete(fields, extraField)

	err := decode(data)
	if !strings.HasSuffix(item.path, customDataName) {
		requireFault(
			t, err, joinField(item.path, extraField),
			ocpp21j.ErrorCodeProtocolError,
		)

		return
	}

	if err != nil {
		t.Fatalf(fnErrFmtUnexpected, err)
	}
}

// takesAnyValue reports whether the value at item takes any JSON value: data
// of DataTransfer, or a custom property of customData.
func takesAnyValue(name string, item node) bool {
	isData := strings.HasPrefix(name, "DataTransfer") &&
		(item.path == "data" || strings.HasPrefix(item.path, "data."))
	isCustom := strings.HasSuffix(item.parent, customDataName) &&
		!strings.HasSuffix(item.path, customDataName+".vendorId")

	return isData || isCustom
}

// readTree returns the full Payload of the message name as a JSON tree.
func readTree(t *testing.T, name string) any {
	t.Helper()

	data, err := os.ReadFile( //nolint:gosec // A file of testdata.
		filepath.Join(fullDir, name+".json"),
	)
	if err != nil {
		t.Fatalf(fnErrFmtUnexpected, err)
	}

	return mustTree(t, data)
}

// mustTree returns data as a JSON tree or fails the test.
func mustTree(t *testing.T, data []byte) any {
	t.Helper()

	var root any

	err := json.Unmarshal(data, &root)
	if err != nil {
		t.Fatalf(fnErrFmtUnexpected, err)
	}

	return root
}

// walk returns value and every value inside it, with their paths.
func walk(path, parent string, value any) []node {
	nodes := []node{{path: path, parent: parent, value: value}}

	switch value := value.(type) {
	case map[string]any:
		for _, name := range slices.Sorted(mapKeys(value)) {
			nodes = append(
				nodes, walk(joinField(path, name), path, value[name])...,
			)
		}
	case []any:
		for index, item := range value {
			nodes = append(nodes, walk(itemPath(path, index), path, item)...)
		}
	default:
	}

	return nodes
}

// mapKeys returns an iterator over the names of fields.
func mapKeys(fields map[string]any) func(func(string) bool) {
	return func(yield func(string) bool) {
		for name := range fields {
			if !yield(name) {
				return
			}
		}
	}
}

// joinField returns the path of field in the object at path.
func joinField(path, field string) string {
	if path == "" {
		return field
	}

	return path + "." + field
}

// itemPath returns the path of item index of the list at path.
func itemPath(path string, index int) string {
	return path + "[" + strconv.Itoa(index) + "]"
}

// replaceAt returns a copy of root with the value at path set to value.
func replaceAt(t *testing.T, root any, path string, value any) any {
	t.Helper()

	return replacePath(mustTree(t, mustJSON(t, root)), "", path, value)
}

// replacePath returns tree, the JSON value at path, with the value at
// target set to value.
func replacePath(tree any, path, target string, value any) any {
	if path == target {
		return value
	}

	switch tree := tree.(type) {
	case map[string]any:
		for name, child := range tree {
			childPath := joinField(path, name)
			tree[name] = replacePath(child, childPath, target, value)
		}
	case []any:
		replaceItems(tree, path, target, value)
	default:
	}

	return tree
}

// replaceItems sets the value at target in the items of the list at path.
func replaceItems(items []any, path, target string, value any) {
	for index, child := range items {
		childPath := itemPath(path, index)
		items[index] = replacePath(child, childPath, target, value)
	}
}

// wrongType returns a JSON value whose type differs from that of value.
func wrongType(value any) any {
	if _, isText := value.(string); isText {
		return wrongNumber
	}

	return wrongText
}

// mustJSON returns the JSON text of value or fails the test.
func mustJSON(t *testing.T, value any) json.RawMessage {
	t.Helper()

	data, err := json.Marshal(value)
	if err != nil {
		t.Fatalf(fnErrFmtUnexpected, err)
	}

	return data
}

// requireFault fails the test if err has no *ocpp21j.PayloadError for field
// with code.
func requireFault(
	t *testing.T,
	err error,
	field string,
	code ocpp21j.ErrorCode,
) {
	t.Helper()

	var faults []string

	for _, cause := range payloadErrors(err) {
		if cause.Field == field && cause.ErrorCode == code {
			return
		}

		faults = append(faults, cause.Error())
	}

	t.Fatalf("no %s at %s in %v", code, field, faults)
}

// payloadErrors returns every *ocpp21j.PayloadError in err.
func payloadErrors(err error) []*ocpp21j.PayloadError {
	joined, isJoined := err.(interface{ Unwrap() []error })
	if !isJoined {
		return nil
	}

	var causes []*ocpp21j.PayloadError

	for _, cause := range joined.Unwrap() {
		payloadErr, _ := errors.AsType[*ocpp21j.PayloadError](cause)
		causes = append(causes, payloadErr)
	}

	return causes
}
