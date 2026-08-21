package structs

import "encoding/json"

// --- Task 07: MarshalUser ----------------------------------------------------
// Level: medium | Type: fix
//
// MarshalUser should encode name as JSON {"name":"..."}. It compiles and
// returns a JSON object, but the test gets {}.
//
// Find the bug and fix it. Keep the signature.
func MarshalUser(name string) string {
	type user struct {
		name string `json:"name"`
	}
	b, err := json.Marshal(user{name: name})
	if err != nil {
		return ""
	}
	return string(b)
}
