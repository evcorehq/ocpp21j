//go:build !unit && !integration

package ocpp21j_test

import (
	"bytes"
	"encoding/json"
	"maps"
	"math/big"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

// The schema conformance tests check the payload codec against the official
// OCPP 2.1 JSON schemas (Part 3). The schemas in testdata/schemas are the
// 181 files of the 2025-01-23 edition, copied unchanged from
// spec.d/2.1/OCPP-2.1_part3_JSON_schemas of github.com/aasanchez/ocpp.md,
// as in the testdata of ocpp21types. They name Edition 1; the module
// follows the text of Edition 2.
//
// The tests read each schema with a small validator for the keywords that
// the schemas use (JSON Schema draft-06): type, properties, required,
// additionalProperties, $ref, enum, maxLength, minimum, maximum, items,
// minItems, maxItems and the format date-time. They check:
//
//   - that every schema has a full sample in testdata/full, and every full
//     sample a schema;
//   - that every full sample, and the JSON text that the encoder writes
//     for it, meets its schema;
//   - that the decoder rejects every Payload that the schema rejects, among
//     the samples with one value of the wrong JSON type, one field that the
//     schema does not define or one field left out.
//
// The decoder can reject more than the schema: it also checks the rules of
// Part 2 and the rule of section 4.1.5 against null, {} and [] for an
// optional field.

const (
	// schemaDir holds the official schemas.
	schemaDir = "testdata/schemas"
	// schemaCount is the number of schemas.
	schemaCount = 181
	// jsonExt is the extension of a JSON file.
	jsonExt = ".json"
	// refPrefix starts a reference to a definition.
	refPrefix = "#/definitions/"
	// less and greater are results of big.Rat.Cmp.
	less    = -1
	greater = 1
)

// The JSON types of the schemas.
const (
	typeString  = "string"
	typeObject  = "object"
	typeInteger = "integer"
	typeNumber  = "number"
	typeBoolean = "boolean"
	typeArray   = "array"
)

// schema is the part of a JSON schema (draft-06) that the OCPP 2.1 schemas
// use.
type schema struct {
	Ref                  string             `json:"$ref"`
	Type                 string             `json:"type"`
	Properties           map[string]*schema `json:"properties"`
	Required             []string           `json:"required"`
	AdditionalProperties *bool              `json:"additionalProperties"`
	Enum                 []string           `json:"enum"`
	MaxLength            *int               `json:"maxLength"`
	Minimum              *json.Number       `json:"minimum"`
	Maximum              *json.Number       `json:"maximum"`
	Items                *schema            `json:"items"`
	MinItems             *int               `json:"minItems"`
	MaxItems             *int               `json:"maxItems"`
	Format               string             `json:"format"`
	Definitions          map[string]*schema `json:"definitions"`
}

// schemaFile is one schema with its definitions.
type schemaFile struct {
	root        *schema
	definitions map[string]*schema
}

// readSchema returns the schema of the message name, such as
// "BootNotificationRequest".
func readSchema(t *testing.T, name string) schemaFile {
	t.Helper()

	data, err := os.ReadFile( //nolint:gosec // A file of testdata.
		filepath.Join(schemaDir, name+jsonExt),
	)
	if err != nil {
		t.Fatalf(fnErrFmtUnexpected, err)
	}

	var root schema

	err = json.Unmarshal(data, &root)
	if err != nil {
		t.Fatalf(fnErrFmtUnexpected, err)
	}

	return schemaFile{root: &root, definitions: root.Definitions}
}

// valid reports whether data meets the schema.
func (f schemaFile) valid(data []byte) bool {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()

	var value any

	if decoder.Decode(&value) != nil {
		return false
	}

	return f.check(f.root, value)
}

// check reports whether value meets s.
func (f schemaFile) check(rule *schema, value any) bool {
	if rule.Ref != "" {
		name := strings.TrimPrefix(rule.Ref, refPrefix)

		return f.check(f.definitions[name], value)
	}

	switch rule.Type {
	case typeObject:
		return f.checkObject(rule, value)
	case typeArray:
		return f.checkArray(rule, value)
	case typeString:
		return checkString(rule, value)
	case typeInteger, typeNumber:
		return checkNumber(rule, value)
	case typeBoolean:
		_, isBool := value.(bool)

		return isBool
	default:
		return true
	}
}

// checkObject reports whether value is an object that meets rule.
func (f schemaFile) checkObject(rule *schema, value any) bool {
	fields, isObject := value.(map[string]any)
	if !isObject || !hasAll(fields, rule.Required) {
		return false
	}

	closed := rule.AdditionalProperties != nil && !*rule.AdditionalProperties

	for name, field := range fields {
		if !f.checkProperty(rule, closed, name, field) {
			return false
		}
	}

	return true
}

// checkProperty reports whether field meets the rule of property name.
func (f schemaFile) checkProperty(
	rule *schema, closed bool, name string, field any,
) bool {
	property, defined := rule.Properties[name]
	if !defined {
		return !closed
	}

	return f.check(property, field)
}

// hasAll reports whether fields has every name.
func hasAll(fields map[string]any, names []string) bool {
	for _, name := range names {
		if _, found := fields[name]; !found {
			return false
		}
	}

	return true
}

// checkArray reports whether value is an array that meets rule.
func (f schemaFile) checkArray(rule *schema, value any) bool {
	items, isArray := value.([]any)
	if !isArray ||
		(rule.MinItems != nil && len(items) < *rule.MinItems) ||
		(rule.MaxItems != nil && len(items) > *rule.MaxItems) {
		return false
	}

	for _, item := range items {
		if !f.check(rule.Items, item) {
			return false
		}
	}

	return true
}

// checkString reports whether value is a string that meets rule.
func checkString(rule *schema, value any) bool {
	text, isText := value.(string)
	if !isText ||
		(rule.MaxLength != nil &&
			utf8.RuneCountInString(text) > *rule.MaxLength) ||
		(rule.Enum != nil && !slices.Contains(rule.Enum, text)) {
		return false
	}

	if rule.Format == "date-time" {
		_, err := time.Parse(time.RFC3339Nano, text)

		return err == nil
	}

	return true
}

// checkNumber reports whether value is a number that meets rule: an
// integer has a zero fractional part.
func checkNumber(rule *schema, value any) bool {
	number, isNumber := value.(json.Number)
	if !isNumber {
		return false
	}

	rat, ok := new(big.Rat).SetString(number.String())
	if !ok || (rule.Type == typeInteger && !rat.IsInt()) {
		return false
	}

	return inBounds(rat, rule.Minimum, rule.Maximum)
}

// inBounds reports whether rat is at least minimum and at most maximum,
// when they are set.
func inBounds(rat *big.Rat, minimum, maximum *json.Number) bool {
	if minimum != nil {
		bound, _ := new(big.Rat).SetString(minimum.String())
		if rat.Cmp(bound) == less {
			return false
		}
	}

	if maximum != nil {
		bound, _ := new(big.Rat).SetString(maximum.String())
		if rat.Cmp(bound) == greater {
			return false
		}
	}

	return true
}

// messageName returns the name of the message of a full sample file, such
// as "RequestStartTransactionRequest" for
// "RequestStartTransactionRequest.localFrequency.json".
func messageName(file string) string {
	name, _, _ := strings.Cut(strings.TrimSuffix(file, jsonExt), ".")

	return name
}

// messageNames returns the message name of each file in dir.
func messageNames(t *testing.T, dir string) []string {
	t.Helper()

	files := fileNames(t, dir)
	for index, file := range files {
		files[index] = messageName(file)
	}

	return files
}

// fileNames returns the names of the files in dir.
func fileNames(t *testing.T, dir string) []string {
	t.Helper()

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf(fnErrFmtUnexpected, err)
	}

	names := make([]string, len(entries))
	for index, entry := range entries {
		names[index] = entry.Name()
	}

	return names
}

func TestSchemas_everyMessage(t *testing.T) {
	t.Parallel()

	schemas := messageNames(t, schemaDir)

	samples := slices.Compact(messageNames(t, fullDir))
	if len(schemas) != schemaCount || !slices.Equal(schemas, samples) {
		t.Fatalf("schemas %v, samples %v", schemas, samples)
	}

	if len(payloadDecoders()) < len(schemas) {
		t.Fatalf("%d decoders", len(payloadDecoders()))
	}
}

func TestSchemas_fullSamples(t *testing.T) {
	t.Parallel()

	for _, file := range fileNames(t, fullDir) {
		t.Run(strings.TrimSuffix(file, jsonExt), func(t *testing.T) {
			t.Parallel()

			data := readFull(t)
			if !readSchema(t, messageName(file)).valid(data) {
				t.Fatalf("%s does not meet its schema", file)
			}
		})
	}
}

func TestSchemas_decoderRejectsWhatSchemaRejects(t *testing.T) {
	t.Parallel()

	for name, decode := range payloadDecoders() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			file := readSchema(t, messageName(name))
			for _, mutated := range mutations(t, readTree(t, name)) {
				checkRejected(t, file, mutated, decode)
			}
		})
	}
}

// checkRejected fails the test if decode accepts payload, which the schema
// of file rejects.
func checkRejected(
	t *testing.T,
	file schemaFile,
	payload json.RawMessage,
	decode func(json.RawMessage) error,
) {
	t.Helper()

	if !file.valid(payload) && decode(payload) == nil {
		t.Fatalf("decoder accepts %s", payload)
	}
}

// mutations returns the JSON texts of root with one change each: a value of
// the wrong JSON type, an extra field in an object, or a field left out.
func mutations(t *testing.T, root any) []json.RawMessage {
	t.Helper()

	var texts []json.RawMessage

	for _, item := range walk("", "", root) {
		if item.path == "" {
			continue
		}

		texts = append(texts,
			mustJSON(t, replaceAt(t, root, item.path, wrongType(item.value))),
			mustJSON(t, removeAt(t, root, item.path)),
		)

		if _, isObject := item.value.(map[string]any); isObject {
			texts = append(texts, mustJSON(t, replaceAt(
				t, root, item.path, withExtra(item.value),
			)))
		}
	}

	return texts
}

// removeAt returns a copy of root without the value at path.
func removeAt(t *testing.T, root any, path string) any {
	t.Helper()

	copied := mustTree(t, mustJSON(t, root))
	removePath(copied, "", path)

	return copied
}

// removePath removes the value at target from tree, the JSON value at path.
func removePath(tree any, path, target string) {
	switch tree := tree.(type) {
	case map[string]any:
		removeField(tree, path, target)
	case []any:
		for index, child := range tree {
			removePath(child, itemPath(path, index), target)
		}
	default:
	}
}

// removeField removes the value at target from fields, the object at path.
func removeField(fields map[string]any, path, target string) {
	for name, child := range fields {
		childPath := joinField(path, name)
		if childPath == target {
			delete(fields, name)

			continue
		}

		removePath(child, childPath, target)
	}
}

// withExtra returns a copy of fields with one more field.
func withExtra(value any) map[string]any {
	copied := map[string]any{extraField: true}

	if fields, isObject := value.(map[string]any); isObject {
		maps.Copy(copied, fields)
	}

	return copied
}

func TestSchemas_validator(t *testing.T) {
	t.Parallel()

	const (
		station = `"chargingStation":{"model":"m","vendorName":`
		request = `{"reason":"PowerUp",` + station
		maxText = 20
		oneMore = 1
	)

	file := readSchema(t, "BootNotificationRequest")
	longModel := strings.Replace(
		fnBootPayload,
		"SingleSocketCharger",
		strings.Repeat("m", maxText+oneMore),
		oneMore,
	)

	for payload, want := range map[string]bool{
		fnBootPayload:                         true,
		`{` + station + `"v"}}`:               false,
		`{"reason":"No",` + station + `"v"}}`: false,
		request + `1}}`:                       false,
		request + `"v","x":1}}`:               false,
		longModel:                             false,
		`[`:                                   false,
	} {
		if got := file.valid([]byte(payload)); got != want {
			t.Fatalf("%s: got %v", payload, got)
		}
	}
}

func TestSchemas_validatorNumbers(t *testing.T) {
	t.Parallel()

	const (
		start  = `{"currentTime":"2026-01-02T03:04:05Z",`
		status = `,"status":"Accepted"}`
	)

	file := readSchema(t, "BootNotificationResponse")

	for payload, want := range map[string]bool{
		start + `"interval":5.0` + status:              true,
		start + `"interval":5.5` + status:              false,
		`{"currentTime":"today","interval":5` + status: false,
	} {
		if got := file.valid([]byte(payload)); got != want {
			t.Fatalf("%s: got %v", payload, got)
		}
	}
}
