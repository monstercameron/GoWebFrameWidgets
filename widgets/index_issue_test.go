//go:build !js || !wasm

package widgets

import (
	"context"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/testkit"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func TestIndexListNumberingAndTags(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return IndexList(ctx, IndexListOpts{Numbering: NumberOrdinal, TagPlacement: TagsBelow,
			Items: []IndexItem{{Title: kit.Lit("First entry"), Tags: []string{"one"}, Href: "/one"}, {Title: kit.Lit("Second entry"), Tags: []string{"two"}, Href: "/two"}}})
	})
	links := dom.QueryAll("a")
	if len(links) != 2 {
		t.Fatalf("got %d links, want one named link per entry", len(links))
	}
	for i, link := range links {
		if got := link.Text(); !strings.Contains(got, string(rune('1'+i))) || !strings.Contains(got, []string{"First entry", "Second entry"}[i]) {
			t.Errorf("link %d text = %q, missing ordinal or title", i, got)
		}
		if got, _ := link.Attr("data-numbered"); got != "true" {
			t.Errorf("link %d numbered attr = %q, want true", i, got)
		}
	}
	plain := testkit.Mount(t, func(ctx context.Context) h.Node {
		return IndexList(ctx, IndexListOpts{Numbering: NumberNone, Items: []IndexItem{{Title: kit.Lit("Unnumbered"), Href: "/plain"}}})
	})
	if got, _ := plain.QueryAll("a")[0].Attr("data-numbered"); got != "false" {
		t.Errorf("unnumbered row attr = %q, want false", got)
	}
}
