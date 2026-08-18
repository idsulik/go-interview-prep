package slices

import "testing"

func Test01_RemoveAt(t *testing.T) {
	tests := []struct {
		name string
		in   []int
		i    int
		want []int
	}{
		{"middle", []int{1, 2, 3, 4}, 1, []int{1, 3, 4}},
		{"first", []int{1, 2, 3}, 0, []int{2, 3}},
		{"last", []int{1, 2, 3}, 2, []int{1, 2}},
		{"single element", []int{7}, 0, []int{}},
		{"index too large", []int{1, 2}, 2, []int{1, 2}},
		{"negative index", []int{1, 2}, -1, []int{1, 2}},
		{"empty slice", []int{}, 0, []int{}},
		{"nil slice", nil, 0, nil},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			in := append([]int(nil), tc.in...)
			got := RemoveAt(in, tc.i)
			if !equalInts(got, tc.want) {
				t.Errorf("RemoveAt(%v, %d) = %v, want %v", tc.in, tc.i, got, tc.want)
			}
		})
	}
}

func Test01_RemoveAtReusesBackingArray(t *testing.T) {
	in := []int{1, 2, 3, 4}
	got := RemoveAt(in, 1)

	if !sharesBackingArray(in, got) {
		t.Error("RemoveAt allocated a new slice; it must modify s in place and reuse its backing array")
	}
	if cap(got) != cap(in) {
		t.Errorf("cap(result) = %d, want %d: the backing array must not change", cap(got), cap(in))
	}
}
