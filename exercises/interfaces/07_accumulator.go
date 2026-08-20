package interfaces

// --- Task 07: Accumulator ----------------------------------------------------
// Level: medium | Type: fix
//
// Accumulator should add numbers through the Adder interface. The methods
// compile and Value looks fine, but the total never grows.
//
// Find the bug and fix it. Keep the Adder interface and the Accumulator type.
type Adder interface {
	Add(n int)
	Value() int
}

type Accumulator struct {
	n int
}

func (a Accumulator) Add(n int) { a.n += n }

func (a Accumulator) Value() int { return a.n }
