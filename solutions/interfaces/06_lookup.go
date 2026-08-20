package interfaces

// --- Task 06: Lookup ---------------------------------------------------------
// Level: easy | Type: fix
//
// Lookup returns an error when name is missing from store, and nil when it is
// present. The implementation below compiles and even looks right, but the
// test fails for names that ARE in the store.
//
// Find the bug and fix it. Keep the signature and keep missingError.
//
// Interview note: this is the most famous Go interface bug. Returning a nil
// *T stored in error is not a nil error: the interface has a type, so err !=
// nil is true. Return the untyped nil instead.
func Lookup(store map[string]int, name string) error {
	if _, ok := store[name]; !ok {
		return &missingError{Name: name}
	}
	return nil
}

type missingError struct {
	Name string
}

func (e *missingError) Error() string {
	return e.Name + " not found"
}
