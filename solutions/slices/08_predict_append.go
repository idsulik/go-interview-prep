package slices

import "fmt"

// --- Task 08: predicting append ----------------------------------------------
// Level: easy | Type: predict
//
// snippet08 below is real, runnable code. Work out exactly what it prints, then
// write those lines into Answer08 - one string per printed line, in order. The
// test runs the snippet, captures its output and compares it to your answer, so
// the correct answer is not written down anywhere for you to peek at.
//
// Do not change snippet08.
//
// Interview note: two appends to the same slice, each with spare capacity, is a
// favourite whiteboard question. Think about where each append writes.
var Answer08 = []string{
	"s [1 2] len 2 cap 4",
	"t [1 2 4]",
	"u [1 2 4]",
	"s [1 2] len 2 cap 4",
}

func snippet08() {
	s := make([]int, 0, 4)
	s = append(s, 1, 2)
	fmt.Println("s", s, "len", len(s), "cap", cap(s))

	t := append(s, 3)
	u := append(s, 4)

	fmt.Println("t", t)
	fmt.Println("u", u)
	fmt.Println("s", s, "len", len(s), "cap", cap(s))
}
