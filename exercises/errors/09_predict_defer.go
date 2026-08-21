package errors

import "fmt"

// --- Task 09: predicting defer and recover -----------------------------------
// Level: hard | Type: predict
//
// snippet09 below is real, runnable code. Work out exactly what it prints, then
// write those lines into Answer09 - one string per printed line, in order.
//
// Do not change snippet09.
var Answer09 = []string{
	// TODO: write your prediction here, one string per printed line, in the exact
	// format the snippet prints, e.g. "C".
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
