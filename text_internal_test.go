//go:build !functional && !integration

package ocpp21j

import "testing"

// encoding/json reads half of a surrogate pair and a wrong byte as U+FFFD, so
// two different texts would become one.
func TestIsJSON(t *testing.T) {
	t.Parallel()

	for text, want := range map[string]bool{
		`"plain"`:                true,
		`"\n \\ud800 \"`:         false,
		`"\n \\ud800"`:           true,
		`"\u00e9 \uD7FF \ue000"`: true,
		`"\ud83d\ude00"`:         true,
		`"\uD83D\uDE00 \ud800"`:  false,
		`"\ud800"`:               false,
		`"\ude00"`:               false,
		`"\ud83d "`:              false,
		`"\ud83d\n"`:             false,
		`"\ud83d\u0041"`:         false,
		`"\ude00\ud83d"`:         false,
		`{"\ud800":1}`:           false,
		"\"\xff\"":               false,
		`{`:                      false,
	} {
		if got := isJSON([]byte(text)); got != want {
			t.Errorf("isJSON(%+q) = %t, want %t", text, got, want)
		}
	}
}
