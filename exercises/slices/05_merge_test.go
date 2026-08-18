package slices

import (
	"testing"

	"goprep/internal/buildinfo"
)

func Test05_Merge(t *testing.T) {
	tests := []struct {
		name string
		a, b []int
		want []int
	}{
		{"interleaved", []int{1, 3, 5}, []int{2, 4, 6}, []int{1, 2, 3, 4, 5, 6}},
		{"disjoint ranges", []int{1, 2}, []int{8, 9}, []int{1, 2, 8, 9}},
		{"b exhausted first", []int{1, 2, 3, 4}, []int{2}, []int{1, 2, 2, 3, 4}},
		{"duplicates kept", []int{1, 1, 2}, []int{1, 2}, []int{1, 1, 1, 2, 2}},
		{"a empty", nil, []int{1, 2}, []int{1, 2}},
		{"b empty", []int{1, 2}, nil, []int{1, 2}},
		{"both empty", nil, nil, []int{}},
		{"negatives", []int{-5, -1}, []int{-3, 0}, []int{-5, -3, -1, 0}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			a := append([]int(nil), tc.a...)
			b := append([]int(nil), tc.b...)

			got := Merge(a, b)
			if !equalInts(got, tc.want) {
				t.Errorf("Merge(%v, %v) = %v, want %v", tc.a, tc.b, got, tc.want)
			}
			if got == nil {
				t.Error("Merge must return an empty non-nil slice, never nil")
			}
			if !equalInts(a, tc.a) || !equalInts(b, tc.b) {
				t.Errorf("Merge modified its inputs: a = %v (want %v), b = %v (want %v)", a, tc.a, b, tc.b)
			}
		})
	}
}

func Test05_MergeAllocatesOnce(t *testing.T) {
	if buildinfo.RaceEnabled {
		t.Skip("allocation counts are not reliable under the race detector")
	}

	a := []int{1, 3, 5, 7, 9, 11, 13}
	b := []int{2, 4, 6, 8, 10, 12}
	allocs := testing.AllocsPerRun(50, func() {
		_ = Merge(a, b)
	})
	if allocs > 1 {
		t.Errorf("Merge allocated %.0f time(s) per call, want exactly 1: size the result up front instead of growing it", allocs)
	}
}
