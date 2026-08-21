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
//
// Interview note: zero as "unset" cannot encode a real zero. The follow-up is
// pointer fields or a separate "present" flag.
type User struct {
	Name  string
	Email string
	Age   int
}

func Overlay(base, over User) User {
	if over.Name != "" {
		base.Name = over.Name
	}
	if over.Email != "" {
		base.Email = over.Email
	}
	if over.Age != 0 {
		base.Age = over.Age
	}
	return base
}
