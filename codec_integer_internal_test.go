//go:build !functional && !integration

package ocpp21j

import (
	"strings"
	"testing"
)

func TestIntegerText(t *testing.T) {
	t.Parallel()

	const (
		outOfRange = "10000000000000000000"
		five       = "5"
		zero       = "0"
		manyDigits = 1000
	)

	// More zeros than any exponent bound that does not look at the number.
	zeros := strings.Repeat(zero, manyDigits)

	for _, test := range []struct {
		number, want string
		isInteger    bool
	}{
		{five, five, true},
		{"-5", "-5", true},
		{"5.0", five, true},
		{"5e0", five, true},
		{"5E1", "50", true},
		{"5.25e2", "525", true},
		{"500e-2", five, true},
		{"0.0", zero, true},
		{"-0", zero, true},
		{"1e19", outOfRange, true},
		{"-1e19", "-" + outOfRange, true},
		{"1e99999999999999999999", outOfRange, true},
		{"1e9223372036854775807", outOfRange, true},
		{"10e9223372036854775807", outOfRange, true},
		{"0." + zeros + "1e99999999999999999999", outOfRange, true},
		{"3.5", "", false},
		{"5e-1", "", false},
		{"1e-99999999999999999999", "", false},
		{"0.5e-9223372036854775808", "", false},
		{"1" + zeros + "e-99999999999999999999", "", false},
	} {
		got, isInteger := integerText(test.number)
		if got != test.want || isInteger != test.isInteger {
			t.Fatalf(
				"%s: got %q, %v, want %q, %v",
				test.number, got, isInteger, test.want, test.isInteger,
			)
		}
	}
}
