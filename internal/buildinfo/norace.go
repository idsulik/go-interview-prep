//go:build !race

package buildinfo

// RaceEnabled reports whether the binary was built with -race. See race.go.
const RaceEnabled = false
