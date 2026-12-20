//go:build !js || !wasm

package widgets

import (
	"context"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/testkit"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func TestGridSpans(t *testing.T) {
	for _, tc := range []struct {
		name    string
		columns int
		want    string
	}{
		{"auto", 0, "1"}, {"one", 1, "1"}, {"clamped", 2, "2"}, {"wide", 4, "3"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			body := func(context.Context) h.Node { calls++; return h.Span(h.T("Cell")) }
			dom := testkit.Mount(t, func(ctx context.Context) h.Node {
				return Grid(ctx, GridOpts{Common: kit.Common{ID: "grid", AriaLabel: kit.Lit("Readings"), Description: kit.Lit("Latest")}, Columns: tc.columns, Gap: GapSM,
					Items: []GridItem{{Span: 3, Body: body}, {}, {Span: -1, Body: body}, {Span: 2, Full: true, Body: body}}})
			})
			cells := dom.QueryAll("[data-span]")
			if len(cells) != 3 || calls != 3 {
				t.Fatalf("got %d cells and %d calls, want three of each", len(cells), calls)
			}
			for i, want := range []string{tc.want, "1", "full"} {
				if got, _ := cells[i].Attr("data-span"); got != want {
					t.Errorf("cell %d got span %q, want %q", i, got, want)
				}
			}
			group := dom.ByRole("group", "Readings")
			if got, _ := group.Attr("aria-describedby"); got != "grid-desc" || len(dom.QueryAll("#grid-desc")) != 1 {
				t.Errorf("got description %q, want a single grid-desc", got)
			}
			if len(dom.QueryAll(`[data-gap="sm"]`)) != 1 {
				t.Error("missing small gap")
			}
		})
	}
}
