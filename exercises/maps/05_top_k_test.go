package maps

import "testing"

func Test05_TopK(t *testing.T) {
	counts := map[string]int{"go": 9, "rust": 9, "c": 7, "zig": 3, "java": 1}

	tests := []struct {
		name   string
		counts map[string]int
		k      int
		want   []string
	}{
		{"top two, alphabetical tie break", counts, 2, []string{"go", "rust"}},
		{"top three", counts, 3, []string{"go", "rust", "c"}},
		{"k equals size", counts, 5, []string{"go", "rust", "c", "zig", "java"}},
		{"k larger than size", counts, 50, []string{"go", "rust", "c", "zig", "java"}},
		{"k is one", counts, 1, []string{"go"}},
		{"k is zero", counts, 0, []string{}},
		{"k is negative", counts, -1, []string{}},
		{"empty map", map[string]int{}, 3, []string{}},
		{"nil map", nil, 3, []string{}},
		{"zero and negative counts", map[string]int{"a": 0, "b": -1, "c": 1}, 3, []string{"c", "a", "b"}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			size := len(tc.counts)

			got := TopK(tc.counts, tc.k)
			if !equalStrings(got, tc.want) {
				t.Errorf("TopK(%v, %d) = %v, want %v", tc.counts, tc.k, got, tc.want)
			}
			if len(tc.counts) != size {
				t.Errorf("TopK modified its input map: len = %d, want %d", len(tc.counts), size)
			}
		})
	}
}

func Test05_TopKIsDeterministic(t *testing.T) {
	counts := map[string]int{"a": 5, "b": 5, "c": 5, "d": 5, "e": 5}

	first := TopK(counts, 3)
	for i := 0; i < 20; i++ {
		if got := TopK(counts, 3); !equalStrings(got, first) {
			t.Fatalf("run %d returned %v, want %v: ties must be broken alphabetically, not by iteration order", i, got, first)
		}
	}
}
