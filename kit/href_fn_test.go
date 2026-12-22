//go:build !js || !wasm

package kit

import (
	"context"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/app"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/router"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"
)

func hrefFnApp(dest *rx.Signal[string]) *app.App {
	mux := router.New()
	mux.HandleIndex(func(ctx context.Context, _ *router.Context) h.Node {
		return h.Div(
			Button(ctx, ButtonOpts{Common: Common{ID: "send"}, Label: Lit("Send"), HrefFn: dest.Get}),
			Link(ctx, LinkOpts{Common: Common{ID: "open"}, Label: Lit("Open"), HrefFn: dest.Get}),
		)
	})
	mux.Handle("/docs", func(ctx context.Context, _ *router.Context) h.Node {
		return h.P(h.Attr("id", "docs"), h.T("Docs page"))
	})
	return app.New(mux)
}

// A reactive destination keeps the same two anchors as it changes, and an
// empty one renders a disabled link.
func TestHrefFnFollowsStateOnOneAnchor(t *testing.T) {
	dest := rx.New("/docs")
	dom := testkit.RoundTripHydrate(t, hrefFnApp(dest), "/")
	anchors := func() []*testkit.TestEl {
		t.Helper()
		links := dom.QueryAll("a")
		if len(links) != 2 {
			t.Fatalf("got %d anchors, want the button and the link", len(links))
		}
		return links
	}
	if got, _ := anchors()[0].Attr("href"); got != "/docs" {
		t.Fatalf("got href %q, want /docs", got)
	}

	dest.Set("https://example.com/a")
	dom.Flush()
	for i, el := range anchors() {
		if got, _ := el.Attr("href"); got != "https://example.com/a" {
			t.Errorf("anchor %d href %q, want the new full URL", i, got)
		}
		if _, current := el.Attr("aria-current"); current {
			t.Errorf("anchor %d is aria-current for a full URL", i)
		}
	}

	dest.Set("")
	dom.Flush()
	for i, el := range anchors() {
		if _, ok := el.Attr("href"); ok {
			t.Errorf("anchor %d kept an href while empty", i)
		}
		if got, _ := el.Attr("aria-disabled"); got != "true" {
			t.Errorf("anchor %d aria-disabled %q, want true", i, got)
		}
	}
	if got, _ := anchors()[1].Attr("data-disabled"); got != "true" {
		t.Errorf("link data-disabled %q, want true while empty", got)
	}

	dest.Set("/")
	dom.Flush()
	for i, el := range anchors() {
		if got, _ := el.Attr("aria-current"); got != "page" {
			t.Errorf("anchor %d aria-current %q, want page on the path it names", i, got)
		}
		if _, ok := el.Attr("aria-disabled"); ok {
			t.Errorf("anchor %d still aria-disabled with a destination", i)
		}
	}
}

func TestHrefFnSanitisesDestination(t *testing.T) {
	dest := rx.New("javascript:alert(1)")
	dom := testkit.RoundTripHydrate(t, hrefFnApp(dest), "/")
	for i, el := range dom.QueryAll("a")[:2] {
		if got, _ := el.Attr("href"); got != "" {
			t.Errorf("anchor %d: got href %q, want a blocked URL to leave no destination", i, got)
		}
		if got, _ := el.Attr("aria-disabled"); got != "true" {
			t.Errorf("anchor %d: got aria-disabled %q, want true", i, got)
		}
	}
}

// A click on a path in this app is taken by the router, as router.Link takes
// it; a full URL is left to the browser. testkit does not run router
// navigation on a click, so this checks the prevented default.
func TestHrefFnAppPathStaysClientSide(t *testing.T) {
	dest := rx.New("/docs")
	dom := testkit.RoundTripHydrate(t, hrefFnApp(dest), "/")
	for _, want := range []bool{true, false} {
		for i := range 2 {
			if got := dom.QueryAll("a")[i].DispatchEventData("click", testkit.EventData{}); got != want {
				t.Errorf("anchor %d prevented=%v for %q, want %v", i, got, dest.Peek(), want)
			}
		}
		dest.Set("https://example.com/")
		dom.Flush()
	}
}

func TestHrefFnWithHrefWarns(t *testing.T) {
	dest := rx.Const("/docs")
	label := Lit("Open")
	if got := (ButtonOpts{Label: label, Href: "/a", HrefFn: dest}).problems(); len(got) != 1 || !strings.Contains(got[0], "HrefFn wins") {
		t.Errorf("got %q for a button with Href and HrefFn, want a warning that HrefFn wins", got)
	}
	if got := (LinkOpts{Label: label, Href: "/a", HrefFn: dest}).problems(); len(got) != 1 || !strings.Contains(got[0], "HrefFn wins") {
		t.Errorf("got %q for a link with Href and HrefFn, want a warning that HrefFn wins", got)
	}
	if got := (LinkOpts{Label: label, HrefFn: dest}).problems(); got != nil {
		t.Errorf("got %q for a link with only HrefFn, want no warning", got)
	}
}
