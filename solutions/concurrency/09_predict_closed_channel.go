package concurrency

import "fmt"

// --- Task 09: predicting closed and nil channels -----------------------------
// Level: hard | Type: predict
//
// Same rules as task 08: work out exactly what snippet09 prints and write the
// lines into Answer09, in order.
//
// Do not change snippet09.
//
// Interview note: this snippet covers most of the channel questions an
// interviewer can ask in one go - what a receive from a closed channel returns,
// what happens to buffered values after close, which channel operations panic and
// with what message, and how a nil channel behaves in select. The exact panic
// wording is part of the answer.
var Answer09 = []string{
	"len 2 cap 2",
	"first 1 true",
	"second 2 true",
	"third 0 false",
	"range over closed finished",
	"recovered: send on closed channel",
	"recovered: close of closed channel",
	"a nil channel is never ready",
	"len 0 cap 2",
}

func snippet09() {
	ch := make(chan int, 2)
	ch <- 1
	ch <- 2
	fmt.Println("len", len(ch), "cap", cap(ch))

	close(ch)

	v, ok := <-ch
	fmt.Println("first", v, ok)
	v, ok = <-ch
	fmt.Println("second", v, ok)
	v, ok = <-ch
	fmt.Println("third", v, ok)

	for v := range ch {
		fmt.Println("range", v)
	}
	fmt.Println("range over closed finished")

	func() {
		defer func() { fmt.Println("recovered:", recover()) }()
		ch <- 3
	}()

	func() {
		defer func() { fmt.Println("recovered:", recover()) }()
		close(ch)
	}()

	var nilCh chan int
	select {
	case <-nilCh:
		fmt.Println("received from a nil channel")
	default:
		fmt.Println("a nil channel is never ready")
	}

	fmt.Println("len", len(ch), "cap", cap(ch))
}
