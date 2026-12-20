// Package testutil builds valid values of ocpp21types for the tests of
// ocpp21j. Each function panics if the build fails, because that means a
// broken test, not a broken payload. Its builders follow those of
// ocpp21messages.
//
// It is internal, so it is not part of the public API. Examples must not
// use it: a reader of pkg.go.dev cannot import it.
package testutil
