package structs

import "fmt"

// --- Task 09: predicting embed and pointer -----------------------------------
// Level: hard | Type: predict
//
// snippet09 below is real, runnable code. Work out exactly what it prints, then
// write those lines into Answer09 - one string per printed line, in order.
//
// Do not change snippet09.
var Answer09 = []string{
	// TODO: write your prediction here, one string per printed line, in the exact
	// format the snippet prints, e.g. "0 0 0 0".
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
