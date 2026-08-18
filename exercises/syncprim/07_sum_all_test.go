package syncprim

import (
	"testing"
	"time"
)

func Test07_SumAll(t *testing.T) {
	double := func(n int) int { return n * 2 }

	tests := []struct {
		name  string
		items []int
		want  int
	}{
		{"several items", []int{1, 2, 3}, 12},
		{"single item", []int{5}, 10},
		{"negatives", []int{-1, -2}, -6},
		{"empty", []int{}, 0},
		{"nil", nil, 0},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var got int
			runWithTimeout(t, 3*time.Second, "SumAll", func() {
				got = SumAll(tc.items, double)
			})
			if got != tc.want {
				t.Errorf("SumAll(%v, double) = %d, want %d", tc.items, got, tc.want)
			}
		})
	}
}

func Test07_SumAllWaitsForEveryItem(t *testing.T) {
	// Every item takes a moment. A Wait that returns too early would produce a
	// partial sum, and a Done that never reaches the original WaitGroup means Wait
	// never returns at all.
	items := make([]int, 50)
	want := 0
	for i := range items {
		items[i] = i
		want += i
	}

	slow := func(n int) int {
		time.Sleep(10 * time.Millisecond)
		return n
	}

	var got int
	runWithTimeout(t, 10*time.Second, "SumAll over 50 slow items", func() {
		got = SumAll(items, slow)
	})

	if got != want {
		t.Errorf("SumAll = %d, want %d: the results were read before every goroutine had written its own", got, want)
	}
}
