package syncprim

import "sync"

// --- Task 07: SumAll ---------------------------------------------------------
// Level: medium | Type: fix
//
// SumAll applies f to every item concurrently and returns the total. It compiles
// cleanly, it reads like textbook code - and it never returns. The test will tell
// you it timed out rather than hanging your terminal.
//
// Find the bug and fix it. Keep both functions and keep one goroutine per item.
func SumAll(items []int, f func(int) int) int {
	var wg sync.WaitGroup
	results := make([]int, len(items))

	for i, v := range items {
		wg.Add(1)
		go work(wg, &results[i], v, f)
	}
	wg.Wait()

	total := 0
	for _, r := range results {
		total += r
	}
	return total
}

func work(wg sync.WaitGroup, dst *int, v int, f func(int) int) {
	defer wg.Done()
	*dst = f(v)
}
