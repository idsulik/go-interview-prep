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
//
// Interview note: == on any is the (type, value) pair. It panics only when the
// types match and are incomparable. recover is honest here; reflect.DeepEqual
// is a different function with different rules (it looks inside slices).
func Equal(a, b any) (eq bool) {
	defer func() {
		if recover() != nil {
			eq = false
		}
	}()
	eq = a == b
	return
}
