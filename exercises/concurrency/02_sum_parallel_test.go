package concurrency

import (
	"math"
	"testing"
	"time"
)

func Test02_SumParallel(t *testing.T) {
	big := make([]int, 1000)
	wantBig := 0
	for i := range big {
		big[i] = i
		wantBig += i
	}

	wantSubSliceSum := 0
	for _, v := range big[100:200] {
		wantSubSliceSum += v
	}

	tests := []struct {
		name    string
		nums    []int
		workers int
		want    int
	}{
		{"one worker", []int{1, 2, 3, 4}, 1, 10},
		{"two workers", []int{1, 2, 3, 4}, 2, 10},
		{"three workers, uneven split", []int{1, 2, 3, 4, 5}, 3, 15},
		{"five elements four workers", []int{1, 2, 3, 4, 5}, 4, 15},
		{"more workers than elements", []int{1, 2}, 8, 3},
		{"huge workers count", []int{1, 2, 3}, 10000, 6},
		{"zero workers behaves as one", []int{1, 2, 3}, 0, 6},
		{"negative workers behaves as one", []int{1, 2, 3}, -4, 6},
		{"negative values", []int{-5, 5, -1}, 2, -1},
		{"empty input", nil, 4, 0},
		{"empty non-nil slice", []int{}, 4, 0},
		{"single element", []int{7}, 4, 7},
		{"sub-slice input", big[100:200], 4, wantSubSliceSum},
		{"thousand elements", big, 8, wantBig},
		{"large numbers overflow check", []int{math.MaxInt64 - 10, 5, 2}, 2, math.MaxInt64 - 3},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var got int
			runWithTimeout(t, 5*time.Second, "SumParallel", func() {
				got = SumParallel(tc.nums, tc.workers)
			})
			if got != tc.want {
				t.Errorf("SumParallel(len %d, workers %d) = %d, want %d", len(tc.nums), tc.workers, got, tc.want)
			}
		})
	}
}

func Test02_SumParallelIsStable(t *testing.T) {
	// A lost update from a shared accumulator shows up as an occasional wrong
	// answer, so one run is not enough evidence. Run it with -race too.
	nums := make([]int, 5000)
	want := 0
	for i := range nums {
		nums[i] = i % 17
		want += nums[i]
	}

	for i := 0; i < 50; i++ {
		if got := SumParallel(nums, 8); got != want {
			t.Fatalf("run %d returned %d, want %d: partial sums are being combined unsafely", i, got, want)
		}
	}
}
