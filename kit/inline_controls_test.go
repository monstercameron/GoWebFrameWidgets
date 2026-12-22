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

func TestChipSlotsToneAndLongLabel(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Chip(ctx, ChipOpts{Common: Common{ID: "state"}, Label: Lit("Calibration complete"), Tone: ChipSuccess, Removable: true, OnRemove: func() {}, RemoveLabel: Lit("Remove calibration result"), MaxText: 8, Leading: func(context.Context) h.Node { return h.Span(h.TestID("avatar"), h.T("A")) }})
	})
	if !dom.ByTestID("avatar").Exists() || !strings.Contains(dom.HTML(), `data-tone="success"`) || !strings.Contains(dom.HTML(), "Calibration complete") {
		t.Fatalf("chip slots, tone, or full label missing: %s", dom.HTML())
	}
	if !dom.ByRole("button", "Remove calibration result").Exists() {
		t.Fatalf("remove override missing: %s", dom.HTML())
	}
}

func TestLinkTypedDownloadAndTarget(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Link(ctx, LinkOpts{Common: Common{ID: "download"}, Label: Lit("Export"), Href: "/report.csv", Download: "report.csv"})
	})
	link := dom.QueryAll("#download")[0]
	if got, _ := link.Attr("download"); got != "report.csv" {
		t.Errorf("download %q, want report.csv", got)
	}
	if _, ok := link.Attr("target"); ok {
		t.Error("default target should be omitted")
	}
}

func TestLinkStandaloneMarksEveryForm(t *testing.T) {
	for _, tt := range []struct {
		name string
		opts LinkOpts
		want string
	}{
		{"in a sentence", LinkOpts{Href: "/docs"}, ""},
		{"inherit alone", LinkOpts{Href: "/docs", Inherit: true}, ""},
		{"path", LinkOpts{Href: "/docs", Standalone: true}, "true"},
		{"with inherit", LinkOpts{Href: "/docs", Inherit: true, Standalone: true}, "true"},
		{"download", LinkOpts{Href: "/a.csv", Download: "a.csv", Standalone: true}, "true"},
		{"reactive", LinkOpts{HrefFn: rx.Const("/docs"), Standalone: true}, "true"},
		{"disabled", LinkOpts{Href: "/docs", Common: Common{Disabled: rx.Const(true)}, Standalone: true}, "true"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			o := tt.opts
			o.ID, o.Label = "standalone", Lit("Guide")
			dom := testkit.Mount(t, func(ctx context.Context) h.Node { return Link(ctx, o) })
			if got, _ := dom.QueryAll("#standalone")[0].Attr("data-standalone"); got != tt.want {
				t.Errorf("got data-standalone %q, want %q", got, tt.want)
			}
		})
	}
}

func TestKbdSequenceAndAccessibility(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Kbd(ctx, KbdOpts{Common: Common{ID: "shortcut", Description: Lit("Opens search")}, Steps: []KbdStep{{Keys: []string{"Ctrl", "+"}, Label: Lit("Control plus")}, {Keys: []string{"K"}, Label: Lit("K")}}})
	})
	if got := len(dom.QueryAll("#shortcut kbd")); got != 3 {
		t.Fatalf("got %d keycaps, want 3: %s", got, dom.HTML())
	}
	if !strings.Contains(dom.HTML(), "Control plus") || !strings.Contains(dom.HTML(), "Opens search") {
		t.Fatalf("spoken labels or description missing: %s", dom.HTML())
	}
}

func TestLinkNewTabPolicy(t *testing.T) {
	for _, tt := range []struct {
		name string
		opts LinkOpts
		rel  string
		hint bool
	}{
		{"explicit blank", LinkOpts{Target: LinkBlank}, "noopener noreferrer", true},
		{"external custom rel", LinkOpts{External: true, Rel: LinkNoFollow, NoMark: true}, "noopener noreferrer nofollow", true},
		{"existing protected rel", LinkOpts{External: true, Rel: LinkNoOpener}, "noopener noreferrer", true},
		{"target wins", LinkOpts{Target: LinkSelf, External: true, Rel: LinkExternalRel}, "external", false},
		{"download", LinkOpts{Target: LinkBlank, Download: "manual.pdf"}, "noopener noreferrer", false},
		{"parent", LinkOpts{Target: LinkParent, External: true}, "", false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			o := tt.opts
			o.Label = Lit("Manual")
			o.Href = "https://example.com/manual.pdf"
			dom := testkit.Mount(t, func(ctx context.Context) h.Node { return Link(ctx, o) })
			link := dom.QueryAll("a")[0]
			if got, _ := link.Attr("rel"); got != tt.rel {
				t.Errorf("rel = %q, want %q", got, tt.rel)
			}
			want := 0
			if tt.hint {
				want = 1
			}
			if got := strings.Count(link.Text(), "opens in a new tab"); got != want {
				t.Errorf("new-tab hints = %d, want %d", got, want)
			}
		})
	}
}

func TestKbdSingleSpokenLabelAndStepFallback(t *testing.T) {
	name := rx.New("Control plus")
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return h.Div(
			Kbd(ctx, KbdOpts{Common: Common{ID: "one"}, Keys: "Ctrl++", Label: Fn(name.Get)}),
			Kbd(ctx, KbdOpts{Common: Common{ID: "sequence"}, Platform: KbdPlatformMac, Steps: []KbdStep{Chord("Ctrl++", Fn(name.Get)), Chord("Meta+P", Text{})}}),
			Kbd(ctx, KbdOpts{Common: Common{ID: "override", AriaLabel: Fn(name.Get)}, Label: Lit("whole"), Steps: []KbdStep{Chord("Ctrl+P", Lit("step"))}}),
		)
	})
	if got := dom.QueryAll("#sequence kbd"); len(got) != 4 || got[0].Text() != "\u2303" || got[1].Text() != "+" || got[2].Text() != "\u2318" {
		t.Fatalf("unexpected keycaps: %s", dom.HTML())
	}
	for _, label := range []string{"Control plus", "Control mas"} {
		name.Set(label)
		dom.Flush()
		if got := strings.Count(dom.QueryAll("#one")[0].Text(), label); got != 1 {
			t.Errorf("single chord label repeated %d times", got)
		}
		if got := dom.QueryAll("#sequence")[0].Text(); !strings.HasSuffix(got, label+", Meta + P") {
			t.Errorf("sequence omitted a step: %q", got)
		}
		if got, _ := dom.QueryAll("#override")[0].Attr("aria-label"); got != label {
			t.Errorf("override = %q, want %q", got, label)
		}
	}
	if got := keycap("Meta", KbdPlatformWindows); got != "Win" {
		t.Errorf("Windows Meta = %q, want Win", got)
	}
}

func TestLinkHydratedDestinations(t *testing.T) {
	mux := router.New()
	mux.HandleIndex(func(ctx context.Context, _ *router.Context) h.Node {
		return h.Div(
			Link(ctx, LinkOpts{Href: "/docs", Label: Lit("Current tab")}),
			Link(ctx, LinkOpts{Href: "/docs", Target: LinkBlank, Label: Lit("New tab")}),
			Link(ctx, LinkOpts{Href: "/file.csv", Download: "file.csv", Label: Lit("Download")}),
		)
	})
	application := app.New(mux)
	ssr := testkit.RenderSSR(t, application, "/")
	if strings.Count(ssr.HTML, `href="/docs"`) != 2 || !strings.Contains(ssr.HTML, `href="/file.csv"`) {
		t.Fatalf("incorrect SSR destinations: %s", ssr.HTML)
	}
	dom := testkit.RoundTripHydrate(t, application, "/")
	links := dom.QueryAll("a")
	if len(links) != 3 {
		t.Fatalf("got %d anchors, want 3", len(links))
	}
	for i, want := range []string{"/docs", "/docs", "/file.csv"} {
		if got, _ := links[i].Attr("href"); got != want {
			t.Errorf("link %d href = %q, want %q", i, got, want)
		}
	}
}
