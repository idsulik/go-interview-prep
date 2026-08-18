package concurrency

import "sync"

// --- Task 02: SumParallel ----------------------------------------------------
// Level: easy | Type: implement
//
// Sum nums by splitting the work across the given number of goroutines and
// combining the partial sums.
//
// Requirements:
//   - the result must equal the plain sequential sum, always
//   - workers <= 0 behaves as workers == 1
//   - more workers than elements is allowed and must still be correct
//   - no data race: run `make test-race TOPIC=concurrency` to check
//
// Interview note: the interesting part is not the speed, it is how you combine
// the partial results. Two goroutines adding into one shared int is a data race;
// each goroutine owning its own slot, or sending through a channel, is not.
func SumParallel(nums []int, workers int) int {
	if len(nums) == 0 {
		return 0
	}
	if workers < 1 {
		workers = 1
	}
	if workers > len(nums) {
		workers = len(nums)
	}

	// Each worker owns one slot in partials, so no two goroutines ever write to
	// the same memory and no mutex is needed.
	partials := make([]int, workers)
	chunk := (len(nums) + workers - 1) / workers

	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		start := w * chunk
		if start >= len(nums) {
			break
		}
		end := start + chunk
		if end > len(nums) {
			end = len(nums)
		}

		wg.Add(1)
		go func() {
			defer wg.Done()
			sum := 0
			for _, v := range nums[start:end] {
				sum += v
			}
			partials[w] = sum
		}()
	}
	wg.Wait()

	total := 0
	for _, p := range partials {
		total += p
	}
	return total
}
