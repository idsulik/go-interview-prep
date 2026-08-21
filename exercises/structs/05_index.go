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
type Item struct {
	SKU string
	N   int
}

func Index(items []Item) map[Item]int {
	// TODO: implement Index
	return nil
}
