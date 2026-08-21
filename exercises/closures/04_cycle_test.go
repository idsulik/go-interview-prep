package closures

import "testing"

func Test04_Cycle(t *testing.T) {
	t.Run("wraps", func(t *testing.T) {
		next := Cycle(1, 2, 3)
		want := []int{1, 2, 3, 1, 2, 3, 1}
		for i, w := range want {
			if got := call(t, next); got != w {
				t.Fatalf("call %d: Cycle(1,2,3)() = %d, want %d", i, got, w)
			}
		}
	})

	t.Run("one value", func(t *testing.T) {
		next := Cycle(9)
		for i := 0; i < 3; i++ {
			if got := call(t, next); got != 9 {
				t.Fatalf("Cycle(9)() = %d, want 9", got)
			}
		}
	})

	t.Run("empty", func(t *testing.T) {
		next := Cycle()
		if got := call(t, next); got != 0 {
			t.Errorf("Cycle()() = %d, want 0", got)
		}
	})

	t.Run("independent", func(t *testing.T) {
		a, b := Cycle(1, 2), Cycle(1, 2)
		if call(t, a) != 1 {
			t.Fatal("a first value")
		}
		if got := call(t, b); got != 1 {
			t.Errorf("b() = %d, want 1 (separate from a)", got)
		}
	})
}
