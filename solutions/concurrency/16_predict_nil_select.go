package concurrency

import "fmt"

// --- Task 16: predicting a disabled select case ------------------------------
// Level: medium | Type: predict
//
// Same rules as task 08: work out exactly what snippet16 prints and write the
// lines into Answer16, in order.
//
// The snippet is deterministic: at every select, either one case is ready or
// none are, so default is not competing with a ready receive.
//
// Do not change snippet16.
//
// Interview note: a closed channel is always ready (drain, then zero/false). A
// nil channel is never ready, which is how you disable a case. default runs
// only when no other case is ready - after a is niled, b is still open with no
// sender, so default fires and close(b) makes the next iteration's b case ready.
var Answer16 = []string{
	"got 1",
	"a done",
	"nothing ready",
	"b done",
	"done",
}

func snippet16() {
	a := make(chan int, 1)
	b := make(chan int)
	a <- 1
	close(a)

	for a != nil || b != nil {
		select {
		case v, ok := <-a:
			if !ok {
				fmt.Println("a done")
				a = nil
				continue
			}
			fmt.Println("got", v)
		case _, ok := <-b:
			if !ok {
				fmt.Println("b done")
				b = nil
				continue
			}
		default:
			fmt.Println("nothing ready")
			close(b)
		}
	}
	fmt.Println("done")
}
