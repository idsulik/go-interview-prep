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
//
// Interview note: encoding/json unmarshals numbers into any as float64. The
// type assertion to int never succeeds. Decode into a struct, or accept
// float64. A follow-up is json.Number via UseNumber.
func AgeFromJSON(data []byte) (int, error) {
	var payload struct {
		Age *float64 `json:"age"`
	}
	if err := json.Unmarshal(data, &payload); err != nil {
		return 0, err
	}
	if payload.Age == nil {
		return 0, fmt.Errorf("age missing")
	}
	return int(*payload.Age), nil
}
