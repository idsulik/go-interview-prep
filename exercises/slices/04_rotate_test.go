package slices

import (
	"testing"

	"goprep/internal/buildinfo"
)

func Test04_Rotate(t *testing.T) {
	tests := []struct {
		name string
		in   []int
		k    int
		want []int
	}{
		{"by one", []int{1, 2, 3, 4, 5}, 1, []int{2, 3, 4, 5, 1}},
		{"by two", []int{1, 2, 3, 4, 5}, 2, []int{3, 4, 5, 1, 2}},
		{"by zero", []int{1, 2, 3}, 0, []int{1, 2, 3}},
		{"by len", []int{1, 2, 3}, 3, []int{1, 2, 3}},
		{"more than len", []int{1, 2, 3, 4}, 6, []int{3, 4, 1, 2}},
		{"far more than len", []int{1, 2, 3}, 100, []int{2, 3, 1}},
		{"negative rotates right", []int{1, 2, 3, 4, 5}, -1, []int{5, 1, 2, 3, 4}},
		{"negative beyond len", []int{1, 2, 3, 4}, -6, []int{3, 4, 1, 2}},
		{"single element", []int{7}, 3, []int{7}},
		{"empty", []int{}, 2, []int{}},
		{"nil", nil, 2, nil},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			in := append([]int(nil), tc.in...)
			Rotate(in, tc.k)
			if !equalInts(in, tc.want) {
				t.Errorf("after Rotate(%v, %d) slice = %v, want %v", tc.in, tc.k, in, tc.want)
			}
		})
	}
}

func Test04_RotateDoesNotAllocate(t *testing.T) {
	if buildinfo.RaceEnabled {
		t.Skip("allocation counts are not reliable under the race detector")
	}

	s := []int{1, 2, 3, 4, 5, 6, 7, 8}
	allocs := testing.AllocsPerRun(50, func() {
		Rotate(s, 3)
	})
	if allocs > 0 {
		t.Errorf("Rotate allocated %.0f time(s) per call, want 0: it must rotate in place with O(1) extra space", allocs)
	}
}
