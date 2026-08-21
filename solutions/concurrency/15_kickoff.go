package concurrency

import "sync"

// --- Task 15: Kickoff --------------------------------------------------------
// Level: medium | Type: fix
//
// Kickoff starts n goroutines, each waiting on a start signal before calling
// fn with its id (0..n-1), then returns after every fn has finished. For a
// single worker it works.
//
// With more than one worker, Kickoff never returns.
//
// Find the bug and fix it. Keep the signature, keep one goroutine per id, and
// keep the start channel that every worker waits on before calling fn.
//
// Interview note: a send wakes one receiver; close wakes every receiver at
// once, and they all see the zero value. That is the "broadcast" use of close,
// distinct from "no more values are coming". Sending n times also works, but
// close is the idiom, and a second close panics.
func Kickoff(n int, fn func(id int)) {
	if n <= 0 {
		return
	}

	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			<-start
			fn(id)
		}(i)
	}

	close(start)
	wg.Wait()
}
