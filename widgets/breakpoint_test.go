//go:build !js || !wasm

package widgets

import (
	"testing"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
)

// The site's fold point is read when a sheet is built, so a configured split
// reaches the NavBar's media queries.
func TestBelowSplitFollowsTheConfiguredBreakpoint(t *testing.T) {
	t.Cleanup(func() { ds.Globals() })
	ds.Config{Breakpoints: ds.Breakpoints{Split: "64rem"}}.Globals()
	if got := belowSplit(); got != "(width < 64rem)" {
		t.Errorf("belowSplit() = %q with Split 64rem, want (width < 64rem)", got)
	}
	ds.Globals()
	if got := belowSplit(); got != "(width < 56.25rem)" {
		t.Errorf("belowSplit() = %q after the stock Globals, want the stock split", got)
	}
}
