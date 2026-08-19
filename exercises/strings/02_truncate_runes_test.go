package strings

import (
	"testing"
	"unicode/utf8"
)

func Test02_TruncateRunes(t *testing.T) {
	tests := []struct {
		name string
		s    string
		n    int
		want string
	}{
		{"ascii shorter", "hello", 3, "hel"},
		{"ascii exact", "hello", 5, "hello"},
		{"ascii longer than s", "hi", 10, "hi"},
		{"cyrillic two runes", "привет", 2, "пр"},
		{"cyrillic one rune", "привет", 1, "п"},
		{"emoji", "a🙂b", 2, "a🙂"},
		{"zero", "hello", 0, ""},
		{"negative", "hello", -3, ""},
		{"empty", "", 2, ""},
		{"empty with zero", "", 0, ""},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := TruncateRunes(tc.s, tc.n)
			if got != tc.want {
				t.Errorf("TruncateRunes(%q, %d) = %q, want %q", tc.s, tc.n, got, tc.want)
			}
			if !utf8.ValidString(got) {
				t.Errorf("TruncateRunes(%q, %d) = %q, which is not valid UTF-8; a rune was split", tc.s, tc.n, got)
			}
		})
	}
}

func Test02_TruncateRunesDoesNotUseByteIndex(t *testing.T) {
	// "го" is two runes and four bytes. s[:2] is the first rune, not both.
	got := TruncateRunes("го", 2)
	if got != "го" {
		t.Errorf("TruncateRunes(%q, 2) = %q, want %q: n is a rune count, not a byte index", "го", got, "го")
	}
}
