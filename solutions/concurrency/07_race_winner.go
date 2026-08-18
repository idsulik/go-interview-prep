package concurrency

// --- Task 07: RaceWinner -----------------------------------------------------
// Level: medium | Type: fix
//
// RaceWinner starts one goroutine per name, each reporting back over a channel,
// and returns whichever reports first. It returns the right answer, and it
// returns quickly - so the tests for its result pass.
//
// The bug is that every goroutine except the winner is left blocked on its send
// forever. Those goroutines are never scheduled again and never collected: this
// is a goroutine leak, and in a long-running service it is a slow memory leak.
//
// Fix it so that no goroutine stays blocked once all of them have run. Keep the
// signature, keep one goroutine per name, and keep returning as soon as the first
// result arrives.
//
// Interview note: "how would you detect this in production?" - runtime.NumGoroutine,
// a /debug/pprof/goroutine dump, or the goroutine count on a dashboard that only
// ever climbs.
func RaceWinner(names []string) string {
	if len(names) == 0 {
		return ""
	}

	// The bug was an unbuffered channel: only the winner's send completed and
	// every other goroutine stayed parked on its send forever. One slot per
	// goroutine lets all of them finish and be collected.
	results := make(chan string, len(names))

	for _, name := range names {
		go func() {
			results <- name
		}()
	}

	return <-results
}
