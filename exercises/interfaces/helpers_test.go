package interfaces

// Shared test helpers for this topic. Nothing here reveals a solution.

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

type stubNamed string

func (s stubNamed) Name() string { return string(s) }
