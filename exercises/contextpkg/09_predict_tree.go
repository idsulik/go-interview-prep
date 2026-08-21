package contextpkg

import (
	"context"
	"fmt"
)

// --- Task 09: predicting parent, child, and values ---------------------------
// Level: hard | Type: predict
//
// snippet09 below is real, runnable code. Work out exactly what it prints, then
// write those lines into Answer09 - one string per printed line, in order.
//
// Do not change snippet09.
var Answer09 = []string{
	// TODO: write your prediction here, one string per printed line, in the exact
	// format the snippet prints, e.g. "root err context.DeadlineExceeded".
}

func snippet09() {
	type userKey struct{}
	root, stop := context.WithCancel(context.Background())
	withUser := context.WithValue(root, userKey{}, "ada")
	child, stopChild := context.WithCancel(withUser)
	defer stopChild()

	fmt.Println("root value", root.Value(userKey{}))
	fmt.Println("child value", child.Value(userKey{}))

	stop()
	fmt.Println("root err", root.Err())
	fmt.Println("child err", child.Err())

	p, pcancel := context.WithCancel(context.Background())
	c, ccancel := context.WithCancel(p)
	ccancel()
	fmt.Println("after child cancel parent", p.Err())
	fmt.Println("after child cancel child", c.Err())
	pcancel()
}
