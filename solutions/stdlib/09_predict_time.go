package stdlib

import (
	"fmt"
	"time"
)

// --- Task 09: predicting time ------------------------------------------------
// Level: hard | Type: predict
//
// snippet09 below is real, runnable code. Work out exactly what it prints, then
// write those lines into Answer09 - one string per printed line, in order.
//
// Do not change snippet09.
//
// Interview note: == on time.Time includes Location. Equal compares the
// instant. In(est) keeps the same instant, so Hour is 7, not 12.
var Answer09 = []string{
	"equal true",
	"== false",
	"hour 7",
}

func snippet09() {
	utc := time.Date(2020, 1, 1, 12, 0, 0, 0, time.UTC)
	est := time.FixedZone("EST", -5*3600)
	local := utc.In(est)
	fmt.Println("equal", utc.Equal(local))
	fmt.Println("==", utc == local)
	fmt.Println("hour", local.Hour())
}
