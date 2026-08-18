package syncprim

import (
	"testing"
	"time"
)

func Test01_SafeCounterZeroValueIsUsable(t *testing.T) {
	var c SafeCounter

	runWithTimeout(t, 2*time.Second, "using a zero-value SafeCounter", func() {
		c.Inc()
	})
	if got := c.Value(); got != 1 {
		t.Errorf("after one Inc on a zero-value counter, Value = %d, want 1", got)
	}
}

func Test01_SafeCounterSequential(t *testing.T) {
	var c SafeCounter

	c.Inc()
	c.Inc()
	if got := c.Value(); got != 2 {
		t.Errorf("after two Inc, Value = %d, want 2", got)
	}

	c.Add(5)
	if got := c.Value(); got != 7 {
		t.Errorf("after Add(5), Value = %d, want 7", got)
	}

	c.Add(-3)
	if got := c.Value(); got != 4 {
		t.Errorf("after Add(-3), Value = %d, want 4", got)
	}

	if got := c.Reset(); got != 4 {
		t.Errorf("Reset returned %d, want the previous value 4", got)
	}
	if got := c.Value(); got != 0 {
		t.Errorf("after Reset, Value = %d, want 0", got)
	}
	if got := c.Reset(); got != 0 {
		t.Errorf("Reset on a zero counter returned %d, want 0", got)
	}
}

func Test01_SafeCounterUnderConcurrentUse(t *testing.T) {
	const goroutines, each = 100, 100

	var c SafeCounter
	runWithTimeout(t, 10*time.Second, "hammering SafeCounter", func() {
		hammer(goroutines, each, func(g, i int) { c.Inc() })
	})

	want := goroutines * each
	if got := c.Value(); got != want {
		t.Errorf("Value = %d, want %d: %d increments were lost, so the updates are not synchronised", got, want, want-got)
	}
}

func Test01_SafeCounterConcurrentReadsAndWrites(t *testing.T) {
	// Value must take the lock too. Without it, this is a data race even though
	// the arithmetic looks fine: run with -race to see it.
	var c SafeCounter

	runWithTimeout(t, 10*time.Second, "reading and writing SafeCounter at once", func() {
		hammer(50, 200, func(g, i int) {
			if g%2 == 0 {
				c.Add(1)
				return
			}
			_ = c.Value()
		})
	})

	if got := c.Value(); got != 25*200 {
		t.Errorf("Value = %d, want %d", got, 25*200)
	}
}
