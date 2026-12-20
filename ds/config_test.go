package ds

import (
	"slices"
	"testing"
)

func TestDeclarationChecks(t *testing.T) {
	const list = " ; --gap: 1rem; field-sizing: content; -webkit-touch-callout: default; gap: var(--gap); "
	if got := len(Decl(list)); got != 4 {
		t.Fatalf("got %d rules, want 4", got)
	}
	for _, invalid := range []string{
		"colour: green", "display", "field-sizing:", "-webkit-touch-callout",
		"field-sizing: content}", "-webkit-touch-callout: url(bad)",
	} {
		t.Run(invalid, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Errorf("Decl(%q) returned, want validation panic", invalid)
				}
			}()
			Decl(invalid)
		})
	}
}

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
		{"--fw-cobalt", "light", teal.Light},
		{"--fw-cobalt", "dark", teal.Dark},
		{"--fw-red", "dark", "#B00020"}, // an empty Dark takes Light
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
