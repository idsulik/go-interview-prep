package concurrency

import "context"

// --- Task 10: ContextWorker --------------------------------------------------
// Level: medium | Type: implement
//
// Consume values from in, calling fn for each one, until either in is closed or
// ctx is cancelled. Return as soon as either happens.
//
// Requirements:
//   - when in is closed, call fn for every remaining value and then return
//   - when ctx is cancelled, return even if in is still open: do not wait for a
//     value or a close
//   - if ctx is already cancelled, return without calling fn (in will not have
//     a value ready in the tests that check this)
//   - ctx and in are never nil; fn is never nil
//
// Interview note: this is the loop behind every cancellable worker. Both cases
// have to live in the same select - a `for v := range in` cannot see ctx.Done()
// while it is blocked on receive.
func ContextWorker(ctx context.Context, in <-chan int, fn func(int)) {
	for {
		select {
		case <-ctx.Done():
			return
		case v, ok := <-in:
			if !ok {
				return
			}
			fn(v)
		}
	}
}
