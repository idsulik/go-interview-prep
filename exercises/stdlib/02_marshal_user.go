package stdlib

type User struct {
	Name  string
	Admin bool
	Bio   string
}

// --- Task 02: MarshalUser ----------------------------------------------------
// Level: medium | Type: implement
//
// Encode u as a compact JSON object with keys name, admin, and bio.
//
// Requirements:
//   - name and admin are always present (admin is present even when false)
//   - bio is omitted when it is the empty string
//   - MarshalUser(User{Name: "a", Admin: false}) is {"name":"a","admin":false}
func MarshalUser(u User) ([]byte, error) {
	// TODO: implement MarshalUser
	return nil, nil
}
