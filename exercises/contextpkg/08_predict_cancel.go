package contextpkg

import (
	"context"
	"fmt"
)

// --- Task 08: predicting cancel and Err --------------------------------------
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
	// format the snippet prints, e.g. "err context.DeadlineExceeded".
}

func snippet08() {
	ctx, cancel := context.WithCancel(context.Background())
	fmt.Println("err", ctx.Err())
	cancel()
	fmt.Println("err", ctx.Err())
	select {
	case <-ctx.Done():
		fmt.Println("done")
	default:
		fmt.Println("not done")
	}
	cancel()
	fmt.Println("err", ctx.Err())
}
