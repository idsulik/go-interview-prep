//go:build race

package buildinfo

// RaceEnabled reports whether the binary was built with -race. Allocation
// counts measured by testing.AllocsPerRun are not reliable under the race
// detector, so tests that assert on them skip that assertion when this is true.
const RaceEnabled = true
