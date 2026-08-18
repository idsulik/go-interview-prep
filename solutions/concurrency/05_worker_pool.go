package concurrency

import "sync"

// --- Task 05: WorkerPool -----------------------------------------------------
// Level: hard | Type: implement
//
// Apply f to every job using at most the given number of concurrent goroutines,
// and return the results in the same order as the input jobs.
//
// Requirements:
//   - results[i] must be f(jobs[i]): the output order follows the input, not the
//     completion order
//   - never run more than `workers` calls to f at the same time
//   - actually use the workers: with workers == 4 and 4 jobs, all four calls to f
//     must be able to run concurrently
//   - workers <= 0 behaves as workers == 1
//   - an empty job list returns an empty slice and starts nothing
//   - no data race: run `make test-race TOPIC=concurrency`
//
// Interview note: the ordering requirement is the whole exercise. Sending results
// back over a channel loses the order; writing into a preallocated slice at the
// job's own index keeps it, and is race-free because no two workers ever touch
// the same element.
func WorkerPool(jobs []int, workers int, f func(int) int) []int {
	if len(jobs) == 0 {
		return nil
	}
	if workers < 1 {
		workers = 1
	}

	results := make([]int, len(jobs))
	indexes := make(chan int)

	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			// Workers pull indexes, not values, and write the result back at that
			// index. The input order is preserved for free, and no two workers
			// ever touch the same element.
			for i := range indexes {
				results[i] = f(jobs[i])
			}
		}()
	}

	for i := range jobs {
		indexes <- i
	}
	close(indexes)
	wg.Wait()

	return results
}
