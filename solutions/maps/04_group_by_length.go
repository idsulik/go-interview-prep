package maps

import "unicode/utf8"

// --- Task 04: GroupByLength --------------------------------------------------
// Level: medium | Type: implement
//
// Group words by their length in runes, not in bytes, so that "über" counts as
// 4. Within each group, words keep the order they had in the input.
//
// Requirements:
//   - never return nil; an empty input returns an empty, non-nil map
//   - an empty string belongs to group 0
//
// Interview note: len(s) on a string returns bytes. Reaching for
// utf8.RuneCountInString, or for a range loop over the string, is the signal the
// interviewer is waiting for.
func GroupByLength(words []string) map[int][]string {
	out := make(map[int][]string)
	for _, w := range words {
		// len(w) would count bytes; runes are what the task asks for.
		n := utf8.RuneCountInString(w)
		out[n] = append(out[n], w)
	}
	return out
}
