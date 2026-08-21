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
func StringValue(ctx context.Context, key any) (string, bool) {
	// TODO: implement StringValue
	return "", false
}
