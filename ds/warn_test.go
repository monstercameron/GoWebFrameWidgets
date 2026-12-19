package ds

import (
	"strconv"
	"testing"
)

func TestWarnOncePerMessageUpToLimit(t *testing.T) {
	var got []string
	previous := sink
	sink = func(m string) { got = append(got, m) }
	clear(warned.seen)
	t.Cleanup(func() {
		sink = previous
		clear(warned.seen)
	})

	Warn("first")
	Warn("first")
	want := 0
	if Dev {
		want = 1
	}
	if len(got) != want {
		t.Fatalf("got %q, want %d message(s)", got, want)
	}

	for i := range warnLimit * 2 {
		Warn(strconv.Itoa(i))
	}
	if Dev {
		want = warnLimit
	}
	if len(got) != want {
		t.Errorf("got %d messages, want %d", len(got), want)
	}
}
