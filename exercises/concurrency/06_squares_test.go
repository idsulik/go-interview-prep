package concurrency

import (
	"testing"
	"time"
)

func Test06_Squares(t *testing.T) {
	tests := []struct {
		name string
		in   []int
		want []int
	}{
		{"several values", []int{1, 2, 3}, []int{1, 4, 9}},
		{"single value", []int{5}, []int{25}},
		{"negatives", []int{-2, -3}, []int{4, 9}},
		{"empty", []int{}, nil},
		{"nil", nil, nil},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var got []int
			runWithTimeout(t, 2*time.Second, "Squares", func() {
				got = Squares(tc.in)
			})
			if !equalInts(got, tc.want) {
				t.Errorf("Squares(%v) = %v, want %v", tc.in, got, tc.want)
			}
		})
	}
}

func Test06_SquaresDoesNotLeak(t *testing.T) {
	before, _ := waitForGoroutines(0)

	for i := 0; i < 20; i++ {
		runWithTimeout(t, 2*time.Second, "Squares", func() {
			_ = Squares([]int{1, 2, 3})
		})
	}

	if got, ok := waitForGoroutines(before); !ok {
		t.Errorf("goroutine count went from %d to %d after 20 calls: the producer goroutines are still alive", before, got)
	}
}
