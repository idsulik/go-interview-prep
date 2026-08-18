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
func Generator(n int) <-chan int {
	// TODO: implement Generator
	return nil
}
