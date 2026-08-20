package concurrency

// --- Task 07: RaceWinner -----------------------------------------------------
// Level: medium | Type: fix
//
// RaceWinner starts one goroutine per name, each reporting back over a channel,
// and returns whichever reports first. It returns the right answer, and it
// returns quickly - so the tests for its result pass.
//
// The bug is a goroutine leak: after the winner is chosen, leftover goroutines
// never finish.
//
// Fix it so that no goroutine stays blocked once all of them have run. Keep the
// signature, keep one goroutine per name, and keep returning as soon as the first
// result arrives.
func RaceWinner(names []string) string {
	if len(names) == 0 {
		return ""
	}

	results := make(chan string)

	for _, name := range names {
		go func() {
			results <- name
		}()
	}

	return <-results
}
