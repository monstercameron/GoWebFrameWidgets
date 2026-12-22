//go:build !js || !wasm

package widgets

import (
	"context"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func TestNavBarCallbackCommandIsButtonAndRunsOnce(t *testing.T) {
	calls := 0
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return NavBar(ctx, NavBarOpts{Brand: kit.Lit("App"), Links: []NavLink{{ID: "refresh", Label: kit.Lit("Refresh"), OnClick: func() { calls++ }}}})
	})
	button := dom.QueryAll("nav button")
	if len(button) != 1 {
		t.Fatalf("got %d command buttons, want 1", len(button))
	}
	if typ, _ := button[0].Attr("type"); typ != "button" {
		t.Fatalf("command type = %q, want button", typ)
	}
	if gap, _ := dom.QueryAll("nav")[0].Attr("data-link-gap"); gap != "default" {
		t.Fatalf("default link gap = %q, want default", gap)
	}
	button[0].Click()
	if calls != 1 {
		t.Fatalf("got %d command activations, want 1", calls)
	}
}

func TestNavBarDisclosureEscapeRestoresMenuFocus(t *testing.T) {
	open := rx.New(false)
	gap := GapMD
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return NavBar(ctx, NavBarOpts{Common: kit.Common{ID: "bar"}, Brand: kit.Lit("App"), NarrowMode: NarrowDisclosure, MenuOpen: open, LinkGap: &gap,
			Links: []NavLink{{ID: "one", Label: kit.Lit("One"), Href: "/one"}, {ID: "two", Label: kit.Lit("Two"), Href: "/two"}}})
	})
	if got, _ := dom.QueryAll("nav")[0].Attr("data-link-gap"); got != "" {
		t.Fatalf("explicit medium link gap = %q, want empty enum value", got)
	}
	trigger := dom.QueryAll("#bar-menu")[0]
	trigger.Click()
	dom.Flush()
	if open.Peek() != true {
		t.Fatal("menu did not open")
	}
	dom.QueryAll("nav")[0].KeyDown("Escape")
	dom.Flush()
	if open.Peek() || dom.FocusedID() != "bar-menu" {
		t.Fatalf("after Escape open=%t focus=%q, want closed and bar-menu", open.Peek(), dom.FocusedID())
	}
}

func TestNavBarBrandLinkNamedByItsVisibleText(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return NavBar(ctx, NavBarOpts{Common: kit.Common{AriaLabel: kit.Lit("Site")}, Brand: kit.Lit("Earl Cameron"), NoMark: true})
	})
	if _, ok := dom.QueryAll("header a")[0].Attr("aria-label"); ok {
		t.Error("the brand link has an aria-label, so its visible name is replaced")
	}
	if got, _ := dom.QueryAll("nav")[0].Attr("aria-label"); got != "Site" {
		t.Errorf("navigation name = %q, want the Common AriaLabel", got)
	}

	named := testkit.Mount(t, func(ctx context.Context) h.Node {
		return NavBar(ctx, NavBarOpts{Brand: kit.Lit("Earl Cameron"), BrandLabel: kit.Lit("Earl Cameron home"), NoMark: true})
	})
	if got, _ := named.QueryAll("header a")[0].Attr("aria-label"); got != "Earl Cameron home" {
		t.Errorf("brand label = %q, want the BrandLabel", got)
	}

	mark := testkit.Mount(t, func(ctx context.Context) h.Node {
		return NavBar(ctx, NavBarOpts{})
	})
	if got, _ := mark.QueryAll("header a")[0].Attr("aria-label"); got != "Home" {
		t.Errorf("mark-only brand label = %q, want Home", got)
	}
}

func TestNavLinkExternalShowsMarkAndSpokenHint(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return NavBar(ctx, NavBarOpts{Brand: kit.Lit("App"), Links: []NavLink{
			{Label: kit.Lit("Docs"), Href: "https://example.com/docs", External: true},
			{Label: kit.Lit("Quiet"), Href: "https://example.com/quiet", External: true, NoMark: true},
		}})
	})
	docs := dom.QueryAll("nav a[href='https://example.com/docs']")[0].Text()
	if !strings.Contains(docs, "\u2197") || !strings.Contains(docs, "(opens in a new tab)") {
		t.Errorf("external link text = %q, want the drawn mark and the spoken hint", docs)
	}
	quiet := dom.QueryAll("nav a[href='https://example.com/quiet']")[0].Text()
	if strings.Contains(quiet, "\u2197") || !strings.Contains(quiet, "(opens in a new tab)") {
		t.Errorf("NoMark link text = %q, want the spoken hint without the drawn mark", quiet)
	}
}

func TestNavBarDisclosureEscapeFromMenuButton(t *testing.T) {
	open := rx.New(false)
	var parentSaw []string
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return h.Div(h.OnKeyDown(func(e h.Event) { parentSaw = append(parentSaw, e.Key()) }),
			NavBar(ctx, NavBarOpts{Common: kit.Common{ID: "bar"}, Brand: kit.Lit("App"), NarrowMode: NarrowDisclosure, MenuOpen: open,
				Links: []NavLink{{ID: "one", Label: kit.Lit("One"), Href: "/one"}}}))
	})
	menu := dom.QueryAll("#bar-menu")[0]
	menu.KeyDown("Escape")
	dom.Flush()
	if len(parentSaw) != 1 {
		t.Fatalf("Escape with the menu closed reached the parent %d times, want once", len(parentSaw))
	}
	menu.Click()
	dom.Flush()
	menu.KeyDown("Escape")
	dom.Flush()
	if open.Peek() || dom.FocusedID() != "bar-menu" {
		t.Fatalf("after Escape on the button open=%t focus=%q, want closed and bar-menu", open.Peek(), dom.FocusedID())
	}
	if len(parentSaw) != 1 {
		t.Fatalf("Escape that closed the menu reached the parent %d times, want it stopped", len(parentSaw)-1)
	}
}

func TestNavLinkRendersIDAttrsAndShow(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return NavBar(ctx, NavBarOpts{Brand: kit.Lit("App"), Links: []NavLink{
			{ID: "language", Label: kit.Lit("Español"), Href: "/es", Attrs: []h.Item{h.Attr("lang", "es"), h.Attr("hreflang", "es")}, Show: NavShowNarrow},
			{Label: kit.Lit("Home"), Href: "/", Show: NavShowWide},
		}})
	})
	link := dom.QueryAll("#language")
	if len(link) != 1 {
		t.Fatalf("got %d elements with the link ID, want 1", len(link))
	}
	if got, _ := link[0].Attr("lang"); got != "es" {
		t.Errorf("lang = %q, want es", got)
	}
	if got, _ := link[0].Attr("data-show"); got != "narrow" {
		t.Errorf("data-show = %q, want narrow", got)
	}
	if _, ok := dom.QueryAll("nav a[href='/']")[0].Attr("data-show"); !ok {
		t.Error("a wide-only link has no data-show")
	}
	if _, ok := dom.QueryAll("nav a[href='/']")[0].Attr("id"); ok {
		t.Error("a link without an ID rendered an id attribute")
	}
}

func TestNavBarUnsetLinkIDsAreNotReportedAsDuplicates(t *testing.T) {
	o := NavBarOpts{Brand: kit.Lit("App"), Links: []NavLink{{Label: kit.Lit("A"), Href: "/a"}, {Label: kit.Lit("B"), Href: "/b"}}}
	if got := o.problems(); len(got) != 0 {
		t.Errorf("links without IDs reported %q, want no problems", got)
	}
}

func TestNavBarBrandTokensAndNarrowSize(t *testing.T) {
	var base, narrow string
	for _, rule := range navBarBrand.Sheet().StyleEntries() {
		if strings.Contains(rule.CSS, "--fw-text-brand-narrow") {
			narrow = rule.CSS
		} else if strings.Contains(rule.CSS, "--fw-weight-brand") {
			base = rule.CSS
		}
	}
	if !strings.Contains(base, "font-size:var(--fw-text-brand)") || strings.Contains(base, "--fw-text-brand-narrow") {
		t.Errorf("brand base rule %q, want the wide size token only", base)
	}
	if !strings.Contains(narrow, "@media") || !strings.Contains(narrow, ds.Value("--fw-bp-split")) {
		t.Errorf("brand narrow rule %q, want it under the split media query", narrow)
	}
}

func TestNavBarCurrentMarkIsDrawnPerOption(t *testing.T) {
	for _, tt := range []struct {
		mark NavMark
		attr string
	}{{NavMarkBar, ""}, {NavMarkUnderline, "underline"}, {NavMarkNone, "none"}} {
		dom := testkit.Mount(t, func(ctx context.Context) h.Node {
			return NavBar(ctx, NavBarOpts{Brand: kit.Lit("App"), CurrentMark: tt.mark, Links: []NavLink{{ID: "one", Label: kit.Lit("One"), Href: "/one", Current: rx.Const(true)}}})
		})
		got, ok := dom.QueryAll("#one")[0].Attr("data-mark")
		if tt.attr == "" && ok || tt.attr != "" && got != tt.attr {
			t.Errorf("mark %q: data-mark = %q (present %t), want %q", tt.mark, got, ok, tt.attr)
		}
	}
	var css strings.Builder
	for _, rule := range navBarLink.Sheet().StyleEntries() {
		css.WriteString(rule.CSS)
	}
	style := strings.ReplaceAll(css.String(), " ", "")
	for _, want := range []string{`[data-mark="underline"]`, "text-decoration:underline", "text-underline-offset:var(--fw-size-underline-offset)", `[data-mark="none"]`, "font-weight:var(--fw-weight-bold)"} {
		if !strings.Contains(style, want) {
			t.Errorf("link styles lack %q", want)
		}
	}
}

func TestNavRailCollapseFallbackAndCallback(t *testing.T) {
	collapsed := rx.New(false)
	changes := 0
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return NavRail(ctx, NavRailOpts{Common: kit.Common{ID: "rail-test"}, Collapsible: true, Collapsed: collapsed,
			OnCollapseChange: func(bool) { changes++ }, Groups: []NavGroup{{Label: kit.Lit("Pages"), Items: []NavItem{{ID: "docs", Label: kit.Lit("Documentation"), Badge: kit.Lit("12 pending"), Href: "/docs"}, {ID: "disabled", Label: kit.Lit("Disabled"), Disabled: true}}}}})
	})
	fallback := dom.QueryAll(`#rail-test [data-label-mode]`)[0]
	if got, _ := fallback.Attr("data-collapsed"); got != "false" {
		t.Fatalf("expanded fallback state = %q, want false", got)
	}
	collapsed.Set(true)
	dom.Flush()
	if changes != 0 {
		t.Fatalf("external state change called callback %d times, want 0", changes)
	}
	if got := dom.QueryAll("#rail-test")[0].Text(); !strings.Contains(got, "Documentation") {
		t.Fatalf("collapsed item lost its accessible label: %q", got)
	}
	if got, _ := fallback.Attr("data-collapsed"); got != "true" {
		t.Fatalf("collapsed fallback state = %q, want true", got)
	}
	value := dom.QueryAll(`#rail-test [aria-disabled="true"]`)[0]
	value.Click()
	dom.Flush()
	if got := dom.QueryAll("#rail-test [aria-current='page']"); len(got) != 0 {
		t.Fatalf("disabled item changed selection: found %d current destinations", len(got))
	}
	dom.QueryAll("#rail-test button")[0].Click()
	dom.Flush()
	if collapsed.Peek() || changes != 1 {
		t.Fatalf("after user toggle collapsed=%t callbacks=%d, want false and 1", collapsed.Peek(), changes)
	}
}

func TestFooterCustomBodyPlainColumnsAndVerticalLinks(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Footer(ctx, FooterOpts{Variant: FooterPlain, ColumnGap: GapLG, Cells: []FooterCell{{Label: kit.Lit("Tools"), Body: func(context.Context) h.Node { return h.Button(h.Type("button"), h.T("Mode")) },
			LinkDirection: DirectionColumn, Links: []FooterLink{{Label: kit.Lit("Internal"), Href: "/internal"}, {Label: kit.Lit("External"), Href: "https://example.com", External: true, NoMark: true}}}}})
	})
	if len(dom.QueryAll(`footer [data-variant="plain"]`)) != 2 || !strings.Contains(dom.Text(), "Mode") {
		t.Fatalf("plain footer variants=%d text=%q; want grid and cell variants plus custom body", len(dom.QueryAll(`footer [data-variant="plain"]`)), dom.Text())
	}
	links := dom.QueryAll("a[href='https://example.com']")
	if len(links) == 0 {
		t.Fatal("external footer destination is missing")
	}
	external := links[0]
	if target, _ := external.Attr("target"); target != "_blank" {
		t.Fatalf("external target = %q, want _blank", target)
	}
	if rel, _ := external.Attr("rel"); !strings.Contains(rel, "noopener") || !strings.Contains(rel, "noreferrer") {
		t.Fatalf("external rel = %q, want noopener noreferrer", rel)
	}
}

func TestAppShellMainInsetsAndEmbeddedLandmark(t *testing.T) {
	padding := PaddingNone
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return AppShell(ctx, AppShellOpts{Common: kit.Common{ID: "shell-test"}, Embedded: true, Fit: FitWide, MainPadding: &padding, MainGutter: GutterCompact,
			Main: func(context.Context) h.Node { return h.P(h.T("Content")) }})
	})
	wide := dom.QueryAll(`#shell-test-main [data-fit="wide"]`)
	if len(dom.QueryAll("main")) != 0 || len(wide) != 2 {
		t.Fatalf("embedded main count=%d wide container nodes=%d, want 0 and the Container outer and inner nodes", len(dom.QueryAll("main")), len(wide))
	}
	if got, _ := dom.QueryAll("#shell-test-main")[0].Attr("data-main-padding"); got != "none" {
		t.Fatalf("main padding = %q, want none", got)
	}
}

func TestAppShellDrawerRestoresTriggerFocusAndUsesUniqueRailIDs(t *testing.T) {
	open := rx.New(false)
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return h.Div(h.ID("modal-root"), AppShell(ctx, AppShellOpts{Common: kit.Common{ID: "drawer-shell"}, NarrowSide: NarrowSideDrawer, SideOpen: open, SideLabel: kit.Lit("Sections"),
			Header: func(context.Context) h.Node { return h.H2(h.T("Page")) },
			Side: func(ctx context.Context) h.Node {
				return NavRail(ctx, NavRailOpts{Groups: []NavGroup{{Items: []NavItem{{ID: "overview", Label: kit.Lit("Overview"), Href: "/"}}}}})
			}, Main: func(context.Context) h.Node { return h.P(h.T("Content")) }}))
	})
	trigger := dom.QueryAll("#drawer-shell-side-trigger")[0]
	testkit.NewUser(dom.Env()).Click(trigger)
	dom.Flush()
	if !open.Peek() {
		t.Fatal("drawer trigger did not open the drawer")
	}
	navs := dom.QueryAll("nav")
	if len(navs) != 2 {
		t.Fatalf("mounted %d side nav regions, want desktop and drawer copies", len(navs))
	}
	desktopID, _ := navs[0].Attr("id")
	drawerID, _ := navs[1].Attr("id")
	if desktopID == "" || drawerID == "" || desktopID == drawerID {
		t.Fatalf("desktop and drawer IDs are %q and %q, want unique generated IDs", desktopID, drawerID)
	}
	panel := dom.QueryAll(`[role="dialog"]`)[0]
	controlled, _ := trigger.Attr("aria-controls")
	actual, _ := panel.Attr("id")
	if controlled == "" || controlled != actual {
		t.Fatalf("trigger controls %q, want dialog %q", controlled, actual)
	}
	panel.KeyDown("Escape")
	dom.Flush()
	triggerID, _ := trigger.Attr("id")
	if open.Peek() || dom.FocusedID() != triggerID {
		t.Fatalf("after Escape open=%t focus=%q, want closed and trigger %q", open.Peek(), dom.FocusedID(), triggerID)
	}
}

// The links have a content basis and wrap inside themselves, so they move to a
// row of their own when they do not fit beside the brand; a fixed zero basis
// drew them over it. Under the split they keep their scrolling row.
func TestNavBarLinksWrapRatherThanOverlapTheBrand(t *testing.T) {
	var base, narrow string
	for _, rule := range navBarLinks.Sheet().StyleEntries() {
		if strings.Contains(rule.CSS, "flex-wrap") && !strings.Contains(rule.CSS, "@media") {
			base = rule.CSS
		}
		if strings.Contains(rule.CSS, "@media") && strings.Contains(rule.CSS, "overflow-x:auto") {
			narrow = rule.CSS
		}
	}
	if !strings.Contains(base, "flex:1 1 auto") || !strings.Contains(base, "flex-wrap:wrap") {
		t.Errorf("links rule %q, want a content basis and flex-wrap: wrap", base)
	}
	if !strings.Contains(narrow, "flex-wrap:nowrap") {
		t.Errorf("narrow links rule %q, want the scrolling row to stay nowrap", narrow)
	}
}

// A drawn icon takes the place of the glyph and of the iconless fallback, and
// stays out of the item's name.
func TestNavRailItemDrawsItsOwnIcon(t *testing.T) {
	collapsed := rx.New(true)
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return NavRail(ctx, NavRailOpts{Collapsible: true, Collapsed: collapsed, Groups: []NavGroup{{Items: []NavItem{
			{ID: "bills", Label: kit.Lit("Bills"), Icon: "B", Href: "/bills",
				Leading: func(context.Context) h.Node { return h.Span(h.ID("drawn"), h.T("svg")) }},
			{ID: "budgets", Label: kit.Lit("Budgets"), Icon: "G"},
		}}}})
	})
	if got := dom.QueryAll(`li [aria-hidden="true"] #drawn`); len(got) != 1 {
		t.Fatalf("got %d drawn icons hidden from assistive tech, want 1", len(got))
	}
	rows := dom.QueryAll("li")
	if got := rows[0].Text(); got != "svgBills" {
		t.Errorf("first item reads %q, want the drawn icon and the label with no glyph or fallback", got)
	}
	if got := rows[1].Text(); got != "GBudgets" {
		t.Errorf("second item reads %q, want its glyph and label", got)
	}
}
