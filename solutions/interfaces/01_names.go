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
//
// Interview note: ranging over interfaces looks ordinary until a nil element
// panics on the method call. item == nil is the nil-interface check, not a
// typed-nil check.
func Names(items []Named) []string {
	out := make([]string, 0, len(items))
	for _, item := range items {
		if item == nil {
			continue
		}
		out = append(out, item.Name())
	}
	return out
}
