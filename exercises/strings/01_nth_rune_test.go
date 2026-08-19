package strings

import (
	"testing"
	"unicode/utf8"
)

func Test01_NthRune(t *testing.T) {
	invalid := string([]byte{0xff})

	tests := []struct {
		name string
		s    string
		n    int
		r    rune
		ok   bool
	}{
		{"first ascii", "hello", 0, 'h', true},
		{"last ascii", "hello", 4, 'o', true},
		{"cyrillic second", "го", 1, 'о', true},
		{"cyrillic first", "го", 0, 'г', true},
		{"emoji in the middle", "a🙂b", 1, '🙂', true},
		{"after emoji", "a🙂b", 2, 'b', true},
		{"empty", "", 0, 0, false},
		{"negative", "ab", -1, 0, false},
		{"past the end", "го", 2, 0, false},
		{"far past the end", "a", 99, 0, false},
		{"invalid utf-8 is one rune", invalid, 0, utf8.RuneError, true},
		{"after invalid utf-8", invalid, 1, 0, false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := NthRune(tc.s, tc.n)
			if got != tc.r || ok != tc.ok {
				t.Errorf("NthRune(%q, %d) = %q, %v, want %q, %v", tc.s, tc.n, got, ok, tc.r, tc.ok)
			}
		})
	}
}
