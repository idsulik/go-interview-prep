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
//
// Interview note: Err is nil until Done is closed. cancel is idempotent. After
// cancel, a receive on Done is ready immediately, so default does not run.
var Answer08 = []string{
	"err <nil>",
	"err context canceled",
	"done",
	"err context canceled",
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
