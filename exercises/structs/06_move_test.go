package structs

import "testing"

func Test06_Move(t *testing.T) {
	tests := []struct {
		name   string
		p      Point
		dx, dy int
		want   Point
	}{
		{"origin", Point{}, 1, 2, Point{X: 1, Y: 2}},
		{"positive", Point{X: 1, Y: 2}, 3, 4, Point{X: 4, Y: 6}},
		{"negative", Point{X: 5, Y: 5}, -1, -2, Point{X: 4, Y: 3}},
		{"zero delta", Point{X: 1, Y: 1}, 0, 0, Point{X: 1, Y: 1}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			p := tc.p
			p.Move(tc.dx, tc.dy)
			if p != tc.want {
				t.Errorf("after Point%+v.Move(%d, %d) got %+v, want %+v", tc.p, tc.dx, tc.dy, p, tc.want)
			}
		})
	}
}
