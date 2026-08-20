package interfaces

// --- Task 07: Accumulator ----------------------------------------------------
// Level: medium | Type: fix
//
// Accumulator should add numbers through the Adder interface. The methods
// compile and Value looks fine, but the total never grows.
//
// Find the bug and fix it. Keep the Adder interface and the Accumulator type.
//
// Interview note: a value receiver copies the struct out of the interface, so
// Add mutates a throwaway. Pointer receiver is what lets the method see the
// same Accumulator the Adder holds. The method set of *T includes T's methods;
// the reverse is not true.
type Adder interface {
	Add(n int)
	Value() int
}

type Accumulator struct {
	n int
}

func (a *Accumulator) Add(n int) { a.n += n }

func (a Accumulator) Value() int { return a.n }
