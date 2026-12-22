//go:build !js || !wasm

package widgets

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/app"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/router"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func TestBottomBarProblems(t *testing.T) {
	item := BottomBarItem{ID: "home", Label: kit.Lit("Home"), Icon: "H", Href: "/"}
	tests := []struct {
		name string
		opts BottomBarOpts
		want []string // substrings, one per expected problem
	}{
		{"a complete bar has no problems", BottomBarOpts{Label: kit.Lit("Main"), Items: []BottomBarItem{item}}, nil},
		{"five items are fine", BottomBarOpts{Label: kit.Lit("Main"), Items: []BottomBarItem{item, item, item, item, item}}, nil},
		{"six items are too many", BottomBarOpts{Label: kit.Lit("Main"), Items: []BottomBarItem{item, item, item, item, item, item}}, []string{"up to five"}},
		{"an item needs a label", BottomBarOpts{Label: kit.Lit("Main"), Items: []BottomBarItem{{ID: "x", Icon: "X", Href: "/x"}}}, []string{`"x" has no Label`}},
		{"an item needs an icon", BottomBarOpts{Label: kit.Lit("Main"), Items: []BottomBarItem{{ID: "x", Label: kit.Lit("X"), Href: "/x"}}}, []string{`"x" has no Icon or Leading`}},
		{"a drawn icon will do", BottomBarOpts{Label: kit.Lit("Main"), Items: []BottomBarItem{{ID: "x", Label: kit.Lit("X"), Href: "/x", Leading: func(context.Context) h.Node { return h.T("svg") }}}}, nil},
		{"an item needs an action", BottomBarOpts{Label: kit.Lit("Main"), Items: []BottomBarItem{{ID: "x", Label: kit.Lit("X"), Icon: "X"}}}, []string{"neither Href nor OnClick"}},
		{"a command is a link", BottomBarOpts{Items: []BottomBarItem{{ID: "add", Label: kit.Lit("Add"), Icon: "+", Href: "/x?open=new", Command: true}}}, nil},
		{"a button needs no Command", BottomBarOpts{Items: []BottomBarItem{{ID: "add", Label: kit.Lit("Add"), Icon: "+", OnClick: func() {}, Command: true}}}, []string{"Command without Href"}},
		{"the landmark has a default name", BottomBarOpts{Items: []BottomBarItem{item}}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.opts.problems()
			if len(tt.want) == 0 && len(got) != 0 {
				t.Fatalf("got problems %q, want none", got)
			}
			for _, w := range tt.want {
				if !slices.ContainsFunc(got, func(p string) bool { return strings.Contains(p, w) }) {
					t.Errorf("got problems %q, want one containing %q", got, w)
				}
			}
		})
	}
}

func TestBottomBarRendersLinksAndButtons(t *testing.T) {
	open := rx.New(false)
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return BottomBar(ctx, BottomBarOpts{Common: kit.Common{ID: "bar"}, Label: kit.Lit("Main"), Items: []BottomBarItem{
			{ID: "home", Label: kit.Lit("Home"), Icon: "H", Href: "/", Badge: kit.Lit("3")},
			{ID: "more", Label: kit.Lit("More"), Icon: "M", Open: open.Get, OnClick: func() {}},
		}})
	})
	html := dom.HTML()
	for _, want := range []string{
		`<nav`, `aria-label="Main"`, `data-bottom-bar="true"`,
		`href="/"`, `>Home<`, `>3<`,
		`type="button"`, `>More<`, `aria-expanded="false"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("got %q, want it to contain %q", html, want)
		}
	}
}

func TestBottomBarNamesItselfWhenUnlabelled(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return BottomBar(ctx, BottomBarOpts{Items: []BottomBarItem{{ID: "home", Label: kit.Lit("Home"), Icon: "H", Href: "/"}}})
	})
	if html := dom.HTML(); !strings.Contains(html, `aria-label="Bottom navigation"`) {
		t.Errorf("got %q, want the landmark named Bottom navigation", html)
	}
}

func TestBottomBarEmbeddedPublishesNoSpace(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return BottomBar(ctx, BottomBarOpts{Embedded: true, Items: []BottomBarItem{{ID: "home", Label: kit.Lit("Home"), Icon: "H", Href: "/"}}})
	})
	if html := dom.HTML(); !strings.Contains(html, `data-embedded="true"`) || strings.Contains(html, "data-bottom-bar") {
		t.Errorf("got %q, want data-embedded and not data-bottom-bar, which makes the page leave space", html)
	}
}

func TestAppShellBottomBarSlot(t *testing.T) {
	bar := func(ctx context.Context) h.Node {
		return BottomBar(ctx, BottomBarOpts{Label: kit.Lit("Main"), Items: []BottomBarItem{{ID: "home", Label: kit.Lit("Home"), Icon: "H", Href: "/"}}})
	}
	shell := func(o AppShellOpts) string {
		o.Main = func(context.Context) h.Node { return h.T("Body") }
		return testkit.Mount(t, func(ctx context.Context) h.Node { return AppShell(ctx, o) }).HTML()
	}
	with := shell(AppShellOpts{Common: kit.Common{ID: "page"}, BottomBar: bar})
	for _, want := range []string{`data-bottom-bar="true"`, `data-has-bottom-bar="true"`} {
		if !strings.Contains(with, want) {
			t.Errorf("got %q with a BottomBar, want %q", with, want)
		}
	}
	without := shell(AppShellOpts{Common: kit.Common{ID: "page"}})
	if strings.Contains(without, "bottom-bar") {
		t.Errorf("got %q without a BottomBar, want no bottom bar markup", without)
	}
}

func TestBottomBarItemDrawsItsOwnIcon(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return BottomBar(ctx, BottomBarOpts{Items: []BottomBarItem{{ID: "bills", Label: kit.Lit("Bills"), Icon: "B", Href: "/bills", Badge: kit.Lit("3"),
			Leading: func(context.Context) h.Node { return h.Span(h.ID("drawn"), h.T("svg")) }}}})
	})
	if got := dom.QueryAll(`li [aria-hidden="true"] #drawn`); len(got) != 1 {
		t.Fatalf("got %d drawn icons hidden from assistive tech, want 1", len(got))
	}
	if got := dom.QueryAll("li")[0].Text(); got != "svg3Bills" {
		t.Errorf("item reads %q, want the drawn icon, badge and label with no glyph", got)
	}
}

// marked gives the labels of the links of a bar that the server marks as the
// current page at an address.
func marked(t *testing.T, at string, items ...BottomBarItem) []string {
	t.Helper()
	path, _, _ := strings.Cut(at, "?")
	mux := router.New()
	mux.Handle(path, func(ctx context.Context, _ *router.Context) h.Node {
		return BottomBar(ctx, BottomBarOpts{Items: items})
	})
	var out []string
	for _, link := range strings.Split(testkit.RenderSSR(t, app.New(mux), at).HTML, "<a ")[1:] {
		tag, _, _ := strings.Cut(link, ">")
		if strings.Contains(tag, `aria-current="page"`) {
			_, label, _ := strings.Cut(link, `data-label="`)
			label, _, _ = strings.Cut(label, `"`)
			out = append(out, label)
		}
	}
	return out
}

func TestBottomBarMarksOneItemAtMost(t *testing.T) {
	link := func(label, href string) BottomBarItem {
		return BottomBarItem{ID: label, Label: kit.Lit(label), Icon: "*", Href: href}
	}
	command := func(label, href string) BottomBarItem {
		it := link(label, href)
		it.Command = true
		return it
	}
	home, list := link("Home", "/"), link("List", "/list")
	tests := []struct {
		name, at string
		items    []BottomBarItem
		want     []string
	}{
		{"home only on the home page", "/", []BottomBarItem{home, list}, []string{"Home"}},
		{"a page below a section", "/list/7", []BottomBarItem{home, list}, []string{"List"}},
		{"no section holds the page", "/other", []BottomBarItem{home, list}, nil},
		{"a longer name is another section", "/listing", []BottomBarItem{home, list}, nil},
		{"a command on its page", "/list", []BottomBarItem{command("Add", "/list?open=new"), list}, []string{"List"}},
		{"a command at its address", "/list?open=new", []BottomBarItem{command("Add", "/list?open=new"), list}, []string{"List"}},
		{"a command alone", "/list?open=new", []BottomBarItem{home, command("Add", "/list?open=new")}, nil},
		{"a command on the home page's path", "/list", []BottomBarItem{command("Add", "/?open=new"), list}, []string{"List"}},
		{"home with a query is not every page", "/other", []BottomBarItem{link("Home", "/?tab=1")}, nil},
		{"the nearest of nested sections", "/list/old/7", []BottomBarItem{list, link("Old", "/list/old/")}, []string{"Old"}},
		{"the outer of nested sections", "/list/7", []BottomBarItem{link("Old", "/list/old"), list}, []string{"List"}},
		{"views told apart by their query", "/list?sort=a&view=b", []BottomBarItem{link("A", "/list?view=a"), link("B", "/list?view=b")}, []string{"B"}},
		{"no view fits, so the first", "/list", []BottomBarItem{link("A", "/list?view=a"), link("B", "/list?view=b")}, []string{"A"}},
		{"one link with another query", "/list?view=b", []BottomBarItem{home, link("A", "/list?view=a")}, []string{"A"}},
		{"a query with an address in it", "/list", []BottomBarItem{link("A", "/list?from=https://example.com")}, []string{"A"}},
		{"the same address twice", "/list", []BottomBarItem{list, link("Again", "/list")}, []string{"List"}},
		{"a section of the page and another site", "/", []BottomBarItem{link("Part", "#part"), link("Far", "//example.com"), link("Site", "https://example.com/")}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := marked(t, tt.at, tt.items...); !slices.Equal(got, tt.want) {
				t.Errorf("at %s got %q marked, want %q", tt.at, got, tt.want)
			}
		})
	}
}
