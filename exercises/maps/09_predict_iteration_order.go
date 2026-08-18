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
var Answer09 = []string{
	// TODO: write your prediction here, one line per printed line, in any order.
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
