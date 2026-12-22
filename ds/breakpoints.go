package ds

import (
	"maps"
	"math"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
)

// Breakpoints are the widths at which the layout changes. Each field is a rem
// length such as "48rem"; an empty field keeps the stock width. A set field
// changes its --fw-bp-* token, what Value and Pixels return for it, and the media
// strings BelowMD, BelowLG, AtMD, AtLG, AtXL, At2XL, Short and TallPhone, so
// every component media query follows it.
//
// The breakpoints are process-wide, not per Config: Config.Globals sets them for
// the whole program, because the media strings are plain variables that apps
// read directly. Call Config.Globals once, at start-up, before the first render.
// A later call with the same breakpoints changes nothing. A change after a
// sheet has read a breakpoint keeps that sheet's old widths, and a development
// build warns about it.
type Breakpoints struct {
	SM    string // --fw-bp-sm
	MD    string // --fw-bp-md: phones and up get two columns
	LG    string // --fw-bp-lg: laptops
	XL    string // --fw-bp-xl: large desktops
	XXL   string // --fw-bp-2xl: ultrawide screens
	Short string // --fw-bp-short: landscape phones
	Split string // --fw-bp-split: where a site's bar folds into its menu
}

// breakpointFields lists the token each Breakpoints field sets.
var breakpointFields = [...]struct {
	token string
	field func(*Breakpoints) *string
}{
	{"--fw-bp-sm", func(b *Breakpoints) *string { return &b.SM }},
	{"--fw-bp-md", func(b *Breakpoints) *string { return &b.MD }},
	{"--fw-bp-lg", func(b *Breakpoints) *string { return &b.LG }},
	{"--fw-bp-xl", func(b *Breakpoints) *string { return &b.XL }},
	{"--fw-bp-2xl", func(b *Breakpoints) *string { return &b.XXL }},
	{"--fw-bp-short", func(b *Breakpoints) *string { return &b.Short }},
	{"--fw-bp-split", func(b *Breakpoints) *string { return &b.Split }},
}

// The breakpoints in use, by token, as Config.Globals last set them. The
// pointer is nil until then, and the stock tables are read.
var (
	breakpointsInUse atomic.Pointer[map[string]string]
	// breakpointsRead records that a breakpoint has been read, so that a later
	// change can warn that sheets built before it keep the old widths.
	breakpointsRead atomic.Bool
	// breakpointsMu serialises the writes to the media strings. The strings are
	// plain variables, so they are written only when a value really changes.
	breakpointsMu sync.Mutex
)

// The media strings, set from the breakpoints in use.
var (
	// BelowMD matches phones: one column.
	BelowMD string
	// BelowLG matches tablets and below: the collapsed bar filters.
	BelowLG string
	// AtMD matches tablets and up: two columns.
	AtMD string
	// AtLG matches laptops and up.
	AtLG string
	// AtXL matches large desktops: wider pages.
	AtXL string
	// At2XL matches ultrawide screens: the widest pages and denser forms.
	At2XL string
	// Short matches landscape phones: little vertical room.
	Short string
	// TallPhone matches portrait phones.
	TallPhone string
)

func init() { setMedia(currentBreakpoints()) }

// setMedia sets the media strings from a breakpoint set. It reads the map, not
// Value, so that setting them does not count as a sheet reading a breakpoint.
func setMedia(bp map[string]string) {
	BelowMD = "(max-width: " + besideRem(bp["--fw-bp-md"], -0.01) + ")"
	BelowLG = "(max-width: " + besideRem(bp["--fw-bp-lg"], -0.01) + ")"
	AtMD = "(min-width: " + bp["--fw-bp-md"] + ")"
	AtLG = "(min-width: " + bp["--fw-bp-lg"] + ")"
	AtXL = "(min-width: " + bp["--fw-bp-xl"] + ")"
	At2XL = "(min-width: " + bp["--fw-bp-2xl"] + ")"
	Short = "(max-height: " + bp["--fw-bp-short"] + ")"
	TallPhone = BelowMD + " and (min-height: " + besideRem(bp["--fw-bp-short"], 0.01) + ")"
}

// besideRem is a rem breakpoint moved just off itself, so that the ranges on the
// two sides of it do not overlap.
func besideRem(rem string, by float64) string {
	n, err := strconv.ParseFloat(strings.TrimSuffix(rem, "rem"), 64)
	if err != nil {
		panic("ds: " + rem + " is not a rem length")
	}
	return strconv.FormatFloat(n+by, 'f', 2, 64) + "rem"
}

// checkRem returns a breakpoint value that is a positive rem length, and panics
// with the field's name otherwise.
func checkRem(token, value string) string {
	if problem := remProblem(token, value); problem != "" {
		panic(problem)
	}
	return value
}

// remProblem says what is wrong with a breakpoint value, or "".
func remProblem(token, value string) string {
	if n, ok := strings.CutSuffix(value, "rem"); ok {
		if f, err := strconv.ParseFloat(n, 64); err == nil && f > 0 && !math.IsInf(f, 0) {
			return ""
		}
	}
	return "ds: Config.Breakpoints sets " + token + " to " + strconv.Quote(value) + "; a breakpoint is a positive length in rem"
}

// isBreakpoint reports whether a token is one of the breakpoints.
func isBreakpoint(name string) bool {
	for _, bp := range breakpointFields {
		if bp.token == name {
			return true
		}
	}
	return false
}

// installedBreakpoint returns a breakpoint's value in use. It reports false for
// any other token, and for a breakpoint before Config.Globals has set one.
func installedBreakpoint(name string) (string, bool) {
	if !isBreakpoint(name) {
		return "", false
	}
	breakpointsRead.Store(true)
	if set := breakpointsInUse.Load(); set != nil {
		return (*set)[name], true
	}
	return "", false
}

// stockBreakpoints returns the breakpoints of the stock tables.
func stockBreakpoints() map[string]string {
	m := make(map[string]string, len(breakpointFields))
	for _, bp := range breakpointFields {
		m[bp.token] = stock(bp.token).Light
	}
	return m
}

// currentBreakpoints returns the breakpoints in use, or the stock ones.
func currentBreakpoints() map[string]string {
	if set := breakpointsInUse.Load(); set != nil {
		return *set
	}
	return stockBreakpoints()
}

// overrides returns the tokens of the breakpoints that are set, after checking
// each value.
func (b Breakpoints) overrides() []Token {
	var out []Token
	for _, bp := range breakpointFields {
		if v := *bp.field(&b); v != "" {
			out = append(out, every(bp.token, checkRem(bp.token, v)))
		}
	}
	return out
}

// useBreakpoints makes the breakpoints of b the ones in use: the stock width of
// each one that b leaves empty, and the set width of the others.
func useBreakpoints(b Breakpoints) {
	want := stockBreakpoints()
	for _, t := range b.overrides() {
		want[t.Name] = t.Light
	}
	breakpointsMu.Lock()
	defer breakpointsMu.Unlock()
	if maps.Equal(want, currentBreakpoints()) {
		return
	}
	if breakpointsRead.Load() {
		Warn("Config.Globals changed the breakpoints after a sheet had read them; that sheet keeps the old widths. Call Config.Globals once, at start-up, before the first render")
	}
	breakpointsInUse.Store(&want)
	setMedia(want)
}
