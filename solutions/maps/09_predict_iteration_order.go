package maps

import (
	"fmt"
	"sort"
)

// --- Task 09: predicting iteration order -------------------------------------
// Level: hard | Type: predict
//
// Same idea as task 08, with one difference: this snippet does not guarantee the
// order of its output, so the test compares your lines as a multiset. Every line
// you predict must be printed, the same number of times, but the order is up to
// the runtime.
//
// Write the lines into Answer09, in any order.
//
// Do not change snippet09.
//
// Interview note: map iteration order in Go is randomised deliberately, per
// range statement, so nobody can depend on it. The follow-up is "so how do you
// produce deterministic output from a map?" - the last two lines of the snippet
// are the answer.
var Answer09 = []string{
	// The order of the "pair" lines is not guaranteed; the test compares as a multiset.
	"pair a 1",
	"pair b 2",
	"pair c 3",
	"sorted [a b c]",
}

func snippet09() {
	m := map[string]int{"a": 1, "b": 2, "c": 3}

	for k, v := range m {
		fmt.Println("pair", k, v)
	}

	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	fmt.Println("sorted", keys)
}
