//go:build !js || !wasm

package kit

import (
	"context"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"
	"github.com/monstercameron/GoWebFrameWidgets/ds"
)

func TestIssues333To340Kit(t *testing.T) {
	// #333 Segmented non-wrapping group sets data-seg-group and ds.Globals drops trailing border.
	domSeg := testkit.Mount(t, func(ctx context.Context) h.Node {
		val := rx.New("a")
		return Segmented(ctx, SegmentedOpts{
			Value:   val,
			Options: []Option{{Value: "a", Label: Lit("A")}, {Value: "b", Label: Lit("B")}},
		})
	})
	if len(domSeg.QueryAll("button")) != 2 {
		t.Fatalf("expected 2 segmented buttons")
	}
	if len(domSeg.QueryAll(`[data-seg-group="true"]`)) != 1 {
		t.Fatalf("expected data-seg-group=true on non-wrapping Segmented")
	}
	globals := css.RenderGlobalCSS(ds.Globals())
	if !strings.Contains(globals, "::-webkit-search-cancel-button") {
		t.Fatalf("ds.Globals missing ::-webkit-search-cancel-button rule (#336)")
	}
	if !strings.Contains(globals, `[data-seg-group="true"] > button:last-child`) {
		t.Fatalf("ds.Globals missing segmented last-child border rule (#333)")
	}

	// #334 Leading icon wrapper uses btnSlot; #339 Expanded + Controls; #340 iconBtn scales with --c-text and line-height: 1.
	expanded := rx.New(false)
	domBtn := testkit.Mount(t, func(ctx context.Context) h.Node {
		return h.Div(
			Button(ctx, ButtonOpts{
				Common:   Common{ID: "toggle"},
				Label:    Lit("Tags"),
				Expanded: expanded.Get,
				Controls: "tag-panel",
				Leading:  func(context.Context) h.Node { return h.T("+") },
			}),
			Button(ctx, ButtonOpts{
				Common:   Common{ID: "icon", Size: SizeSm},
				Label:    Lit("More"),
				Icon:     "v",
				IconOnly: true,
			}),
		)
	})
	toggle := domBtn.QueryAll("#toggle")[0]
	if got := attrOf(t, toggle, "aria-expanded"); got != "false" {
		t.Fatalf("aria-expanded = %q, want false", got)
	}
	if got := attrOf(t, toggle, "aria-controls"); got != "tag-panel" {
		t.Fatalf("aria-controls = %q, want tag-panel", got)
	}
	expanded.Set(true)
	domBtn.Flush()
	if got := attrOf(t, domBtn.QueryAll("#toggle")[0], "aria-expanded"); got != "true" {
		t.Fatalf("aria-expanded after Set(true) = %q, want true", got)
	}
	if got := attrOf(t, domBtn.QueryAll("#icon")[0], "data-icon"); got != "true" {
		t.Fatalf("expected data-icon=true on IconOnly button, got %q", got)
	}
	if !strings.Contains(iconBtn, "var(--fw-leading-none)") || !strings.Contains(iconBtn, "var(--c-text)") {
		t.Fatalf("iconBtn should scale with --c-text and --fw-leading-none: %q", iconBtn)
	}

	// #336 Search + Clearable field renders cleanly.
	domSearch := testkit.Mount(t, func(ctx context.Context) h.Node {
		return TextField(ctx, TextFieldOpts{
			Common:    Common{ID: "q"},
			Label:     Lit("Search"),
			Value:     rx.New("go"),
			Kind:      KindSearch,
			Clearable: true,
		})
	})
	in := domSearch.QueryAll("#q")[0]
	if attrOf(t, in, "type") != "search" || attrOf(t, in, "data-trail") != "clear" {
		t.Fatalf("search input attrs mismatch")
	}

	// #338 Chip NoMark and ChipInfo suppress status prefix glyph.
	domChip := testkit.Mount(t, func(ctx context.Context) h.Node {
		return h.Div(
			Chip(ctx, ChipOpts{Common: Common{ID: "c-nomark"}, Label: Lit("go"), Tone: ChipSuccess, NoMark: true}),
			Chip(ctx, ChipOpts{Common: Common{ID: "c-info"}, Label: Lit("wasm"), Tone: ChipInfo}),
			Chip(ctx, ChipOpts{Common: Common{ID: "c-mark"}, Label: Lit("ok"), Tone: ChipSuccess}),
		)
	})
	if txt := domChip.QueryAll("#c-nomark")[0].Text(); strings.Contains(txt, "✓") {
		t.Fatalf("NoMark chip leaked checkmark: %q", txt)
	}
	if txt := domChip.QueryAll("#c-info")[0].Text(); strings.Contains(txt, "✓") || strings.Contains(txt, "!") || strings.Contains(txt, "×") {
		t.Fatalf("ChipInfo leaked status mark: %q", txt)
	}
	if txt := domChip.QueryAll("#c-mark")[0].Text(); !strings.Contains(txt, "✓") {
		t.Fatalf("default ChipSuccess missing checkmark: %q", txt)
	}
}
