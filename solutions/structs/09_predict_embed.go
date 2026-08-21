package structs

import "fmt"

// --- Task 09: predicting embed and pointer -----------------------------------
// Level: hard | Type: predict
//
// snippet09 below is real, runnable code. Work out exactly what it prints, then
// write those lines into Answer09 - one string per printed line, in order.
//
// Do not change snippet09.
//
// Interview note: the embedded struct is copied; the pointer field is not.
// Promotion makes b.N look like a field of outer, but it is inner.N on the copy.
var Answer09 = []string{
	"1 3 2 3",
}

func snippet09() {
	type inner struct{ N int }
	type outer struct {
		inner
		P *inner
	}
	a := outer{inner: inner{N: 1}, P: &inner{N: 1}}
	b := a
	b.N = 2
	b.P.N = 3
	fmt.Println(a.N, a.P.N, b.N, b.P.N)
}
