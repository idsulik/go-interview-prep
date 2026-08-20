package interfaces

import "fmt"

// --- Task 08: predicting nil interfaces --------------------------------------
// Level: easy | Type: predict
//
// snippet08 below is real, runnable code. Work out exactly what it prints, then
// write those lines into Answer08 - one string per printed line, in order. The
// test runs the snippet, captures its output and compares it to your answer, so
// the correct answer is not written down anywhere for you to peek at.
//
// Do not change snippet08.
//
// Interview note: an interface is nil only when both words are unset. Storing a
// nil pointer still sets the type, which is why err != nil surprises people.
var Answer08 = []string{
	"p nil true",
	"i nil false",
	"i type *int",
	"j nil true",
}

func snippet08() {
	var p *int
	var i any = p
	fmt.Println("p nil", p == nil)
	fmt.Println("i nil", i == nil)
	fmt.Printf("i type %T\n", i)

	var j any
	fmt.Println("j nil", j == nil)
}
