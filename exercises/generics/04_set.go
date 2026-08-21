package generics

// --- Task 04: Set ------------------------------------------------------------
// Level: hard | Type: implement
//
// A set of unique values. NewSet may be given initial values.
//
// Requirements:
//   - NewSet[int]() is empty: Len 0, Has anything is false
//   - NewSet(1, 2, 1) has Len 2 and Has(1), Has(2); Has(3) is false
//   - Add inserts; adding an existing value does not change Len
//   - two sets are independent: Add on one does not affect the other
func NewSet[T comparable](vals ...T) *Set[T] {
	// TODO: implement NewSet
	return &Set[T]{}
}

type Set[T comparable] struct {
	// TODO
}

func (s *Set[T]) Add(v T) {
	// TODO: implement Set.Add
}

func (s *Set[T]) Has(v T) bool {
	// TODO: implement Set.Has
	return false
}

func (s *Set[T]) Len() int {
	// TODO: implement Set.Len
	return 0
}
