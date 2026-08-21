package concurrency

import (
	"testing"
	"time"
)

func Test14_MergeTwo(t *testing.T) {
	tests := []struct {
		name string
		a, b []int
		want []int
	}{
		{"both have values", []int{1, 2}, []int{3}, []int{1, 2, 3}},
		{"one input empty", []int{1}, []int{}, []int{1}},
		{"other input empty", []int{}, []int{4, 5}, []int{4, 5}},
		{"both empty", []int{}, []int{}, nil},
		{"duplicate values are kept", []int{7}, []int{7}, []int{7, 7}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := collectWithTimeout(t, 2*time.Second, "MergeTwo",
				MergeTwo(sendAndClose(tc.a...), sendAndClose(tc.b...)))
			if !equalInts(sortedInts(got), sortedInts(tc.want)) {
				t.Errorf("MergeTwo(%v, %v) yielded %v, want the same values as %v in any order",
					tc.a, tc.b, got, tc.want)
			}
		})
	}
}

func Test14_MergeTwoNilInputIsAlreadyDone(t *testing.T) {
	t.Run("one nil input", func(t *testing.T) {
		var none <-chan int
		got := collectWithTimeout(t, 2*time.Second, "MergeTwo(nil, b)",
			MergeTwo(none, sendAndClose(1, 2)))
		if !equalInts(got, []int{1, 2}) {
			t.Errorf("MergeTwo(nil, [1 2]) yielded %v, want [1 2]: a nil input is already done, not a hang", got)
		}
	})

	t.Run("both nil", func(t *testing.T) {
		var none <-chan int
		got := collectWithTimeout(t, 2*time.Second, "MergeTwo(nil, nil)",
			MergeTwo(none, none))
		if len(got) != 0 {
			t.Errorf("MergeTwo(nil, nil) yielded %v, want nothing: both inputs are already done", got)
		}
	})
}

func Test14_MergeTwoDoesNotWaitForTheOtherInput(t *testing.T) {
	a := make(chan int)
	b := sendAndClose(1)

	out := MergeTwo(a, b)
	if out == nil {
		t.Fatal("MergeTwo returned a nil channel")
	}

	var v int
	runWithTimeout(t, 2*time.Second, "receiving b's value while a is still open", func() {
		v = <-out
	})
	if v != 1 {
		t.Errorf("first value = %d, want 1: b was already closed, so its value must appear without waiting for a", v)
	}

	select {
	case extra, ok := <-out:
		t.Fatalf("output produced (%d, %t) while a is still open; it must stay open until both inputs are done", extra, ok)
	case <-time.After(80 * time.Millisecond):
	}

	close(a)

	runWithTimeout(t, 2*time.Second, "draining MergeTwo after the last input closed", func() {
		if extra, ok := <-out; ok {
			t.Errorf("a further receive returned (%d, true), want (0, false): the output must be closed", extra)
		}
	})
}

func Test14_MergeTwoDoesNotLeak(t *testing.T) {
	before, _ := waitForGoroutines(0)

	var none <-chan int
	for i := 0; i < 20; i++ {
		_ = collectWithTimeout(t, 2*time.Second, "MergeTwo",
			MergeTwo(sendAndClose(1, 2), sendAndClose(3)))
		_ = collectWithTimeout(t, 2*time.Second, "MergeTwo(nil, b)",
			MergeTwo(none, sendAndClose(4)))
	}

	if got, ok := waitForGoroutines(before); !ok {
		t.Errorf("goroutine count went from %d to %d after draining 40 merge-twos: MergeTwo's goroutines are not exiting", before, got)
	}
}
