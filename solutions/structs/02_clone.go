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
//
// Interview note: copying a struct copies the slice header. The follow-up is
// maps and pointers, which alias the same way.
type Profile struct {
	Name string
	Tags []string
}

func Clone(p Profile) Profile {
	if p.Tags != nil {
		tags := make([]string, len(p.Tags))
		copy(tags, p.Tags)
		p.Tags = tags
	}
	return p
}
