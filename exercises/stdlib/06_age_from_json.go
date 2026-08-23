package stdlib

import (
	"encoding/json"
	"fmt"
)

// --- Task 06: AgeFromJSON ----------------------------------------------------
// Level: easy | Type: fix
//
// AgeFromJSON should return the integer "age" field from a JSON object.
// The code below compiles and looks reasonable, but the test fails on ordinary
// payloads such as {"age":7}.
//
// Find the bug and fix it. Keep the signature.
func AgeFromJSON(data []byte) (int, error) {
	var payload map[string]any
	if err := json.Unmarshal(data, &payload); err != nil {
		return 0, err
	}
	age, ok := payload["age"].(int)
	if !ok {
		return 0, fmt.Errorf("age missing")
	}
	return age, nil
}
