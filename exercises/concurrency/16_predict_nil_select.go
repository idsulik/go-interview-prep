package concurrency

import "fmt"

// --- Task 16: predicting a disabled select case ------------------------------
// Level: medium | Type: predict
//
// Same rules as task 08: work out exactly what snippet16 prints and write the
// lines into Answer16, in order.
//
// The snippet is deterministic: at every select, either one case is ready or
// none are, so default is not competing with a ready receive.
//
// Do not change snippet16.
var Answer16 = []string{
	// TODO: write your prediction here, one line per printed line.
}

func snippet16() {
	a := make(chan int, 1)
	b := make(chan int)
	a <- 1
	close(a)

	for a != nil || b != nil {
		select {
		case v, ok := <-a:
			if !ok {
				fmt.Println("a done")
				a = nil
				continue
			}
			fmt.Println("got", v)
		case _, ok := <-b:
			if !ok {
				fmt.Println("b done")
				b = nil
				continue
			}
		default:
			fmt.Println("nothing ready")
			close(b)
		}
	}
	fmt.Println("done")
}
