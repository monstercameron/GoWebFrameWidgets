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

// The index's links are ordinary fragment links, and the server's HTML marks no
// section as current, so the page works before the client loads.
func TestSectionNavLinksAreFragmentLinksInTheServerHTML(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		nav := NewSectionNav(ctx, []SectionLink{{ID: "summary", Label: kit.Lit("Summary")}, {ID: "assets", Label: kit.Lit("Assets")}}, SectionNavOpts{})
		return h.Div(nav.Node(ctx, kit.Lit("On this page")),
			h.Section(nav.Mark("summary"), h.P(h.T("Body"))),
			h.Section(nav.Mark("assets"), h.P(h.T("More"))))
	})
	html := dom.HTML()
	for _, want := range []string{`<nav`, `aria-label="On this page"`, `href="#summary"`, `href="#assets"`, `data-section="assets"`, `id="summary"`, `id="assets"`, `tabindex="-1"`} {
		if !strings.Contains(html, want) {
			t.Errorf("got %q, want %q", html, want)
		}
	}
	if strings.Contains(html, `aria-current="location"`) {
		t.Errorf("got %q, want no section marked as current before the client reads the page", html)
	}
}

// Current reads the section being read, and is empty until the client has read
// the page.
func TestSectionNavCurrentIsEmptyOnTheServer(t *testing.T) {
	ctx, owner := rx.NewRootContext(context.Background())
	defer owner.Dispose()
	nav := NewSectionNav(ctx, []SectionLink{{ID: "a", Label: kit.Lit("A")}}, SectionNavOpts{})
	if got := nav.Current(rx.Untracked()); got != "" {
		t.Errorf("got %q, want no section current", got)
	}
}

// Two sections with one ID, or a link without one, are reported in development.
func TestSectionNavNeedsAnIDForEachLink(t *testing.T) {
	if !ds.Dev {
		t.Skip("warnings exist only in development builds")
	}
	var got []string
	restore := ds.SetWarnSink(func(s string) { got = append(got, s) })
	defer restore()
	NewSectionNav(context.Background(), []SectionLink{{ID: "a"}, {ID: "a"}}, SectionNavOpts{})
	if !strings.Contains(strings.Join(got, "\n"), "section link") {
		t.Errorf("got %q, want a warning about the repeated section link", got)
	}
}
