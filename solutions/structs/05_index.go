package structs

// --- Task 05: Index ----------------------------------------------------------
// Level: medium | Type: implement
//
// Count how many times each item appears.
//
// Requirements:
//   - items with the same SKU and N count as one key
//   - nil or empty items returns an empty, non-nil map
//   - never return nil
//
// Interview note: a struct is a map key iff every field is comparable. Add a
// []byte and this stops compiling. That is the follow-up.
type Item struct {
	SKU string
	N   int
}

func Index(items []Item) map[Item]int {
	out := make(map[Item]int, len(items))
	for _, it := range items {
		out[it]++
	}
	return out
}
