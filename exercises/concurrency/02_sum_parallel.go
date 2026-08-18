package concurrency

// --- Task 02: SumParallel ----------------------------------------------------
// Level: easy | Type: implement
//
// Sum nums by splitting the work across the given number of goroutines and
// combining the partial sums.
//
// Requirements:
//   - the result must equal the plain sequential sum, always
//   - workers <= 0 behaves as workers == 1
//   - more workers than elements is allowed and must still be correct
//   - no data race: run `make test-race TOPIC=concurrency` to check
//
// Interview note: the interesting part is not the speed, it is how you combine
// the partial results. Two goroutines adding into one shared int is a data race;
// each goroutine owning its own slot, or sending through a channel, is not.
func SumParallel(nums []int, workers int) int {
	// TODO: implement SumParallel
	return 0
}
