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
//
// Interview note: the two-input form is a single select loop, not FanIn's
// WaitGroup. A finished (or already nil) input is set to nil so its case is
// never ready; ranging a nil channel would block forever, which is why FanIn
// does not take nil inputs.
func MergeTwo(a, b <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for a != nil || b != nil {
			select {
			case v, ok := <-a:
				if ok {
					out <- v
				} else {
					a = nil
				}
			case v, ok := <-b:
				if ok {
					out <- v
				} else {
					b = nil
				}
			}
		}
	}()
	return out
}
