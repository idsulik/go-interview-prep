package structs

import "testing"

func Test04_Set(t *testing.T) {
	t.Run("sets field", func(t *testing.T) {
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Set panicked: %v", r)
			}
		}()
		p := Point{X: 1, Y: 2}
		Set(&p, "X", 3)
		if p.X != 3 || p.Y != 2 {
			t.Errorf("Set(&p, \"X\", 3) left Point%+v, want X=3 Y=2", p)
		}
	})

	t.Run("unknown field", func(t *testing.T) {
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Set panicked: %v", r)
			}
		}()
		p := Point{X: 1, Y: 2}
		Set(&p, "Z", 3)
		if p != (Point{X: 1, Y: 2}) {
			t.Errorf("Set unknown field changed Point%+v, want original", p)
		}
	})

	t.Run("wrong type", func(t *testing.T) {
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Set panicked: %v", r)
			}
		}()
		p := Point{X: 1, Y: 2}
		Set(&p, "X", "nope")
		if p.X != 1 {
			t.Errorf("Set wrong type changed X to %d, want 1", p.X)
		}
	})

	t.Run("value not pointer", func(t *testing.T) {
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Set panicked: %v", r)
			}
		}()
		p := Point{X: 1, Y: 2}
		Set(p, "X", 3)
		if p.X != 1 {
			t.Errorf("Set on a value changed X to %d, want 1", p.X)
		}
	})

	t.Run("nil", func(t *testing.T) {
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Set(nil, ...) panicked: %v", r)
			}
		}()
		Set(nil, "X", 3)
	})
}
