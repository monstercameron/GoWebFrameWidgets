package ds

import (
	"slices"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/rx"
)

func TestValidateNamesEachProblem(t *testing.T) {
	tests := []struct {
		name string
		c    Config
		want []string // a part of each error; empty means valid
	}{
		{"zero", Config{}, nil},
		{"full", Config{Accent: Accents[1].Colour, Signal: Pair{Light: "rebeccapurple", Dark: "oklch(70% 0.1 200)"}, Corners: CornersRound, Density: DensityTouch, Fonts: SystemFonts,
			Breakpoints: Breakpoints{MD: "40rem"}, Tokens: []Token{{Name: "--fw-bg", Light: "#fff"}}, Extra: []Token{{Name: "--app-x", Light: "1px"}}}, nil},
		{"not a colour", Config{Accent: Pair{Light: "bluish", Dark: "#12345"}}, []string{"Config.Accent.Light", "Config.Accent.Dark"}},
		{"injection", Config{Signal: Pair{Light: "red;} body{display:none"}}, []string{"Config.Signal.Light"}},
		{"dark only", Config{Accent: Pair{Dark: "red"}}, []string{"no Light"}},
		{"ranges", Config{Corners: 9, Density: -1}, []string{"Config.Corners", "Config.Density"}},
		{"font", Config{Fonts: Fonts{Body: "a; b"}}, []string{"Config.Fonts.Body"}},
		{"breakpoint", Config{Breakpoints: Breakpoints{MD: "40px"}}, []string{"--fw-bp-md"}},
		{"tokens", Config{Tokens: []Token{{Name: "--fw-nope", Light: "1px"}, {Name: "--fw-bp-md", Light: "1rem"}, {Name: "--fw-bg"}, {Name: "--fw-fg", Light: "{"}}},
			[]string{"--fw-nope", "Config.Breakpoints", "--fw-bg has no Light", "--fw-fg"}},
		{"extra", Config{Extra: []Token{{Name: "app", Light: "1px"}, {Name: "--app-a", Light: "url(x)"}, {Name: "--app-a", Light: "1px"}}},
			[]string{"not a custom property name", "safe CSS value", "more than once"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.c.Validate()
			if len(tc.want) == 0 {
				if err != nil {
					t.Fatalf("Validate() = %v, want nil", err)
				}
				return
			}
			if err == nil {
				t.Fatal("Validate() = nil, want an error")
			}
			if got := strings.Count(err.Error(), "\n") + 1; got != len(tc.want) {
				t.Errorf("got %d errors, want %d: %v", got, len(tc.want), err)
			}
			for _, part := range tc.want {
				if !strings.Contains(err.Error(), part) {
					t.Errorf("Validate() = %v, want it to mention %q", err, part)
				}
			}
		})
	}
}

func TestIsColour(t *testing.T) {
	for v, want := range map[string]bool{"#abc": true, "#ABCD": true, "#a1b2c3": true, "#a1b2c3d4": true, "Red": true, "transparent": true,
		"rgb(1 2 3 / 50%)": true, "var(--app-brand)": true, "color-mix(in srgb, red 10%, var(--x))": true,
		"": false, "#ab": false, "#ggg": false, "12px": false, "calc(1px)": false, "rgb()": false, "rgb(1) rgb(2)": false, "red blue": false, "url(x)": false} {
		if got := isColour(v); got != want {
			t.Errorf("isColour(%q) = %v, want %v", v, got, want)
		}
	}
}

// reader returns the values that Bind's items evaluate to. tests/browser/theme.mjs
// checks the items themselves on a page.
func reader(cfg rx.Getter[Config], mode rx.Getter[string]) func(string) string {
	b := newBinding(cfg, mode)
	return func(name string) string { return b.value(rx.Untracked(), name) }
}

func TestBindFollowsTheConfigurationAndTheMode(t *testing.T) {
	cfg := rx.NewEqual(Config{Tokens: []Token{{Name: "--fw-bg", Light: "#FAFAFA", Dark: "#050505"}}}, Config.Equal)
	mode := rx.New("light")
	value := reader(cfg.Get, mode.Get)
	check := func(step, name, want string) {
		t.Helper()
		if got := value(name); got != want {
			t.Errorf("%s: %s = %q, want %q", step, name, got, want)
		}
	}
	check("start", "--fw-focus", Config{}.ValueIn("--fw-focus", "light"))
	check("start", "--fw-bg", "#FAFAFA")
	next := Config{Accent: Pair{Light: "#0F6B6B", Dark: "#5CC8C0"}, Corners: CornersRound}
	cfg.Set(next)
	check("accent", "--fw-focus", "#0F6B6B")
	check("dropped token", "--fw-bg", Config{}.ValueIn("--fw-bg", "light"))
	for _, tok := range Derived() {
		check("derived", tok.Name, next.ValueIn(tok.Name, "light"))
	}
	mode.Set("dark")
	check("dark", "--fw-focus", "#5CC8C0")
	mode.Set("contrast")
	check("contrast", "--fw-focus", Config{}.ValueIn("--fw-focus", "contrast"))
}

func TestBindKeepsTheLastGoodConfiguration(t *testing.T) {
	var warned []string
	defer SetWarnSink(func(m string) { warned = append(warned, m) })()
	cfg := rx.NewEqual(Config{Accent: Pair{Light: "teal"}}, Config.Equal)
	value := reader(cfg.Get, nil)
	if got := value("--fw-focus"); got != "teal" {
		t.Fatalf("--fw-focus = %q, want teal", got)
	}
	cfg.Set(Config{Accent: Pair{Light: "te;al"}})
	if got := value("--fw-focus"); got != "teal" {
		t.Errorf("after a bad colour: --fw-focus = %q, want the last good one, teal", got)
	}
	cfg.Set(Config{Tokens: []Token{{Name: "--fw-bg", Light: "#fff"}}})
	value("--fw-focus")
	if Dev && (!slices.ContainsFunc(warned, func(m string) bool { return strings.Contains(m, "last good configuration") }) ||
		!slices.ContainsFunc(warned, func(m string) bool { return strings.Contains(m, "does not apply --fw-bg") })) {
		t.Errorf("warnings = %q, want one for the bad colour and one for the late token", warned)
	}
}
