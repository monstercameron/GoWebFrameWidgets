//go:build !js || !wasm

package pages

import (
	"context"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"
)

// Two elements with one id break labels, aria-describedby and aria-controls,
// and a lab parameter shares a page with the control it sets.
func TestControlsPageHasUniqueIDs(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node { return ControlsPage(ctx, rx.New("light").Get) })
	seen := map[string]bool{}
	els := dom.QueryAll("[id]")
	if len(els) == 0 {
		t.Fatal("the page has no ids at all")
	}
	for _, el := range els {
		id, _ := el.Attr("id")
		if seen[id] {
			t.Errorf("the id %q is used more than once", id)
		}
		seen[id] = true
	}
}
