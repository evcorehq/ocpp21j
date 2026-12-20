package testutil

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	types "github.com/aasanchez/ocpp21types"
)

// RequireFieldError fails the test unless err holds at least one
// [*types.ValidationError] and the Field of each one is field or a path
// inside it, such as "field.status" or "field[0]". When want is not nil,
// err must also wrap want, such as [types.ErrEmptyValue].
func RequireFieldError(t *testing.T, err error, field string, want error) {
	t.Helper()

	validationErrs := types.ValidationErrors(err)
	if validationErrs == nil {
		t.Fatalf("error = %v, want a *types.ValidationError for %q", err, field)
	}

	if want != nil && !errors.Is(err, want) {
		t.Errorf("error = %v, want it to wrap %v", err, want)
	}

	for _, validationErr := range validationErrs {
		if !inside(validationErr.Field, field) {
			t.Errorf("Field = %q, want %q or a path inside it",
				validationErr.Field, field)
		}
	}
}

// inside reports whether path is field or a path inside field.
func inside(path, field string) bool {
	return path == field ||
		strings.HasPrefix(path, field+".") ||
		strings.HasPrefix(path, field+"[")
}

// RequireNoError fails the test now if err is not nil.
func RequireNoError(t *testing.T, err error) {
	t.Helper()

	if err != nil {
		t.Fatalf("error = %v, want nil", err)
	}
}

// RequireEqual fails the test unless got and want are deeply equal. name
// names the value in the failure message, such as an accessor.
func RequireEqual(t *testing.T, name string, got, want any) {
	t.Helper()

	if !reflect.DeepEqual(got, want) {
		t.Errorf("%s = %v, want %v", name, got, want)
	}
}
