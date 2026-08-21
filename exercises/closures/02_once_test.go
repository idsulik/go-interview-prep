package closures

import "testing"

func Test02_Once(t *testing.T) {
	t.Run("runs once", func(t *testing.T) {
		calls := 0
		g := Once(func() int {
			calls++
			return 7
		})
		if got := call(t, g); got != 7 {
			t.Fatalf("first Once(...)() = %d, want 7", got)
		}
		if got := call(t, g); got != 7 {
			t.Errorf("second Once(...)() = %d, want 7", got)
		}
		if calls != 1 {
			t.Errorf("f ran %d times, want 1", calls)
		}
	})

	t.Run("nil f", func(t *testing.T) {
		g := Once(nil)
		if got := call(t, g); got != 0 {
			t.Errorf("Once(nil)() = %d, want 0", got)
		}
		if got := call(t, g); got != 0 {
			t.Errorf("second Once(nil)() = %d, want 0", got)
		}
	})

	t.Run("independent", func(t *testing.T) {
		n := 0
		f := func() int {
			n++
			return n
		}
		a, b := Once(f), Once(f)
		if call(t, a) != 1 {
			t.Fatal("a should take the first f result")
		}
		if got := call(t, b); got != 2 {
			t.Errorf("b() = %d, want 2 (its own first call)", got)
		}
	})
}
