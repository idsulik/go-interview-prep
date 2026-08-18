package maps

// --- Task 05: TopK -----------------------------------------------------------
// Level: hard | Type: implement
//
// Return the k keys with the highest counts, most frequent first. Keys with
// equal counts are ordered alphabetically, so the result is fully deterministic.
//
// Requirements:
//   - k <= 0 returns a slice of length 0
//   - k larger than the number of keys returns every key
//   - do not modify counts
//
// Interview note: the follow-up is always "what if the map has a million keys
// and k is 10?" Have an answer ready about a bounded min-heap, and about why
// sorting everything is O(n log n) instead of O(n log k).
func TopK(counts map[string]int, k int) []string {
	// TODO: implement TopK
	return nil
}
