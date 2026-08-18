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
//
// Interview note: sync.WaitGroup must never be copied. `go vet` catches this one
// (`make vet-exercises` will show you), which is a good answer to "how do you
// prevent this class of bug?" Note that plain `go test` does not run the copylocks
// check, so the compiler and the test run both stay silent.
func SumAll(items []int, f func(int) int) int {
	var wg sync.WaitGroup
	results := make([]int, len(items))

	for i, v := range items {
		wg.Add(1)
		// The bug was passing wg by value. Each goroutine got its own copy, so
		// every Done decremented a counter nobody was waiting on, and Wait here
		// never reached zero. A WaitGroup must be shared by pointer.
		go work(&wg, &results[i], v, f)
	}
	wg.Wait()

	total := 0
	for _, r := range results {
		total += r
	}
	return total
}

func work(wg *sync.WaitGroup, dst *int, v int, f func(int) int) {
	defer wg.Done()
	*dst = f(v)
}
