package ds

import (
	"strings"
	"sync"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/css"
)

// restoreBreakpoints puts the stock breakpoints back when the test ends.
func restoreBreakpoints(t *testing.T) {
	t.Helper()
	Globals()
	t.Cleanup(func() { Globals() })
}

func TestStockBreakpointsAreUnchangedByAZeroConfig(t *testing.T) {
	restoreBreakpoints(t)
	if got := Value("--fw-bp-split"); got != "56.25rem" {
		t.Errorf("Value(--fw-bp-split) = %q, want the stock 56.25rem", got)
	}
	for _, tc := range []struct{ name, got, want string }{
		{"BelowMD", BelowMD, "(max-width: 47.99rem)"},
		{"AtMD", AtMD, "(min-width: 48rem)"},
		{"TallPhone", TallPhone, "(max-width: 47.99rem) and (min-height: 36.01rem)"},
	} {
		if tc.got != tc.want {
			t.Errorf("%s = %q, want %q", tc.name, tc.got, tc.want)
		}
	}
}

func TestBreakpointsChangeTheTokenValueAndTheMediaStrings(t *testing.T) {
	restoreBreakpoints(t)
	out := css.RenderGlobalCSS(Config{Breakpoints: Breakpoints{MD: "40rem", Split: "64rem"}}.Globals())
	if got := Value("--fw-bp-md"); got != "40rem" {
		t.Errorf("Value(--fw-bp-md) = %q, want 40rem", got)
	}
	if got := Pixels("--fw-bp-md"); got != 640 {
		t.Errorf("Pixels(--fw-bp-md) = %v, want 640", got)
	}
	if got := Value("--fw-bp-split"); got != "64rem" {
		t.Errorf("Value(--fw-bp-split) = %q, want 64rem", got)
	}
	if got := Value("--fw-bp-lg"); got != "64rem" {
		t.Errorf("Value(--fw-bp-lg) = %q, want the unchanged stock 64rem", got)
	}
	for _, tc := range []struct{ name, got, want string }{
		{"BelowMD", BelowMD, "(max-width: 39.99rem)"},
		{"AtMD", AtMD, "(min-width: 40rem)"},
		{"BelowLG", BelowLG, "(max-width: 63.99rem)"},
		{"TallPhone", TallPhone, "(max-width: 39.99rem) and (min-height: 36.01rem)"},
	} {
		if tc.got != tc.want {
			t.Errorf("%s = %q, want %q", tc.name, tc.got, tc.want)
		}
	}
	if !strings.Contains(out, "--fw-bp-md:40rem") {
		t.Errorf("Globals() does not set --fw-bp-md to 40rem")
	}
}

func TestOverridesAndValueInChangeNothingGlobal(t *testing.T) {
	restoreBreakpoints(t)
	c := Config{Breakpoints: Breakpoints{MD: "40rem"}}
	if got := c.ValueIn("--fw-bp-md", "light"); got != "40rem" {
		t.Errorf("ValueIn(--fw-bp-md) = %q, want the configured 40rem", got)
	}
	c.Overrides()
	if got := Value("--fw-bp-md"); got != "48rem" {
		t.Errorf("Value(--fw-bp-md) = %q after Overrides and ValueIn, want the stock 48rem", got)
	}
	if BelowMD != "(max-width: 47.99rem)" {
		t.Errorf("BelowMD = %q after Overrides and ValueIn, want it unchanged", BelowMD)
	}
}

func TestBreakpointValuesAreCheckedAsRemLengths(t *testing.T) {
	for _, tt := range []struct {
		value string
		ok    bool
	}{
		{"48rem", true},
		{"3.5rem", true},
		{"48px", false},
		{"rem", false},
		{"0rem", false},
		{"-2rem", false},
		{"abc", false},
		{"NaNrem", false},
		{"Infrem", false},
	} {
		func() {
			defer func() {
				r := recover()
				if tt.ok && r != nil {
					t.Errorf("Breakpoints{MD: %q} panicked: %v", tt.value, r)
				}
				if !tt.ok && (r == nil || !strings.Contains(r.(string), "--fw-bp-md")) {
					t.Errorf("Breakpoints{MD: %q} recovered %v, want a panic naming --fw-bp-md", tt.value, r)
				}
			}()
			Breakpoints{MD: tt.value}.overrides()
		}()
	}
}

func TestBreakpointsAreSetThroughBreakpointsNotTokens(t *testing.T) {
	defer func() {
		if r := recover(); r == nil || !strings.Contains(r.(string), "Config.Breakpoints") {
			t.Errorf("a breakpoint in Config.Tokens recovered %v, want a panic that names Config.Breakpoints", r)
		}
	}()
	Config{Tokens: []Token{{Name: "--fw-bp-md", Light: "40rem"}}}.Overrides()
}

func TestChangingBreakpointsAfterAReadWarns(t *testing.T) {
	restoreBreakpoints(t)
	var sunk []string
	restore := SetWarnSink(func(m string) { sunk = append(sunk, m) })
	defer restore()
	_ = Value("--fw-bp-md")
	Config{Breakpoints: Breakpoints{MD: "40rem"}}.Globals()
	if Dev && len(sunk) != 1 {
		t.Fatalf("a change after a read logged %d warnings, want 1", len(sunk))
	}
	sunk = nil
	Config{Breakpoints: Breakpoints{MD: "40rem"}}.Globals()
	if len(sunk) != 0 {
		t.Errorf("repeating the same breakpoints logged %q, want nothing", sunk)
	}
	Globals()
}

// Value is read by sheets built on other goroutines during server rendering,
// while Globals may install breakpoints. Run with -race.
func TestBreakpointReadsAreRaceFreeWhileInstalling(t *testing.T) {
	restoreBreakpoints(t)
	var wg sync.WaitGroup
	stop := make(chan struct{})
	for range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-stop:
					return
				default:
					if v := Value("--fw-bp-md"); v != "40rem" && v != "48rem" {
						t.Errorf("Value(--fw-bp-md) = %q, want 40rem or 48rem", v)
						return
					}
				}
			}
		}()
	}
	for i := range 50 {
		if i%2 == 0 {
			Config{Breakpoints: Breakpoints{MD: "40rem"}}.Globals()
		} else {
			Globals()
		}
	}
	close(stop)
	wg.Wait()
}
