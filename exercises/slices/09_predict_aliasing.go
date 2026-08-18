package slices

import "fmt"

// --- Task 09: predicting subslice aliasing -----------------------------------
// Level: hard | Type: predict
//
// Same rules as task 08: work out exactly what snippet09 prints and write the
// lines into Answer09, in order.
//
// Do not change snippet09.
var Answer09 = []string{
	// TODO: write your prediction here, one line per printed line.
}

func snippet09() {
	a := []int{1, 2, 3, 4, 5}
	b := a[1:3]
	fmt.Println("b", b, "len", len(b), "cap", cap(b))

	b = append(b, 99)
	fmt.Println("a", a)

	b = append(b, 100)
	fmt.Println("a", a)
	fmt.Println("b", b, "len", len(b), "cap", cap(b))

	c := a[1:3:3]
	c = append(c, 42)
	fmt.Println("a", a)
	fmt.Println("c", c)
}
