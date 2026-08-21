package structs

import "reflect"

// Shared test helpers for this topic. Nothing here reveals a solution.

func sameBacking(a, b []string) bool {
	if a == nil || b == nil {
		return false
	}
	ha := reflect.ValueOf(a)
	hb := reflect.ValueOf(b)
	return ha.Pointer() == hb.Pointer()
}
