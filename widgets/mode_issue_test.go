//go:build !js || !wasm

package widgets

import (
	"context"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"
	"github.com/monstercameron/GoWebFrameWerks/web/storage"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func TestModeToggleSystemPreferenceChoice(t *testing.T) {
	var mode *ModeToggle
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		mode = NewModeToggle(ctx, ModeToggleOpts{ShowSystem: true, Segmented: true})
		return mode.Node(ctx)
	})
	if got := mode.Preference()(rx.Untracked()); got != "" {
		t.Fatalf("got preference %q, want system", got)
	}
	buttons := dom.QueryAll("button")
	if len(buttons) != 4 {
		t.Fatalf("got %d mode choices, want three modes and system", len(buttons))
	}
	buttons[3].Click()
	if got := mode.Preference()(rx.Untracked()); got != "" {
		t.Errorf("got preference %q, want system after selection", got)
	}
	mode.Set("dark")
	if got := mode.Preference()(rx.Untracked()); got != "dark" {
		t.Errorf("got preference %q, want dark", got)
	}
}

func TestModeToggleDisabledBarIgnoresActivation(t *testing.T) {
	disabled := rx.New(true)
	changed := 0
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return NewModeToggle(ctx, ModeToggleOpts{Common: kit.Common{ID: "reg-mode", Disabled: disabled.Get}, Bar: true, IconOnly: true, OnChange: func(string) { changed++ }}).Node(ctx)
	})
	button := dom.QueryAll("#reg-mode")[0]
	button.Click()
	button.KeyDown("Enter")
	if changed != 0 {
		t.Errorf("got %d changes, want disabled bar to ignore activation", changed)
	}
	if _, ok := button.Attr("disabled"); !ok {
		t.Error("got enabled bar button, want disabled")
	}
}

// Root must paint the page in the mode in effect; a switch outside it changes nothing.
func TestModeRootPaintsThePageInTheChosenMode(t *testing.T) {
	var mode *ModeToggle
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		mode = NewModeToggle(ctx, ModeToggleOpts{})
		return mode.Root(h.P(h.ID("page"), h.T("Page")))
	})
	roots := dom.QueryAll("[data-theme]")
	if len(roots) != 1 {
		t.Fatalf("got %d elements with data-theme, want the root", len(roots))
	}
	if got, _ := roots[0].Attr("data-theme"); got != "light" {
		t.Errorf("got data-theme %q, want light before any choice", got)
	}
	if len(dom.QueryAll("[data-theme] #page")) != 1 {
		t.Error("got the page outside the root, want it inside")
	}
	var painted strings.Builder
	for _, rule := range modeRoot.Sheet().StyleEntries() {
		painted.WriteString(strings.ReplaceAll(rule.CSS, " ", ""))
	}
	for _, want := range []string{"background:var(--fw-bg)", "color:var(--fw-fg)", "color-scheme:var(--fw-color-scheme)", "min-block-size:var(--fw-size-viewport)", "font-family:var(--fw-font-body)"} {
		if !strings.Contains(painted.String(), want) {
			t.Errorf("root lacks %q", want)
		}
	}
}

func TestModeToggleOnLoadReportsStoredChoice(t *testing.T) {
	for _, tc := range []struct {
		name, stored string
	}{{"stored choice", "dark"}, {"following the system", ""}} {
		t.Run(tc.name, func(t *testing.T) {
			var loaded []string
			var changed int
			testkit.Mount(t, func(ctx context.Context) h.Node {
				if tc.stored != "" {
					storage.LocalSignal(ctx, DefaultModeKey, "").Set(tc.stored)
				}
				return NewModeToggle(ctx, ModeToggleOpts{OnLoad: func(mode string) { loaded = append(loaded, mode) }, OnChange: func(string) { changed++ }}).Node(ctx)
			})
			if len(loaded) != 1 || loaded[0] != tc.stored {
				t.Errorf("got OnLoad calls %q, want one call with %q", loaded, tc.stored)
			}
			if changed != 0 {
				t.Errorf("got %d OnChange calls at hydration, want none", changed)
			}
		})
	}
}
