package generics

import "fmt"

// --- Task 09: predicting type sets -------------------------------------------
// Level: hard | Type: predict
//
// snippet09 below is real, runnable code. Work out exactly what it prints, then
// write those lines into Answer09 - one string per printed line, in order.
//
// Do not change snippet09.
//
// Interview note: untyped constants default to int when T is inferred.
// add[Age](2, 3) converts the constants; add(Age, Age) infers Age. %T includes
// the package name.
var Answer09 = []string{
	"int 5",
	"generics.Age 5",
	"generics.Age 5",
}

func add[T ~int](a, b T) T {
	return a + b
}

type Age int

func snippet09() {
	fmt.Printf("%T %v\n", add(2, 3), add(2, 3))
	fmt.Printf("%T %v\n", add[Age](2, 3), add[Age](2, 3))
	fmt.Printf("%T %v\n", add(Age(2), Age(3)), add(Age(2), Age(3)))
}
