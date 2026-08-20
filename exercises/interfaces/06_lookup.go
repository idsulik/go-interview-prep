package interfaces

// --- Task 06: Lookup ---------------------------------------------------------
// Level: easy | Type: fix
//
// Lookup returns an error when name is missing from store, and nil when it is
// present. The implementation below compiles and even looks right, but the
// test fails for names that ARE in the store.
//
// Find the bug and fix it. Keep the signature and keep missingError.
func Lookup(store map[string]int, name string) error {
	var err *missingError
	if _, ok := store[name]; !ok {
		err = &missingError{Name: name}
	}
	return err
}

type missingError struct {
	Name string
}

func (e *missingError) Error() string {
	return e.Name + " not found"
}
