//go:build !js || !wasm

package pages

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/testkit"
)

// The widgets page puts every widget in a section of its own, labelled by an
// h2 with the widget's name, and filters them by category.
func TestWidgetsPageShowsEveryWidget(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node { return WidgetsPage(ctx, nil) })
	labs := widgetLabs()
	for _, l := range labs {
		sect := dom.QueryAll("#widget-" + l.id)
		if len(sect) != 1 {
			t.Errorf("%s: got %d sections, want 1", l.id, len(sect))
			continue
		}
		if v, _ := sect[0].Attr("data-hidden"); v != "false" {
			t.Errorf("%s: got data-hidden %q, want false while the category is all", l.id, v)
		}
	}
	if got := len(dom.QueryAll("h2")); got < len(labs) {
		t.Errorf("got %d h2 headings, want at least one for each of %d widgets", got, len(labs))
	}

	// The sidebar's category buttons are in the order of Types.
	dom.QueryAll("#wb-category button")[slices.Index(Types, "overlay")].Click()

	for _, l := range labs {
		want := "true"
		if l.category == "overlay" {
			want = "false"
		}
		if v, _ := dom.QueryAll("#widget-" + l.id)[0].Attr("data-hidden"); v != want {
			t.Errorf("%s: got data-hidden %q, want %q for the overlay category", l.id, v, want)
		}
	}
	if !strings.Contains(dom.Text(), "wb.shown") && !strings.Contains(dom.Text(), "shown") {
		t.Error("the page does not say how many widgets it shows")
	}
}

func TestEveryWidgetHasACategoryOnThePage(t *testing.T) {
	known := map[string]bool{}
	for _, c := range Types {
		known[c] = true
	}
	for _, l := range widgetLabs() {
		if !known[l.category] || l.category == "all" {
			t.Errorf("%s: category %q is not one the filter offers", l.id, l.category)
		}
	}
}
