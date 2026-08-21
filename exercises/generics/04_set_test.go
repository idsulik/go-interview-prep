package generics

import "testing"

func Test04_Set(t *testing.T) {
	t.Run("empty", func(t *testing.T) {
		s := NewSet[int]()
		if s == nil {
			t.Fatal("NewSet[int]() returned nil")
		}
		if s.Len() != 0 {
			t.Errorf("NewSet[int]().Len() = %d, want 0", s.Len())
		}
		if s.Has(1) {
			t.Error("empty set Has(1) = true, want false")
		}
	})

	t.Run("initial values unique", func(t *testing.T) {
		s := NewSet(1, 2, 1)
		if s == nil {
			t.Fatal("NewSet returned nil")
		}
		if s.Len() != 2 {
			t.Errorf("NewSet(1, 2, 1).Len() = %d, want 2", s.Len())
		}
		if !s.Has(1) || !s.Has(2) {
			t.Error("NewSet(1, 2, 1) missing 1 or 2")
		}
		if s.Has(3) {
			t.Error("NewSet(1, 2, 1).Has(3) = true, want false")
		}
	})

	t.Run("add", func(t *testing.T) {
		s := NewSet[string]()
		s.Add("a")
		s.Add("a")
		s.Add("b")
		if s.Len() != 2 {
			t.Errorf("after Add a, a, b: Len = %d, want 2", s.Len())
		}
		if !s.Has("a") || !s.Has("b") {
			t.Error("missing a or b after Add")
		}
	})

	t.Run("independent", func(t *testing.T) {
		a := NewSet(1)
		b := NewSet[int]()
		b.Add(2)
		if a.Has(2) {
			t.Error("Add on one set was visible on another")
		}
		if b.Has(1) {
			t.Error("NewSet values leaked into a different set")
		}
	})
}
