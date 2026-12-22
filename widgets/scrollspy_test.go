//go:build !js || !wasm

package widgets

import (
	"context"
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/router"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func TestFragmentLinkSplitsPathAndSection(t *testing.T) {
	for _, tt := range []struct {
		href, path, frag string
		ok               bool
	}{
		{"/#work", "/", "work", true},
		{"#work", "", "work", true},
		{"/encores", "", "", false},
		{"/#", "", "", false},
		{"https://example.com/#work", "", "", false},
		{"//example.com/#work", "", "", false},
	} {
		path, frag, ok := fragmentLink(tt.href)
		if path != tt.path || frag != tt.frag || ok != tt.ok {
			t.Errorf("fragmentLink(%q) = (%q, %q, %t), want (%q, %q, %t)", tt.href, path, frag, ok, tt.path, tt.frag, tt.ok)
		}
	}
}

func TestSpySectionPicksTheSectionBeingRead(t *testing.T) {
	nan := math.NaN()
	for _, tt := range []struct {
		name  string
		tops  []float64
		line  float64
		atEnd bool
		want  int
	}{
		{"none above the first", []float64{400, 900}, 300, false, -1},
		{"no sections", nil, 300, false, -1},
		{"last one passed", []float64{-500, -100, 200, 700}, 300, false, 2},
		{"top on the line counts", []float64{-500, 300, 700}, 300, false, 1},
		{"sections in a jumbled order", []float64{200, -100, 50}, 300, false, 0},
		{"at the end the last in the document", []float64{-500, -100, 200}, 300, true, 2},
		{"at the end, all below the line", []float64{500, 900}, 300, true, 1},
		{"missing section is skipped", []float64{nan, 100}, 300, false, 1},
		{"only a missing section", []float64{nan}, 300, false, -1},
		{"missing section at the end", []float64{nan, 50}, 300, true, 1},
	} {
		if got := spySection(tt.tops, tt.line, tt.atEnd); got != tt.want {
			t.Errorf("%s: spySection(%v, %v, %t) = %d, want %d", tt.name, tt.tops, tt.line, tt.atEnd, got, tt.want)
		}
	}
}

func TestSectionsOnFollowOnlyLinksOnThePath(t *testing.T) {
	links := []NavLink{
		{Label: kit.Lit("A"), Href: "/#repertoire"},
		{Label: kit.Lit("B"), Href: "/#rehearsal"},
		{Label: kit.Lit("C"), Href: "/encores#notes"},
		{Label: kit.Lit("D"), Href: "/encores"},
		{Label: kit.Lit("E"), Href: "#repertoire"},
		{Label: kit.Lit("F"), Href: "/#pinned"},
	}
	for _, tt := range []struct {
		path string
		want []string
	}{
		{"/", []string{"repertoire", "rehearsal", "pinned"}},
		{"/encores", []string{"notes", "repertoire"}},
		{"/other", []string{"repertoire"}},
	} {
		if got := sectionsOn(tt.path, links); !slices.Equal(got, tt.want) {
			t.Errorf("sectionsOn(%q) = %v, want %v", tt.path, got, tt.want)
		}
	}
	explicit := NavLink{Label: kit.Lit("G"), Href: "/#work", Current: rx.Const(false)}
	if got := sectionsOn("/", []NavLink{explicit}); len(got) != 0 {
		t.Errorf("a link with an explicit Current gave sections %v, want none", got)
	}
}

func TestSectionLinksAreNotCurrentByPathAlone(t *testing.T) {
	mux := router.New()
	mux.Handle("/", func(ctx context.Context, _ *router.Context) h.Node {
		return NavBar(ctx, NavBarOpts{Brand: kit.Lit("App"), Links: []NavLink{
			{ID: "work", Label: kit.Lit("Work"), Href: "/#work"},
			{ID: "home", Label: kit.Lit("Home"), Href: "/"},
			{ID: "encores", Label: kit.Lit("Encores"), Href: "/encores"},
		}})
	})
	dom := testkit.RoundTripHydrate(t, widgetTestApp(mux), "/")
	if got, ok := dom.QueryAll("#work")[0].Attr("aria-current"); ok && got != "" {
		t.Errorf("section link aria-current = %q on its own page, want none", got)
	}
	if got, _ := dom.QueryAll("#home")[0].Attr("aria-current"); got != "page" {
		t.Errorf("path link aria-current = %q on its page, want page", got)
	}
}

func TestScrollSpyWithoutAWindowMarksNoSection(t *testing.T) {
	mux := router.New()
	mux.Handle("/", func(ctx context.Context, _ *router.Context) h.Node {
		return NavBar(ctx, NavBarOpts{Brand: kit.Lit("App"), ScrollSpy: true, Links: []NavLink{
			{ID: "work", Label: kit.Lit("Work"), Href: "/#work"},
		}})
	})
	dom := testkit.RoundTripHydrate(t, widgetTestApp(mux), "/")
	if got, ok := dom.QueryAll("#work")[0].Attr("aria-current"); ok && got != "" {
		t.Errorf("section link aria-current = %q off the browser, want none", got)
	}
}

func TestScrollSpyNeedsAFragmentLink(t *testing.T) {
	if got := (NavBarOpts{Brand: kit.Lit("App"), ScrollSpy: true, Links: []NavLink{{Label: kit.Lit("A"), Href: "/a"}}}).problems(); !slices.ContainsFunc(got, func(p string) bool { return strings.Contains(p, "ScrollSpy") }) {
		t.Errorf("ScrollSpy without a fragment link reported %q, want a ScrollSpy problem", got)
	}
}
