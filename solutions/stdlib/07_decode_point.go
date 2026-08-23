package stdlib

import "encoding/json"

type Point struct {
	X int `json:"x"`
	Y int `json:"y"`
}

// --- Task 07: DecodePoint ----------------------------------------------------
// Level: medium | Type: fix
//
// DecodePoint should fill X and Y from a JSON object with keys "x" and "y".
// The implementation below compiles and even works for some JSON, but the test
// fails on {"x":1,"y":2}.
//
// Find the bug and fix it. Keep the signature and keep the Point type.
//
// Interview note: JSON keys in a map are exact. "X" is not "x". Unmarshal
// into a struct is case-insensitive, so tagging Point with json:"x" (or even
// leaving it untagged) also works. The map lookup is the bug. A follow-up is
// marshal: tags still control the output key.
func DecodePoint(data []byte) (Point, error) {
	var p Point
	err := json.Unmarshal(data, &p)
	return p, err
}
