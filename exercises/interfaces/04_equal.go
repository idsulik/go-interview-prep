package interfaces

// --- Task 04: Equal ----------------------------------------------------------
// Level: hard | Type: implement
//
// Report whether a and b are equal as interface values: same dynamic type and
// equal dynamic values.
//
// Requirements:
//   - Equal(nil, nil) is true
//   - Equal((*int)(nil), nil) is false
//   - Equal((*int)(nil), (*int)(nil)) is true
//   - different types are never equal, even if the numbers look the same
//   - incomparable dynamic types (slices, maps, functions) must not panic;
//     return false
func Equal(a, b any) bool {
	// TODO: implement Equal
	return false
}
