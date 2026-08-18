package concurrency

// --- Task 06: Squares --------------------------------------------------------
// Level: easy | Type: fix
//
// Squares returns the squares of nums, computed in a producer goroutine and
// collected by the caller. The code compiles and the producer is correct - but
// calling Squares never returns.
//
// Find the bug and fix it. Keep the signature and keep the producer goroutine.
//
// Interview note: a range over a channel ends when the channel is closed, and
// only then. Forgetting to close is the most common way Go programs hang, and
// the runtime cannot help you: the main goroutine is legitimately waiting.
func Squares(nums []int) []int {
	ch := make(chan int)

	go func() {
		// The bug was the missing close: the range loop below waits for a close
		// that never came. The sender closes, on every exit path.
		defer close(ch)
		for _, n := range nums {
			ch <- n * n
		}
	}()

	out := make([]int, 0, len(nums))
	for v := range ch {
		out = append(out, v)
	}

	return out
}
