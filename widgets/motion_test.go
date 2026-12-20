//go:build !js || !wasm

package widgets

import (
	"context"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// Check the compiled rules because the reset layer cannot override component
// transitions, and attribute selectors can outrank a reduced-motion rule.
func TestMotionPreferences(t *testing.T) {
	for name, sheet := range map[string]css.Sheet{
		"button": plainButton(css.Decls("padding: 0")), "accordion": accMark.Sheet(), "tree": treeMark.Sheet(),
		"carousel": carouselMark.Sheet(), "sort": sortMark.Sheet(), "drop": dropIcon.Sheet(),
		"mode": modeBar.Sheet(), "navigation": navBarLink.Sheet(), "palette": paletteIn.Sheet(),
		"step": stepDot.Sheet(), "lamp": statsLamp.Sheet(), "spinner": spinnerRing.Sheet(), "skeleton": bone.Sheet(),
		"calendar": calDay.Sheet(), "range": rangeDay.Sheet(), "menu": menuRow.Sheet(),
		"row": tableRow.Sheet(), "rail": railItem.Sheet(), "tag": tagBox.Sheet(),
		"virtual": virtualOption.Sheet(), "list": listItem.Sheet(), "index": indexRow.Sheet(),
		"card": cardStyle.Sheet(), "split": splitHandle.Sheet(), "stat": statDelta.Sheet(),
		"breadcrumbs": crumbLink.Sheet(), "zone": dropStyle.Sheet(), "tree row": treeRow.Sheet(),
	} {
		t.Run(name, func(t *testing.T) {
			var transition, animation, calm bool
			for _, rule := range sheet.StyleEntries() {
				s := strings.ReplaceAll(rule.CSS, " ", "")
				if strings.Contains(s, ":hover{") && !strings.Contains(s, "(hover:hover)") {
					t.Errorf("got unguarded hover %q, want a hover-capable pointer", s)
				}
				if strings.Contains(s, "transition:var(--fw-transition-") {
					transition = true
					if !strings.Contains(s, "(prefers-reduced-motion:no-preference)") {
						t.Errorf("got unguarded transition %q, want a motion preference check", s)
					}
				}
				if strings.Contains(s, "(prefers-reduced-motion:reduce)") && strings.Contains(s, "animation:none") {
					calm = true
				}
				if strings.Contains(s, "animation:var(") {
					animation = true
				}
			}
			if !transition && !animation {
				t.Error("got no motion, want token-driven feedback")
			}
			if animation && !calm {
				t.Error("got no reduced-motion override, want animation disabled")
			}
		})
	}
}

func TestStatLampOnlyFlashesOnChange(t *testing.T) {
	value, lit := rx.New("10"), rx.New(false)
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return StatGrid(ctx, StatGridOpts{Items: []StatItem{
			{Label: kit.Lit("Volume"), Value: kit.Fn(value.Get), Lamp: true},
			{Label: kit.Lit("Level"), Value: kit.Fn(value.Get), Lamp: true, Lit: lit.Get},
		}})
	})
	lamps := dom.QueryAll("[aria-hidden=true]")
	if len(lamps) != 2 {
		t.Fatalf("got %d lamps, want 2", len(lamps))
	}
	for _, tc := range []struct{ value, flash string }{
		{"10", ""}, {"11", "a"}, {"11", "a"}, {"12", "b"}, {"13", "a"},
	} {
		value.Set(tc.value)
		dom.Flush()
		if got, _ := lamps[0].Attr("data-flash"); got != tc.flash {
			t.Errorf("at %q got flash %q, want %q", tc.value, got, tc.flash)
		}
		if got, _ := lamps[1].Attr("data-flash"); got != "" {
			t.Errorf("got flash %q, want a steady indicator", got)
		}
	}
	lit.Set(true)
	dom.Flush()
	if got, _ := lamps[1].Attr("data-lit"); got != "true" {
		t.Errorf("got data-lit %q, want true", got)
	}
}

func TestCarouselMotionAndDisabled(t *testing.T) {
	synctest.Test(t, testCarouselMotionAndDisabled)
}

func withWidgetMessages(ctx context.Context) context.Context {
	b := i18n.NewBundle("en")
	b.AddCatalog("en", i18n.Catalog{Messages: CatalogEN()})
	return i18n.WithBundle(ctx, b)
}

func testCarouselMotionAndDisabled(t *testing.T) {
	disabled, current := rx.New(false), rx.New(0)
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Carousel(withWidgetMessages(ctx), CarouselOpts{
			Common: kit.Common{ID: "slides", Disabled: disabled.Get}, Label: kit.Lit("Readings"),
			Value: current, Autoplay: true, Interval: time.Second, NoArrows: true,
			Slides: []Slide{{Body: func(context.Context) h.Node { return h.T("A") }},
				{Body: func(context.Context) h.Node { return h.T("B") }}},
		})
	})
	env := dom.Env()
	viewport := dom.QueryAll("#slides-viewport")[0]
	play := dom.QueryAll("button")[0]
	dots := dom.QueryAll("button[aria-current]")
	if len(dots) != 2 {
		t.Fatalf("got %d slide buttons, want 2", len(dots))
	}
	advance := func() {
		t.Helper()
		<-time.After(time.Second)
		synctest.Wait()
		dom.Flush()
	}
	advance()
	if got := current.Peek(); got != 1 {
		t.Fatalf("got slide %d after autoplay, want 1", got)
	}
	env.SetReducedMotion(true)
	advance()
	if got := current.Peek(); got != 1 {
		t.Fatalf("got slide %d under reduced motion, want 1", got)
	}
	if _, ok := play.Attr("disabled"); !ok {
		t.Error("got enabled autoplay under reduced motion, want disabled")
	}
	if got, _ := viewport.Attr("aria-live"); got != "polite" {
		t.Errorf("got aria-live %q while paused, want polite", got)
	}
	dots[0].Click()
	if got := current.Peek(); got != 0 {
		t.Fatalf("got slide %d after manual selection, want 0", got)
	}
	disabled.Set(true)
	env.SetReducedMotion(false)
	if _, ok := dots[1].Attr("disabled"); !ok {
		t.Error("got enabled slide button, want disabled")
	}
	dots[1].Click()
	viewport.KeyDown("ArrowRight")
	advance()
	if got := current.Peek(); got != 0 {
		t.Fatalf("got slide %d while disabled, want 0", got)
	}
	disabled.Set(false)
	dom.Flush()
	viewport.KeyDown("ArrowRight")
	if got, _ := dots[1].Attr("aria-current"); got != "true" {
		t.Errorf("got aria-current %q after keyboard selection, want true", got)
	}
	env.AssertNoLeaks()
}

func TestTreeMarkerTracksDirectionAndExpansion(t *testing.T) {
	locale := rx.New("en")
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		ctx = i18n.WithLocaleSignal(ctx, locale)
		return Tree(ctx, TreeOpts{Label: kit.Lit("Files"), Nodes: []TreeItem{
			{ID: "dir", Label: kit.Lit("Directory"), Children: []TreeItem{{ID: "file", Label: kit.Lit("File")}}},
		}})
	})
	mark := dom.QueryAll("[data-point]")[0]
	check := func(want string) {
		t.Helper()
		dom.Flush()
		if got, _ := mark.Attr("data-point"); got != want {
			t.Errorf("got direction %q, want %q", got, want)
		}
	}
	check("right")
	locale.Set("ar")
	check("left")
	mark.Click()
	check("down")
	locale.Set("en")
	check("down")
	mark.Click()
	check("right")
}

func TestStepperActivePanel(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Stepper(withWidgetMessages(ctx), StepperOpts{Label: kit.Lit("Setup"), Steps: []Step{
			{Title: kit.Lit("Name"), Body: func(context.Context) h.Node { return h.Input(h.Type("text")) }},
			{Title: kit.Lit("Review"), Body: func(context.Context) h.Node { return h.P(h.T("Review")) }},
		}})
	})
	steps := dom.QueryAll("ol button")
	dots := dom.QueryAll("[data-state]")
	check := func(active int, first string) {
		t.Helper()
		for i, step := range steps {
			id, _ := step.Attr("aria-controls")
			targets := dom.QueryAll("#" + id)
			if len(targets) != 1 {
				t.Fatalf("got %d panels for %q, want 1", len(targets), id)
			}
			if _, inert := targets[0].Attr("inert"); inert != (i != active) {
				t.Errorf("got inert %t for step %d, want %t", inert, i, i != active)
			}
		}
		if got, _ := dots[0].Attr("data-state"); got != first {
			t.Errorf("got first step %q, want %q", got, first)
		}
	}
	check(0, "current")
	buttons := dom.QueryAll("button")
	buttons[len(buttons)-1].Click()
	check(1, "done")
	steps[0].Click()
	check(0, "current")
}

func TestCopyNoticeResetsWithoutSuccess(t *testing.T) {
	c := newCopier(nil)
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return h.Div(c.status(withWidgetMessages(ctx), kit.Common{}, kit.Lit("Done"), kit.Text{}))
	})
	for _, state := range []string{"", "failed", "", "ok", ""} {
		c.state.Set(state)
		dom.Flush()
		lines := dom.QueryAll("[role=status]")
		if state == "" {
			if len(lines) != 0 {
				t.Errorf("got %d notices at rest, want 0", len(lines))
			}
			continue
		}
		if len(lines) != 1 {
			t.Fatalf("got %d notices, want 1", len(lines))
		}
		want := "Done"
		if state == "failed" {
			want = CatalogEN()["wg.copyfail"]
		}
		if got := lines[0].Text(); got != want {
			t.Errorf("got copy notice %q, want %q", got, want)
		}
	}
}
