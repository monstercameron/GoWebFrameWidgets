//go:build !js || !wasm

package widgets

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func TestPanelScrollAndControlledOpen(t *testing.T) {
	open := rx.New(false)
	var toggles []bool
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Panel(ctx, PanelOpts{
			Common: kit.Common{ID: "panel-check"}, Title: kit.Lit("Details"), HeadingLevel: 5, Collapsible: true,
			Open: open, Scroll: true, ScrollLimit: PanelScrollTall,
			Body:          func(context.Context) h.Node { return h.P(h.T("Long body")) },
			HeaderActions: []Action{{ID: "zero", Label: kit.Lit("Zero")}},
			Actions:       []Action{{ID: "save", Label: kit.Lit("Save")}},
			OnToggle:      func(v bool) { toggles = append(toggles, v) },
		})
	})
	html := dom.HTML()
	for _, want := range []string{`aria-expanded="false"`, `aria-controls="panel-check-body"`} {
		if !strings.Contains(html, want) {
			t.Errorf("got %q, want %q", html, want)
		}
	}
	button := dom.ByRole("button")
	button.Click()
	if !open.Peek() || !slices.Equal(toggles, []bool{true}) {
		t.Errorf("open and callbacks: got %v and %v, want true and [true]", open.Peek(), toggles)
	}
	if got, _ := button.Attr("aria-expanded"); got != "true" {
		t.Errorf("aria-expanded: got %q, want %q", got, "true")
	}
	openedHTML := dom.HTML()
	for _, want := range []string{`<h5`, `data-scroll-limit="tall"`, `tabindex="0"`} {
		if !strings.Contains(openedHTML, want) {
			t.Errorf("got %q, want %q after opening", openedHTML, want)
		}
	}
	bodyAt, headerAt, actionAt := strings.Index(openedHTML, "Long body"), strings.Index(openedHTML, "Zero"), strings.Index(openedHTML, "Save")
	scrollAt := strings.Index(openedHTML, `data-scroll="true"`)
	scrollEnd := -1
	if scrollAt >= 0 {
		if end := strings.Index(openedHTML[scrollAt:], "</div>"); end >= 0 {
			scrollEnd = scrollAt + end
		}
	}
	if bodyAt < 0 || headerAt < 0 || actionAt < 0 || headerAt > scrollAt || actionAt < scrollEnd {
		t.Errorf("header and footer actions should sit outside the scrolling body: %q", openedHTML)
	}
}

func TestPanelBodyGapAndScrollOff(t *testing.T) {
	gap := GapNone
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Panel(ctx, PanelOpts{Scroll: false, BodyGap: &gap, Body: func(context.Context) h.Node { return h.P(h.T("Body")) }})
	})
	html := dom.HTML()
	if !strings.Contains(html, `data-gap="none"`) || strings.Contains(html, `data-scroll="true"`) || strings.Contains(html, `tabindex=`) {
		t.Errorf("got %q, want no scroll cap or body tab stop and zero gap", html)
	}
}

func TestSplitPaneHeightInsetsAndClampedInitialSize(t *testing.T) {
	size := rx.New(99.0)
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return SplitPane(ctx, SplitOpts{
			Common: kit.Common{ID: "split-check"}, Start: func(context.Context) h.Node { return h.T("Table") },
			End: func(context.Context) h.Node { return h.T("Notes") }, Size: size, Min: 25, Max: 75,
			Vertical: true, Height: SplitHeightFill, StartPadding: PaddingNone, EndPadding: PaddingLg,
		})
	})
	html := dom.HTML()
	for _, want := range []string{`aria-valuenow="75"`, `data-height="fill"`, `data-start-pad="none"`, `data-end-pad="lg"`, `data-vertical="true"`} {
		if !strings.Contains(html, want) {
			t.Errorf("got %q, want %q", html, want)
		}
	}
	handle := dom.ByRole("separator")
	handle.KeyDown("Home")
	if got := size.Peek(); got != 25 {
		t.Errorf("Home size: got %v, want 25", got)
	}
	if got, _ := handle.Attr("aria-valuenow"); got != "25" {
		t.Errorf("Home aria-valuenow: got %q, want 25", got)
	}
	handle.KeyDown("End")
	if got := size.Peek(); got != 75 {
		t.Errorf("End size: got %v, want 75", got)
	}
	if panes := dom.QueryAll(`[data-pane]`); len(panes) != 2 {
		t.Errorf("scrollable panes: got %d, want 2", len(panes))
	}
	rtlSize := rx.New(50.0)
	rtlDOM := testkit.Mount(t, func(ctx context.Context) h.Node {
		return SplitPane(i18n.WithLocale(ctx, "ar"), SplitOpts{
			Start: func(context.Context) h.Node { return h.T("Start") }, End: func(context.Context) h.Node { return h.T("End") },
			Size: rtlSize,
		})
	})
	rtlDOM.ByRole("separator").KeyDown("ArrowLeft")
	if got := rtlSize.Peek(); got != 55 {
		t.Errorf("RTL ArrowLeft size: got %v, want 55", got)
	}
}

func TestAccordionControlledExpansion(t *testing.T) {
	expanded := rx.NewEqual([]int{0}, slices.Equal[[]int])
	changes := 0
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Accordion(ctx, AccordionOpts{
			Common: kit.Common{ID: "acc-check"}, Multiple: true, KeepOne: true, Expanded: expanded,
			Sections: []Section{
				{Title: kit.Lit("First"), Body: func(context.Context) h.Node { return h.T("one") }},
				{Title: kit.Lit("Second"), Disabled: true, Body: func(context.Context) h.Node { return h.T("two") }},
				{Title: kit.Lit("Third"), Body: func(context.Context) h.Node { return h.T("three") }},
			},
			OnChange: func([]int) { changes++ },
		})
	})
	buttons := dom.QueryAll("button")
	first, third := buttons[0], buttons[2]
	firstID, hasID := first.Attr("id")
	if !hasID || firstID == "" {
		t.Fatalf("first trigger ID is missing: %q", dom.HTML())
	}
	expanded.Set([]int{2, 2, 1, -1, 40})
	if got := expanded.Peek(); !slices.Equal(got, []int{2}) {
		t.Fatalf("normalized expansion: got %v, want [2]", got)
	}
	if changes != 0 {
		t.Fatalf("callbacks after external write: got %d, want 0", changes)
	}
	if got, _ := third.Attr("aria-expanded"); got != "true" {
		t.Fatalf("third aria-expanded: got %q, want true", got)
	}
	if got, _ := first.Attr("id"); got != firstID {
		t.Fatalf("first trigger ID after external update: got %q, want stable ID %q", got, firstID)
	}
	first.Click()
	if got := expanded.Peek(); !slices.Equal(got, []int{0, 2}) || changes != 1 {
		t.Fatalf("user change: got expansion %v and %d callbacks, want [0 2] and 1", got, changes)
	}
	first.Click()
	if got := expanded.Peek(); !slices.Equal(got, []int{2}) || changes != 2 {
		t.Fatalf("closing one of two sections: got expansion %v and %d callbacks, want [2] and 2", got, changes)
	}
	third.Click()
	if got := expanded.Peek(); !slices.Equal(got, []int{2}) || changes != 2 {
		t.Fatalf("closing the only enabled section: got expansion %v and %d callbacks, want [2] and 2", got, changes)
	}
	if got, _ := first.Attr("aria-controls"); got == "" {
		t.Fatalf("first controls ID is missing: %q", dom.HTML())
	}
}

func TestAccordionMarkerNoneAddsNoMarker(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Accordion(ctx, AccordionOpts{Marker: MarkerNone, Sections: []Section{{Title: kit.Lit("One")}}})
	})
	if html := dom.HTML(); strings.Contains(html, `aria-hidden="true"`) || strings.Contains(html, `data-turn=`) {
		t.Errorf("got %q, want no marker element", html)
	}
}

func TestAccordionKeepOne(t *testing.T) {
	expanded := rx.NewEqual([]int{}, slices.Equal[[]int])
	padding := PaddingNone
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Accordion(ctx, AccordionOpts{
			KeepOne: true, Multiple: true, Expanded: expanded, MarkerSide: MarkerSideStart, ContentPadding: &padding,
			Sections: []Section{{Title: kit.Lit("One"), Disabled: true}, {Title: kit.Lit("Two")}},
		})
	})
	html := dom.HTML()
	button := dom.QueryAll("button")[1]
	if got, _ := button.Attr("aria-expanded"); got != "true" {
		t.Fatalf("enabled section after KeepOne normalization: got %q, want true", got)
	}
	marker := strings.Index(html, `aria-hidden="true"`)
	title := strings.Index(html, `>Two</span>`)
	if marker < 0 || title < 0 || marker > title {
		t.Errorf("marker should precede the title at logical start: %q", html)
	}
	if !strings.Contains(html, `data-pad="none"`) {
		t.Errorf("got %q, want zero content padding", html)
	}

	single := rx.NewEqual([]int{1, 0}, slices.Equal[[]int])
	singleDOM := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Accordion(ctx, AccordionOpts{
			Multiple: false, KeepOne: true, Expanded: single,
			Sections: []Section{{Title: kit.Lit("Disabled"), Disabled: true}, {Title: kit.Lit("Enabled")}},
		})
	})
	if got := single.Peek(); !slices.Equal(got, []int{1}) {
		t.Errorf("single-open normalization: got %v, want [1]", got)
	}
	singleDOM.QueryAll("button")[1].Click()
	if got := single.Peek(); !slices.Equal(got, []int{1}) {
		t.Errorf("single-open KeepOne close: got %v, want [1]", got)
	}
}

func TestPanelPaddingNoneAppliesToBodyOnly(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Panel(ctx, PanelOpts{
			Common:        kit.Common{ID: "edge-panel"},
			Title:         kit.Lit("Accounts"),
			Padding:       PaddingNone,
			HeaderActions: []Action{{ID: "all", Label: kit.Lit("All")}},
			Actions:       []Action{{ID: "save", Label: kit.Lit("Save")}},
			Body:          func(context.Context) h.Node { return h.P(h.T("Rows")) },
		})
	})
	if got, _ := dom.QueryAll("#edge-panel")[0].Attr("data-pad"); got != "none" {
		t.Errorf("panel data-pad = %q, want none", got)
	}
}
