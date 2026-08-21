package generics

import "testing"

func Test07_Reverse(t *testing.T) {
	t.Run("ints", func(t *testing.T) {
		in := []int{1, 2, 3}
		got := Reverse(in)
		if !equal(got, []int{3, 2, 1}) {
			t.Errorf("Reverse([1 2 3]) = %v, want [3 2 1]", got)
		}
		if !equal(in, []int{1, 2, 3}) {
			t.Errorf("Reverse mutated s: %v, want [1 2 3]", in)
		}
		if len(got) > 0 && sharesBacking(in, got) {
			t.Error("Reverse result shares its backing array with s")
		}
	})

	t.Run("strings", func(t *testing.T) {
		in := []string{"a", "b"}
		got := Reverse(in)
		if !equal(got, []string{"b", "a"}) {
			t.Errorf("Reverse = %v, want [b a]", got)
		}
		if !equal(in, []string{"a", "b"}) {
			t.Errorf("Reverse mutated s: %v, want [a b]", in)
		}
	})

	t.Run("nil", func(t *testing.T) {
		if got := Reverse([]int(nil)); got != nil {
			t.Errorf("Reverse(nil) = %v, want nil", got)
		}
	})

	t.Run("empty", func(t *testing.T) {
		got := Reverse([]int{})
		if got == nil {
			t.Fatal("Reverse(empty) returned nil, want an empty non-nil slice")
		}
		if len(got) != 0 {
			t.Errorf("Reverse(empty) len = %d, want 0", len(got))
		}
	})
}
