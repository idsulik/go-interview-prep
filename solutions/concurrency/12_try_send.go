package concurrency

// --- Task 12: TrySend --------------------------------------------------------
// Level: easy | Type: implement
//
// Send v on ch if the send can complete immediately. If it would block, drop v
// and return false.
//
// Requirements:
//   - return true if the value was sent
//   - return false if the send would block: a full buffer, or an unbuffered
//     channel with no receiver waiting
//   - do not block, even for a moment
//   - ch is never nil and never closed
//
// Interview note: this is how metrics, rate limiters and "drop if busy" paths
// avoid stalling the caller. `len(ch) < cap(ch)` looks equivalent and is wrong:
// an unbuffered channel has len 0 and cap 0, even when a receiver is waiting.
func TrySend(ch chan<- int, v int) bool {
	select {
	case ch <- v:
		return true
	default:
		return false
	}
}
