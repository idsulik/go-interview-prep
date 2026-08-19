package strings

// --- Task 05: Concat ---------------------------------------------------------
// Level: medium | Type: implement
//
// Join every string in parts, in order, with no separator.
//
// Requirements:
//   - nil or empty parts returns ""
//   - a single element is returned as-is
//   - do not concatenate with += in a loop; that is quadratic in the number of
//     parts. Build the result in linear time (strings.Builder, strings.Join,
//     or a pre-sized []byte).
//
// Interview note: += in a loop is the thing they want you to refuse. Pre-size
// or use strings.Builder / strings.Join. The follow-up is why the naive version
// is quadratic.
func Concat(parts []string) string {
	n := 0
	for _, p := range parts {
		n += len(p)
	}
	buf := make([]byte, 0, n)
	for _, p := range parts {
		buf = append(buf, p...)
	}
	return string(buf)
}
