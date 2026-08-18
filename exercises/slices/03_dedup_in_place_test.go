package slices

import (
	"testing"

	"goprep/internal/buildinfo"
)

func Test03_DedupInPlace(t *testing.T) {
	tests := []struct {
		name string
		in   []int
		want []int
	}{
		{"no duplicates", []int{1, 2, 3}, []int{1, 2, 3}},
		{"one run", []int{1, 1, 2, 3}, []int{1, 2, 3}},
		{"several runs", []int{1, 1, 2, 2, 2, 3, 4, 4}, []int{1, 2, 3, 4}},
		{"all the same", []int{5, 5, 5, 5}, []int{5}},
		{"duplicates at the end", []int{1, 2, 3, 3}, []int{1, 2, 3}},
		{"negatives", []int{-3, -3, -1, 0, 0}, []int{-3, -1, 0}},
		{"single element", []int{9}, []int{9}},
		{"empty", []int{}, []int{}},
		{"nil", nil, nil},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			in := append([]int(nil), tc.in...)
			got := DedupInPlace(in)
			if !equalInts(got, tc.want) {
				t.Errorf("DedupInPlace(%v) = %v, want %v", tc.in, got, tc.want)
			}
		})
	}
}

func Test03_DedupInPlaceReusesBackingArray(t *testing.T) {
	in := []int{1, 1, 2, 3}
	got := DedupInPlace(in)

	if !sharesBackingArray(in, got) {
		t.Error("DedupInPlace must work in place and return a slice backed by the original array")
	}
	if cap(got) != cap(in) {
		t.Errorf("cap(result) = %d, want %d: no new backing array may be allocated", cap(got), cap(in))
	}
}

func Test03_DedupInPlaceDoesNotAllocate(t *testing.T) {
	if buildinfo.RaceEnabled {
		t.Skip("allocation counts are not reliable under the race detector")
	}

	s := []int{1, 1, 2, 2, 3, 4, 4, 5, 5, 5}
	allocs := testing.AllocsPerRun(50, func() {
		_ = DedupInPlace(s)
	})
	if allocs > 0 {
		t.Errorf("DedupInPlace allocated %.0f time(s) per call, want 0: O(1) extra space means no allocations", allocs)
	}
}
