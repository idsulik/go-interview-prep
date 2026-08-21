package closures

import "testing"

func Test06_Finish(t *testing.T) {
	tests := []struct {
		name string
		n    int
		want int
	}{
		{"positive", 1, 2},
		{"zero", 0, 1},
		{"negative", -3, -2},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := Finish(tc.n); got != tc.want {
				t.Errorf("Finish(%d) = %d, want %d", tc.n, got, tc.want)
			}
		})
	}
}
