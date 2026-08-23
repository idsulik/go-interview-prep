package stdlib

import "sort"

type Person struct {
	Name string
	Age  int
}

// --- Task 01: SortPeople -----------------------------------------------------
// Level: easy | Type: implement
//
// Sort people in place: younger first, and for the same age sort by Name
// ascending.
//
// Requirements:
//   - the slice is modified in place
//   - nil or empty input is a no-op
//
// Interview note: sort.Slice (or slices.SortFunc) is the usual answer. A
// follow-up is stability: this task has a total order, so unstable sort is
// fine. Drop the Name tie-break and it is not.
func SortPeople(people []Person) {
	sort.Slice(people, func(i, j int) bool {
		if people[i].Age != people[j].Age {
			return people[i].Age < people[j].Age
		}
		return people[i].Name < people[j].Name
	})
}
