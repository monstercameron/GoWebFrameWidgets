package dstest

import (
	"fmt"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
)

// recorder stands in for a test: it keeps the errors and the cleanups, and
// runs the cleanups in order when the fake test ends.
type recorder struct {
	testing.TB
	errs     []string
	cleanups []func()
}

func (r *recorder) Helper() {}

func (r *recorder) Error(args ...any) { r.errs = append(r.errs, fmt.Sprint(args...)) }

func (r *recorder) Cleanup(f func()) { r.cleanups = append(r.cleanups, f) }

func (r *recorder) end() {
	for i := len(r.cleanups) - 1; i >= 0; i-- {
		r.cleanups[i]()
	}
}

func TestFailOnWarningsReportsEachWarning(t *testing.T) {
	outer := ds.SetWarnSink(nil)
	defer outer()
	ds.Warn("already reported before the test")

	r := &recorder{}
	FailOnWarnings(r)
	ds.Warn("already reported before the test")
	ds.Warn("a fresh mistake")
	r.end()
	ds.Warn("after the test")

	var want []string
	if ds.Dev {
		want = []string{"gowebframewidgets: already reported before the test", "gowebframewidgets: a fresh mistake"}
	}
	if strings.Join(r.errs, "\n") != strings.Join(want, "\n") {
		t.Errorf("got errors %q, want %q", r.errs, want)
	}
}
