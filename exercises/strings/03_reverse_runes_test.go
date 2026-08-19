package strings

import (
	"testing"
	"unicode/utf8"
)

func Test03_ReverseRunes(t *testing.T) {
	tests := []struct {
		name string
		s    string
		want string
	}{
		{"ascii", "hello", "olleh"},
		{"cyrillic", "привет", "тевирп"},
		{"two runes", "го", "ог"},
		{"emoji stays intact", "a🙂b", "b🙂a"},
		{"only emoji", "🙂", "🙂"},
		{"single ascii", "x", "x"},
		{"empty", "", ""},
		{"spaces kept", "a b", "b a"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := ReverseRunes(tc.s)
			if got != tc.want {
				t.Errorf("ReverseRunes(%q) = %q, want %q", tc.s, got, tc.want)
			}
			if !utf8.ValidString(got) {
				t.Errorf("ReverseRunes(%q) = %q, which is not valid UTF-8; the bytes were reversed, not the runes", tc.s, got)
			}
		})
	}
}
