//go:build !js || !wasm

package widgets

import (
	"context"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/router"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func never(a, b []NavGroup) bool { return false }

func railItems(ids ...string) []NavItem {
	out := make([]NavItem, len(ids))
	for i, id := range ids {
		out[i] = NavItem{ID: id, Label: kit.Lit("Item " + id), Icon: "*"}
	}
	return out
}

func mountRail(t *testing.T, o NavRailOpts, groups ...NavGroup) (*testkit.TestDOM, *rx.Signal[[]NavGroup]) {
	t.Helper()
	data := rx.NewEqual(groups, never)
	o.ID, o.GroupsFn = "rail", data.Get
	return testkit.Mount(t, func(ctx context.Context) h.Node { return NavRail(ctx, o) }), data
}

func railText(dom *testkit.TestDOM, selector string) string {
	var out []string
	for _, el := range dom.QueryAll(selector) {
		out = append(out, el.Text())
	}
	return strings.Join(out, "|")
}

func TestNavRailFollowsItsGroups(t *testing.T) {
	main := NavGroup{ID: "main", Label: kit.Lit("Main"), Items: railItems("a", "b")}
	for _, tt := range []struct {
		name   string
		groups []NavGroup
		items  string
		heads  string
	}{
		{"an item is added", []NavGroup{{ID: "main", Label: kit.Lit("Main"), Items: railItems("a", "x", "b")}}, "*Item a|*Item x|*Item b", "Main"},
		{"items are reordered", []NavGroup{{ID: "main", Label: kit.Lit("Main"), Items: railItems("b", "a")}}, "*Item b|*Item a", "Main"},
		{"a group is renamed", []NavGroup{{ID: "main", Label: kit.Lit("Other"), Items: railItems("a", "b")}}, "*Item a|*Item b", "Other"},
		{"a group loses its name", []NavGroup{{ID: "main", Items: railItems("a", "b")}}, "*Item a|*Item b", ""},
		{"a group comes first", []NavGroup{{ID: "own", Label: kit.Lit("Own"), Items: railItems("p")}, main}, "*Item p|*Item a|*Item b", "Own|Main"},
		{"an empty group is not drawn", []NavGroup{{ID: "own", Label: kit.Lit("Own")}, main}, "*Item a|*Item b", "Main"},
		{"nothing is left", nil, "", ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dom, data := mountRail(t, NavRailOpts{}, main)
			data.Set(tt.groups)
			dom.Flush()
			if got := railText(dom, "#rail li"); got != tt.items {
				t.Errorf("items = %q, want %q", got, tt.items)
			}
			if got := railText(dom, "#rail p"); got != tt.heads {
				t.Errorf("headings = %q, want %q", got, tt.heads)
			}
			for _, ul := range dom.QueryAll("#rail ul") {
				if by, ok := ul.Attr("aria-labelledby"); ok && len(dom.QueryAll("#"+by)) != 1 {
					t.Errorf("a list is labelled by %q, which is not on the page once", by)
				}
			}
		})
	}
}

func TestNavRailDrawsNoEmptyGroupBeforeTheDataArrives(t *testing.T) {
	dom, data := mountRail(t, NavRailOpts{}, NavGroup{ID: "own", Label: kit.Lit("Own")})
	if n := len(dom.QueryAll("#rail ul")); n != 0 {
		t.Fatalf("got %d lists for a group without items, want none", n)
	}
	data.Set([]NavGroup{{ID: "own", Label: kit.Lit("Own"), Items: railItems("a")}})
	dom.Flush()
	if got := railText(dom, "#rail li"); got != "*Item a" {
		t.Errorf("items = %q, want the item that arrived", got)
	}
}

// An item with a new value under the same ID shows it, and its handlers are the new ones.
func TestNavRailChangedItemShowsItsNewContent(t *testing.T) {
	var ran []string
	run := func(s string) func() { return func() { ran = append(ran, s) } }
	drawn := func(s string) func(context.Context) h.Node {
		return func(context.Context) h.Node { return h.T(s) }
	}
	base := NavItem{ID: "a", Label: kit.Lit("A"), Icon: "*", OnClick: run("old")}
	for _, tt := range []struct {
		name   string
		change func(*NavItem)
		text   string
		link   string // the element and its address
	}{
		{"label", func(it *NavItem) { it.Label = kit.Lit("New") }, "*New", "button"},
		{"icon", func(it *NavItem) { it.Icon = "+" }, "+A", "button"},
		{"icon removed", func(it *NavItem) { it.Icon = "" }, "AA", "button"},
		{"leading", func(it *NavItem) { it.Leading = drawn("svg") }, "svgA", "button"},
		{"badge", func(it *NavItem) { it.Badge = kit.Lit("3") }, "*A3", "button"},
		{"href", func(it *NavItem) { it.Href = "https://example.com/" }, "*A", "https://example.com/"},
		{"disabled", func(it *NavItem) { it.Disabled = true }, "*A", ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			ran = nil
			dom, data := mountRail(t, NavRailOpts{}, NavGroup{Items: []NavItem{base}})
			for _, back := range []bool{false, true} {
				it, text, link := base, "*A", "button"
				if !back {
					it, text, link = base, tt.text, tt.link
					it.OnClick = run("new")
					tt.change(&it)
				}
				data.Set([]NavGroup{{Items: []NavItem{it}}})
				dom.Flush()
				if got := railText(dom, "#rail li"); got != text {
					t.Errorf("back=%t: item reads %q, want %q", back, got, text)
				}
				buttons, links := dom.QueryAll("#rail li button"), dom.QueryAll("#rail li a")
				switch {
				case link == "button" && len(buttons) != 1, link != "button" && len(buttons) != 0, (link != "button" && link != "") != (len(links) == 1):
					t.Errorf("back=%t: got %d buttons and %d links, want %q", back, len(buttons), len(links), link)
				case len(links) == 1:
					if got, _ := links[0].Attr("href"); got != link {
						t.Errorf("href = %q, want %q", got, link)
					}
				case len(buttons) == 1:
					buttons[0].Click()
				}
			}
			if last := len(ran) - 1; last < 0 || ran[last] != "old" || (tt.link == "button" && (len(ran) != 2 || ran[0] != "new")) {
				t.Errorf("handlers run = %q, want the one of the item as it is", ran)
			}
		})
	}
}

func TestNavRailFnMarksAndReportsTheCurrentItem(t *testing.T) {
	var picked []string
	dom, data := mountRail(t, NavRailOpts{OnSelect: func(id string) { picked = append(picked, id) }}, NavGroup{Items: railItems("a", "b")})
	dom.QueryAll("#rail li button")[1].Click()
	data.Set([]NavGroup{{Items: railItems("b", "a")}})
	dom.Flush()
	if got := railText(dom, "#rail [aria-current='page']"); got != "*Item b" {
		t.Errorf("current item = %q, want Item b after the order changed", got)
	}
	if len(picked) != 1 || picked[0] != "b" {
		t.Errorf("OnSelect got %q, want [b]", picked)
	}
}

func TestNavRailHeir(t *testing.T) {
	set := func(ids ...string) map[string]bool {
		m := map[string]bool{}
		for _, id := range ids {
			m[id] = true
		}
		return m
	}
	before := []string{"a", "b", "c", "d"}
	for _, tt := range []struct {
		name, held string
		enabled    map[string]bool
		want       string
	}{
		{"it is still there", "b", set("d", "b", "a"), "b"},
		{"the next one", "b", set("a", "c", "d"), "c"},
		{"the next one that is left", "b", set("a", "d"), "d"},
		{"the last one goes back", "d", set("a", "b", "c"), "c"},
		{"new items do not count", "b", set("x"), ""},
		{"nothing is left", "b", nil, ""},
	} {
		if got := railHeir(before, tt.held, tt.enabled); got != tt.want {
			t.Errorf("%s: got %q, want %q", tt.name, got, tt.want)
		}
	}
}

func TestNavRailFnProblems(t *testing.T) {
	fn := func(groups ...NavGroup) rx.Getter[[]NavGroup] { return rx.Const(groups) }
	for _, tt := range []struct {
		name string
		opts NavRailOpts
		want string
	}{
		{"no groups yet", NavRailOpts{GroupsFn: fn()}, ""},
		{"groups with and without an ID", NavRailOpts{GroupsFn: fn(NavGroup{Items: railItems("a")}, NavGroup{Items: railItems("b")}, NavGroup{ID: "x"})}, ""},
		{"both sources", NavRailOpts{GroupsFn: fn(), Groups: []NavGroup{{}}}, "Groups is ignored while GroupsFn is set"},
		{"an item ID twice", NavRailOpts{GroupsFn: fn(NavGroup{Items: railItems("a")}, NavGroup{Items: railItems("a")})}, "every NavItem needs its own ID"},
		{"a group ID twice", NavRailOpts{GroupsFn: fn(NavGroup{ID: "x"}, NavGroup{ID: "x"})}, "every NavGroup needs its own ID"},
		{"no label", NavRailOpts{GroupsFn: fn(NavGroup{Items: []NavItem{{ID: "a"}}})}, "GroupsFn[0].Items[0] has no Label"},
	} {
		if got := strings.Join(tt.opts.problems(), "; "); got != tt.want {
			t.Errorf("%s: got %q, want %q", tt.name, got, tt.want)
		}
	}
}

// Data with the same ID twice, or with none, is drawn, and the mistake is
// reported also when it arrives after the rail was drawn.
func TestNavRailFnSurvivesRepeatedIDs(t *testing.T) {
	var warnings []string
	defer ds.SetWarnSink(func(s string) { warnings = append(warnings, s) })()
	dom, data := mountRail(t, NavRailOpts{}, NavGroup{Items: railItems("a")})
	data.Set([]NavGroup{{ID: "g", Items: railItems("a", "a", "")}, {ID: "g", Items: railItems("b")}})
	dom.Flush()
	if got := railText(dom, "#rail li"); got != "*Item a|*Item a|*Item |*Item b" {
		t.Errorf("items = %q, want all of them", got)
	}
	if got := strings.Join(warnings, "\n"); ds.Dev && (!strings.Contains(got, "every NavItem needs its own ID") || !strings.Contains(got, "every NavGroup needs its own ID")) {
		t.Errorf("warnings = %q, want the repeated IDs named", got)
	}
}

func TestNavRailFnHydrates(t *testing.T) {
	mux := router.New()
	data := rx.NewEqual([]NavGroup{{ID: "own", Label: kit.Lit("Own")}, {ID: "main", Label: kit.Lit("Main"), Items: append(railItems("a"), NavItem{ID: "home", Label: kit.Lit("Home"), Href: "/", Badge: kit.Lit("2")})}}, never)
	mux.Handle("/", func(ctx context.Context, _ *router.Context) h.Node {
		return NavRail(ctx, NavRailOpts{Common: kit.Common{ID: "rail"}, GroupsFn: data.Get})
	})
	dom := testkit.RoundTripHydrate(t, widgetTestApp(mux), "/")
	if got := railText(dom, "#rail li"); got != "*Item a|HomeHome2" {
		t.Errorf("hydrated items = %q, want both, and no empty group", got)
	}
	if got := railText(dom, "#rail a[aria-current='page']"); got != "HomeHome2" {
		t.Errorf("current link = %q, want Home", got)
	}
}

func TestNavRailCommandIsNeverCurrent(t *testing.T) {
	for _, live := range []bool{false, true} {
		value, pressed := rx.New("a"), ""
		groups := []NavGroup{{ID: "g", Items: []NavItem{
			{ID: "a", Label: kit.Lit("A"), Icon: "*"},
			{ID: "new", Label: kit.Lit("New"), Icon: "+", Command: true},
		}}}
		o := NavRailOpts{Value: value, OnSelect: func(id string) { pressed = id }}
		if live {
			o.GroupsFn = rx.Const(groups)
		} else {
			o.Groups = groups
		}
		dom := testkit.Mount(t, func(ctx context.Context) h.Node { return NavRail(ctx, o) })
		testkit.NewUser(dom.Env()).Click(dom.QueryAll("li button")[1])
		dom.Flush()
		if pressed != "new" || value.Peek() != "a" {
			t.Errorf("live %t: after a command OnSelect got %q and Value is %q, want new and a", live, pressed, value.Peek())
		}
		value.Set("new")
		dom.Flush()
		if n := len(dom.QueryAll(`[aria-current="page"]`)); n != 0 {
			t.Errorf("live %t: got %d current entries with Value on a command, want none", live, n)
		}
	}
}

func TestNavRailCollapsibleGroupsAndAutoOpenCurrent(t *testing.T) {
	openA := rx.New(false)
	openB := rx.New(false)
	value := rx.New("b1")
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return NavRail(ctx, NavRailOpts{
			Common: kit.Common{ID: "rail"},
			Value:  value,
			Groups: []NavGroup{
				{ID: "ga", Label: kit.Lit("Group A"), Collapsible: true, Open: openA, Items: railItems("a1")},
				{ID: "gb", Label: kit.Lit("Group B"), Collapsible: true, Open: openB, Items: railItems("b1")},
			},
		})
	})
	heads := dom.QueryAll("#rail button[aria-expanded]")
	if len(heads) != 2 {
		t.Fatalf("got %d collapsible group heading buttons, want 2", len(heads))
	}
	if got, _ := heads[0].Attr("aria-expanded"); got != "false" {
		t.Errorf("Group A aria-expanded = %q, want false", got)
	}
	if got, _ := heads[1].Attr("aria-expanded"); got != "true" || !openB.Peek() {
		t.Errorf("Group B holding current item should auto-open; aria-expanded=%q open=%t", got, openB.Peek())
	}
	// Clicking Group A toggles it open.
	heads[0].Click()
	dom.Flush()
	if !openA.Peek() {
		t.Errorf("Group A did not open after click")
	}
	if got, _ := heads[0].Attr("aria-expanded"); got != "true" {
		t.Errorf("Group A aria-expanded after click = %q, want true", got)
	}
	// Collapse Group A, then set Value to its item: it should auto-open.
	heads[0].Click()
	dom.Flush()
	if openA.Peek() {
		t.Fatalf("Group A did not close after second click")
	}
	value.Set("a1")
	dom.Flush()
	if !openA.Peek() {
		t.Errorf("Group A did not auto-open when Value moved to its item")
	}
}

func TestNavRailCollapsibleGroupProblems(t *testing.T) {
	open := rx.New(true)
	o := NavRailOpts{Groups: []NavGroup{
		{ID: "g1", Label: kit.Lit("One"), Open: open, Items: railItems("a")},
		{ID: "g2", Collapsible: true, Items: railItems("b")},
	}}
	got := strings.Join(o.problems(), "; ")
	for _, want := range []string{"Groups[0].Open needs Collapsible", "Groups[1].Collapsible needs Label"} {
		if !strings.Contains(got, want) {
			t.Errorf("problems = %q, want %q", got, want)
		}
	}
}

func TestNavRailCollapsedIgnoresFolding(t *testing.T) {
	for _, live := range []bool{false, true} {
		name := "static"
		if live {
			name = "GroupsFn"
		}
		t.Run(name, func(t *testing.T) {
			collapsed := rx.New(true)
			open := rx.New(false)
			groups := []NavGroup{
				{ID: "ga", Label: kit.Lit("Folded"), Collapsible: true, Open: open, Items: railItems("a1", "a2")},
			}
			o := NavRailOpts{Common: kit.Common{ID: "rail"}, Collapsible: true, Collapsed: collapsed}
			if live {
				o.GroupsFn = rx.Const(groups)
			} else {
				o.Groups = groups
			}
			dom := testkit.Mount(t, func(ctx context.Context) h.Node { return NavRail(ctx, o) })
			head := dom.QueryAll("#rail button[aria-expanded]")
			if len(head) != 1 {
				t.Fatalf("got %d toggle buttons, want 1", len(head))
			}
			ul := dom.QueryAll("#rail ul")
			if len(ul) != 1 {
				t.Fatalf("got %d lists, want 1", len(ul))
			}
			if _, hidden := head[0].Attr("hidden"); !hidden {
				t.Errorf("toggle button should be hidden while rail is collapsed")
			}
			if _, hidden := ul[0].Attr("hidden"); hidden {
				t.Errorf("folded group list should be visible while rail is collapsed")
			}
			collapsed.Set(false)
			dom.Flush()
			if _, hidden := head[0].Attr("hidden"); hidden {
				t.Errorf("toggle button should be visible while rail is expanded")
			}
			if _, hidden := ul[0].Attr("hidden"); !hidden {
				t.Errorf("closed group list should be hidden again while rail is expanded")
			}
		})
	}
}
