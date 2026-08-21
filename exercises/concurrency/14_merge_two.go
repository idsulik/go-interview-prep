package concurrency

// --- Task 14: MergeTwo -------------------------------------------------------
// Level: medium | Type: implement
//
// Merge two input channels into one. Every value sent on either input must
// appear on the output exactly once. The output is closed once both inputs have
// been closed and drained.
//
// Requirements:
//   - never return nil
//   - a nil input is treated as already closed and drained: MergeTwo(nil, b)
//     forwards b; MergeTwo(nil, nil) returns an already-closed channel
//   - values from one input must be able to appear on the output while the
//     other input is still open
//   - the order of values from different inputs is not specified
//   - do not leak goroutines: once both inputs are done and the output is
//     drained, no goroutine from MergeTwo may still be running
func MergeTwo(a, b <-chan int) <-chan int {
	// TODO: implement MergeTwo
	return nil
}
