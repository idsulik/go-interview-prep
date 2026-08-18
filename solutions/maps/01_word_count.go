package maps

import "strings"

// --- Task 01: WordCount ------------------------------------------------------
// Level: easy | Type: implement
//
// Count how often each word appears in text. Words are separated by any
// whitespace, and counting is case-insensitive: "Go" and "go" are the same word.
// Keys in the result are lower-cased.
//
// Requirements:
//   - an empty or whitespace-only text returns an empty, non-nil map
//   - never return nil
//
// Interview note: the first thing an interviewer looks for is that you do not
// check "does the key exist" before incrementing. Reading a missing key yields
// the zero value, so m[w]++ already does the right thing.
func WordCount(text string) map[string]int {
	out := make(map[string]int)
	for _, w := range strings.Fields(text) {
		// Reading a missing key yields 0, so there is no need to test for
		// existence before incrementing.
		out[strings.ToLower(w)]++
	}
	return out
}
