package closures

import "fmt"

// --- Task 09: predicting loop variables --------------------------------------
// Level: hard | Type: predict
//
// snippet09 below is real, runnable code. Work out exactly what it prints, then
// write those lines into Answer09 - one string per printed line, in order.
//
// Do not change snippet09.
//
// Interview note: Go 1.22 made for i := per-iteration. for i = still mutates
// one variable, and after the loop that variable holds the value that failed
// the condition.
var Answer09 = []string{
	"decl 012",
	"assign 333",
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
