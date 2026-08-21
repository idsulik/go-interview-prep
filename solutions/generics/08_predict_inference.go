package generics

import "fmt"

// --- Task 08: predicting inference -------------------------------------------
// Level: easy | Type: predict
//
// snippet08 below is real, runnable code. Work out exactly what it prints, then
// write those lines into Answer08 - one string per printed line, in order.
//
// Do not change snippet08.
//
// Interview note: inference sees the argument's type, not the dynamic value
// inside any. shown[any](3) is the explicit override.
var Answer08 = []string{
	"[]int",
	"[]interface {}",
	"[]interface {}",
}

func shown[T any](v T) {
	fmt.Printf("%T\n", []T(nil))
}

func snippet08() {
	var x any = 3
	shown(3)
	shown(x)
	shown[any](3)
}
