package syncprim

import (
	"fmt"
	"testing"
	"time"
)

func Test03_CacheBasics(t *testing.T) {
	c := NewCache()
	if c == nil {
		t.Fatal("NewCache returned nil")
	}

	if _, ok := c.Get("missing"); ok {
		t.Error("Get on an empty cache reported the key as present")
	}
	if got := c.Len(); got != 0 {
		t.Errorf("Len on an empty cache = %d, want 0", got)
	}
	if got := c.Keys(); len(got) != 0 {
		t.Errorf("Keys on an empty cache = %v, want no keys", got)
	}

	c.Set("a", 1)
	c.Set("b", 2)

	got, ok := c.Get("a")
	if !ok || got != 1 {
		t.Errorf("Get(\"a\") = (%d, %t), want (1, true)", got, ok)
	}
	if n := c.Len(); n != 2 {
		t.Errorf("Len = %d, want 2", n)
	}

	c.Set("a", 42)
	if got, _ := c.Get("a"); got != 42 {
		t.Errorf("after overwriting, Get(\"a\") = %d, want 42", got)
	}
	if n := c.Len(); n != 2 {
		t.Errorf("after overwriting, Len = %d, want 2: an overwrite is not a new entry", n)
	}

	c.Set("zero", 0)
	got, ok = c.Get("zero")
	if !ok || got != 0 {
		t.Errorf("Get(\"zero\") = (%d, %t), want (0, true): a stored zero is still present", got, ok)
	}

	c.Delete("a")
	if _, ok := c.Get("a"); ok {
		t.Error("after Delete, Get reported the key as present")
	}
	c.Delete("a")
	c.Delete("never existed")
	if n := c.Len(); n != 2 {
		t.Errorf("Len = %d, want 2", n)
	}
}

func Test03_CacheKeysAreSorted(t *testing.T) {
	c := NewCache()
	for _, k := range []string{"delta", "alpha", "charlie", "bravo"} {
		c.Set(k, 1)
	}

	want := []string{"alpha", "bravo", "charlie", "delta"}
	for i := 0; i < 20; i++ {
		if got := c.Keys(); !equalStrings(got, want) {
			t.Fatalf("Keys = %v, want %v: the order must not depend on map iteration order", got, want)
		}
	}
}

func Test03_CacheUnderConcurrentUse(t *testing.T) {
	const goroutines, each = 50, 100

	c := NewCache()
	runWithTimeout(t, 15*time.Second, "hammering Cache", func() {
		hammer(goroutines, each, func(g, i int) {
			key := fmt.Sprintf("key-%d", g)
			switch i % 4 {
			case 0:
				c.Set(key, i)
			case 1:
				_, _ = c.Get(key)
			case 2:
				_ = c.Len()
			case 3:
				_ = c.Keys()
			}
		})
	})

	// Every goroutine wrote its own key at least once and never deleted it.
	if got := c.Len(); got != goroutines {
		t.Errorf("Len = %d, want %d", got, goroutines)
	}
}
