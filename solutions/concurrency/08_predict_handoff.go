package concurrency

import "fmt"

// --- Task 08: predicting an unbuffered handoff -------------------------------
// Level: medium | Type: predict
//
// snippet08 below is real, runnable code. Work out exactly what it prints, then
// write those lines into Answer08 - one string per printed line, in order.
//
// The order here really is deterministic: every step waits for an acknowledgement
// before continuing, which is the only reason two goroutines can produce a
// predictable interleaving at all.
//
// Do not change snippet08.
//
// Interview note: an unbuffered send completes only when a receiver takes the
// value - but that alone does not order the two goroutines' next statements. The
// ack channel is what makes this snippet predictable, and being able to explain
// why is the point of the exercise.
var Answer08 = []string{
	"sending 1",
	"received 1",
	"sending 2",
	"received 2",
	"sending 3",
	"received 3",
	"channel closed",
	"finished",
}

func snippet08() {
	ball := make(chan int)
	ack := make(chan struct{})

	go func() {
		for v := range ball {
			fmt.Println("received", v)
			ack <- struct{}{}
		}
		fmt.Println("channel closed")
		close(ack)
	}()

	for i := 1; i <= 3; i++ {
		fmt.Println("sending", i)
		ball <- i
		<-ack
	}

	close(ball)
	<-ack
	fmt.Println("finished")
}
