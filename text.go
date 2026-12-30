package ocpp21j

import (
	"bytes"
	"encoding/json"
	"strconv"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"
)

// Parts of an escape in a JSON string (RFC 8259 section 7).
const (
	escapeMark = '\\'
	// unicodeMark starts the escape of a UTF-16 code unit, \uXXXX.
	unicodeMark = `\u`
	// shortEscape and unicodeEscape are the lengths of \n and of \uXXXX.
	shortEscape   = 2
	unicodeEscape = 6
	// hexBase and codeUnitBits read the XXXX of \uXXXX.
	hexBase      = 16
	codeUnitBits = 16
)

// isJSON tells whether text is JSON encoded with UTF-8 (section 4.1.2) that
// encoding/json reads without a change. json.Valid alone accepts two texts that
// it changes to U+FFFD in silence: a byte that is not UTF-8, and the escape of
// half of a surrogate pair, which stands for no character.
func isJSON(text []byte) bool {
	return utf8.Valid(text) && json.Valid(text) && hasWholePairs(text)
}

// hasWholePairs tells whether each escape of a surrogate in text, valid JSON,
// is one of a pair: a high surrogate and then a low one (RFC 8259 section 7).
func hasWholePairs(text []byte) bool {
	for {
		start := bytes.IndexByte(text, escapeMark)
		if start < firstByte {
			return true
		}

		length, whole := escapeLength(text[start:])
		if !whole {
			return false
		}

		text = text[start+length:]
	}
}

// escapeLength returns the length of the escape at the start of text. A
// surrogate pair is one escape. It returns false for half of a pair.
func escapeLength(text []byte) (int, bool) {
	if !bytes.HasPrefix(text, []byte(unicodeMark)) {
		return shortEscape, true
	}

	first, rest := codeUnit(text), text[unicodeEscape:]
	if !utf16.IsSurrogate(first) {
		return unicodeEscape, true
	}

	isPair := bytes.HasPrefix(rest, []byte(unicodeMark)) &&
		utf16.DecodeRune(first, codeUnit(rest)) != unicode.ReplacementChar

	return unicodeEscape + unicodeEscape, isPair
}

// codeUnit returns the code unit of escape, which starts with \uXXXX.
func codeUnit(escape []byte) rune {
	digits := string(escape[len(unicodeMark):unicodeEscape])
	number, _ := strconv.ParseUint(digits, hexBase, codeUnitBits)

	return rune(number)
}
