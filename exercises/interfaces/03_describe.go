package interfaces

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
func Describe(v any) string {
	// TODO: implement Describe
	return ""
}
