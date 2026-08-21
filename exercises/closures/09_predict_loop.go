package closures

import "fmt"

// --- Task 09: predicting loop variables --------------------------------------
// Level: hard | Type: predict
//
// snippet09 below is real, runnable code. Work out exactly what it prints, then
// write those lines into Answer09 - one string per printed line, in order.
//
// Do not change snippet09.
var Answer09 = []string{
	// TODO: write your prediction here, one string per printed line, in the exact
	// format the snippet prints, e.g. "decl 000".
}

func snippet09() {
	var a []func()
	for i := 0; i < 3; i++ {
		a = append(a, func() { fmt.Print(i) })
	}
	fmt.Print("decl ")
	for _, f := range a {
		f()
	}
	fmt.Println()

	var b []func()
	var i int
	for i = 0; i < 3; i++ {
		b = append(b, func() { fmt.Print(i) })
	}
	fmt.Print("assign ")
	for _, f := range b {
		f()
	}
	fmt.Println()
}
