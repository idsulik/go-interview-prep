package structs

import "reflect"

// --- Task 04: Set ------------------------------------------------------------
// Level: hard | Type: implement
//
// Set field on dst to value. dst is a pointer to a struct.
//
// Requirements:
//   - Set(&p, "X", 3) makes p.X == 3
//   - unknown field: no change
//   - value of the wrong type: no change
//   - never panic
//
// Interview note: CanSet is false for unexported fields and for a value that
// is not addressable. Passing the struct rather than a pointer is the usual
// miss.
func Set(dst any, field string, value any) {
	v := reflect.ValueOf(dst)
	if v.Kind() != reflect.Ptr || v.IsNil() {
		return
	}
	v = v.Elem()
	if v.Kind() != reflect.Struct {
		return
	}
	f := v.FieldByName(field)
	if !f.IsValid() || !f.CanSet() {
		return
	}
	src := reflect.ValueOf(value)
	if !src.IsValid() || !src.Type().AssignableTo(f.Type()) {
		return
	}
	f.Set(src)
}
