package concurrency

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
	// TODO: implement FanIn
	return nil
}
