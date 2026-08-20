package interfaces

import "testing"

func Test06_Lookup(t *testing.T) {
	store := map[string]int{"alice": 1}

	t.Run("present", func(t *testing.T) {
		err := Lookup(store, "alice")
		if err != nil {
			t.Errorf("Lookup(present) != nil (type %T, value %#v); the caller uses err != nil, so a found name must return a nil interface", err, err)
		}
	})

	t.Run("missing", func(t *testing.T) {
		err := Lookup(store, "bob")
		if err == nil {
			t.Fatal("Lookup(missing) = nil, want an error")
		}
		if got, want := err.Error(), "bob not found"; got != want {
			t.Errorf("Lookup(missing).Error() = %q, want %q", got, want)
		}
	})

	t.Run("empty store", func(t *testing.T) {
		err := Lookup(map[string]int{}, "x")
		if err == nil {
			t.Fatal("Lookup on an empty store = nil, want an error")
		}
	})
}
