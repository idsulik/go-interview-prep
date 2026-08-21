package structs

import "fmt"

// --- Task 08: predicting copy ------------------------------------------------
// Level: easy | Type: predict
//
// snippet08 below is real, runnable code. Work out exactly what it prints, then
// write those lines into Answer08 - one string per printed line, in order. The
// test runs the snippet, captures its output and compares it to your answer, so
// the correct answer is not written down anywhere for you to peek at.
//
// Do not change snippet08.
var Answer08 = []string{
	// TODO: write your prediction here, one string per printed line, in the exact
	// format the snippet prints, e.g. "0 0".
}

func snippet08() {
	type pair struct{ X, Y int }
	a := pair{X: 1, Y: 2}
	b := a
	b.X = 9
	fmt.Println(a.X, b.X)
}
