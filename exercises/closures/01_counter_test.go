package closures

import "testing"

func Test01_Counter(t *testing.T) {
	t.Run("sequence", func(t *testing.T) {
		next := Counter()
		for _, want := range []int{1, 2, 3, 4} {
			if got := call(t, next); got != want {
				t.Fatalf("next() = %d, want %d", got, want)
			}
		}
	})

	t.Run("independent", func(t *testing.T) {
		a, b := Counter(), Counter()
		if got := call(t, a); got != 1 {
			t.Fatalf("a() = %d, want 1", got)
		}
		if got := call(t, a); got != 2 {
			t.Fatalf("a() = %d, want 2", got)
		}
		if got := call(t, b); got != 1 {
			t.Errorf("b() = %d, want 1 (separate from a)", got)
		}
	})
}
