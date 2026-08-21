package concurrency

import (
	"testing"
	"time"
)

func Test13_RecvWithTimeoutTakesAReadyValue(t *testing.T) {
	ch := make(chan int, 1)
	ch <- 7

	var v int
	var ok bool
	runWithTimeout(t, 2*time.Second, "RecvWithTimeout on a buffered value", func() {
		v, ok = RecvWithTimeout(ch, 2*time.Second)
	})
	if !ok || v != 7 {
		t.Errorf("RecvWithTimeout = (%d, %t), want (7, true): the value was already there", v, ok)
	}

	select {
	case leftover := <-ch:
		t.Errorf("RecvWithTimeout left %d on the channel; it must consume the value it returns", leftover)
	default:
	}
}

func Test13_RecvWithTimeoutWaitsForASender(t *testing.T) {
	ch := make(chan int)
	go func() {
		time.Sleep(30 * time.Millisecond)
		ch <- 9
	}()

	var v int
	var ok bool
	runWithTimeout(t, 2*time.Second, "RecvWithTimeout waiting for a sender", func() {
		v, ok = RecvWithTimeout(ch, 2*time.Second)
	})
	if !ok || v != 9 {
		t.Errorf("RecvWithTimeout = (%d, %t), want (9, true): the sender arrived well before the timeout. "+
			"A select with default returns immediately and misses this value", v, ok)
	}
}

func Test13_RecvWithTimeoutGivesUp(t *testing.T) {
	ch := make(chan int)

	var v int
	var ok bool
	runWithTimeout(t, 2*time.Second, "RecvWithTimeout with no sender", func() {
		v, ok = RecvWithTimeout(ch, 80*time.Millisecond)
	})
	if ok || v != 0 {
		t.Errorf("RecvWithTimeout = (%d, %t), want (0, false): nothing was sent, so the timeout must win", v, ok)
	}
}

func Test13_RecvWithTimeoutLeavesLaterValues(t *testing.T) {
	ch := make(chan int, 2)
	ch <- 1
	ch <- 2

	var v int
	var ok bool
	runWithTimeout(t, 2*time.Second, "RecvWithTimeout on a two-value buffer", func() {
		v, ok = RecvWithTimeout(ch, 2*time.Second)
	})
	if !ok || v != 1 {
		t.Errorf("RecvWithTimeout = (%d, %t), want (1, true)", v, ok)
	}
	if leftover := <-ch; leftover != 2 {
		t.Errorf("the second buffered value is %d, want 2: RecvWithTimeout must take only one value", leftover)
	}
}
