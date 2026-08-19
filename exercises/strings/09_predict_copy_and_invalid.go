package strings

import (
	"fmt"
	"unicode/utf8"
)

// --- Task 09: predicting copies and invalid UTF-8 ----------------------------
// Level: hard | Type: predict
//
// snippet09 below is real, runnable code. Work out exactly what it prints, then
// write those lines into Answer09 - one string per printed line, in order.
//
// Do not change snippet09.
var Answer09 = []string{
	// TODO: write your prediction here, one string per printed line, in the exact
	// format the snippet prints, e.g. "bytes 6 runes 5".
}

func snippet09() {
	s := "héllo"
	fmt.Println("bytes", len(s), "runes", utf8.RuneCountInString(s))
	fmt.Println("valid slice", utf8.ValidString(s[:2]))

	b := []byte(s)
	b[0] = 'H'
	fmt.Println("original", s)
	fmt.Println("from bytes", string(b))

	bad := string([]byte{0xff, 'a'})
	fmt.Println("bad len", len(bad), "valid", utf8.ValidString(bad))
	for i, r := range bad {
		fmt.Println("range", i, r)
	}
}
