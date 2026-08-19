package strings

import "testing"

func Test07_FindRune(t *testing.T) {
	tests := []struct {
		name string
		s    string
		r    rune
		want int
	}{
		{"ascii present", "hello", 'l', 2},
		{"ascii missing", "hello", 'z', -1},
		{"ascii first", "abc", 'a', 0},
		{"cyrillic first", "го", 'г', 0},
		{"cyrillic second", "го", 'о', 2},
		{"after ascii prefix", "xго", 'г', 1},
		{"emoji", "a🙂b", '🙂', 1},
		{"after emoji", "a🙂b", 'b', 5},
		{"empty", "", 'a', -1},
		{"continuation byte is not a rune", "го", rune(0xb3), -1},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := FindRune(tc.s, tc.r)
			if got != tc.want {
				t.Errorf("FindRune(%q, %q) = %d, want %d", tc.s, tc.r, got, tc.want)
			}
		})
	}
}
