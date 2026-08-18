package slices

import "testing"

func Test07_SplitHalf(t *testing.T) {
	tests := []struct {
		name            string
		in              []int
		wantFirst, want []int
	}{
		{"even length", []int{1, 2, 3, 4}, []int{1, 2}, []int{3, 4}},
		{"odd length keeps extra in second", []int{1, 2, 3}, []int{1}, []int{2, 3}},
		{"single element", []int{9}, []int{}, []int{9}},
		{"empty", []int{}, []int{}, []int{}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			first, second := SplitHalf(tc.in)
			if !equalInts(first, tc.wantFirst) {
				t.Errorf("SplitHalf(%v) first = %v, want %v", tc.in, first, tc.wantFirst)
			}
			if !equalInts(second, tc.want) {
				t.Errorf("SplitHalf(%v) second = %v, want %v", tc.in, second, tc.want)
			}
		})
	}
}

func Test07_SplitHalfReturnsViews(t *testing.T) {
	in := []int{1, 2, 3, 4}
	first, second := SplitHalf(in)

	if !sharesBackingArray(in, first) {
		t.Error("the first half must be a view into s, not a copy")
	}
	if !sharesBackingArray(in[2:], second) {
		t.Error("the second half must be a view into s, not a copy")
	}
}

func Test07_AppendToFirstHalfDoesNotTouchSecond(t *testing.T) {
	in := []int{1, 2, 3, 4}
	first, second := SplitHalf(in)

	before := append([]int(nil), second...)
	grown := append(first, 999)

	if !equalInts(second, before) {
		t.Errorf("after appending to the first half, the second half = %v, want %v: the append overwrote it", second, before)
	}
	if !equalInts(grown, []int{1, 2, 999}) {
		t.Errorf("append to the first half produced %v, want [1 2 999]", grown)
	}
	if len(in) == 4 && in[2] == 999 {
		t.Error("the append wrote into the original slice at index 2, which belongs to the second half")
	}
}
