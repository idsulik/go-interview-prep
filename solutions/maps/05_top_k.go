package maps

import "sort"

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
	if k <= 0 {
		return []string{}
	}

	keys := make([]string, 0, len(counts))
	for key := range counts {
		keys = append(keys, key)
	}

	// Sorting by count descending, then by key ascending, makes the result
	// independent of map iteration order.
	sort.Slice(keys, func(i, j int) bool {
		if counts[keys[i]] != counts[keys[j]] {
			return counts[keys[i]] > counts[keys[j]]
		}
		return keys[i] < keys[j]
	})

	if k > len(keys) {
		k = len(keys)
	}
	return keys[:k]
}
