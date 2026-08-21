package structs

import "reflect"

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
//
// Interview note: tags live on the type, not the value, which is why a nil
// pointer still works. The follow-up is json.Marshal seeing only exported
// fields.
func Tag(v any, field, key string) string {
	t := reflect.TypeOf(v)
	if t == nil {
		return ""
	}
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}
	if t.Kind() != reflect.Struct {
		return ""
	}
	f, ok := t.FieldByName(field)
	if !ok {
		return ""
	}
	return f.Tag.Get(key)
}
