//go:build !js || !wasm

package widgets

import (
	"context"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/testkit"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// The server's HTML holds the button hidden and the mark out of the tab order:
// the reader sees neither until the client has measured the scroll.
func TestBackToTopIsHiddenAndNotATabStopInTheServerHTML(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		top := NewBackToTop(ctx, BackToTopOpts{Common: kit.Common{ID: "top"}})
		return h.Div(top.Top(), top.Button(ctx, kit.Lit("Back to top")))
	})
	html := dom.HTML()
	for _, want := range []string{`data-shown="false"`, "Back to top", `tabindex="-1"`} {
		if !strings.Contains(html, want) {
			t.Errorf("got %q, want %q", html, want)
		}
	}
	if strings.Contains(html, `data-shown="true"`) {
		t.Errorf("got %q, want the button hidden before the client measures the scroll", html)
	}
	if strings.Contains(html, `tabindex="0"`) {
		t.Errorf("got %q, want no tab stop in the mark", html)
	}
}

// The mark is an empty element: nothing in it is read, and it does not appear as
// text on the page.
func TestBackToTopMarkHasNoContent(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return NewBackToTop(ctx, BackToTopOpts{}).Top()
	})
	if text := strings.TrimSpace(dom.Text()); text != "" {
		t.Errorf("got text %q, want none", text)
	}
}

// A scroller that is not an element ID is reported in development.
func TestBackToTopScrollerIsAnID(t *testing.T) {
	var got []string
	if !ds.Dev {
		t.Skip("warnings exist only in development builds")
	}
	restore := ds.SetWarnSink(func(s string) { got = append(got, s) })
	defer restore()
	NewBackToTop(context.Background(), BackToTopOpts{Scroller: "left pane"})
	if len(got) == 0 || !strings.Contains(strings.Join(got, "\n"), "Scroller") {
		t.Errorf("got %q, want a warning that Scroller cannot contain spaces", got)
	}
}
