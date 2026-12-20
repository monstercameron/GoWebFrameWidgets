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

func TestModeToggleCyclesAndFollowsTheSystem(t *testing.T) {
	var mode *ModeToggle
	testkit.Mount(t, func(ctx context.Context) h.Node {
		mode = NewModeToggle(ctx, ModeToggleOpts{})
		return mode.Node(ctx)
	})
	cur := func() string { return mode.Mode()(rx.Untracked()) }
	if got := cur(); got != "light" {
		t.Fatalf("got %q, want light until the visitor chooses", got)
	}
	for _, want := range []string{"dark", "contrast", "light"} {
		mode.Next()
		if got := cur(); got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
	mode.Set("contrast")
	mode.Set("nonsense")
	if got := cur(); got != "contrast" {
		t.Errorf("got %q, want an unknown mode to be ignored", got)
	}
	mode.Set("")
	if got := cur(); got != "light" {
		t.Errorf("got %q, want the system mode again after clearing", got)
	}
}

func TestListChoosesItems(t *testing.T) {
	for _, tt := range []struct {
		name  string
		mode  SelectMode
		click []int
		want  []string
	}{
		{"single replaces", SelectSingle, []int{0, 1}, []string{"b"}},
		{"single keeps", SelectSingle, []int{1, 1}, []string{"b"}},
		{"multiple adds", SelectMultiple, []int{0, 2}, []string{"a", "c"}},
		{"multiple toggles off", SelectMultiple, []int{0, 2, 0}, []string{"c"}},
		{"disabled is skipped", SelectMultiple, []int{3}, nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			picked := rx.NewEqual([]string(nil), slices.Equal[[]string])
			dom := testkit.Mount(t, func(ctx context.Context) h.Node {
				return List(ctx, ListOpts{Label: kit.Lit("Gauges"), Selection: tt.mode, Selected: picked, Items: []ListItem{
					{ID: "a", Label: kit.Lit("Alpha")}, {ID: "b", Label: kit.Lit("Bravo")}, {ID: "c", Label: kit.Lit("Charlie")}, {ID: "d", Label: kit.Lit("Delta"), Disabled: true}}})
			})
			options := dom.QueryAll(`[role="option"]`)
			if len(options) != 4 {
				t.Fatalf("got %d options, want 4", len(options))
			}
			for _, i := range tt.click {
				options[i].Click()
			}
			if got := picked.Peek(); !slices.Equal(got, tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestListTabStopIsOne(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return List(ctx, ListOpts{Label: kit.Lit("Gauges"), Selection: SelectSingle, Items: []ListItem{
			{ID: "a", Label: kit.Lit("Alpha"), Disabled: true}, {ID: "b", Label: kit.Lit("Bravo")}, {ID: "c", Label: kit.Lit("Charlie")}}})
	})
	stops := 0
	for _, el := range dom.QueryAll(`[role="option"]`) {
		if v, _ := el.Attr("tabindex"); v == "0" {
			stops++
		}
	}
	if stops != 1 {
		t.Errorf("got %d tab stops, want 1", stops)
	}
}

func TestCarouselMovesAndStopsAtTheEnds(t *testing.T) {
	at := rx.New(0)
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		slide := func(s string) Slide {
			return Slide{Label: kit.Lit(s), Body: func(context.Context) h.Node { return h.P(h.T("body " + s)) }}
		}
		return Carousel(ctx, CarouselOpts{Label: kit.Lit("Gauges"), Value: at, NoLoop: true, Slides: []Slide{slide("one"), slide("two")}})
	})
	if !strings.Contains(dom.Text(), "body one") || strings.Contains(dom.Text(), "body two") {
		t.Fatalf("got %q, want only the first slide", dom.Text())
	}
	buttons := dom.QueryAll("button")
	next := buttons[1]
	next.Click()
	if at.Peek() != 1 {
		t.Errorf("got slide %d, want 1", at.Peek())
	}
	next.Click()
	if at.Peek() != 1 {
		t.Errorf("got slide %d, want it to stop at the last", at.Peek())
	}
}

func TestDateRangeOrdersItsEnds(t *testing.T) {
	start, end := rx.New("2026-12-10"), rx.New("")
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return DateRangePicker(ctx, DateRangePickerOpts{Label: kit.Lit("Stay"), Start: start, End: end})
	})
	cell := func(iso string) *testkit.TestEl { return dom.QueryAll(`[data-date="` + iso + `"]`)[0] }
	cell("2026-12-03").Click()
	if start.Peek() != "2026-12-03" || end.Peek() != "2026-12-10" {
		t.Errorf("got %s to %s, want the earlier day first", start.Peek(), end.Peek())
	}
	cell("2026-12-20").Click()
	if start.Peek() != "2026-12-20" || end.Peek() != "" {
		t.Errorf("got %s to %q, want a third pick to start again", start.Peek(), end.Peek())
	}
	cell("2026-12-20").Click()
	if start.Peek() != "2026-12-20" || end.Peek() != "2026-12-20" {
		t.Errorf("got %s to %q, want a one-day range", start.Peek(), end.Peek())
	}
}

type gauge struct{ Name, State string }

func TestDataTableFiltersAndCounts(t *testing.T) {
	rows := rx.NewEqual([]gauge{{"Dial A", "OK"}, {"Dial B", "High"}, {"Caliper", "OK"}}, func(a, b []gauge) bool { return false })
	chosen := rx.NewEqual([]string(nil), slices.Equal[[]string])
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return DataTable(ctx, DataTableOpts[gauge]{Title: kit.Lit("Gauges"), Rows: rows, Selection: SelectMultiple, Selected: chosen, Key: func(g gauge) string { return g.Name },
			Columns: []Column[gauge]{
				{ID: "name", Title: kit.Lit("Gauge"), Value: func(g gauge) string { return g.Name }, Sortable: true},
				{ID: "state", Title: kit.Lit("State"), Value: func(g gauge) string { return g.State }, Facet: true}}})
	})
	if !strings.Contains(dom.Text(), "Showing 3 of 3 rows.") {
		t.Errorf("got %q, want the count of every row", dom.Text())
	}
	dom.ByLabel("State").Change("High")
	if !strings.Contains(dom.Text(), "Showing 1 of 3 rows.") {
		t.Errorf("got %q, want one row after filtering", dom.Text())
	}
	dom.ByLabel("State").Change("")
	checks := dom.QueryAll(`tbody input[type="checkbox"]`)
	checks[0].Click()
	if !strings.Contains(dom.Text(), "1 chosen.") {
		t.Errorf("got %q, want the chosen count", dom.Text())
	}
}

func TestStackedTableLabelsItsCells(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Table(ctx, TableOpts[gauge]{Title: kit.Lit("Gauges"), Stack: true, Rows: rx.NewEqual([]gauge{{"Dial A", "OK"}}, func(a, b []gauge) bool { return false }), Key: func(g gauge) string { return g.Name },
			Columns: []Column[gauge]{{ID: "name", Title: kit.Lit("Gauge"), Value: func(g gauge) string { return g.Name }}}})
	})
	td := dom.QueryAll("td")
	if len(td) == 0 {
		t.Fatal("no cells")
	}
	if v, _ := td[0].Attr("data-label"); v != "Gauge" {
		t.Errorf("got data-label %q, want Gauge", v)
	}
	if v, _ := td[0].Attr("role"); v != "cell" {
		t.Errorf("got role %q, want cell kept for assistive technology", v)
	}
}

func TestSiteWidgetsRenderTheirContent(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return h.Div(
			CodeBlock(ctx, CodeBlockOpts{Code: "go get example.com/x", Language: "sh"}),
			CopyField(ctx, CopyFieldOpts{Value: "go get example.com/y", Label: kit.Lit("Install")}),
			StatGrid(ctx, StatGridOpts{Items: []StatItem{{Label: kit.Lit("Controls"), Value: kit.Lit("17")}}}),
			SpecSection(ctx, SpecSectionOpts{Title: kit.Lit("Install"), Note: kit.Lit("One line."), Body: func(context.Context) h.Node { return h.P(h.T("inside")) }}),
			Footer(ctx, FooterOpts{Cells: []FooterCell{{Label: kit.Lit("Licence"), Value: kit.Lit("MIT")}}}))
	})
	for _, want := range []string{"go get example.com/x", "go get example.com/y", "Controls", "17", "Install", "One line.", "inside", "Licence", "MIT", "Copy"} {
		if !strings.Contains(dom.Text(), want) {
			t.Errorf("the page does not say %q", want)
		}
	}
	if len(dom.QueryAll(`h2`)) != 1 {
		t.Error("want the section title to be one h2")
	}
}

func TestBelowIsARangeQuery(t *testing.T) {
	if got, want := below("--fw-bp-split"), "(width < 56.25rem)"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestPageHeaderAndHeroTitlesAreLevelOneHeadings(t *testing.T) {
	for _, tc := range []struct {
		name string
		node func(context.Context) h.Node
	}{
		{"page header", func(ctx context.Context) h.Node {
			return PageHeader(ctx, PageHeaderOpts{Title: kit.Lit("Demos")})
		}},
		{"hero", func(ctx context.Context) h.Node {
			return Hero(ctx, HeroOpts{Title: kit.Lit("Web apps")})
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dom := testkit.Mount(t, tc.node)
			if html := dom.HTML(); !strings.Contains(html, "<h1") {
				t.Errorf("got %q, want an h1 for the page title", html)
			}
		})
	}
}
