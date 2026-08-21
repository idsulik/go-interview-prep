package contextpkg

import "context"

// --- Task 03: StringValue ----------------------------------------------------
// Level: medium | Type: implement
//
// Return the string stored in ctx under key, if any.
//
// Requirements:
//   - a missing key is "", false
//   - a value that is not a string is "", false
//   - a stored string is that string, true
//
// Interview note: Value returns any, so you need the comma-ok assertion.
// Interviewers also want to hear that keys should be an unexported type, not a
// string, and that WithValue is not how you pass optional parameters.
func StringValue(ctx context.Context, key any) (string, bool) {
	s, ok := ctx.Value(key).(string)
	return s, ok
}
