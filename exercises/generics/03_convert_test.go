package generics

import (
	"fmt"
	"testing"
)

func Test03_Convert(t *testing.T) {
	t.Run("int to string", func(t *testing.T) {
		in := []int{1, 2}
		got := Convert(in, func(n int) string { return fmt.Sprintf("%d", n) })
		if got == nil {
			t.Fatal("Convert returned nil, want a non-nil slice")
		}
		if !equal(got, []string{"1", "2"}) {
			t.Errorf("Convert(int→string) = %v, want [1 2]", got)
		}
		if !equal(in, []int{1, 2}) {
			t.Errorf("Convert mutated s: %v, want [1 2]", in)
		}
	})

	t.Run("string to len", func(t *testing.T) {
		got := Convert([]string{"a", "bb"}, func(s string) int { return len(s) })
		if !equal(got, []int{1, 2}) {
			t.Errorf("Convert(len) = %v, want [1 2]", got)
		}
	})

	t.Run("nil slice", func(t *testing.T) {
		got := Convert([]int(nil), func(n int) int { return n })
		if got == nil {
			t.Fatal("Convert(nil) returned nil, want an empty non-nil slice")
		}
		if len(got) != 0 {
			t.Errorf("Convert(nil) len = %d, want 0", len(got))
		}
	})

	t.Run("empty", func(t *testing.T) {
		got := Convert([]string{}, func(s string) int { return len(s) })
		if got == nil {
			t.Fatal("Convert(empty) returned nil, want an empty non-nil slice")
		}
		if len(got) != 0 {
			t.Errorf("Convert(empty) len = %d, want 0", len(got))
		}
	})
}
