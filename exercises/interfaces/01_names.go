package interfaces

// Named is satisfied by any type with a Name method.
type Named interface {
	Name() string
}

// --- Task 01: Names ----------------------------------------------------------
// Level: easy | Type: implement
//
// Return the Name() of every element in items, in order.
//
// Requirements:
//   - nil or empty items returns an empty, non-nil slice
//   - never return nil
func Names(items []Named) []string {
	// TODO: implement Names
	return nil
}
