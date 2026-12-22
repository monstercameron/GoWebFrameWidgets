package ds

import (
	"slices"
	"strconv"
	"sync"
	"testing"
)

func TestWarnOncePerMessageUpToLimit(t *testing.T) {
	var got []string
	restore := SetWarnSink(func(m string) { got = append(got, m) })
	t.Cleanup(restore)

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

func TestWarningsListsWhatTheSinkTook(t *testing.T) {
	var sunk []string
	restore := SetWarnSink(func(m string) { sunk = append(sunk, m) })
	defer restore()

	Warn("alpha")
	Warn("beta")
	Warn("alpha")
	var want []string
	if Dev {
		want = []string{"gowebframewidgets: alpha", "gowebframewidgets: beta"}
	}
	if got := Warnings(); !slices.Equal(got, want) {
		t.Errorf("Warnings() = %q, want %q", got, want)
	}
	if !slices.Equal(sunk, want) {
		t.Errorf("sink got %q, want %q", sunk, want)
	}
}

func TestSetWarnSinkRestoresThePreviousRecord(t *testing.T) {
	outer := SetWarnSink(nil)
	defer outer()
	Warn("outer")
	inner := SetWarnSink(nil)
	Warn("outer")
	if Dev && len(Warnings()) != 1 {
		t.Errorf("a new sink should start empty, got %q", Warnings())
	}
	inner()
	var want []string
	if Dev {
		want = []string{"gowebframewidgets: outer"}
	}
	if got := Warnings(); !slices.Equal(got, want) {
		t.Errorf("after restore Warnings() = %q, want %q", got, want)
	}
}

func TestWarnIsSafeForConcurrentUse(t *testing.T) {
	restore := SetWarnSink(func(string) {})
	defer restore()
	var wg sync.WaitGroup
	for g := range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range 50 {
				Warn(strconv.Itoa(g*50 + i))
				_ = Warnings()
			}
		}()
	}
	wg.Wait()
	want := 0
	if Dev {
		want = warnLimit
	}
	if got := len(Warnings()); got != want {
		t.Errorf("got %d warnings, want %d", got, want)
	}
}
