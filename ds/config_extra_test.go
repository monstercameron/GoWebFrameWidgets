package ds

import (
	"slices"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/css"
)

func TestExtraIsEmittedInEveryMode(t *testing.T) {
	c := Config{Extra: []Token{{Name: "--app-brand", Light: "#F5C400", Dark: "#F2C94C", Contrast: "#FFE14D"}}}
	out := css.RenderGlobalCSS(c.Globals())
	for _, block := range []struct{ selector, value string }{
		{":root", "#F5C400"},
		{`[data-theme="light"]`, "#F5C400"},
		{`[data-theme="dark"]`, "#F2C94C"},
		{`[data-theme="contrast"]`, "#FFE14D"},
	} {
		i := strings.Index(out, block.selector+"{")
		if i < 0 {
			t.Fatalf("Globals() has no %s block", block.selector)
		}
		end := strings.Index(out[i:], "}")
		if got := out[i : i+end]; !strings.Contains(got, "--app-brand:"+block.value) {
			t.Errorf("%s block lacks --app-brand:%s; block is %s", block.selector, block.value, got)
		}
	}
}

func TestExtraFallbacks(t *testing.T) {
	c := Config{Extra: []Token{
		{Name: "--app-plain", Light: "#111111"},
		{Name: "--app-dark", Light: "#222222", Dark: "#333333"},
	}}
	tests := []struct{ name, mode, want string }{
		{"--app-plain", "light", "#111111"},
		{"--app-plain", "dark", "#111111"},     // an empty Dark takes Light
		{"--app-plain", "contrast", "#111111"}, // and an empty Contrast takes Dark
		{"--app-dark", "light", "#222222"},
		{"--app-dark", "dark", "#333333"},
		{"--app-dark", "contrast", "#333333"}, // the contrast mode is dark
	}
	for _, tc := range tests {
		if got := c.ValueIn(tc.name, tc.mode); got != tc.want {
			t.Errorf("ValueIn(%s, %s) = %q, want %q", tc.name, tc.mode, got, tc.want)
		}
	}
}

func TestExtraStaysOutOfStockListings(t *testing.T) {
	c := Config{Extra: []Token{{Name: "--app-brand", Light: "#F5C400"}}}
	if got := c.Overrides(); len(got) != 0 {
		t.Errorf("Overrides() = %v, want none for an Extra-only Config", got)
	}
	if slices.Contains(Configurable(), "--app-brand") {
		t.Errorf("Configurable() lists --app-brand, an application token")
	}
}

func TestExtraBadDeclarationsPanic(t *testing.T) {
	tests := []struct {
		name  string
		extra []Token
	}{
		{"no prefix", []Token{{Name: "app-brand", Light: "#000"}}},
		{"single dash", []Token{{Name: "-app-brand", Light: "#000"}}},
		{"bare prefix", []Token{{Name: "--", Light: "#000"}}},
		{"space in name", []Token{{Name: "--app brand", Light: "#000"}}},
		{"injected rule", []Token{{Name: "--app;x", Light: "#000"}}},
		{"stock namespace", []Token{{Name: "--fw-brand", Light: "#000"}}},
		{"duplicate", []Token{{Name: "--app-brand", Light: "#000"}, {Name: "--app-brand", Light: "#FFF"}}},
		{"no light value", []Token{{Name: "--app-brand"}}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			defer func() {
				r := recover()
				if r == nil {
					t.Fatal("Globals() did not panic")
				}
				if msg, _ := r.(string); !strings.HasPrefix(msg, "ds: Config.Extra") {
					t.Errorf("panic = %v, want a message that names Config.Extra", r)
				}
			}()
			Config{Extra: tc.extra}.Globals()
		})
	}
}

func TestTokensPanicPointsToExtra(t *testing.T) {
	defer func() {
		r := recover()
		if msg, _ := r.(string); !strings.Contains(msg, "Config.Extra") {
			t.Fatalf("Tokens with an application name panicked with %v, want a message that points to Config.Extra", r)
		}
	}()
	Config{Tokens: []Token{{Name: "--app-brand", Light: "#000"}}}.Overrides()
}

func TestCustomName(t *testing.T) {
	for name, want := range map[string]bool{
		"--app-brand": true,
		"--a":         true,
		"--Brand_2":   true,
		"--1":         true,
		"app-brand":   false,
		"--":          false,
		"-app":        false,
		"--a b":       false,
		"--a;":        false,
		"--ü":         false,
	} {
		if got := customName(name); got != want {
			t.Errorf("customName(%q) = %v, want %v", name, got, want)
		}
	}
}
