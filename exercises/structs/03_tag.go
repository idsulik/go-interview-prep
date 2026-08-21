package structs

// --- Task 03: Tag ------------------------------------------------------------
// Level: medium | Type: implement
//
// Return the struct tag for field on v, looked up by key. v is a struct or a
// pointer to one.
//
// Requirements:
//   - Tag(v, "Name", "json") is the json tag of field Name
//   - missing field or key returns ""
//   - a pointer to a struct works, including a nil pointer of that type
//   - nil or a non-struct returns ""
//   - never panic
func Tag(v any, field, key string) string {
	// TODO: implement Tag
	return ""
}
