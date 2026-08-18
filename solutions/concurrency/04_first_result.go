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
	if len(fns) == 0 {
		return ""
	}

	// One slot per function is what keeps the losers from blocking forever: each
	// of them can complete its send even though nobody will ever receive it.
	results := make(chan string, len(fns))

	for _, fn := range fns {
		go func() {
			results <- fn()
		}()
	}

	return <-results
}
