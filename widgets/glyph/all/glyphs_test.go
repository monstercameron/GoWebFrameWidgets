//go:build !js

package all

import (
	"context"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/app"
	"github.com/monstercameron/GoWebFrameWerks/css"

	"github.com/monstercameron/GoWebFrameWidgets/widgets/glyph"
)

// row is one glyph as the issues describe it: its table row, and the path data
// of its SVG markup in the issue's order.
type row struct {
	name     string
	cat      glyph.Category
	stateful bool
	mirror   bool
	special  string
	paths    []string
}

// table holds the glyphs of issues #157 to #164. Each category adds its rows.
var table = []row{
	{"menu", glyph.CatNavigation, true, false, "the bars fold into a cross and back; Active keeps the cross",
		[]string{"M4 6h16", "M4 12h16", "M4 18h16"}},
	{"close", glyph.CatNavigation, false, false, "the cross turns a quarter and settles",
		[]string{"M6 6l12 12", "M18 6 6 18"}},
	{"chevron", glyph.CatNavigation, true, false, "nudges downward twice; Active turns it over",
		[]string{"M6 9l6 6 6-6"}},
	{"arrow-right", glyph.CatNavigation, false, true, "darts forward and springs back",
		[]string{"M5 12h14", "M13 6l6 6-6 6"}},
	{"external", glyph.CatNavigation, false, true, "the arrow lifts out of the box and drops back in",
		[]string{"M18 13.5V18a2 2 0 0 1-2 2H6a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h4.5", "M14 4h6v6", "M20 4 10.5 13.5"}},
	{"home", glyph.CatNavigation, false, false, "the roof settles onto the walls and the door draws in",
		[]string{"M3 11 12 4l9 7", "M5.5 9.5V20h13V9.5", "M10 20v-5h4v5"}},
	{"search", glyph.CatNavigation, false, false, "the lens circles as if scanning",
		[]string{"M20 20l-4.4-4.4"}},
}

var pathData = regexp.MustCompile(` d="([^"]*)"`)

func TestCatalogueHasTheIssuesGlyphs(t *testing.T) {
	if got := len(All()); got != len(table) {
		t.Fatalf("got %d symbols in the catalogue, want %d (one per issue row)", got, len(table))
	}
	for _, r := range table {
		d, ok := Describe(r.name)
		if !ok {
			t.Errorf("%s: not in the catalogue", r.name)
			continue
		}
		want := glyph.Description{Name: r.name, Category: r.cat, Special: r.special, Stateful: r.stateful, Mirrors: r.mirror}
		if d != want {
			t.Errorf("%s: got %+v, want %+v", r.name, d, want)
		}
	}
}

func TestCategoriesListTheirGlyphsInOrder(t *testing.T) {
	for _, c := range Categories {
		var want []string
		for _, r := range table {
			if r.cat == c {
				want = append(want, r.name)
			}
		}
		var got []string
		for _, s := range In(c) {
			got = append(got, s.Describe().Name)
		}
		if !slices.Equal(got, want) {
			t.Errorf("%s: got %v, want %v", c, got, want)
		}
	}
}

func TestNamesAreSortedAndComplete(t *testing.T) {
	names := Names()
	if len(names) != len(table) || !slices.IsSorted(names) {
		t.Errorf("got %d names %v, want %d sorted names", len(names), names, len(table))
	}
	if _, ok := Lookup("no-such-glyph"); ok {
		t.Error("Lookup found a glyph that does not exist")
	}
}

// Every shape's path data matches the issue's SVG markup, and every shape is
// on the unit path length that the dash animations rely on.
func TestShapesMatchTheIssueMarkup(t *testing.T) {
	for _, r := range table {
		s, _ := Lookup(r.name)
		out := app.RenderNodeSSR(context.Background(), glyph.Glyph(context.Background(), glyph.Opts{Symbol: s, Decorative: true}), css.NewSink(), nil, nil)
		var got []string
		for _, m := range pathData.FindAllStringSubmatch(out, -1) {
			got = append(got, m[1])
		}
		if !slices.Equal(got, r.paths) {
			t.Errorf("%s: got path data %q, want %q", r.name, got, r.paths)
		}
		shapes := strings.Count(out, "<path") + strings.Count(out, "<circle") + strings.Count(out, "<rect")
		if units := strings.Count(out, `pathLength="1"`); units != shapes {
			t.Errorf("%s: %d of %d shapes have pathLength 1", r.name, units, shapes)
		}
	}
}

// Every symbol carries its own special animation, and Globals of that symbol
// alone is the CSS that animation needs.
func TestEverySymbolHasSpecialRules(t *testing.T) {
	for _, s := range All() {
		name := s.Describe().Name
		if s.Describe().Special == "" {
			t.Errorf("%s has no special animation described", name)
		}
		if got := css.RenderGlobalCSS(glyph.Globals(s)); !strings.Contains(got, `svg[data-glyph="`+name+`"][data-anim="special"]`) {
			t.Errorf("%s has no special CSS", name)
		}
	}
}

// Globals is never empty and holds the generic animations every glyph uses.
func TestGlobalsCarryTheGenericAnimations(t *testing.T) {
	got := css.RenderGlobalCSS(Globals())
	for _, want := range []string{`svg[data-glyph][data-anim="spin"]`, `@keyframes glyph-spin`, `prefers-reduced-motion: no-preference`} {
		if !strings.Contains(got, want) {
			t.Errorf("Globals lacks %s", want)
		}
	}
}

// Motion sits behind the motion preference; a reader who asks for less motion
// gets state changes only. Each rule is its own @layer block.
func TestMotionSitsBehindTheMotionPreference(t *testing.T) {
	for _, rule := range strings.Split(css.RenderGlobalCSS(Globals()), "@layer ") {
		if (strings.Contains(rule, "animation:") || strings.Contains(rule, "transition:")) && !strings.Contains(rule, "prefers-reduced-motion: no-preference") {
			t.Errorf("motion outside the reduced-motion query: %.120s", rule)
		}
	}
}
