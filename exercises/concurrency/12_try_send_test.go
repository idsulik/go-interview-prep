package concurrency

import (
	"testing"
	"time"
)

func Test12_TrySendBuffered(t *testing.T) {
	t.Run("sends when there is room", func(t *testing.T) {
		ch := make(chan int, 2)
		var ok bool
		runWithTimeout(t, 2*time.Second, "TrySend into a buffered channel", func() {
			ok = TrySend(ch, 3)
		})
		if !ok {
			t.Fatal("TrySend on a buffered channel with room returned false, want true")
		}
		select {
		case v := <-ch:
			if v != 3 {
				t.Errorf("the channel received %d, want 3", v)
			}
		default:
			t.Error("TrySend returned true, but the value is not on the channel")
		}
	})

	t.Run("does not block when the buffer is full", func(t *testing.T) {
		ch := make(chan int, 1)
		ch <- 1

		var ok bool
		runWithTimeout(t, 2*time.Second, "TrySend on a full channel", func() {
			ok = TrySend(ch, 99)
		})
		if ok {
			t.Error("TrySend on a full channel returned true, want false: the send must not block")
		}
		if v := <-ch; v != 1 {
			t.Errorf("the value already in the channel was overwritten: got %d, want 1", v)
		}
	})
}

func Test12_TrySendUnbufferedWithoutReceiver(t *testing.T) {
	ch := make(chan int)

	var ok bool
	runWithTimeout(t, 2*time.Second, "TrySend on an unbuffered channel with no receiver", func() {
		ok = TrySend(ch, 7)
	})
	if ok {
		t.Error("TrySend on an unbuffered channel with no receiver returned true, want false")
	}
}

func Test12_TrySendUnbufferedWhenReceiverIsReady(t *testing.T) {
	ch := make(chan int)
	received := make(chan int, 1)
	go func() {
		received <- <-ch
	}()

	var sent bool
	runWithTimeout(t, 2*time.Second, "TrySend to an unbuffered channel with a receiver", func() {
		// The receiver needs a moment to park on <-ch. A single TrySend can
		// lose that race and return false even when the solution is correct.
		for i := 0; i < 50; i++ {
			if TrySend(ch, 7) {
				sent = true
				return
			}
			time.Sleep(10 * time.Millisecond)
		}
	})
	if !sent {
		t.Error("TrySend on an unbuffered channel returned false 50 times while a receiver was waiting: " +
			"`len(ch) < cap(ch)` is false for every unbuffered channel. Use select with default")
		return
	}

	select {
	case v := <-received:
		if v != 7 {
			t.Errorf("the receiver got %d, want 7", v)
		}
	case <-time.After(2 * time.Second):
		t.Error("the receiver never got the value")
	}
}
