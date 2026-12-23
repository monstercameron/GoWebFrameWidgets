//go:build !js || !wasm

package pages

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"
)

// testItems builds the search items of one page the way the page does.
func testItems(labs []*lab, ctor func(*lab) string) []browseItem {
	items := make([]browseItem, len(labs))
	for i, l := range labs {
		c := ctor(l)
		items[i] = browseItem{lab: l, ctor: c, doc: newSearchDoc(labTerms(l, c))}
	}
	return items
}

// matched returns the ids of the items a query and a category leave.
func matched(items []browseItem, query, kind string, label func(string) string) []string {
	var ids []string
	for i, c := range filterItems(items, query, kind, label) {
		if c == '1' {
			ids = append(ids, items[i].lab.id)
		}
	}
	return ids
}

func TestFold(t *testing.T) {
	tests := []struct{ in, want string }{
		{"Combobox", "combobox"},
		{"Búsqueda", "busqueda"},
		{"ÁÉÍÓÚ Ñandú", "aeiou nandu"},
		{"Gráficos", "graficos"},
		{"الإِدْخَال", "الادخال"},
		{"", ""},
	}
	for _, tc := range tests {
		if got := fold(tc.in); got != tc.want {
			t.Errorf("fold(%q): got %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestSearchMatchesNamesOptionsAndKinds(t *testing.T) {
	controls := testItems(withKinds(controlLabs(), controlKindOf), constructor)
	widgetItems := testItems(widgetLabs(), widgetCtor)
	kindLabel := func(k string) string {
		return map[string]string{"action": "Actions", "text": "Text and values", "choice": "Choice", "selection": "Selection", "range": "Range", "display": "Display",
			"data": "Data", "overlay": "Overlays", "navigation": "Navigation", "input": "Input", "feedback": "Feedback", "layout": "Layout"}[k]
	}
	tests := []struct {
		name    string
		items   []browseItem
		query   string
		kind    string
		want    []string // ids that must match
		exclude []string // ids that must not
		exactly bool     // the match is exactly want
	}{
		{name: "empty query keeps all", items: controls, query: "", kind: "all", want: []string{"button", "kbd", "slider"}},
		{name: "blank query keeps all", items: controls, query: "   ", kind: "all", want: []string{"button", "kbd"}},
		{name: "go name", items: controls, query: "kit.Combobox", kind: "all", want: []string{"combobox"}, exactly: true},
		{name: "name in lower case", items: controls, query: "combobox", kind: "all", want: []string{"combobox"}, exactly: true},
		{name: "title with a space", items: controls, query: "text field", kind: "all", want: []string{"textfield"}},
		{name: "upper case", items: controls, query: "COMBOBOX", kind: "all", want: []string{"combobox"}, exactly: true},
		{name: "option field name", items: controls, query: "OnChange", kind: "all", want: []string{"checkbox", "segmented", "select"}, exclude: []string{"kbd", "progress"}},
		{name: "option field of one component", items: controls, query: "Href", kind: "all", want: []string{"button", "link"}, exclude: []string{"checkbox"}},
		{name: "option path part", items: controls, query: "MoveThrottle", kind: "all", want: []string{"button"}, exclude: []string{"checkbox"}},
		{name: "parameter label", items: controls, query: "Searchable", kind: "all", want: []string{"select"}, exclude: []string{"kbd"}},
		{name: "every word must match", items: controls, query: "Href OnChange", kind: "all", exclude: []string{"button", "link", "checkbox"}, exactly: true},
		{name: "two words in different terms", items: controls, query: "button href", kind: "all", want: []string{"button"}, exactly: true},
		{name: "category id", items: controls, query: "range", kind: "all", want: []string{"slider", "range", "rating"}},
		{name: "category label", items: controls, query: "selection", kind: "all", want: []string{"checkbox", "switch"}},
		{name: "category filter alone", items: controls, query: "", kind: "range", want: []string{"slider", "range", "rating"}, exactly: true},
		{name: "category and query combine", items: controls, query: "OnChange", kind: "range", want: []string{"slider", "range", "rating"}, exclude: []string{"checkbox"}},
		{name: "category excludes a name match", items: controls, query: "checkbox", kind: "range", exactly: true},
		{name: "no match", items: controls, query: "zzzz", kind: "all", exactly: true},
		{name: "widget name", items: widgetItems, query: "widgets.DataTable", kind: "all", want: []string{"datatable"}, exactly: true},
		{name: "widget category", items: widgetItems, query: "", kind: "overlay", want: []string{"dialog", "drawer", "popover"}, exclude: []string{"table"}},
		{name: "widget kind label", items: widgetItems, query: "overlays", kind: "all", want: []string{"dialog", "drawer", "popover"}, exclude: []string{"table"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := matched(tc.items, tc.query, tc.kind, kindLabel)
			for _, id := range tc.want {
				if !slices.Contains(got, id) {
					t.Errorf("query %q kind %q: %s is missing from %v", tc.query, tc.kind, id, got)
				}
			}
			for _, id := range tc.exclude {
				if slices.Contains(got, id) {
					t.Errorf("query %q kind %q: %s should not match, got %v", tc.query, tc.kind, id, got)
				}
			}
			if tc.exactly && len(got) != len(tc.want) {
				t.Errorf("query %q kind %q: got %v, want exactly %v", tc.query, tc.kind, got, tc.want)
			}
		})
	}
}

func TestSearchIgnoresAccentsInTheKindLabel(t *testing.T) {
	items := testItems(withKinds(chartLabs(), chartKindOf), chartCtor)
	label := func(k string) string {
		if k == "distribution" {
			return "Distribución"
		}
		return "Otro"
	}
	got := matched(items, "distribucion", "all", label)
	want := []string{"histogram", "scatter", "heatmap", "boxplot"}
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestEveryLabHasAKind(t *testing.T) {
	for name, tc := range map[string]struct {
		labs  []*lab
		kinds []string
	}{
		"controls": {withKinds(controlLabs(), controlKindOf), controlKinds},
		"charts":   {withKinds(chartLabs(), chartKindOf), chartKinds},
		"widgets":  {widgetLabs(), Types},
	} {
		used := map[string]bool{}
		for _, l := range tc.labs {
			if l.category == "" || l.category == "all" || !slices.Contains(tc.kinds, l.category) {
				t.Errorf("%s: %s has kind %q, which the page does not offer", name, l.id, l.category)
			}
			used[l.category] = true
		}
		for _, k := range tc.kinds[1:] {
			if !used[k] {
				t.Errorf("%s: no lab has the kind %q", name, k)
			}
		}
	}
	for id := range controlKindOf {
		if !slices.ContainsFunc(controlLabs(), func(l *lab) bool { return l.id == id }) {
			t.Errorf("controlKindOf names %q, which is no control", id)
		}
	}
	for id := range chartKindOf {
		if !slices.ContainsFunc(chartLabs(), func(l *lab) bool { return l.id == id }) {
			t.Errorf("chartKindOf names %q, which is no chart", id)
		}
	}
}

func TestBrowseQueryRoundTrip(t *testing.T) {
	tests := []struct{ q, kind, want string }{
		{"", "all", ""},
		{"table", "all", "q=table"},
		{"", "data", "kind=data"},
		{"table", "data", "q=table&kind=data"},
		{"  table  ", "all", "q=table"},
		{"on change", "all", "q=on%20change"},
		{"a&b=c#d", "all", "q=a%26b%3Dc%23d"},
		{"búsqueda", "all", "q=b%C3%BAsqueda"},
	}
	for _, tc := range tests {
		if got := browseRawQuery(tc.q, tc.kind); got != tc.want {
			t.Errorf("browseRawQuery(%q, %q): got %q, want %q", tc.q, tc.kind, got, tc.want)
		}
	}
	if got := kindOrAll(Types, "data"); got != "data" {
		t.Errorf("kindOrAll(data): got %q", got)
	}
	for _, bad := range []string{"", "nope", "all", "DATA"} {
		if got := kindOrAll(Types, bad); got != "all" {
			t.Errorf("kindOrAll(%q): got %q, want all", bad, got)
		}
	}
}

// hiddenSections returns the ids of the sections a page marks hidden.
func hiddenSections(dom *testkit.TestDOM, section string, labs []*lab) []string {
	var hidden []string
	for _, l := range labs {
		el := dom.QueryAll("#" + section + "-" + l.id)
		if len(el) != 1 {
			continue
		}
		if v, _ := el[0].Attr("data-hidden"); v == "true" {
			hidden = append(hidden, l.id)
		}
	}
	return hidden
}

// A query hides the sections, and the index entries with them, without
// rebuilding either; clearing it brings everything back.
func TestSearchHidesSectionsAndIndex(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node { return ControlsPage(ctx, rx.New("light").Get) })
	labs := controlLabs()
	if got := hiddenSections(dom, "control", labs); len(got) != 0 {
		t.Fatalf("got %v hidden before any search, want none", got)
	}
	section := dom.QueryAll("#control-checkbox")[0]

	dom.QueryAll("#ctl-search")[0].Input("href")
	hidden := hiddenSections(dom, "control", labs)
	if slices.Contains(hidden, "button") || slices.Contains(hidden, "link") {
		t.Errorf("got %v hidden for \"href\", but Button and Link have Href", hidden)
	}
	if !slices.Contains(hidden, "checkbox") || len(hidden) != len(labs)-2 {
		t.Errorf("got %d hidden for \"href\", want %d (all but Button and Link)", len(hidden), len(labs)-2)
	}
	if again := dom.QueryAll("#control-checkbox")[0]; again != section && !strings.EqualFold(again.Text(), section.Text()) {
		t.Error("the checkbox section was rebuilt by the search")
	}

	entries := dom.QueryAll(`nav[aria-labelledby="index-title"] ul li`)
	visible := 0
	for _, li := range entries {
		if v, ok := li.Attr("data-hidden"); ok && v == "false" {
			visible++
		}
	}
	if visible != 2 {
		t.Errorf("got %d visible index entries for \"href\", want 2", visible)
	}

	dom.QueryAll("#ctl-search")[0].Input("zzzz")
	if len(dom.QueryAll("#ctl-empty")) != 1 {
		t.Error("no empty state while nothing matches")
	}
	dom.QueryAll("#ctl-empty button")[0].Click()
	if got := hiddenSections(dom, "control", labs); len(got) != 0 {
		t.Errorf("got %v hidden after Clear search, want none", got)
	}
	if len(dom.QueryAll("#ctl-empty")) != 0 {
		t.Error("the empty state stays after Clear search")
	}
}

func TestCategoryAndSearchCombineOnTheChartsPage(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node { return ChartsPage(ctx, rx.New("light").Get) })
	labs := chartLabs()
	order := slices.Index(chartKinds, "trend")
	dom.QueryAll("#chp-category button")[order].Click()
	hidden := hiddenSections(dom, "chart", withKinds(labs, chartKindOf))
	if len(hidden) != len(labs)-6 || slices.Contains(hidden, "line") || !slices.Contains(hidden, "pie") {
		t.Errorf("got %v hidden for the trend kind, want only Line, Area, Sparkline, Combo, RangeBand and Candlestick visible", hidden)
	}
	dom.QueryAll("#chp-search")[0].Input("area")
	hidden = hiddenSections(dom, "chart", labs)
	if slices.Contains(hidden, "area") || !slices.Contains(hidden, "line") || !slices.Contains(hidden, "pie") {
		t.Errorf("got %v hidden for trend and \"area\", want Area shown and Line and Pie hidden", hidden)
	}
}
