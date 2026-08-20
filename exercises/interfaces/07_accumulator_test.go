package interfaces

import "testing"

func Test07_Accumulator(t *testing.T) {
	acc := &Accumulator{}
	var a Adder = acc

	a.Add(3)
	a.Add(4)

	if got := a.Value(); got != 7 {
		t.Errorf("after Add(3), Add(4) through Adder, Value() = %d, want 7: the updates are not sticking", got)
	}
	if got := acc.Value(); got != 7 {
		t.Errorf("the concrete Accumulator has Value() = %d, want 7", got)
	}
}

func Test07_AccumulatorZero(t *testing.T) {
	var acc Accumulator
	var a Adder = &acc
	if got := a.Value(); got != 0 {
		t.Errorf("fresh Accumulator Value() = %d, want 0", got)
	}
}
