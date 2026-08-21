package closures

import "testing"

func Test03_Compose(t *testing.T) {
	plus1 := func(x int) int { return x + 1 }
	times2 := func(x int) int { return x * 2 }

	tests := []struct {
		name string
		f, g func(int) int
		x    int
		want int
	}{
		{"f then g inside", plus1, times2, 3, 7}, // 3*2+1
		{"other order", times2, plus1, 3, 8},     // (3+1)*2
		{"nil g", plus1, nil, 3, 4},
		{"nil f", nil, times2, 3, 6},
		{"both nil", nil, nil, 9, 9},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := call1(t, Compose(tc.f, tc.g), tc.x)
			if got != tc.want {
				t.Errorf("Compose(...)(%d) = %d, want %d", tc.x, got, tc.want)
			}
		})
	}
}
