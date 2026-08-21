package generics

import "testing"

func Test01_First(t *testing.T) {
	t.Run("ints", func(t *testing.T) {
		got, ok := First([]int{7, 8, 9})
		if !ok || got != 7 {
			t.Errorf("First([]int{7, 8, 9}) = %d, %v, want 7, true", got, ok)
		}
	})

	t.Run("strings", func(t *testing.T) {
		got, ok := First([]string{"a", "b"})
		if !ok || got != "a" {
			t.Errorf("First([]string{\"a\", \"b\"}) = %q, %v, want \"a\", true", got, ok)
		}
	})

	t.Run("nil int slice", func(t *testing.T) {
		got, ok := First([]int(nil))
		if ok || got != 0 {
			t.Errorf("First([]int(nil)) = %d, %v, want 0, false", got, ok)
		}
	})

	t.Run("empty string slice", func(t *testing.T) {
		got, ok := First([]string{})
		if ok || got != "" {
			t.Errorf("First([]string{}) = %q, %v, want \"\", false", got, ok)
		}
	})
}
