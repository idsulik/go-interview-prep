package slices

import "fmt"

// --- Task 09: predicting subslice aliasing -----------------------------------
// Level: hard | Type: predict
//
// Same rules as task 08: work out exactly what snippet09 prints and write the
// lines into Answer09, in order.
//
// Do not change snippet09.
//
// Interview note: this one hides three separate facts - how cap is derived from
// a slice expression, when append writes through to the original array, and
// what a full slice expression changes. The snippet deliberately never prints
// cap after a reallocation, because Go's growth factor is an implementation
// detail you should not have to memorise.
var Answer09 = []string{
	"b [2 3] len 2 cap 4",
	"a [1 2 3 99 5]",
	"a [1 2 3 99 100]",
	"b [2 3 99 100] len 4 cap 4",
	"a [1 2 3 99 100]",
	"c [2 3 42]",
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
