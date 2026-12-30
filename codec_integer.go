package ocpp21j

import (
	"strconv"
	"strings"
)

// More parts of a JSON number (RFC 8259, section 6).
const (
	exponentMarks = "eE"
	plusMark      = "+"
	oneDigit      = "1"
)

// maxIntegerDigits is more digits than any value of [types.Integer] has. A
// whole number with more digits is out of its range.
const maxIntegerDigits = 19

// noExponent is the exponent of a number without one, and the least
// exponent of a whole number.
const noExponent = 0

// markLength is the length of the exponent mark e or E.
const markLength = 1

// integerText returns number, a JSON number, as the text of a whole number
// with no point and no exponent, such as "50" for 5e1 or 5.0e1. It returns
// false if number has a fraction that is not zero, such as 3.5.
//
// The JSON schemas of Part 3 are draft-06, where the type integer means a
// number with a zero fractional part, so 5.0 and 5e0 are integers too. A
// whole number with more than maxIntegerDigits digits comes back as a text
// that strconv.ParseInt reports out of range, without building a long text.
func integerText(number string) (string, bool) {
	sign := ""
	if unsigned, negative := strings.CutPrefix(number, minusSign); negative {
		sign = minusSign
		number = unsigned
	}

	mantissa, exponent := splitExponent(number)
	integerPart, fractionPart, _ := strings.Cut(mantissa, decimalPoint)

	// The value is digits times 10 to the power shift.
	digits := strings.TrimLeft(integerPart+fractionPart, zeroDigit)
	if digits == "" {
		return zeroDigit, true
	}

	trimmed := strings.TrimRight(digits, zeroDigit)
	shift := exponent - len(fractionPart) + len(digits) - len(trimmed)

	switch {
	case shift < noExponent:
		return "", false
	case len(trimmed)+shift > maxIntegerDigits:
		return sign + oneDigit + strings.Repeat(zeroDigit, maxIntegerDigits),
			true
	default:
		return sign + trimmed + strings.Repeat(zeroDigit, shift), true
	}
}

// splitExponent returns the mantissa and the exponent of number, a JSON
// number with no sign. It cuts a larger exponent to a bound that no count of
// digits in number outweighs, so a sum with it is right and cannot overflow.
func splitExponent(number string) (string, int) {
	mark := strings.IndexAny(number, exponentMarks)
	if mark < noExponent {
		return number, noExponent
	}

	bound := len(number) + maxIntegerDigits
	text := strings.TrimPrefix(number[mark+markLength:], plusMark)

	exponent, err := strconv.Atoi(text)

	switch {
	case err != nil && strings.HasPrefix(text, minusSign):
		return number[:mark], -bound
	case err != nil:
		return number[:mark], bound
	default:
		return number[:mark], min(max(exponent, -bound), bound)
	}
}
