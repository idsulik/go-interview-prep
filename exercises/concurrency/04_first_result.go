package concurrency

// --- Task 04: FirstResult ----------------------------------------------------
// Level: medium | Type: implement
//
// Run every function concurrently and return the result of whichever finishes
// first. The slower ones keep running - you cannot stop them - but they must not
// be left blocked forever.
//
// Requirements:
//   - return as soon as the first function returns; do not wait for the rest
//   - no goroutine may stay blocked after every function has returned: give the
//     channel enough room for all of them
//   - an empty or nil slice returns the empty string
//
// Interview note: this is where interviewers look for the leak. An unbuffered
// result channel means every loser blocks on its send forever, because nobody
// will ever receive again. The follow-up is "how would you actually cancel the
// losers?" - and the answer is context, which is a later topic.
func FirstResult(fns []func() string) string {
	// TODO: implement FirstResult
	return ""
}
