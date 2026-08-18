package concurrency

// --- Task 01: Generator ------------------------------------------------------
// Level: easy | Type: implement
//
// Return a channel that yields 0, 1, ... n-1 and is then closed, so that a
// caller can consume it with a plain range loop.
//
// Requirements:
//   - never return nil: ranging over a nil channel blocks forever
//   - n <= 0 returns an already-closed channel that yields nothing
//   - Generator must not block: it returns immediately and produces values in a
//     goroutine
//   - close the channel exactly once, from the sending side
//
// Interview note: "who closes a channel?" has one answer - the sender, never the
// receiver. Closing tells the receiver there is no more data, which is
// information only the sender has.
func Generator(n int) <-chan int {
	out := make(chan int)

	go func() {
		// defer close means the channel is closed on every exit path, including
		// n <= 0, where the loop body never runs.
		defer close(out)
		for i := 0; i < n; i++ {
			out <- i
		}
	}()

	return out
}
