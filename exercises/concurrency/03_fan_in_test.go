package concurrency

import (
	"testing"
	"time"
)

// sendAndClose returns a channel that yields values and is then closed.
func sendAndClose(values ...int) <-chan int {
	ch := make(chan int, len(values))
	for _, v := range values {
		ch <- v
	}
	close(ch)
	return ch
}

func Test03_FanIn(t *testing.T) {
	tests := []struct {
		name  string
		input [][]int
		want  []int
	}{
		{"three inputs", [][]int{{1, 2}, {3}, {4, 5, 6}}, []int{1, 2, 3, 4, 5, 6}},
		{"one input", [][]int{{1, 2, 3}}, []int{1, 2, 3}},
		{"one input is empty", [][]int{{1}, {}}, []int{1}},
		{"all inputs empty", [][]int{{}, {}}, nil},
		{"duplicate values are kept", [][]int{{7}, {7}}, []int{7, 7}},
		{"no inputs at all", nil, nil},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			chans := make([]<-chan int, 0, len(tc.input))
			for _, values := range tc.input {
				chans = append(chans, sendAndClose(values...))
			}

			got := collectWithTimeout(t, 2*time.Second, "FanIn", FanIn(chans...))
			if !equalInts(sortedInts(got), sortedInts(tc.want)) {
				t.Errorf("FanIn(%v) yielded %v, want the same values as %v in any order", tc.input, got, tc.want)
			}
		})
	}
}

func Test03_FanInClosesOutputOnlyWhenAllInputsAreDone(t *testing.T) {
	slow := make(chan int)
	fast := sendAndClose(1)

	out := FanIn(fast, slow)
	if out == nil {
		t.Fatal("FanIn returned a nil channel")
	}

	if v := <-out; v != 1 {
		t.Errorf("first value = %d, want 1", v)
	}

	select {
	case v, ok := <-out:
		t.Fatalf("output produced (%d, %t) while one input is still open; it must stay open until every input is closed", v, ok)
	case <-time.After(100 * time.Millisecond):
	}

	slow <- 2
	close(slow)

	runWithTimeout(t, 2*time.Second, "draining FanIn after the last input closed", func() {
		if v := <-out; v != 2 {
			t.Errorf("second value = %d, want 2", v)
		}
		if v, ok := <-out; ok {
			t.Errorf("a further receive returned (%d, true), want (0, false): the output must be closed", v)
		}
	})
}

func Test03_FanInDoesNotLeak(t *testing.T) {
	before, _ := waitForGoroutines(0)

	for i := 0; i < 20; i++ {
		_ = collectWithTimeout(t, 2*time.Second, "FanIn",
			FanIn(sendAndClose(1, 2), sendAndClose(3), sendAndClose(4, 5)))
	}

	if got, ok := waitForGoroutines(before); !ok {
		t.Errorf("goroutine count went from %d to %d after draining 20 fan-ins: FanIn's goroutines are not exiting", before, got)
	}
}
