//go:build !js || !wasm

package widgets

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/testkit"
)

// A seeded switch renders the seeded mode everywhere the mode shows, and its
// label names the mode it switches to, in running text.
func TestWithModeSeedsTheServerRender(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		mode := NewModeToggle(WithMode(ctx, "dark"), ModeToggleOpts{})
		return mode.Root(mode.Node(ctx))
	})
	if got, _ := dom.QueryAll("[data-theme]")[0].Attr("data-theme"); got != "dark" {
		t.Errorf("got data-theme %q, want the seeded dark", got)
	}
	if len(dom.QueryAll("[data-page]")) != 1 {
		t.Error("got no data-page on the root, which the canvas rules key on")
	}
	button := dom.QueryAll("[data-mode]")[0]
	if got, _ := button.Attr("data-mode"); got != "dark" {
		t.Errorf("got data-mode %q, want dark", got)
	}
	if got, _ := button.Attr("aria-label"); got != "Switch to the contrast theme" {
		t.Errorf("got aria-label %q, want the next mode in lower case", got)
	}
}

func TestWithModeIgnoresAModeTheSwitchDoesNotOffer(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		mode := NewModeToggle(WithMode(ctx, "contrast"), ModeToggleOpts{Modes: []string{"light", "dark"}})
		return mode.Root()
	})
	if got, _ := dom.QueryAll("[data-theme]")[0].Attr("data-theme"); got != "light" {
		t.Errorf("got data-theme %q, want the first mode when the seed is not offered", got)
	}
}

func TestModeFromRequest(t *testing.T) {
	withCookie := func(v string) *http.Request {
		r := httptest.NewRequest(http.MethodGet, "/", nil)
		r.AddCookie(&http.Cookie{Name: "m", Value: v})
		return r
	}
	withHint := func(v string) *http.Request {
		r := httptest.NewRequest(http.MethodGet, "/", nil)
		r.Header.Set("Sec-CH-Prefers-Color-Scheme", v)
		return r
	}
	for _, tc := range []struct {
		name   string
		r      *http.Request
		cookie string
		modes  []string
		want   string
	}{
		{"cookie wins over the hint", withCookie("light"), "m", nil, "light"},
		{"invalid cookie falls through to the hint", withCookie("neon"), "m", nil, ""},
		{"invalid cookie, dark hint", func() *http.Request {
			r := withHint(`"dark"`)
			r.AddCookie(&http.Cookie{Name: "m", Value: "neon"})
			return r
		}(), "m", nil, "dark"},
		{"cookie not offered by the list", withCookie("contrast"), "m", []string{"light", "dark"}, ""},
		{"empty cookie name skips the cookie", withCookie("dark"), "", nil, ""},
		{"quoted dark hint", withHint(`"dark"`), "m", nil, "dark"},
		{"bare dark hint", withHint("dark"), "", nil, "dark"},
		{"light hint, light first", withHint(`"light"`), "", []string{"light", "dark"}, "light"},
		{"light hint, dark first follows the default", withHint(`"light"`), "", []string{"dark", "light"}, "dark"},
		{"dark hint not offered gives the first mode", withHint(`"dark"`), "", []string{"light"}, "light"},
		{"unknown hint", withHint("sepia"), "", nil, ""},
		{"no cookie and no hint", httptest.NewRequest(http.MethodGet, "/", nil), "m", nil, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := ModeFromRequest(tc.r, tc.cookie, tc.modes...); got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

// The first mode of the list is the default, and the system only moves the
// page off it to a mode the list offers, which is what the seed relies on.
func TestFallbackModeFollowsTheSystemOnlyWhenListed(t *testing.T) {
	for _, tc := range []struct {
		name       string
		modes      []string
		dark, more bool
		want       string
	}{
		{"default", []string{"light", "dark"}, false, false, "light"},
		{"system dark", []string{"light", "dark"}, true, false, "dark"},
		{"system dark, dark not listed", []string{"light"}, true, false, "light"},
		{"system contrast", []string{"light", "contrast"}, false, true, "contrast"},
		{"system contrast and dark", []string{"dark", "contrast"}, true, true, "contrast"},
		{"dark first ignores a light system", []string{"dark", "light"}, false, false, "dark"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := fallbackMode(tc.modes, tc.dark, tc.more); got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}
