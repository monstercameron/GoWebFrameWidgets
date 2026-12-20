//go:build !js || !wasm

package widgets

import (
	"context"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func TestCardPaddingMediaAndActionSlots(t *testing.T) {
	padding := PaddingNone
	var actions []string
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Card(ctx, CardOpts{
			Common: kit.Common{ID: "card"}, Title: kit.Lit("Calibration"), Horizontal: true,
			Padding: &padding, MediaSide: MediaEnd, MediaWidth: MediaWidthCompact,
			Media:         func(context.Context) h.Node { return h.Span(h.T("figure")) },
			HeaderActions: []Action{{ID: "header", Label: kit.Lit("Details")}},
			Actions:       []Action{{ID: "footer", Label: kit.Lit("Open")}},
			OnAction:      func(id string) { actions = append(actions, id) },
		})
	})
	card := dom.QueryAll("#card")[0]
	if got, _ := card.Attr("data-pad"); got != "none" {
		t.Errorf("got padding %q, want none", got)
	}
	if got, _ := dom.QueryAll("#card > div")[1].Attr("data-media-side"); got != "end" {
		t.Errorf("got media side %q, want end", got)
	}
	if got, _ := dom.QueryAll("#card > div")[0].Attr("data-width"); got != "compact" {
		t.Errorf("got media width %q, want compact", got)
	}
	dom.ByRole("button", "Details").Click()
	dom.ByRole("button", "Open").Click()
	if len(actions) != 2 || actions[0] != "header" || actions[1] != "footer" {
		t.Errorf("got action IDs %v, want [header footer]", actions)
	}
}

func TestFeatureGridResponsiveColumnsAndRuledGap(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return FeatureGrid(ctx, FeatureGridOpts{
			Common: kit.Common{ID: "features"}, Columns: 4, Responsive: ResponsiveColumns{Base: 1, MD: 2, LG: 3},
			Gap: GapXL, Ruled: true,
			Items: []CardOpts{{Title: kit.Lit("One")}, {Title: kit.Lit("Two")}},
		})
	})
	grid := dom.QueryAll("#features")[0]
	for attr, want := range map[string]string{"data-cols-base": "1", "data-cols-md": "2", "data-cols-lg": "3", "data-gap": "xl", "data-ruled": "true"} {
		if got, _ := grid.Attr(attr); got != want {
			t.Errorf("got %s %q, want %q", attr, got, want)
		}
	}
	if got := len(dom.QueryAll("#features > li")); got != 2 {
		t.Errorf("got %d cards, want 2", got)
	}
}

func TestCalloutHideIconAndActionDisabledState(t *testing.T) {
	disabled := rx.New(true)
	calls := 0
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Callout(ctx, CalloutOpts{
			Common: kit.Common{ID: "callout", Disabled: disabled.Get}, Tone: ToneWarning,
			Title: kit.Lit("Check the source"), HideIcon: true, Variant: CalloutTint,
			Actions: []Action{{ID: "inspect", Label: kit.Lit("Inspect")}}, OnAction: func(string) { calls++ },
		})
	})
	if got := len(dom.QueryAll("#callout > span[aria-hidden=true]")); got != 0 {
		t.Errorf("got %d spans, want no icon glyph", got)
	}
	dom.ByRole("button", "Inspect").Click()
	if calls != 0 {
		t.Errorf("got %d callbacks while disabled, want 0", calls)
	}
}

func TestBannerOffsetAndExternalOpenDoNotDismiss(t *testing.T) {
	open := rx.New(true)
	dismissed := 0
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Banner(ctx, BannerOpts{Common: kit.Common{ID: "banner"}, Text: kit.Lit("Service note"), Dismissible: true,
			Sticky: true, StickyOffset: StickyBelowWrapped, Open: open, OnDismiss: func() { dismissed++ }})
	})
	if got, _ := dom.QueryAll("#banner")[0].Attr("data-offset"); got != "wrapped" {
		t.Errorf("got offset %q, want wrapped", got)
	}
	open.Set(false)
	dom.Flush()
	open.Set(true)
	dom.Flush()
	if dismissed != 0 {
		t.Errorf("got %d dismiss callbacks after external Open updates, want 0", dismissed)
	}
}

func TestStatGridNarrowColumnsAndFigurePresets(t *testing.T) {
	lit := rx.New(false)
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return StatGrid(ctx, StatGridOpts{Common: kit.Common{ID: "stats"}, NarrowColumns: true, FigureSize: FigureSizeCompact, CellPadding: CellPaddingRoomy,
			Items: []StatItem{{Label: kit.Lit("Latency"), Value: kit.Lit("120"), Unit: kit.Lit("ms"), Note: kit.Lit("median"), Kind: kit.Lit("duration"), Lamp: true, Lit: lit.Get}}})
	})
	grid := dom.QueryAll("#stats")[0]
	if got, _ := grid.Attr("data-narrow"); got != "true" {
		t.Errorf("got narrow columns %q, want true", got)
	}
	if got, _ := dom.QueryAll("#stats dd")[0].Attr("data-figure-size"); got != "compact" {
		t.Errorf("got figure size %q, want compact", got)
	}
	if got, _ := dom.QueryAll("#stats > div")[0].Attr("data-cell-padding"); got != "roomy" {
		t.Errorf("got cell padding %q, want roomy", got)
	}
	lit.Set(true)
	dom.Flush()
	if got, _ := dom.QueryAll("#stats [data-lit]")[0].Attr("data-lit"); got != "true" {
		t.Errorf("got lamp state %q, want true", got)
	}
}
