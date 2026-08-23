package stdlib

import (
	"encoding/json"
	"fmt"
)

// --- Task 08: predicting JSON ------------------------------------------------
// Level: easy | Type: predict
//
// snippet08 below is real, runnable code. Work out exactly what it prints, then
// write those lines into Answer08 - one string per printed line, in order.
//
// Do not change snippet08.
//
// Interview note: omitempty treats a nil slice and a non-nil empty slice as
// empty, so both omit a. Without omitempty, nil is null and empty is [].
var Answer08 = []string{
	`{"b":null}`,
	`{"b":[]}`,
}

type bag struct {
	A []int `json:"a,omitempty"`
	B []int `json:"b"`
}

func snippet08() {
	b, _ := json.Marshal(bag{})
	fmt.Println(string(b))
	b, _ = json.Marshal(bag{A: []int{}, B: []int{}})
	fmt.Println(string(b))
}
