//go:build !js || !wasm

package kit

import (
	"context"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/testkit"
)

// The described element names the hidden text by id, and the text itself is
// beside the element, so it is not part of the element's own name.
func TestDescriptionPointsAtHiddenTextBesideElement(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		note, by := Description(ctx, "repo-desc", Lit("4,149 commits"))
		return h.Div(h.Button(by, h.T("CashFlux")), note)
	})
	button := dom.QueryAll("button")[0]
	if got := attrOf(t, button, "aria-describedby"); got != "repo-desc" {
		t.Errorf("got aria-describedby %q, want repo-desc", got)
	}
	if got := button.Text(); got != "CashFlux" {
		t.Errorf("got button text %q, want the visible label only", got)
	}
	var found bool
	for _, el := range dom.QueryAll("span") {
		if id, _ := el.Attr("id"); id != "repo-desc" {
			continue
		}
		found = true
		if got := el.Text(); got != "4,149 commits" {
			t.Errorf("got description %q, want 4,149 commits", got)
		}
	}
	if !found {
		t.Error("got no span with the described id, want the hidden description")
	}
}
