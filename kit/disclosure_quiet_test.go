//go:build !js || !wasm

package kit

import (
	"context"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/testkit"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
)

func TestDisclosureQuietMarksEveryPart(t *testing.T) {
	for _, tt := range []struct {
		name  string
		quiet bool
		want  int
	}{{"boxed", false, 0}, {"quiet marks details, summary and body", true, 3}} {
		t.Run(tt.name, func(t *testing.T) {
			dom := testkit.Mount(t, func(ctx context.Context) h.Node {
				return Disclosure(ctx, DisclosureOpts{Common: Common{ID: "q"}, Summary: Lit("How it works"), Quiet: tt.quiet,
					Body: func(context.Context) h.Node { return h.T("Body") }})
			})
			if got := strings.Count(dom.HTML(), `data-quiet="true"`); got != tt.want {
				t.Errorf("got %d quiet parts, want %d", got, tt.want)
			}
		})
	}
}

func TestDisclosureQuietMarkerIsAccent(t *testing.T) {
	if globals := css.RenderGlobalCSS(ds.Globals()); !strings.Contains(globals, `details[data-quiet="true"] > summary::marker`) {
		t.Error("got no accent marker rule for quiet disclosures")
	}
}
