package structs

import "encoding/json"

// --- Task 07: MarshalUser ----------------------------------------------------
// Level: medium | Type: fix
//
// MarshalUser should encode name as JSON {"name":"..."}. It compiles and
// returns a JSON object, but the test gets {}.
//
// Find the bug and fix it. Keep the signature.
//
// Interview note: json only encodes exported fields. The tag was fine; the
// field name was not. Same rule as reflect Set from another package.
func MarshalUser(name string) string {
	type user struct {
		Name string `json:"name"`
	}
	b, err := json.Marshal(user{Name: name})
	if err != nil {
		return ""
	}
	return string(b)
}
