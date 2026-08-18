package maps

import "fmt"

// --- Task 08: predicting nil map behaviour -----------------------------------
// Level: medium | Type: predict
//
// snippet08 below is real, runnable code. Work out exactly what it prints, then
// write those lines into Answer08 - one string per printed line, in order. The
// test runs the snippet and compares; it will not show you the actual output.
//
// Do not change snippet08.
//
// Interview note: four of the five things you can do to a nil map are perfectly
// legal. Know which one is not, and know the exact wording of the panic - the
// message is part of the answer here.
var Answer08 = []string{
	"len 0",
	"read 0",
	"comma ok 0 false",
	"delete survived",
	"range finished",
	"recovered: assignment to entry in nil map",
	"still nil true",
}

func snippet08() {
	var m map[string]int

	fmt.Println("len", len(m))
	fmt.Println("read", m["missing"])

	v, ok := m["missing"]
	fmt.Println("comma ok", v, ok)

	delete(m, "missing")
	fmt.Println("delete survived")

	for k := range m {
		fmt.Println("range", k)
	}
	fmt.Println("range finished")

	func() {
		defer func() { fmt.Println("recovered:", recover()) }()
		m["boom"] = 1
	}()

	fmt.Println("still nil", m == nil)
}
