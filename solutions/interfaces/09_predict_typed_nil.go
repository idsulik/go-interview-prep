package interfaces

import "fmt"

// --- Task 09: predicting typed nil -------------------------------------------
// Level: hard | Type: predict
//
// snippet09 below is real, runnable code. Work out exactly what it prints, then
// write those lines into Answer09 - one string per printed line, in order.
//
// Do not change snippet09.
//
// Interview note: a typed nil still has a method table, so Speak runs and can
// see c == nil. A nil interface does not, so the call panics. case nil matches
// only the empty interface, never a typed nil.
var Answer09 = []string{
	"s nil false",
	"speak nil cat",
	"s2 nil true",
	"recovered true",
	"case *cat true",
}

type speaker interface {
	Speak() string
}

type cat struct{}

func (c *cat) Speak() string {
	if c == nil {
		return "nil cat"
	}
	return "meow"
}

func snippet09() {
	var c *cat
	var s speaker = c
	fmt.Println("s nil", s == nil)
	fmt.Println("speak", s.Speak())

	var s2 speaker
	fmt.Println("s2 nil", s2 == nil)
	func() {
		defer func() { fmt.Println("recovered", recover() != nil) }()
		fmt.Println("s2 speak", s2.Speak())
	}()

	switch x := s.(type) {
	case nil:
		fmt.Println("case nil")
	case *cat:
		fmt.Println("case *cat", x == nil)
	default:
		fmt.Println("case other")
	}
}
