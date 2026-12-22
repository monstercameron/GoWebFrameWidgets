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

func TestSkipLinkIsAnAnchorToItsTarget(t *testing.T) {
	tests := []struct {
		name string
		opts SkipLinkOpts
		want []string
	}{
		{"defaults to main", SkipLinkOpts{Label: kit.Lit("Skip to content")}, []string{`<a`, `href="#main"`, "Skip to content"}},
		{"target with a hash", SkipLinkOpts{Target: "#article", Label: kit.Lit("Skip to article")}, []string{`href="#article"`, "Skip to article"}},
		{"target by ID", SkipLinkOpts{Target: "results", Label: kit.Lit("Skip")}, []string{`href="#results"`}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dom := testkit.Mount(t, func(ctx context.Context) h.Node { return SkipLink(ctx, tt.opts) })
			html := dom.HTML()
			for _, want := range tt.want {
				if !strings.Contains(html, want) {
					t.Errorf("got %q, want %q", html, want)
				}
			}
			if strings.Contains(html, "<button") {
				t.Errorf("got a button in %q, want an anchor that works without JavaScript", html)
			}
		})
	}
}

func TestAppShellSkipLinkPointsAtMain(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return AppShell(ctx, AppShellOpts{Common: kit.Common{ID: "page"}, Main: func(context.Context) h.Node { return h.T("Body") }})
	})
	html := dom.HTML()
	if !strings.Contains(html, `href="#page-main"`) || !strings.Contains(html, `id="page-main"`) {
		t.Errorf("got %q, want the skip link to point at the main landmark", html)
	}
}
