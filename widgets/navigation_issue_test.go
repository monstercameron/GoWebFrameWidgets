//go:build !js || !wasm

package widgets

import (
	"context"
	"slices"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func TestCrumbHiddenIndexesMatchCollapsedTrail(t *testing.T) {
	for _, tt := range []struct {
		n, limit int
		want     []int
	}{
		{4, 3, []int{1}},
		{4, 2, []int{1, 2}},
		{4, 0, nil},
		{2, 3, nil},
	} {
		if got := crumbHidden(tt.n, tt.limit); !slices.Equal(got, tt.want) {
			t.Errorf("crumbHidden(%d, %d): got %v, want %v", tt.n, tt.limit, got, tt.want)
		}
	}
}

func TestBreadcrumbMenuReportsOriginalIndexAndClosesWhenDisabled(t *testing.T) {
	disabled := rx.New(false)
	var navigated []int
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Breadcrumbs(ctx, BreadcrumbsOpts{Common: kit.Common{ID: "trail", Disabled: disabled.Get}, MaxItems: 3, Collapse: CrumbCollapseMenu,
			Items:      []Crumb{{Label: kit.Lit("one"), Href: "/one"}, {Label: kit.Lit("two"), Href: "/two"}, {Label: kit.Lit("three"), Href: "/three"}, {Label: kit.Lit("four")}},
			OnNavigate: func(i int) { navigated = append(navigated, i) }})
	})
	dom.QueryAll("#trail button")[0].Click()
	dom.Flush()
	items := dom.QueryAll(`[role="menuitem"]`)
	if len(items) != 1 {
		t.Fatalf("got %d hidden ancestor menu items, want 1", len(items))
	}
	if got, _ := items[0].Attr("href"); got != "/two" {
		t.Errorf("hidden ancestor href = %q, want /two", got)
	}
	triggerID, _ := dom.QueryAll("#trail button")[0].Attr("id")
	menuLabelledBy, _ := dom.QueryAll(`[role="menu"]`)[0].Attr("aria-labelledby")
	if menuLabelledBy != triggerID {
		t.Errorf("menu labelledby = %q, want trigger id %q", menuLabelledBy, triggerID)
	}
	if got := dom.QueryAll(`[aria-current="page"]`); len(got) != 1 {
		t.Errorf("got %d current crumbs, want exactly one", len(got))
	}
	items[0].Click()
	dom.Flush()
	if !slices.Equal(navigated, []int{1}) {
		t.Errorf("got navigation indexes %v, want [1]", navigated)
	}
	dom.QueryAll("#trail button")[0].Click()
	dom.Flush()
	disabled.Set(true)
	dom.Flush()
	trigger := dom.QueryAll("#trail button")[0]
	if got, _ := trigger.Attr("aria-expanded"); got != "false" {
		t.Errorf("menu expanded state while disabled = %q, want false", got)
	}
	menuItems := dom.QueryAll(`[role="menuitem"]`)
	if len(menuItems) > 0 {
		if got, _ := menuItems[0].Attr("aria-disabled"); got != "true" {
			t.Errorf("menu item disabled state = %q, want true", got)
		}
		if got, _ := menuItems[0].Attr("tabindex"); got != "-1" {
			t.Errorf("menu item tab stop while disabled = %q, want -1", got)
		}
		menuItems[0].Click()
	}
	dom.QueryAll(`[aria-disabled="true"]`)[0].Click()
	if !slices.Equal(navigated, []int{1}) {
		t.Errorf("disabled crumb changed navigation indexes to %v", navigated)
	}
	disabled.Set(false)
	dom.Flush()
	dom.QueryAll(`a[href="/one"]`)[0].Click()
	if !slices.Equal(navigated, []int{1, 0}) {
		t.Errorf("re-enabled link navigation indexes = %v, want [1 0]", navigated)
	}
}

func TestPaginationSyncBoundsAndJumpValidation(t *testing.T) {
	page, pages := rx.New(8), rx.New(9)
	changes := 0
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Pagination(ctx, PaginationOpts{Common: kit.Common{ID: "pages"}, Page: page, PagesFn: pages.Get, SyncBounds: true, Jump: true, Compact: true,
			JumpLabel: kit.Lit("Go to page"), OnChange: func(int) { changes++ }})
	})
	pages.Set(2)
	dom.Flush()
	if got := page.Peek(); got != 2 {
		t.Fatalf("page after total shrank = %d, want 2", got)
	}
	if changes != 0 {
		t.Fatalf("bounds sync called OnChange %d times, want 0", changes)
	}
	pages.Set(9)
	dom.Flush()
	if got := page.Peek(); got != 2 {
		t.Errorf("page after total grew = %d, want 2", got)
	}
	input := dom.QueryAll("input")[0]
	buttons := dom.QueryAll("#pages button")
	if len(buttons) < 2 {
		t.Fatalf("got %d pagination buttons, want jump commit button", len(buttons))
	}
	commit := buttons[1]
	for _, value := range []string{"", "1.5", "0", "10"} {
		input.Change(value)
		commit.Click()
		if got := page.Peek(); got != 2 {
			t.Errorf("page after invalid jump %q = %d, want 2", value, got)
		}
	}
	input.Change("4")
	commit.Click()
	if got := page.Peek(); got != 4 || changes != 1 {
		t.Errorf("valid jump: got page %d and %d callbacks, want page 4 and 1 callback", got, changes)
	}
}

func TestTabsWrapAndPanelInsetOptionsRender(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Tabs(ctx, TabsOpts{Tabs: []Tab{{ID: "one", Label: kit.Lit("one"), Body: func(context.Context) h.Node { return h.P(h.T("panel")) }}},
			Overflow: TabOverflowWrap, PanelInset: TabPanelInsetMd})
	})
	if got, _ := dom.QueryAll(`[role="tablist"]`)[0].Attr("data-overflow"); got != "wrap" {
		t.Errorf("tab overflow = %q, want wrap", got)
	}
	if got, _ := dom.QueryAll(`[role="tabpanel"]`)[0].Attr("data-inset"); got != "md" {
		t.Errorf("panel inset = %q, want md", got)
	}
}

func TestTabsManualActivationKeepsMountedPanelState(t *testing.T) {
	value := rx.New("reading")
	note := rx.New("")
	locale := rx.New("ar")
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		ctx = i18n.WithLocaleSignal(ctx, locale)
		return Tabs(ctx, TabsOpts{Value: value, Manual: true, KeepMounted: true, Overflow: TabOverflowWrap, Variant: TabBoxed, Tabs: []Tab{
			{ID: "reading", Label: kit.Lit("Reading"), Body: func(context.Context) h.Node { return h.P(h.T("Reading panel")) }},
			{ID: "notes", Label: kit.Lit("Calibration and verification notes"), Body: func(ctx context.Context) h.Node {
				return kit.TextField(ctx, kit.TextFieldOpts{Common: kit.Common{ID: "tab-note"}, Label: kit.Lit("Note"), Value: note})
			}},
		}})
	})
	tabs := dom.QueryAll(`[role="tab"]`)
	if len(tabs) != 2 {
		t.Fatalf("got %d tabs, want 2", len(tabs))
	}
	tabs[0].KeyDown("ArrowLeft")
	dom.Flush()
	if got := value.Peek(); got != "reading" {
		t.Fatalf("manual focus changed selected tab to %q, want reading", got)
	}
	if got, _ := tabs[0].Attr("aria-selected"); got != "true" {
		t.Fatalf("selected tab after moving focus = %q, want true", got)
	}
	if got, _ := tabs[1].Attr("tabindex"); got != "0" {
		t.Fatalf("RTL next tab stop = %q, want 0", got)
	}
	tabs[1].KeyDown("Enter")
	dom.Flush()
	if got := value.Peek(); got != "notes" {
		t.Fatalf("selected tab after activation = %q, want notes", got)
	}
	dom.QueryAll("#tab-note")[0].Change("kept note")
	tabs[1].KeyDown("ArrowRight")
	dom.Flush()
	if got, _ := tabs[0].Attr("tabindex"); got != "0" {
		t.Fatalf("RTL previous tab stop = %q, want 0", got)
	}
	tabs[0].KeyDown("Enter")
	tabs[0].KeyDown("ArrowLeft")
	dom.Flush()
	if got, _ := tabs[1].Attr("tabindex"); got != "0" {
		t.Fatalf("RTL next tab stop after switching back = %q, want 0", got)
	}
	tabs[1].KeyDown("Enter")
	dom.Flush()
	if got := note.Peek(); got != "kept note" {
		t.Errorf("note after switching away and back = %q, want kept note", got)
	}
}

func TestTabsSlideOptionAndProblems(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Tabs(ctx, TabsOpts{
			Slide: true,
			Tabs: []Tab{
				{ID: "one", Label: kit.Lit("One"), Body: func(context.Context) h.Node { return h.P(h.T("1")) }},
				{ID: "two", Label: kit.Lit("Two"), Body: func(context.Context) h.Node { return h.P(h.T("2")) }},
			},
		})
	})
	if got, _ := dom.QueryAll(`[role="tablist"]`)[0].Attr("data-slide"); got != "true" {
		t.Errorf("tablist data-slide = %q, want true", got)
	}
	if marks := dom.QueryAll(`[data-tab-mark="true"]`); len(marks) != 1 {
		t.Errorf("got %d sliding marks, want 1", len(marks))
	}
	bad := TabsOpts{
		Slide:    true,
		Variant:  TabPill,
		Vertical: true,
		Tabs:     []Tab{{ID: "one", Label: kit.Lit("One"), Body: func(context.Context) h.Node { return h.T("1") }}},
	}
	if got := bad.problems(); len(got) == 0 {
		t.Errorf("expected warning for Slide on vertical TabPill")
	}
}
