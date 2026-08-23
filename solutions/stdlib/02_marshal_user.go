package stdlib

import "encoding/json"

type User struct {
	Name  string `json:"name"`
	Admin bool   `json:"admin"`
	Bio   string `json:"bio,omitempty"`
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
//
// Interview note: exported field names become JSON keys unless you tag them.
// omitempty skips empty values, including false for bool - that is why admin
// must not have it. A follow-up is omitempty on a nil vs empty slice.
func MarshalUser(u User) ([]byte, error) {
	return json.Marshal(u)
}
