//go:build !js || !wasm

package widgets

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"
	"github.com/monstercameron/GoWebFrameWerks/web/storage"
	"github.com/monstercameron/GoWebFrameWidgets/ds"
)

const testModeCookie = "gwfw-mode"

// cookieValue reads the mode cookie, reporting "" when it is absent.
func cookieValue(t *testing.T, ctx context.Context) string {
	t.Helper()
	v, err := storage.Cookie(ctx, testModeCookie)
	if errors.Is(err, storage.ErrNotFound) {
		return ""
	}
	if err != nil {
		t.Fatalf("reading %s: %v", testModeCookie, err)
	}
	return v
}

// A choice is copied into the cookie on every change, and following the system
// removes the copy.
func TestModeToggleMirrorsTheChoiceIntoTheCookie(t *testing.T) {
	var mode *ModeToggle
	var ctx context.Context
	testkit.Mount(t, func(c context.Context) h.Node {
		ctx = c
		mode = NewModeToggle(c, ModeToggleOpts{Cookie: testModeCookie})
		return mode.Node(c)
	})
	mode.Set("dark")
	if got := cookieValue(t, ctx); got != "dark" {
		t.Errorf("got cookie %q after choosing dark, want dark", got)
	}
	mode.Set("contrast")
	if got := cookieValue(t, ctx); got != "contrast" {
		t.Errorf("got cookie %q after choosing contrast, want contrast", got)
	}
	mode.Set("")
	if got := cookieValue(t, ctx); got != "" {
		t.Errorf("got cookie %q after following the system, want none", got)
	}
}

// At load the stored choice wins over a cookie that disagrees with it, and a
// cookie that outlives a cleared store is removed.
func TestModeToggleLoadMakesTheStoredChoiceWin(t *testing.T) {
	for _, tc := range []struct {
		name, stored, cookie, want string
	}{
		{"agree", "dark", "dark", "dark"},
		{"stored choice overrides the cookie", "dark", "light", "dark"},
		{"following the system removes the cookie", "", "dark", ""},
		{"a cookie with no stored choice is removed", "", "neon", ""},
		{"an invalid stored choice counts as following", "neon", "dark", ""},
		{"a missing cookie is written", "contrast", "", "contrast"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var ctx context.Context
			testkit.Mount(t, func(c context.Context) h.Node {
				ctx = c
				if tc.cookie != "" {
					if err := storage.SetCookie(c, testModeCookie, tc.cookie, storage.CookieOptions{Path: "/"}); err != nil {
						t.Fatalf("seeding the cookie: %v", err)
					}
				}
				if tc.stored != "" {
					storage.LocalSignal(c, DefaultModeKey, "").Set(tc.stored)
				}
				return NewModeToggle(c, ModeToggleOpts{Cookie: testModeCookie}).Node(c)
			})
			if got := cookieValue(t, ctx); got != tc.want {
				t.Errorf("got cookie %q, want %q", got, tc.want)
			}
		})
	}
}

// The cookie is not written for a mode the switch does not offer.
func TestModeToggleCookieOnlyCarriesOfferedModes(t *testing.T) {
	var mode *ModeToggle
	var ctx context.Context
	testkit.Mount(t, func(c context.Context) h.Node {
		ctx = c
		mode = NewModeToggle(c, ModeToggleOpts{Cookie: testModeCookie, Modes: []string{"light", "dark"}})
		return mode.Node(c)
	})
	mode.Set("contrast")
	if got := cookieValue(t, ctx); got != "" {
		t.Errorf("got cookie %q for a mode the switch does not offer, want none", got)
	}
}

// A seeded switch on the server never opens browser storage, so a request
// cannot write the store another request reads.
func TestSeededModeToggleIsReadOnly(t *testing.T) {
	var mode *ModeToggle
	testkit.Mount(t, func(ctx context.Context) h.Node {
		mode = NewModeToggle(WithMode(ctx, "dark"), ModeToggleOpts{Cookie: testModeCookie})
		return mode.Node(ctx)
	})
	mode.Set("light")
	if got := mode.Preference()(rx.Untracked()); got != "dark" {
		t.Errorf("got preference %q after Set on the server, want the seed dark", got)
	}
}

func TestCookieOptionsAreThePublishedAttributes(t *testing.T) {
	got := cookieOptions(modeCookieMaxAge)
	if got.Path != "/" || got.MaxAge != 31536000 || !got.HasMaxAge || got.SameSite != storage.SameSiteLax {
		t.Errorf("got %+v, want Path /, one year, SameSite=Lax", got)
	}
	if got.Secure {
		t.Error("got Secure off the browser, want it only on https in the browser")
	}
}

func TestValidCookieName(t *testing.T) {
	for _, tc := range []struct {
		name string
		want bool
	}{
		{"gwfw-mode", true},
		{"mode_1.v2", true},
		{"", false},
		{"bad name", false},
		{"semi;colon", false},
		{"eq=sign", false},
		{"quote\"", false},
		{"tab\t", false},
		{"ünicode", false},
	} {
		if got := validCookieName(tc.name); got != tc.want {
			t.Errorf("validCookieName(%q) = %v, want %v", tc.name, got, tc.want)
		}
	}
}

// A cookie name the browser would refuse is reported in development, and the
// toggle writes nothing under it.
func TestModeToggleWarnsAboutAnInvalidCookieName(t *testing.T) {
	if !ds.Dev {
		t.Skip("warnings exist only in development builds")
	}
	restore := ds.SetWarnSink(nil)
	defer restore()
	testkit.Mount(t, func(ctx context.Context) h.Node {
		return NewModeToggle(ctx, ModeToggleOpts{Cookie: "bad name"}).Node(ctx)
	})
	found := false
	for _, w := range ds.Warnings() {
		found = found || strings.Contains(w, `Cookie "bad name" is not a cookie name`)
	}
	if !found {
		t.Errorf("got warnings %q, want one naming the cookie", ds.Warnings())
	}
}
