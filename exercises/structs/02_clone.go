package structs

// --- Task 02: Clone ----------------------------------------------------------
// Level: medium | Type: implement
//
// Return a Profile with the same Name and Tags as p. Changing the result must
// not change p.
//
// Requirements:
//   - Clone(p).Name is p.Name, and the Tags values match
//   - writing Clone(p).Tags[i] does not change p.Tags[i]
//   - appending to the clone's Tags does not grow p.Tags
//   - nil Tags stays nil
type Profile struct {
	Name string
	Tags []string
}

func Clone(p Profile) Profile {
	// TODO: implement Clone
	return Profile{}
}
