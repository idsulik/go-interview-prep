package errors

import "fmt"

// --- Task 09: predicting defer and recover -----------------------------------
// Level: hard | Type: predict
//
// snippet09 below is real, runnable code. Work out exactly what it prints, then
// write those lines into Answer09 - one string per printed line, in order.
//
// Do not change snippet09.
//
// Interview note: defers are LIFO, recover only works in a deferred call, and
// recovering does not skip the remaining defers. The line after panic is dead.
var Answer09 = []string{
	"C",
	"B boom",
	"A",
}

func snippet09() {
	defer fmt.Println("A")
	defer func() {
		fmt.Println("B", recover())
	}()
	defer fmt.Println("C")
	func() { panic("boom") }()
	fmt.Println("D")
}
