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
//
// Interview note: comparable is required for map keys. Methods may use T but
// cannot introduce a second type parameter; that stays a function.
func NewSet[T comparable](vals ...T) *Set[T] {
	s := &Set[T]{m: make(map[T]struct{}, len(vals))}
	for _, v := range vals {
		s.m[v] = struct{}{}
	}
	return s
}

type Set[T comparable] struct {
	m map[T]struct{}
}

func (s *Set[T]) Add(v T) {
	if s.m == nil {
		s.m = make(map[T]struct{})
	}
	s.m[v] = struct{}{}
}

func (s *Set[T]) Has(v T) bool {
	_, ok := s.m[v]
	return ok
}

func (s *Set[T]) Len() int {
	return len(s.m)
}
