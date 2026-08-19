package strings

import "fmt"

// --- Task 08: predicting bytes and runes -------------------------------------
// Level: easy | Type: predict
//
// snippet08 below is real, runnable code. Work out exactly what it prints, then
// write those lines into Answer08 - one string per printed line, in order. The
// test runs the snippet, captures its output and compares it to your answer, so
// the correct answer is not written down anywhere for you to peek at.
//
// Do not change snippet08.
//
// Interview note: len, s[i] and range over a string are three different views
// of the same bytes. Mixing them up is the whole topic.
var Answer08 = []string{
	"len 4",
	"s[0] 208",
	"0 г 1075",
	"2 о 1086",
}

func snippet08() {
	s := "го"
	fmt.Println("len", len(s))
	fmt.Println("s[0]", s[0])
	for i, r := range s {
		fmt.Println(i, string(r), r)
	}
}
