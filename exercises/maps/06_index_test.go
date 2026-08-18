package maps

import "testing"

func Test06_Index(t *testing.T) {
	tests := []struct {
		name string
		in   []string
		want map[string]int
	}{
		{"distinct words", []string{"a", "b", "c"}, map[string]int{"a": 0, "b": 1, "c": 2}},
		{"repeats keep the first position", []string{"a", "b", "a"}, map[string]int{"a": 0, "b": 1}},
		{"single word", []string{"only"}, map[string]int{"only": 0}},
		{"empty slice", []string{}, map[string]int{}},
		{"nil slice", nil, map[string]int{}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("Index(%q) panicked: %v", tc.in, r)
				}
			}()

			got := Index(tc.in)
			if got == nil {
				t.Fatal("Index returned nil, want an empty non-nil map")
			}
			if !equalIntMaps(got, tc.want) {
				t.Errorf("Index(%q) = %v, want %v", tc.in, got, tc.want)
			}
		})
	}
}

func Test06_IndexResultIsWritable(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("writing to the returned map panicked: %v; Index must return an initialised map", r)
		}
	}()

	got := Index(nil)
	got["late"] = 42
}
