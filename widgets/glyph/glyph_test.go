//go:build !js

package glyph

import (
	"context"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/app"
	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// render returns the server-rendered HTML of a glyph in a locale.
func render(t *testing.T, locale string, o Opts) string {
	t.Helper()
	ctx := context.Background()
	if locale != "" {
		bundle := i18n.NewBundle("en")
		ctx = i18n.WithBundle(ctx, bundle)
		ctx = i18n.WithLocale(ctx, locale)
	}
	return app.RenderNodeSSR(ctx, Glyph(ctx, o), css.NewSink(), nil, nil)
}

func TestLabelExposesAnImage(t *testing.T) {
	out := render(t, "", Opts{Symbol: Close, Label: kit.Lit("Close")})
	for _, want := range []string{`data-glyph="close"`, `role="img"`, `aria-label="Close"`, `data-cat="navigation"`} {
		if !strings.Contains(out, want) {
			t.Errorf("got %s, want it to contain %s", out, want)
		}
	}
	if strings.Contains(out, `aria-hidden`) {
		t.Errorf("a labelled glyph is hidden from assistive technology: %s", out)
	}
}

func TestDecorativeIsHiddenFromAssistiveTechnology(t *testing.T) {
	for name, o := range map[string]Opts{
		"decorative":  {Symbol: Menu, Decorative: true, Label: kit.Lit("Menu")},
		"without any": {Symbol: Menu},
	} {
		out := render(t, "", o)
		if !strings.Contains(out, `aria-hidden="true"`) || strings.Contains(out, `role="img"`) {
			t.Errorf("%s: got %s, want aria-hidden and no role", name, out)
		}
	}
}

func TestSizeAndInline(t *testing.T) {
	if out := render(t, "", Opts{Symbol: Menu, Decorative: true}); !strings.Contains(out, `data-size="md"`) {
		t.Errorf("got %s, want the control size attribute", out)
	}
	out := render(t, "", Opts{Symbol: Menu, Decorative: true, Inline: true})
	if !strings.Contains(out, `data-inline=""`) || strings.Contains(out, "data-size=") {
		t.Errorf("got %s, want data-inline and no size attribute", out)
	}
}

func TestActiveStateAndTrigger(t *testing.T) {
	on := rx.Const(true)
	out := render(t, "", Opts{Symbol: Menu, Decorative: true, Active: on, Trigger: OnActive, Anim: AnimSpecial})
	for _, want := range []string{`data-active="true"`, `data-trigger="active"`, `data-anim="special"`} {
		if !strings.Contains(out, want) {
			t.Errorf("got %s, want it to contain %s", out, want)
		}
	}
	off := rx.Const(false)
	if out := render(t, "", Opts{Symbol: Menu, Decorative: true, Active: off}); !strings.Contains(out, `data-active="false"`) {
		t.Errorf("got %s, want data-active false", out)
	}
	if out := render(t, "", Opts{Symbol: Close, Decorative: true}); strings.Contains(out, "data-active") {
		t.Errorf("a glyph without Active has the attribute: %s", out)
	}
}

func TestMirrorFollowsTheSymbolUnlessOverridden(t *testing.T) {
	if out := render(t, "", Opts{Symbol: ArrowRight, Decorative: true}); !strings.Contains(out, "data-mirror=") {
		t.Errorf("arrow-right does not mirror by default: %s", out)
	}
	if out := render(t, "", Opts{Symbol: Close, Decorative: true}); strings.Contains(out, "data-mirror") {
		t.Errorf("close mirrors by default: %s", out)
	}
	no, yes := false, true
	if out := render(t, "", Opts{Symbol: ArrowRight, Decorative: true, MirrorRTL: &no}); strings.Contains(out, "data-mirror") {
		t.Errorf("MirrorRTL false still mirrors: %s", out)
	}
	if out := render(t, "", Opts{Symbol: Close, Decorative: true, MirrorRTL: &yes}); !strings.Contains(out, "data-mirror=") {
		t.Errorf("MirrorRTL true does not mirror: %s", out)
	}
}

func TestMirrorReadsTheLocale(t *testing.T) {
	o := Opts{Symbol: ArrowRight, Decorative: true}
	if out := render(t, "ar", o); !strings.Contains(out, `data-mirror="true"`) {
		t.Errorf("in Arabic got %s, want data-mirror true", out)
	}
	if out := render(t, "en", o); !strings.Contains(out, `data-mirror="false"`) {
		t.Errorf("in English got %s, want data-mirror false", out)
	}
}

func TestOptionsBecomeAttributes(t *testing.T) {
	out := render(t, "", Opts{
		Symbol: Home, Decorative: true, Weight: Thin, Tone: Cobalt, AccentTone: Red,
		Anim: AnimSpecial, Trigger: OnHover, Speed: Fast,
	})
	for _, want := range []string{`data-weight="thin"`, `data-tone="cobalt"`, `data-accent="red"`, `data-anim="special"`, `data-trigger="hover"`, `data-speed="fast"`, `pathLength="1"`, `data-p="door"`} {
		if !strings.Contains(out, want) {
			t.Errorf("got %s, want it to contain %s", out, want)
		}
	}
}

func TestReactiveOptionsBind(t *testing.T) {
	weight := func(*rx.Track) Weight { return Bold }
	out := render(t, "", Opts{Symbol: Close, Decorative: true, WeightFn: weight, Tone: Red})
	if !strings.Contains(out, `data-weight="bold"`) {
		t.Errorf("got %s, want the reactive weight", out)
	}
	if !strings.Contains(out, `data-tone="red"`) {
		t.Errorf("got %s, want the static tone alongside", out)
	}
}

func TestNilSymbolRendersAnEmptyFrame(t *testing.T) {
	out := render(t, "", Opts{Decorative: true})
	if strings.Contains(out, "<path") || strings.Contains(out, "<circle") {
		t.Errorf("a nil symbol drew shapes: %s", out)
	}
}

func TestDescribeReportsTheSymbol(t *testing.T) {
	d := Menu.Describe()
	if d.Name != "menu" || d.Category != CatNavigation || !d.Stateful || d.Mirrors || d.Special == "" {
		t.Errorf("got %+v, want the menu symbol", d)
	}
	if got := (*Symbol)(nil).Describe(); got != (Description{}) {
		t.Errorf("got %+v for a nil symbol, want the zero description", got)
	}
}

// Globals carries the CSS of the symbols it is given and no other glyph's.
func TestGlobalsHoldOnlyTheSymbolsGiven(t *testing.T) {
	cssOf := func(symbols ...*Symbol) string { return css.RenderGlobalCSS(Globals(symbols...)) }
	if got := cssOf(); strings.Contains(got, `data-glyph="menu"][data-anim="special"]`) {
		t.Error("Globals() with no symbols holds the menu animation")
	}
	if got := cssOf(Menu); !strings.Contains(got, `svg[data-glyph="menu"][data-anim="special"]`) {
		t.Error("Globals(Menu) lacks the menu animation")
	}
	if got := cssOf(Menu); strings.Contains(got, `data-glyph="close"`) {
		t.Error("Globals(Menu) holds the close rules")
	}
	if got := cssOf(Menu); !strings.Contains(got, "@keyframes glyph-menu-top") {
		t.Error("Globals(Menu) lacks the menu keyframes")
	}
}

func TestCustomSymbolRendersAndAnimates(t *testing.T) {
	custom := New("my-wallet",
		Path("M18 9V5H6a2 2 0 0 0 0 4h14v11H6z", WithPart("body")),
		Circle(16, 13, 1.2, WithFill(), WithAccent()),
		Rect(4, 4, 2, 2, 0.5),
		Group("extra", Path("M2 2h1")),
	)
	if d := custom.Describe(); d.Name != "my-wallet" || d.Special == "" {
		t.Errorf("got %+v, want name my-wallet and special description", d)
	}
	out := render(t, "", Opts{
		Symbol: custom, Decorative: true, Weight: Bold, Tone: Emerald,
		Anim: AnimDraw, Trigger: OnHover,
	})
	for _, want := range []string{
		`data-glyph="my-wallet"`, `data-weight="bold"`, `data-tone="emerald"`,
		`data-anim="draw"`, `data-trigger="hover"`, `pathLength="1"`,
		`data-p="body"`, `data-fill=""`, `data-accent-part=""`, `data-p="extra"`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("got %s, want it to contain %s", out, want)
		}
	}
	if cssOut := css.RenderGlobalCSS(Globals(custom)); !strings.Contains(cssOut, `svg[data-glyph="my-wallet"][data-anim="special"]`) {
		t.Errorf("Globals(custom) missing special animation rule: %s", cssOut)
	}
}
