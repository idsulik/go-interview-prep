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
	if size <= 0 || len(s) == 0 {
		return nil
	}

	out := make([][]int, 0, (len(s)+size-1)/size)
	for start := 0; start < len(s); start += size {
		end := start + size
		if end > len(s) {
			end = len(s)
		}
		// The third index caps the chunk at its own length, so appending to it
		// allocates a new array instead of overwriting the next chunk.
		out = append(out, s[start:end:end])
	}
	return out
}
