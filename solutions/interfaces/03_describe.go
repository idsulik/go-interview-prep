package interfaces

import "fmt"

// --- Task 03: Describe -------------------------------------------------------
// Level: medium | Type: implement
//
// Return a short description of v. Exact formats:
//
//	nil      -> "nil"
//	int      -> "int <value>"          e.g. "int 7"
//	string   -> "string <quoted>"      e.g. string "hi" using %q
//	[]byte   -> "bytes <len>"          e.g. "bytes 3"
//	default  -> "unknown <type>"       using %T, e.g. "unknown *int"
//
// Requirements:
//   - []byte(nil) is "bytes 0", not "nil"
//
// Interview note: case nil in a type switch is the empty interface value, not
// "anything that would panic if you dereferenced it". (*int)(nil) has a type.
func Describe(v any) string {
	switch x := v.(type) {
	case nil:
		return "nil"
	case int:
		return fmt.Sprintf("int %d", x)
	case string:
		return fmt.Sprintf("string %q", x)
	case []byte:
		return fmt.Sprintf("bytes %d", len(x))
	default:
		return fmt.Sprintf("unknown %T", v)
	}
}
