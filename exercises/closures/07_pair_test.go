package closures

import "testing"

func Test07_Pair(t *testing.T) {
	t.Run("starts at zero", func(t *testing.T) {
		inc, get := Pair()
		if inc == nil || get == nil {
			t.Fatal("Pair returned a nil function")
		}
		if got := get(); got != 0 {
			t.Errorf("get() = %d, want 0 before any inc", got)
		}
	})

	t.Run("inc is visible to get", func(t *testing.T) {
		inc, get := Pair()
		if inc == nil || get == nil {
			t.Fatal("Pair returned a nil function")
		}
		inc()
		inc()
		if got := get(); got != 2 {
			t.Errorf("get() = %d after two inc(), want 2", got)
		}
	})

	t.Run("independent pairs", func(t *testing.T) {
		incA, getA := Pair()
		_, getB := Pair()
		if incA == nil || getA == nil || getB == nil {
			t.Fatal("Pair returned a nil function")
		}
		incA()
		if got := getB(); got != 0 {
			t.Errorf("other pair get() = %d, want 0", got)
		}
		if got := getA(); got != 1 {
			t.Errorf("getA() = %d, want 1", got)
		}
	})
}
