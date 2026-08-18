package maps

import "testing"

func Test02_SortedKeys(t *testing.T) {
	tests := []struct {
		name string
		in   map[string]int
		want []string
	}{
		{"already sorted", map[string]int{"a": 1, "b": 2}, []string{"a", "b"}},
		{"needs sorting", map[string]int{"c": 1, "a": 2, "b": 3}, []string{"a", "b", "c"}},
		{"uppercase sorts before lowercase", map[string]int{"b": 1, "A": 2}, []string{"A", "b"}},
		{"single key", map[string]int{"only": 1}, []string{"only"}},
		{"empty map", map[string]int{}, []string{}},
		{"nil map", nil, []string{}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := SortedKeys(tc.in)
			if !equalStrings(got, tc.want) {
				t.Errorf("SortedKeys(%v) = %v, want %v", tc.in, got, tc.want)
			}
		})
	}
}

func Test02_SortedKeysIsStableAcrossRuns(t *testing.T) {
	m := map[string]int{"d": 1, "a": 2, "c": 3, "b": 4}
	first := SortedKeys(m)

	for i := 0; i < 20; i++ {
		if got := SortedKeys(m); !equalStrings(got, first) {
			t.Fatalf("run %d returned %v, want %v: the result must not depend on map iteration order", i, got, first)
		}
	}
}
