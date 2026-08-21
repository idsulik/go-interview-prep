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
//
// Interview note: WithValue wraps; the inner root has no value. Cancel walks
// down, never up. That last pair is the follow-up: "can a child cancel its
// parent?"
var Answer09 = []string{
	"root value <nil>",
	"child value ada",
	"root err context canceled",
	"child err context canceled",
	"after child cancel parent <nil>",
	"after child cancel child context canceled",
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
