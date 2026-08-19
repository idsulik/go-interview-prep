package strings

import (
	"testing"
	"unicode/utf8"
)

func Test06_Prefix(t *testing.T) {
	tests := []struct {
		name string
		s    string
		n    int
		want string
	}{
		{"ascii works either way", "hello", 2, "he"},
		{"ascii whole string", "hi", 2, "hi"},
		{"ascii n past the end", "hi", 10, "hi"},
		{"cyrillic two runes", "привет", 2, "пр"},
		{"cyrillic one rune", "привет", 1, "п"},
		{"two-rune string asked for both", "го", 2, "го"},
		{"n between rune count and byte length", "го", 3, "го"},
		{"emoji", "a🙂b", 2, "a🙂"},
		{"zero", "hello", 0, ""},
		{"negative", "hello", -1, ""},
		{"empty", "", 2, ""},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("Prefix(%q, %d) panicked: %v", tc.s, tc.n, r)
				}
			}()

			got := Prefix(tc.s, tc.n)
			if got != tc.want {
				t.Errorf("Prefix(%q, %d) = %q, want %q", tc.s, tc.n, got, tc.want)
			}
			if !utf8.ValidString(got) {
				t.Errorf("Prefix(%q, %d) = %q, which is not valid UTF-8; n was treated as a byte index", tc.s, tc.n, got)
			}
		})
	}
}
