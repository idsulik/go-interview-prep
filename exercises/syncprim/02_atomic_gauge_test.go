package syncprim

import (
	"testing"
	"time"
)

func Test02_AtomicGaugeSequential(t *testing.T) {
	var g AtomicGauge

	if got := g.Load(); got != 0 {
		t.Errorf("Load on a zero-value gauge = %d, want 0", got)
	}
	if got := g.Add(5); got != 5 {
		t.Errorf("Add(5) = %d, want the new value 5", got)
	}
	if got := g.Add(-2); got != 3 {
		t.Errorf("Add(-2) = %d, want the new value 3", got)
	}
	if got := g.Load(); got != 3 {
		t.Errorf("Load = %d, want 3", got)
	}

	if stored := g.SetIfGreater(10); !stored {
		t.Error("SetIfGreater(10) on a gauge holding 3 returned false, want true")
	}
	if got := g.Load(); got != 10 {
		t.Errorf("after SetIfGreater(10), Load = %d, want 10", got)
	}
	if stored := g.SetIfGreater(7); stored {
		t.Error("SetIfGreater(7) on a gauge holding 10 returned true, want false")
	}
	if got := g.Load(); got != 10 {
		t.Errorf("after a rejected SetIfGreater, Load = %d, want 10", got)
	}
	if stored := g.SetIfGreater(10); stored {
		t.Error("SetIfGreater with a value equal to the current one returned true, want false: only greater values are stored")
	}
}

func Test02_AtomicGaugeUsesNoMutex(t *testing.T) {
	var g AtomicGauge
	if containsLockField(&g) {
		t.Error("AtomicGauge has a sync.Mutex or sync.RWMutex field; this task asks for sync/atomic instead")
	}
}

func Test02_AtomicGaugeAddUnderConcurrentUse(t *testing.T) {
	const goroutines, each = 100, 100

	var g AtomicGauge
	runWithTimeout(t, 10*time.Second, "hammering AtomicGauge.Add", func() {
		hammer(goroutines, each, func(_, _ int) { g.Add(1) })
	})

	want := int64(goroutines * each)
	if got := g.Load(); got != want {
		t.Errorf("Load = %d, want %d: %d increments were lost", got, want, want-got)
	}
}

func Test02_AtomicGaugeSetIfGreaterKeepsTheMaximum(t *testing.T) {
	const goroutines, each = 50, 100

	var g AtomicGauge
	runWithTimeout(t, 10*time.Second, "hammering AtomicGauge.SetIfGreater", func() {
		hammer(goroutines, each, func(gi, i int) {
			g.SetIfGreater(int64(gi*each + i))
		})
	})

	want := int64(goroutines*each - 1)
	if got := g.Load(); got != want {
		t.Errorf("Load = %d, want %d: a load-then-store is not atomic, so the maximum was overwritten by a smaller value. "+
			"Use a compare-and-swap retry loop.", got, want)
	}
}
