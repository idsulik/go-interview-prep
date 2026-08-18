package slices

// --- Task 02: Chunk ----------------------------------------------------------
// Level: medium | Type: implement
//
// Split s into consecutive chunks of at most size elements. The final chunk is
// shorter when len(s) does not divide evenly.
//
// Requirements:
//   - chunks must be subslices of s, so no element is copied
//   - appending to a chunk must never overwrite the next chunk, so every
//     returned chunk must have cap equal to its len
//   - size <= 0 returns nil; an empty s returns nil
//
// Interview note: the cap requirement is the whole point. A three-index slice
// expression s[low:high:max] is how you hand out a subslice that cannot grow
// into its neighbour's memory.
func Chunk(s []int, size int) [][]int {
	// TODO: implement Chunk
	return nil
}
