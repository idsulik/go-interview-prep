package concurrency

import (
	"testing"
	"time"
)

func Test01_Generator(t *testing.T) {
	tests := []struct {
		name string
		n    int
		want []int
	}{
		{"three values", 3, []int{0, 1, 2}},
		{"one value", 1, []int{0}},
		{"zero", 0, nil},
		{"negative", -5, nil},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := collectWithTimeout(t, 2*time.Second, "Generator", Generator(tc.n))
			if !equalInts(got, tc.want) {
				t.Errorf("Generator(%d) yielded %v, want %v", tc.n, got, tc.want)
			}
		})
	}
}

func Test01_GeneratorClosesTheChannel(t *testing.T) {
	ch := Generator(2)
	if ch == nil {
		t.Fatal("Generator returned a nil channel")
	}

	runWithTimeout(t, 2*time.Second, "draining Generator(2)", func() {
		<-ch
		<-ch

		v, ok := <-ch
		if ok {
			t.Errorf("a third receive returned (%d, true), want (0, false): the channel must be closed after n values", v)
		}
	})
}

func Test01_GeneratorDoesNotBlockTheCaller(t *testing.T) {
	// A generator that fills its channel before returning would block here,
	// because nothing has received anything yet.
	runWithTimeout(t, 2*time.Second, "calling Generator(1000)", func() {
		ch := Generator(1000)
		_ = ch
	})
}

func Test01_GeneratorDoesNotLeak(t *testing.T) {
	before, _ := waitForGoroutines(0)

	for i := 0; i < 20; i++ {
		_ = collectWithTimeout(t, 2*time.Second, "Generator", Generator(5))
	}

	if got, ok := waitForGoroutines(before); !ok {
		t.Errorf("goroutine count went from %d to %d after draining 20 generators: the producer goroutines are still alive", before, got)
	}
}
