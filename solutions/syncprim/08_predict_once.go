package syncprim

import (
	"fmt"
	"sync"
)

// --- Task 08: predicting sync.Once -------------------------------------------
// Level: medium | Type: predict
//
// snippet08 below is real, runnable code. Work out exactly what it prints, then
// write those lines into Answer08 - one string per printed line, in order.
//
// Do not change snippet08.
//
// Interview note: three things are being tested here - that Once is per Once
// value and not per function, that a Once which has already fired ignores every
// later Do including one with a different function, and what happens to the
// "has it run" state when the function panics.
var Answer08 = []string{
	// Note what is missing: "retry after the panic" is never printed. A Once that
	// panicked still counts as done, so nothing will ever run through it again.
	"initialising, attempt 1",
	"after Do 1",
	"after Do 2",
	"after Do 3",
	"after the different function",
	"a different Once value",
	"recovered: boom",
	"done",
}

func snippet08() {
	var once sync.Once

	for i := 1; i <= 3; i++ {
		once.Do(func() { fmt.Println("initialising, attempt", i) })
		fmt.Println("after Do", i)
	}

	once.Do(func() { fmt.Println("a different function entirely") })
	fmt.Println("after the different function")

	var other sync.Once
	other.Do(func() { fmt.Println("a different Once value") })

	var panicky sync.Once
	func() {
		defer func() { fmt.Println("recovered:", recover()) }()
		panicky.Do(func() { panic("boom") })
	}()
	panicky.Do(func() { fmt.Println("retry after the panic") })
	fmt.Println("done")
}
