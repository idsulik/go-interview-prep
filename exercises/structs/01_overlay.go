package structs

// --- Task 01: Overlay --------------------------------------------------------
// Level: easy | Type: implement
//
// Return a User that is base, with every non-zero field of over copied on top.
//
// Requirements:
//   - a non-zero field of over replaces that field of base
//   - a zero field of over leaves base's field
//   - Overlay(User{}, User{}) is the zero User
type User struct {
	Name  string
	Email string
	Age   int
}

func Overlay(base, over User) User {
	// TODO: implement Overlay
	return User{}
}
