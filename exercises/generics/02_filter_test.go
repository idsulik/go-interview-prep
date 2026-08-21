package generics

import "testing"

func Test02_Filter(t *testing.T) {
	t.Run("keep some", func(t *testing.T) {
		in := []int{1, 2, 3, 4}
		got := Filter(in, func(n int) bool { return n%2 == 0 })
		if got == nil {
			t.Fatal("Filter returned nil, want a non-nil slice")
		}
		if !equal(got, []int{2, 4}) {
			t.Errorf("Filter(evens) = %v, want [2 4]", got)
		}
		if !equal(in, []int{1, 2, 3, 4}) {
			t.Errorf("Filter mutated s: %v, want [1 2 3 4]", in)
		}
	})

	t.Run("strings", func(t *testing.T) {
		got := Filter([]string{"a", "bb", "c"}, func(s string) bool { return len(s) == 1 })
		if !equal(got, []string{"a", "c"}) {
			t.Errorf("Filter(len==1) = %v, want [a c]", got)
		}
	})

	t.Run("keep none", func(t *testing.T) {
		got := Filter([]int{1, 2}, func(int) bool { return false })
		if got == nil {
			t.Fatal("Filter returned nil, want an empty non-nil slice")
		}
		if len(got) != 0 {
			t.Errorf("Filter(keep none) len = %d, want 0", len(got))
		}
	})

	t.Run("nil keep", func(t *testing.T) {
		got := Filter([]int{1, 2}, nil)
		if got == nil {
			t.Fatal("Filter(nil keep) returned nil, want an empty non-nil slice")
		}
		if len(got) != 0 {
			t.Errorf("Filter(nil keep) = %v, want empty", got)
		}
	})

	t.Run("nil slice", func(t *testing.T) {
		got := Filter([]int(nil), func(int) bool { return true })
		if got == nil {
			t.Fatal("Filter(nil) returned nil, want an empty non-nil slice")
		}
		if len(got) != 0 {
			t.Errorf("Filter(nil) len = %d, want 0", len(got))
		}
	})
}
