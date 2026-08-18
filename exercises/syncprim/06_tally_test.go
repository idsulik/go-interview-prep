package syncprim

import (
	"testing"
	"time"
)

func Test06_TallySequential(t *testing.T) {
	var ta Tally

	ta.Inc()
	ta.Inc()
	ta.Inc()

	if got := ta.Value(); got != 3 {
		t.Errorf("after three Inc, Value = %d, want 3", got)
	}
}

func Test06_TallyUnderConcurrentUse(t *testing.T) {
	const goroutines, each = 200, 200

	var ta Tally
	runWithTimeout(t, 15*time.Second, "hammering Tally", func() {
		hammer(goroutines, each, func(_, _ int) { ta.Inc() })
	})

	want := goroutines * each
	if got := ta.Value(); got != want {
		t.Errorf("Value = %d, want %d: %d increments vanished. n++ is a load, an add and a store, "+
			"and two goroutines can interleave them.", got, want, want-got)
	}
}

func Test06_TallyConcurrentReadsAndWrites(t *testing.T) {
	// Even a read racing with a write is a data race. This test is here mainly for
	// `make test-race TOPIC=syncprim`, which reports it directly.
	var ta Tally

	runWithTimeout(t, 15*time.Second, "reading and writing Tally at once", func() {
		hammer(100, 200, func(g, _ int) {
			if g%2 == 0 {
				ta.Inc()
				return
			}
			_ = ta.Value()
		})
	})

	if got := ta.Value(); got != 50*200 {
		t.Errorf("Value = %d, want %d", got, 50*200)
	}
}
