package generics

import "testing"

type score int

func Test05_Clamp(t *testing.T) {
	t.Run("inside", func(t *testing.T) {
		if got := Clamp(5, 0, 10); got != 5 {
			t.Errorf("Clamp(5, 0, 10) = %d, want 5", got)
		}
	})

	t.Run("below", func(t *testing.T) {
		if got := Clamp(-1, 0, 10); got != 0 {
			t.Errorf("Clamp(-1, 0, 10) = %d, want 0", got)
		}
	})

	t.Run("above", func(t *testing.T) {
		if got := Clamp(11, 0, 10); got != 10 {
			t.Errorf("Clamp(11, 0, 10) = %d, want 10", got)
		}
	})

	t.Run("int64", func(t *testing.T) {
		if got := Clamp(int64(100), int64(0), int64(3)); got != 3 {
			t.Errorf("Clamp(int64) = %d, want 3", got)
		}
	})

	t.Run("float64", func(t *testing.T) {
		if got := Clamp(1.5, 0.0, 1.0); got != 1.0 {
			t.Errorf("Clamp(float64) = %v, want 1", got)
		}
	})

	t.Run("defined type", func(t *testing.T) {
		got := Clamp(score(50), score(0), score(10))
		if got != 10 {
			t.Errorf("Clamp(score(50), 0, 10) = %d, want 10", got)
		}
	})
}
