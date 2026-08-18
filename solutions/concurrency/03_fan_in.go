package concurrency

import "sync"

// --- Task 03: FanIn ----------------------------------------------------------
// Level: medium | Type: implement
//
// Merge several input channels into one. Every value sent on any input must
// appear on the output exactly once. The output is closed once every input has
// been closed and drained.
//
// Requirements:
//   - never return nil; with no inputs at all, return an already-closed channel
//   - the order of values from different inputs is not specified
//   - do not leak goroutines: once every input is closed and the output is
//     drained, no goroutine from FanIn may still be running
//   - a nil channel among the inputs is not something you have to handle
//
// Interview note: this is the fan-in half of the pipeline pattern. The standard
// shape is one goroutine per input plus a sync.WaitGroup, and a single closer
// goroutine that waits and then closes the output.
func FanIn(chans ...<-chan int) <-chan int {
	out := make(chan int)

	var wg sync.WaitGroup
	for _, ch := range chans {
		wg.Add(1)
		// As of Go 1.22 each iteration has its own ch, so the goroutine cannot
		// capture the wrong channel.
		go func() {
			defer wg.Done()
			for v := range ch {
				out <- v
			}
		}()
	}

	// One closer goroutine owns the output: it is the only place out is closed,
	// and it happens exactly once, after every forwarder has finished. With no
	// inputs at all, Wait returns immediately and out is closed straight away.
	go func() {
		wg.Wait()
		close(out)
	}()

	return out
}
