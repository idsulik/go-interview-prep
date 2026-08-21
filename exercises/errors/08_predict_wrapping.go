package errors

import (
	stderrors "errors"
	"fmt"
)

// --- Task 08: predicting wrapping --------------------------------------------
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
	// format the snippet prints, e.g. "== false".
}

func snippet08() {
	errGone := stderrors.New("gone")
	err := fmt.Errorf("load: %w", errGone)
	fmt.Println("==", err == errGone)
	fmt.Println("is", stderrors.Is(err, errGone))
	fmt.Println("plain", err == stderrors.New("gone"))
}
