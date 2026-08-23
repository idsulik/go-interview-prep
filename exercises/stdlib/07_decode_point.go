package stdlib

import "encoding/json"

type Point struct {
	X int
	Y int
}

// --- Task 07: DecodePoint ----------------------------------------------------
// Level: medium | Type: fix
//
// DecodePoint should fill X and Y from a JSON object with keys "x" and "y".
// The code below compiles and even works for some JSON, but the test fails on
// {"x":1,"y":2}.
//
// Find the bug and fix it. Keep the signature and keep the Point type.
func DecodePoint(data []byte) (Point, error) {
	var raw map[string]int
	if err := json.Unmarshal(data, &raw); err != nil {
		return Point{}, err
	}
	return Point{X: raw["X"], Y: raw["Y"]}, nil
}
