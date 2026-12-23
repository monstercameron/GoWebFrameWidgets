package ds

import (
	"slices"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/css"
)

func TestConfigZeroChangesNothing(t *testing.T) {
	if got := (Config{}).Overrides(); len(got) != 0 {
		t.Fatalf("Config{}.Overrides() = %v, want none", got)
	}
	for _, mode := range []string{"light", "dark", "contrast"} {
		for _, name := range Configurable() {
			tok := stock(name)
			if tok == nil {
				t.Fatalf("Configurable() lists %s, which is not a token", name)
			}
			if got, want := (Config{}).ValueIn(name, mode), pick(*tok, mode); got != want {
				t.Errorf("Config{}.ValueIn(%s, %s) = %q, want %q", name, mode, got, want)
			}
		}
	}
}

func TestConfigValues(t *testing.T) {
	teal := Accents[1].Colour
	c := Config{
		Accent:  teal,
		Signal:  Pair{Light: "#B00020"},
		Corners: CornersRound,
		Density: DensityCompact,
		Fonts:   Fonts{Code: "monospace"},
		Tokens:  []Token{{Name: "--fw-bg", Light: "#FFFFFF"}},
	}
	tests := []struct {
		name, mode, want string
	}{
		// Accent and Signal set the role tokens; the palette colours keep their values.
		{"--fw-blue", "light", teal.Light},
		{"--fw-blue", "dark", teal.Dark},
		{"--fw-cobalt", "light", stock("--fw-cobalt").Light},
		{"--fw-cobalt", "dark", stock("--fw-cobalt").Dark},
		{"--fw-signal", "dark", "#B00020"}, // an empty Dark takes Light
		{"--fw-red", "dark", stock("--fw-red").Dark},
		{"--fw-radius-md", "light", "14px"},
		{"--fw-radius-md", "contrast", "14px"},
		{"--fw-control-px-md", "dark", "0.7rem"},
		{"--fw-font-code", "light", "monospace"},
		{"--fw-font-display", "light", stock("--fw-font-display").Light},
		{"--fw-bg", "dark", "#FFFFFF"},
	}
	for _, tc := range tests {
		t.Run(tc.name+"/"+tc.mode, func(t *testing.T) {
			if got := c.ValueIn(tc.name, tc.mode); got != tc.want {
				t.Errorf("ValueIn(%s, %s) = %q, want %q", tc.name, tc.mode, got, tc.want)
			}
		})
	}
	// The contrast mode keeps its own accent and background.
	for _, name := range []string{"--fw-cobalt", "--fw-bg"} {
		if got, want := c.ValueIn(name, "contrast"), contrast[name]; got != want {
			t.Errorf("ValueIn(%s, contrast) = %q, want the stock contrast %q", name, got, want)
		}
	}
}

func TestConfigUnknownTokenPanics(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("Overrides with an unknown token did not panic")
		}
	}()
	Config{Tokens: []Token{{Name: "--fw-nope", Light: "1"}}}.Overrides()
}

func TestConfigTablesAreComplete(t *testing.T) {
	if len(Accents) < 2 {
		t.Fatalf("got %d accents, want at least 2", len(Accents))
	}
	if Accents[0].Colour.Light != stock("--fw-cobalt").Light || Accents[0].Colour.Dark != stock("--fw-cobalt").Dark {
		t.Errorf("the first accent is %v, want the stock --fw-cobalt", Accents[0].Colour)
	}
	for _, c := range []Corners{CornersSoft, CornersRound} {
		for _, d := range []Density{DensityCompact, DensityComfortable, DensityTouch} {
			for _, o := range (Config{Corners: c, Density: d}).Overrides() {
				if !slices.Contains(Configurable(), o.Name) || o.Light == "" {
					t.Errorf("Corners %d, Density %d sets %s = %q", c, d, o.Name, o.Light)
				}
			}
		}
	}
	if Signals[0].Colour.Light != stock("--fw-red").Light || Signals[0].Colour.Dark != stock("--fw-red").Dark {
		t.Errorf("the first signal is %v, want the stock --fw-red", Signals[0].Colour)
	}
	if SystemFonts.Display == "" || SystemFonts.Body == "" || SystemFonts.Code == "" {
		t.Errorf("SystemFonts = %+v, want three stacks", SystemFonts)
	}
}

func TestTouchDensityIsFingerSized(t *testing.T) {
	for _, tc := range []struct{ token, want string }{
		{"--fw-control-icon", "2.75rem"},
		{"--fw-control-icon-sm", "2.5rem"},
		{"--fw-control-icon-lg", "3.25rem"},
	} {
		if got := (Config{Density: DensityTouch}).ValueIn(tc.token, "light"); got != tc.want {
			t.Errorf("%s under DensityTouch got %q, want %q", tc.token, got, tc.want)
		}
		if got := (Config{}).ValueIn(tc.token, "light"); got == tc.want {
			t.Errorf("%s in the stock density is already %q; DensityTouch changes nothing", tc.token, got)
		}
	}
}

// The document reset is in the reset layer, so an application rule beats it.
func TestGlobalsResetTheDocument(t *testing.T) {
	out := css.RenderGlobalCSS(Globals())
	for _, want := range []struct{ layer, rule string }{
		{"fw-reset", "body{margin:0}"},
		{"fw-reset", "img{max-inline-size:100%;block-size:auto}"},
		{"fw-reset", ":target{scroll-margin-top:var(--w-bar-margin, var(--fw-size-bar))}"},
	} {
		if !layerContains(out, want.layer, want.rule) {
			t.Errorf("Globals() lacks %s in layer %s", want.rule, want.layer)
		}
	}
}

// A sticky NavBar gives the page its scroll padding, and what keeps a distance of
// its own from a bar then keeps none, so that the room does not count twice.
func TestGlobalsKeepRoomUnderAStickyNavBar(t *testing.T) {
	out := css.RenderGlobalCSS(Globals())
	for _, rule := range []string{
		":root:has([data-navbar-sticky]){--w-bar-margin:0rem;scroll-padding-top:calc(var(--w-navbar-height, var(--fw-size-bar)) + var(--fw-space-sm))}",
		`[dir="rtl"]{--w-dir:-1}`, `[dir="ltr"]{--w-dir:1}`,
	} {
		if !layerContains(out, "fw-base", rule) {
			t.Errorf("Globals() lacks %s in layer fw-base", rule)
		}
	}
}

// Signal re-colours the danger and current-mark role without touching the
// palette red that charts use.
func TestSignalLeavesThePaletteRed(t *testing.T) {
	c := Config{Signal: Pair{Light: "#B00020"}}
	if got := c.ValueIn("--fw-signal", "light"); got != "#B00020" {
		t.Errorf("--fw-signal = %q, want the configured signal", got)
	}
	if got := stock("--fw-bar-accent").Light; got != "var(--fw-signal)" {
		t.Errorf("--fw-bar-accent = %q, want it to read --fw-signal", got)
	}
	if got, want := c.ValueIn("--fw-red", "light"), stock("--fw-red").Light; got != want {
		t.Errorf("--fw-red = %q, want the palette %q", got, want)
	}
	out := css.RenderGlobalCSS(c.Globals())
	if !strings.Contains(out, "--fw-signal:#B00020") || !strings.Contains(out, "--fw-red:"+stock("--fw-red").Light) {
		t.Errorf("Config{Signal}.Globals() does not set --fw-signal alone")
	}
}

// The canvas takes the mode of the page inside it: each mode sets the
// canvas variables on the document element, keyed on the data-page and data-theme
// that a ModeToggle Root renders, and the document element paints with them. A
// data-theme alone (a control or a toast with its own mode) does not match.
func TestGlobalsPaintTheCanvasOfEachMode(t *testing.T) {
	out := css.RenderGlobalCSS(Globals())
	for _, want := range []struct{ layer, rule string }{
		{"fw-reset", ":root{background:var(--w-canvas-bg, var(--fw-bg));color:var(--w-canvas-fg, var(--fw-fg));color-scheme:var(--w-canvas-color-scheme, var(--fw-color-scheme))}"},
		{"fw-tokens", `:root:has([data-page][data-theme="dark"]){--w-canvas-bg:#1F2427`},
		{"fw-tokens", `:root:has([data-page][data-theme="contrast"]){--w-canvas-bg:#000000`},
		{"fw-tokens", `:root:has([data-page][data-theme="light"]){--w-canvas-bg:#E8ECEA`},
	} {
		if !layerContains(out, want.layer, want.rule) {
			t.Errorf("Globals() lacks %s in layer %s", want.rule, want.layer)
		}
	}
	if strings.Contains(out, "html:has") {
		t.Error("Globals() still uses the html:has rule that base.css used to carry")
	}
}

// layerContains reports whether a block of the layer holds rule. Frameworks
// from v1.20.0 merge neighbouring blocks of one layer.
func layerContains(out, layer, rule string) bool {
	for {
		_, rest, ok := strings.Cut(out, "@layer "+layer+"{")
		if !ok {
			return false
		}
		depth, end := 1, 0
		for end < len(rest) && depth > 0 {
			switch rest[end] {
			case '{':
				depth++
			case '}':
				depth--
			}
			end++
		}
		if strings.Contains(rest[:end], rule) {
			return true
		}
		out = rest[end:]
	}
}
