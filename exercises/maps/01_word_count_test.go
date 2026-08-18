package maps

import "testing"

func Test01_WordCount(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want map[string]int
	}{
		{"simple", "a b a", map[string]int{"a": 2, "b": 1}},
		{"case insensitive", "Go go GO", map[string]int{"go": 3}},
		{"mixed whitespace", "one\ttwo\nthree  one", map[string]int{"one": 2, "two": 1, "three": 1}},
		{"leading and trailing spaces", "  a  ", map[string]int{"a": 1}},
		{"empty string", "", map[string]int{}},
		{"only whitespace", " \t\n ", map[string]int{}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := WordCount(tc.in)
			if got == nil {
				t.Fatal("WordCount returned nil, want an empty non-nil map")
			}
			if !equalIntMaps(got, tc.want) {
				t.Errorf("WordCount(%q) = %v, want %v", tc.in, got, tc.want)
			}
		})
	}
}
