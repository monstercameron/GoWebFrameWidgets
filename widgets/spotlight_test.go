//go:build !js || !wasm

package widgets

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// The first render of a page: a control with a target, and the note in the shell.
// The note's region is on the page before any Point, so the first text is announced.
func TestSpotlightRendersTargetAndEmptyStatusRegion(t *testing.T) {
	var spot *Spotlight
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		spot = NewSpotlight(ctx, SpotlightOpts{})
		return h.Div(
			kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: "export", Attrs: []h.Item{spot.Target("export")}}, Label: kit.Lit("Export")}),
			spot.Note(ctx, kit.Lit("Close")))
	})
	if got := dom.QueryAll(`[data-spot-target="export"]`); len(got) != 1 {
		t.Fatalf("got %d controls with the target, want 1", len(got))
	}
	status := dom.QueryAll(`[role="status"]`)
	if len(status) != 1 {
		t.Fatalf("got %d status regions, want 1", len(status))
	}
	if got, _ := status[0].Attr("aria-live"); got != "polite" {
		t.Errorf("got aria-live %q, want polite", got)
	}
	if got := status[0].Text(); got != "" {
		t.Errorf("got note text %q before any Point, want none", got)
	}
	if got := dom.QueryAll(`[data-spot-ring]`); len(got) != 0 {
		t.Errorf("got %d rings before any Point, want none", len(got))
	}
	closes := dom.QueryAll("button")
	if len(closes) == 0 || closes[len(closes)-1].Text() != "Close" {
		t.Errorf("got no Close button in the note, want one labelled Close")
	}
}

// Off the browser nothing is mounted, so Point only records what it was asked to
// show, and Clear takes it back.
func TestSpotlightPointAndClearRecordTheCurrentControl(t *testing.T) {
	ctx, owner := rx.NewRootContext(context.Background())
	defer owner.Dispose()
	spot := NewSpotlight(ctx, SpotlightOpts{})
	if got := spot.Current(rx.Untracked()); got != "" {
		t.Fatalf("got current %q before Point, want none", got)
	}
	spot.Point("export", kit.Lit("Export is here"))
	if got := spot.Current(rx.Untracked()); got != "export" {
		t.Errorf("got current %q after Point, want export", got)
	}
	spot.Clear()
	if got := spot.Current(rx.Untracked()); got != "" {
		t.Errorf("got current %q after Clear, want none", got)
	}
}

func TestSpotlightTargetWithoutIDWarnsInDevelopment(t *testing.T) {
	if !ds.Dev {
		t.Skip("warnings exist only in development builds")
	}
	ctx, owner := rx.NewRootContext(context.Background())
	defer owner.Dispose()
	var warnings []string
	restore := ds.SetWarnSink(func(s string) { warnings = append(warnings, s) })
	defer restore()
	NewSpotlight(ctx, SpotlightOpts{}).Target("")
	if !slices.ContainsFunc(warnings, func(w string) bool { return strings.Contains(w, "Target needs an ID") }) {
		t.Errorf("got warnings %q for a Target with no ID, want one", warnings)
	}
}
