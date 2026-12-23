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
	{"plus", glyph.CatActions, false, false, "turns a quarter as it grows in",
		[]string{"M12 5v14", "M5 12h14"}},
	{"copy", glyph.CatActions, false, false, "the top sheet slides off the one beneath and settles",
		[]string{"M15 9V6a2 2 0 0 0-2-2H6a2 2 0 0 0-2 2v7a2 2 0 0 0 2 2h3"}},
	{"download", glyph.CatActions, false, false, "the arrow drops into the tray",
		[]string{"M4 15v3a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2v-3", "M12 4v11", "M7 10l5 5 5-5"}},
	{"upload", glyph.CatActions, false, false, "the arrow lifts out of the tray and returns",
		[]string{"M4 15v3a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2v-3", "M12 15V4", "M7 9l5-5 5 5"}},
	{"share", glyph.CatActions, false, false, "the links draw out from the source to each node",
		[]string{"M8.2 10.7l7.6-4.4", "M8.2 13.3l7.6 4.4"}},
	{"edit", glyph.CatActions, false, false, "the pencil scribbles and the line draws under it",
		[]string{"M15.5 4.5a2.12 2.12 0 0 1 3 3L8 18l-4 1 1-4z", "M13.5 6.5l3 3", "M13 20h7"}},
	{"trash", glyph.CatActions, false, false, "the lid lifts on its hinge and settles",
		[]string{"M4 7h16", "M9 7V4.5h6V7", "M6 7l1 13h10l1-13", "M10 11v5.5M14 11v5.5"}},
	{"refresh", glyph.CatActions, false, false, "a full turn that overshoots and settles",
		[]string{"M19.5 9A8 8 0 0 0 5 7.5", "M5 3.5v4h4", "M4.5 15A8 8 0 0 0 19 16.5", "M19 20.5v-4h-4"}},
	{"check", glyph.CatStatus, false, false, "the tick draws itself",
		[]string{"M5 12.5l4.5 4.5L19 7.5"}},
	{"check-circle", glyph.CatStatus, false, false, "the ring closes, then the tick draws",
		[]string{"M8 12.5l2.75 2.75L16 9.75"}},
	{"info", glyph.CatStatus, false, false, "the dot drops onto the stem and bounces",
		[]string{"M12 11v5.5"}},
	{"warning", glyph.CatStatus, false, false, "the sign shivers and the mark blinks",
		[]string{"M10.27 4.5a2 2 0 0 1 3.46 0l7.5 13a2 2 0 0 1-1.73 3H4.5a2 2 0 0 1-1.73-3z", "M12 9.5V14"}},
	{"error", glyph.CatStatus, false, false, "the frame jolts and the cross pops",
		[]string{"M8.3 3h7.4L21 8.3v7.4L15.7 21H8.3L3 15.7V8.3z", "M9.5 9.5l5 5", "M14.5 9.5l-5 5"}},
	{"spinner", glyph.CatStatus, false, false, "the arc chases round the track, stretching and shrinking",
		nil},
	{"live", glyph.CatStatus, false, false, "the waves ripple out from the dot in turn",
		[]string{"M8.5 8.5a5 5 0 0 0 0 7", "M15.5 8.5a5 5 0 0 1 0 7", "M5.6 5.6a9 9 0 0 0 0 12.8", "M18.4 5.6a9 9 0 0 1 0 12.8"}},
	{"sun", glyph.CatDisplay, false, false, "the rays turn an eighth while the core glows",
		[]string{"M12 2.5v2", "M12 19.5v2", "M2.5 12h2", "M19.5 12h2", "M5.3 5.3l1.4 1.4", "M17.3 17.3l1.4 1.4", "M5.3 18.7l1.4-1.4", "M17.3 6.7l1.4-1.4"}},
	{"moon", glyph.CatDisplay, false, false, "the moon rocks and a star twinkles beside it",
		[]string{"M20 14.5A8 8 0 1 1 9.5 4a7 7 0 0 0 10.5 10.5z", "M18 3v3M16.5 4.5h3"}},
	{"contrast", glyph.CatDisplay, false, false, "the filled half turns over",
		[]string{"M12 3a9 9 0 0 1 0 18z"}},
	{"eye", glyph.CatDisplay, true, false, "blinks; Active strikes it through",
		[]string{"M2.5 12S6 5.5 12 5.5 21.5 12 21.5 12 18 18.5 12 18.5 2.5 12 2.5 12z", "M4 4l16 16"}},
	{"mail", glyph.CatCommunication, false, false, "the flap opens and closes",
		[]string{"M3.5 7l8.5 6 8.5-6"}},
	{"chat", glyph.CatCommunication, false, false, "the typing dots bounce in turn",
		[]string{"M4 5.5A1.5 1.5 0 0 1 5.5 4h13A1.5 1.5 0 0 1 20 5.5v10a1.5 1.5 0 0 1-1.5 1.5H9l-5 4z"}},
	{"send", glyph.CatCommunication, false, true, "the plane flies off and a new one glides in",
		[]string{"M21 3l-6.5 18-4-7.5-7.5-4z", "M21 3 10.5 13.5"}},
	{"link", glyph.CatCommunication, false, false, "the links pull apart and snap back together",
		[]string{"M10 13.5a4 4 0 0 0 6 .4l3-3a4 4 0 0 0-5.7-5.7l-1.6 1.6", "M14 10.5a4 4 0 0 0-6-.4l-3 3a4 4 0 0 0 5.7 5.7l1.6-1.6"}},
	{"bell", glyph.CatCommunication, false, false, "the bell swings, the clapper lags and the dot pops",
		[]string{"M6 16v-5a6 6 0 0 1 12 0v5l1.5 2h-15z", "M10 20.5a2 2 0 0 0 4 0"}},
	{"play", glyph.CatMedia, true, false, "nudges forward; Active turns it into pause",
		[]string{"M8 5.5v13l10.5-6.5z", "M8.5 5.5v13", "M15.5 5.5v13"}},
	{"volume", glyph.CatMedia, false, false, "the sound waves pulse out in turn",
		[]string{"M4 9.5h3.5L12 5.5v13l-4.5-4H4z", "M15.5 9a4 4 0 0 1 0 6", "M18.5 6.5a7.5 7.5 0 0 1 0 11"}},
	{"note", glyph.CatMedia, false, false, "the note bobs and tilts as if sung",
		[]string{"M9 18V5.5l10-2v12"}},
	{"image", glyph.CatMedia, false, false, "the sun rises over the hills",
		[]string{"M3.5 18l5.5-5.5 4 4 3-3 4.5 4.5"}},
	{"code", glyph.CatCode, false, false, "the brackets open out and the slash draws between them",
		[]string{"M8.5 7l-5 5 5 5", "M15.5 7l5 5-5 5", "M13.5 5l-3 14"}},
	{"terminal", glyph.CatCode, false, false, "the cursor blinks after the prompt",
		[]string{"M7 9.5l3 2.5-3 2.5", "M12.5 15H17"}},
	{"branch", glyph.CatCode, false, false, "the fork draws out and the new head pops",
		[]string{"M6 7.5v9", "M18 9.5v1a4 4 0 0 1-4 4h-4a4 4 0 0 0-4 2"}},
	{"commit", glyph.CatCode, false, false, "the line runs through and the commit pops onto it",
		[]string{"M3 12h5.5", "M15.5 12H21"}},
	{"package", glyph.CatCode, false, false, "the box hops and lands with a squash",
		[]string{"M12 3l8 4.5v9L12 21l-8-4.5v-9z", "M4 7.5l8 4.5 8-4.5M12 12v9", "M8 5.25l8 4.5"}},
	{"bug", glyph.CatCode, false, false, "the legs scuttle and the body sways",
		[]string{"M9.5 6.5a2.5 2.5 0 0 1 5 0", "M8 10a4 4 0 0 1 8 0v4a4 4 0 0 1-8 0z", "M12 10v8", "M8 12H4.5", "M8.3 9 5.5 7", "M8.3 15.5 5.5 18", "M16 12h3.5", "M15.7 9l2.8-2", "M15.7 15.5l2.8 2.5"}},
	{"sparkle", glyph.CatCode, false, false, "the star flares and the sparks twinkle in turn",
		[]string{"M11 4c.6 4.6 2.4 6.4 7 7-4.6.6-6.4 2.4-7 7-.6-4.6-2.4-6.4-7-7 4.6-.6 6.4-2.4 7-7z", "M19 3v4M17 5h4", "M18.5 17.5v3M17 19h3"}},
	{"file", glyph.CatFiles, false, false, "the corner folds down and the lines write themselves",
		[]string{"M14 3H7a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h10a2 2 0 0 0 2-2V8z", "M14 3v5h5", "M9 13h6", "M9 17h4"}},
	{"folder", glyph.CatFiles, false, false, "the front of the folder opens and closes",
		[]string{"M3.5 18.5v-12A1.5 1.5 0 0 1 5 5h4l2 2.5h7.5A1.5 1.5 0 0 1 20 9v2", "M3.5 18.5l2.4-6.5A1.5 1.5 0 0 1 7.3 11h13a1 1 0 0 1 .95 1.3l-2 6.3a1.5 1.5 0 0 1-1.4 1H5a1.5 1.5 0 0 1-1.5-1.1z"}},
	{"chart", glyph.CatFiles, false, false, "the bars grow from the baseline in turn",
		[]string{"M4 4v16h16", "M8.5 16v-4", "M12.5 16V8", "M16.5 16v-6"}},
	{"calendar", glyph.CatFiles, false, false, "the rings hop and today's date pops",
		[]string{"M8 3v4M16 3v4", "M3.5 10h17"}},
	{"clock", glyph.CatFiles, false, false, "the minute hand sweeps an hour while the hour hand steps on",
		[]string{"M12 12l3.5 2", "M12 12V6.5"}},
	{"wallet", glyph.CatFinance, false, false, "the clasp snaps in as the body settles",
		[]string{"M19 7V5a2 2 0 0 0-2-2H5a2 2 0 0 0 0 4h14a2 2 0 0 1 2 2v9a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V5"}},
	{"pie", glyph.CatFinance, false, false, "the slice pops out from the disc",
		[]string{"M21 12A9 9 0 1 1 12 3v9z", "M15 3.6A9 9 0 0 1 20.4 9H15z"}},
	{"target", glyph.CatFinance, false, false, "the rings tighten and the centre pops",
		nil},
	{"card", glyph.CatFinance, false, false, "the card tilts slightly as the stripe draws",
		[]string{"M3 10h18", "M7 15h4"}},
	{"flag", glyph.CatFinance, false, false, "the pennant ripples from the mast",
		[]string{"M5 21V4", "M5 5h12l-2.5 4L17 13H5"}},
	{"coins", glyph.CatFinance, false, false, "the front coin hops lightly above the back one",
		[]string{"M15.8 8.2a6 6 0 1 1-6.6 10.3"}},
	{"sprout", glyph.CatFinance, false, false, "the stem rises and the leaves open out",
		[]string{"M12 20v-8", "M12 13C12 8 15.5 5 20 5c0 4.5-3 8-8 8z", "M12 15C12 11 9 8.5 4.5 8.5c0 4 3 6.5 7.5 6.5z"}},
	{"heart", glyph.CatFinance, false, false, "the heart beats once",
		[]string{"M12 20 s-7.5-4.8-7.5-10A4.5 4.5 0 0 1 12 6.8 4.5 4.5 0 0 1 19.5 10c0 5.2-7.5 10-7.5 10z"}},
	{"tag", glyph.CatFinance, false, false, "the tag swings slightly from its hole",
		[]string{"M3.5 12.5V5.5a2 2 0 0 1 2-2h7l8 8-8.5 8.5z"}},
	{"people", glyph.CatFinance, false, false, "the second person steps in beside the first",
		[]string{"M3.5 19.5a5.5 5.5 0 0 1 11 0", "M14.8 19.5h5.7a4.2 4.2 0 0 0-5.4-4"}},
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
