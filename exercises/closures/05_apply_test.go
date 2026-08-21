package closures

import "testing"

func Test05_Apply(t *testing.T) {
	plus1 := func(x int) int { return x + 1 }
	times2 := func(x int) int { return x * 2 }

	tests := []struct {
		name  string
		x     int
		steps []func(int) int
		want  int
	}{
		{"no steps", 7, nil, 7},
		{"one", 3, []func(int) int{plus1}, 4},
		{"in order", 3, []func(int) int{plus1, times2}, 8}, // (3+1)*2
		{"other order", 3, []func(int) int{times2, plus1}, 7},
		{"nil step skipped", 3, []func(int) int{plus1, nil, times2}, 8},
		{"only nils", 5, []func(int) int{nil, nil}, 5},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := Apply(tc.x, tc.steps...)
			if got != tc.want {
				t.Errorf("Apply(%d, ...) = %d, want %d", tc.x, got, tc.want)
			}
		})
	}
}
