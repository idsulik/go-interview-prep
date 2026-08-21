package generics

import "testing"

func Test06_Last(t *testing.T) {
	t.Run("ints", func(t *testing.T) {
		got, ok := Last([]int{7, 8, 9})
		if !ok || got != 9 {
			t.Errorf("Last([]int{7, 8, 9}) = %d, %v, want 9, true", got, ok)
		}
	})

	t.Run("strings", func(t *testing.T) {
		got, ok := Last([]string{"a", "b"})
		if !ok || got != "b" {
			t.Errorf("Last([]string{\"a\", \"b\"}) = %q, %v, want \"b\", true", got, ok)
		}
	})

	t.Run("one element", func(t *testing.T) {
		got, ok := Last([]int{4})
		if !ok || got != 4 {
			t.Errorf("Last([]int{4}) = %d, %v, want 4, true", got, ok)
		}
	})

	t.Run("nil", func(t *testing.T) {
		got, ok := Last([]int(nil))
		if ok || got != 0 {
			t.Errorf("Last([]int(nil)) = %d, %v, want 0, false", got, ok)
		}
	})

	t.Run("empty", func(t *testing.T) {
		got, ok := Last([]string{})
		if ok || got != "" {
			t.Errorf("Last([]string{}) = %q, %v, want \"\", false", got, ok)
		}
	})
}
