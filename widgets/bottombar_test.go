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
