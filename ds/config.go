package ds

import (
	"slices"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/css"
)

// Config tunes the design system for one application without forking the
// token tables. The zero Config is the stock look; set only what should
// differ, then pass Config.Globals to app.WithGlobalCSS in place of Globals.
//
// A Config changes the CSS, and Config.Globals also sets the breakpoints for
// Go (see Breakpoints). Value, Duration, Pixels and Number keep reading the stock
// tables for every other token, so override a motion or size token through
// Tokens only when nothing reads it from Go.
type Config struct {
	// Accent is the one interactive colour: focus rings, selection, links and
	// live values. The zero Pair keeps cobalt. It sets the role tokens, not
	// the palette colour --fw-cobalt. The contrast mode keeps its own accent,
	// so it stays legible whatever is chosen here.
	Accent Pair
	// Signal is the brand and danger colour: destructive actions, errors and
	// the current-page mark. The zero Pair keeps signal red. It sets the role
	// token --fw-signal, not the palette colour --fw-red, so data colours that
	// use the palette keep theirs.
	Signal Pair
	// Corners chooses the radius scale.
	Corners Corners
	// Density chooses the padding inside controls.
	Density Density
	// Fonts replaces the type stacks. An empty field keeps its stock stack.
	Fonts Fonts
	// Breakpoints changes the widths at which the layout changes. Unlike the
	// rest of a Config it is process-wide: see Breakpoints.
	Breakpoints Breakpoints
	// Tokens overrides any other token by name, after everything above. An
	// empty Dark takes Light, and an empty Contrast keeps the stock contrast
	// value. An unknown name is a programming error and panics, and so is a
	// breakpoint, which is set through Breakpoints.
	Tokens []Token
	// Extra declares the application's own tokens, emitted in every colour mode
	// like the stock ones. A name starts with "--" and not "--fw-", and is made
	// of ASCII letters, digits, hyphens and underscores. An empty Dark takes
	// Light, and an empty Contrast takes Dark, because the contrast mode is a
	// dark one. A bad name, a repeated name or an empty Light panics. Read them
	// with ValueIn. They are not in Configurable or Overrides, which describe
	// the stock tokens only.
	Extra []Token
}

// Pair is a colour for the light and the dark mode. An empty Dark takes Light.
type Pair struct{ Light, Dark string }

// IsZero reports whether the pair sets nothing.
func (p Pair) IsZero() bool { return p.Light == "" && p.Dark == "" }

func (p Pair) dark() string {
	if p.Dark == "" {
		return p.Light
	}
	return p.Dark
}

// Corners is the radius scale.
type Corners int

// The radius scales, from the square-shouldered stock to fully rounded.
const (
	CornersSquare Corners = iota
	CornersSoft
	CornersRound
)

// Density is the padding inside controls.
type Density int

// The densities, from the stock spacing to tighter and roomier controls, and
// the one sized for fingers.
const (
	DensityStandard Density = iota
	DensityCompact
	DensityComfortable
	// DensityTouch is for tablets and point-of-sale screens used with a finger:
	// every control is at least 44 px tall whatever the pointer reports, which
	// the stock density only guarantees on coarse pointers.
	DensityTouch
)

// Fonts holds the three type stacks: display for headings and readouts, body
// for text and controls, code for code and token names.
type Fonts struct{ Display, Body, Code string }

// Preset is a named colour for Config.Accent or Config.Signal.
type Preset struct {
	ID     string
	Colour Pair
}

// Accents lists the accent presets; the first is the stock accent.
var Accents = parsePresets(accentTable)

// Signals lists the signal presets; the first is the stock signal red.
var Signals = parsePresets(signalTable)

// SystemFonts is a type set made only of the fonts every system already has.
var SystemFonts = parseFonts(systemFonts)

func parsePresets(table string) []Preset {
	var out []Preset
	for _, line := range strings.Split(table, "\n") {
		if f := strings.Split(line, "|"); len(f) == 3 {
			out = append(out, Preset{ID: f[0], Colour: Pair{Light: f[1], Dark: f[2]}})
		}
	}
	return out
}

func parseFonts(row string) Fonts {
	f := strings.Split(row, "|")
	return Fonts{Display: f[0], Body: f[1], Code: f[2]}
}

// Names of the tokens each part of a Config sets.
var (
	accentNames = []string{"--fw-blue", "--fw-cyan-hi", "--fw-focus"}
	signalNames = []string{"--fw-signal"}
	fontNames   = [3]string{"--fw-font-display", "--fw-font-body", "--fw-font-code"}
)

// Configurable lists the tokens a Config can change through its named fields
// (everything except Tokens), in a stable order.
func Configurable() []string {
	names := append([]string{}, accentNames...)
	names = append(names, "--fw-accent-tint")
	names = append(names, signalNames...)
	for _, t := range parse(cornerTable) {
		names = append(names, t.Name)
	}
	for _, t := range parse(densityTable) {
		names = append(names, t.Name)
	}
	return append(names, fontNames[:]...)
}

// Overrides returns the tokens the configuration changes, each with its value
// in every mode. An empty Contrast keeps the stock contrast value.
func (c Config) Overrides() []Token {
	var out []Token
	if !c.Accent.IsZero() {
		for _, n := range accentNames {
			out = append(out, Token{Name: n, Light: c.Accent.Light, Dark: c.Accent.dark()})
		}
		mix := strings.Split(tintMix, "|")
		out = append(out, Token{Name: "--fw-accent-tint",
			Light: strings.Replace(mix[0], "%s", c.Accent.Light, 1),
			Dark:  strings.Replace(mix[1], "%s", c.Accent.dark(), 1)})
	}
	if !c.Signal.IsZero() {
		for _, n := range signalNames {
			out = append(out, Token{Name: n, Light: c.Signal.Light, Dark: c.Signal.dark()})
		}
	}
	out = append(out, choice(cornerTable, int(c.Corners))...)
	out = append(out, choice(densityTable, int(c.Density))...)
	for i, stack := range [3]string{c.Fonts.Display, c.Fonts.Body, c.Fonts.Code} {
		if stack != "" {
			out = append(out, every(fontNames[i], stack))
		}
	}
	out = append(out, c.Breakpoints.overrides()...)
	for _, t := range c.Tokens {
		if problem := overrideProblem(t); problem != "" {
			panic(problem)
		}
		if t.Dark == "" {
			t.Dark = t.Light
		}
		out = append(out, t)
	}
	return out
}

// choice returns the column for choice n (1 to 3) of a name|a|b|c table, or
// nothing for the stock choice 0.
func choice(table string, n int) []Token {
	if n <= 0 {
		return nil
	}
	var out []Token
	for _, line := range strings.Split(table, "\n") {
		if f := strings.Split(line, "|"); len(f) > n {
			out = append(out, every(f[0], f[n]))
		}
	}
	return out
}

// every is a token with the same value in every mode.
func every(name, value string) Token {
	return Token{Name: name, Light: value, Dark: value, Contrast: value}
}

// stock returns the stock token with that name, or nil.
func stock(name string) *Token {
	for _, set := range [][]Token{themed, fixed} {
		for i := range set {
			if set[i].Name == name {
				return &set[i]
			}
		}
	}
	return nil
}

// extra checks Config.Extra and returns it with every mode filled in. It
// panics on a bad declaration, so one fails at start-up, not on a page.
func (c Config) extra() []Token {
	seen := map[string]bool{}
	out := make([]Token, 0, len(c.Extra))
	for _, t := range c.Extra {
		if problem := extraProblem(t, seen[t.Name]); problem != "" {
			panic(problem)
		}
		seen[t.Name] = true
		if t.Dark == "" {
			t.Dark = t.Light
		}
		if t.Contrast == "" {
			t.Contrast = t.Dark
		}
		out = append(out, t)
	}
	return out
}

// overrideProblem says what is wrong with the name of a Config.Tokens entry, or
// "".
func overrideProblem(t Token) string {
	switch {
	case stock(t.Name) == nil:
		return "ds: Config.Tokens names " + t.Name + ", which is not a stock token; declare an application token in Config.Extra"
	case isBreakpoint(t.Name):
		return "ds: Config.Tokens names " + t.Name + ", a breakpoint; set it in Config.Breakpoints"
	}
	return ""
}

// extraProblem says what is wrong with a Config.Extra entry, or "". Repeated is
// whether an earlier entry has its name.
func extraProblem(t Token, repeated bool) string {
	switch {
	case !customName(t.Name):
		return "ds: Config.Extra names " + t.Name + ", which is not a custom property name: use \"--\" then ASCII letters, digits, hyphens or underscores"
	case strings.HasPrefix(t.Name, "--fw-"):
		return "ds: Config.Extra names " + t.Name + ", which is in the --fw- namespace of the stock tokens; change a stock token through Config.Tokens"
	case repeated:
		return "ds: Config.Extra declares " + t.Name + " more than once"
	case t.Light == "":
		return "ds: Config.Extra token " + t.Name + " has no Light value"
	}
	return ""
}

// customName reports whether name is "--" followed by one or more ASCII
// letters, digits, hyphens or underscores, the subset of custom property names
// this package accepts.
func customName(name string) bool {
	body, ok := strings.CutPrefix(name, "--")
	if !ok || body == "" {
		return false
	}
	for _, r := range body {
		if r != '-' && r != '_' && !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9') {
			return false
		}
	}
	return true
}

// ValueIn returns a token's value in a colour mode ("light", "dark" or
// "contrast") under this configuration. An unknown name panics, like Value.
func (c Config) ValueIn(name, mode string) string {
	t := stock(name)
	if t == nil {
		for _, x := range c.extra() {
			if x.Name == name {
				return pick(x, mode)
			}
		}
		panic("ds: there is no token named " + name)
	}
	v := pick(*t, mode)
	for _, o := range c.Overrides() {
		if o.Name != name {
			continue
		}
		if mode == "contrast" && o.Contrast == "" {
			continue
		}
		v = pick(o, mode)
	}
	return v
}

func pick(t Token, mode string) string {
	switch mode {
	case "dark":
		return t.Dark
	case "contrast":
		return t.Contrast
	}
	return t.Light
}

// Derived returns the tokens whose value refers to other tokens, such as
// --fw-line-default. Where an element re-points a token, these must be declared
// on it again, or they keep the value resolved at the root.
func Derived() []Token {
	var out []Token
	for _, set := range [][]Token{themed, fixed} {
		for _, t := range set {
			if strings.Contains(t.Light, "var(") || strings.Contains(t.Dark, "var(") {
				out = append(out, t)
			}
		}
	}
	return out
}

// Globals returns the global CSS for this configuration: the reset, the light
// tokens on :root, one block per colour mode, and the keyframes. Pass it to
// app.WithGlobalCSS. It also sets the breakpoints for Go to c.Breakpoints, so
// call it once at start-up; see Breakpoints. Overrides and ValueIn change
// nothing, so a page may use them to show a configuration live.
func (c Config) Globals() []css.GlobalRule {
	useBreakpoints(c.Breakpoints)
	over := map[string]Token{}
	for _, o := range c.Overrides() {
		over[o.Name] = o
	}
	var day, night, high []css.VarDecl
	add := func(list *[]css.VarDecl, name, value string) {
		*list = append(*list, css.VarDecl{Name: name, Value: value})
	}
	for _, t := range themed {
		o, ok := over[t.Name]
		if !ok {
			o = t
		}
		add(&day, t.Name, o.Light)
		add(&night, t.Name, o.Dark)
		_, stockHigh := contrast[t.Name]
		switch {
		case ok && o.Contrast != "":
			add(&high, t.Name, o.Contrast)
		case stockHigh:
			add(&high, t.Name, t.Contrast)
		case strings.Contains(t.Light, "var("):
			// Re-declared so it resolves against this mode's colours.
			add(&high, t.Name, t.Light)
		}
	}
	for _, t := range fixed {
		v := t.Light
		if o, ok := over[t.Name]; ok {
			v = o.Light
		}
		add(&day, t.Name, v)
		if strings.Contains(v, "var(") {
			// A composite token such as --fw-line-default resolves where it is
			// declared, so each mode declares it again over its own colours.
			add(&night, t.Name, v)
			add(&high, t.Name, v)
		}
	}
	for _, t := range c.extra() {
		add(&day, t.Name, t.Light)
		add(&night, t.Name, t.Dark)
		add(&high, t.Name, t.Contrast)
	}
	rules := []css.GlobalRule{
		css.Reset(css.BoxSizing("border-box"), css.ReducedMotion(css.Transition("none"))),
		// The document reset sits in the reset layer, so any app rule beats it.
		// The shell paints the page, so the body adds no frame; images stay
		// inside their column; in-page links clear a sticky bar.
		css.Global(css.LayerReset, "body", css.Decls("margin: 0")),
		css.Global(css.LayerReset, "img", css.Decls("max-inline-size: 100%; block-size: auto")),
		css.Global(css.LayerReset, ":target", css.Decls("scroll-margin-top: var(--w-bar-margin, var(--fw-size-bar))")),
		css.RootVars(day...),
		css.Theme(`[data-theme="light"]`, day...),
		css.Theme(`[data-theme="dark"]`, night...),
		css.Theme(`[data-theme="contrast"]`, high...),
		// The canvas behind the page (overscroll, the first frame, the scrollbars)
		// takes the mode of the page inside it. The rules key on the data-page that
		// ModeToggle.Root renders with its data-theme, not on any data-theme: a
		// control or a toast with its own mode must not repaint the document
		// (FRAMEWORK_ERRORS.md, FW-015). They set variables of their own, because
		// redefining --fw-bg here would reach whatever is rendered outside Root.
		css.Global(css.LayerReset, ":root", css.Decls("background: var(--w-canvas-bg, var(--fw-bg)); color: var(--w-canvas-fg, var(--fw-fg)); color-scheme: var(--w-canvas-color-scheme, var(--fw-color-scheme))")),
		css.Theme(`:root:has([data-page][data-theme="light"])`, canvasVars(day)...),
		css.Theme(`:root:has([data-page][data-theme="dark"])`, canvasVars(night)...),
		css.Theme(`:root:has([data-page][data-theme="contrast"])`, canvasVars(high)...),
	}
	rules = append(rules, keyframes()...)
	rules = append(rules, stackRules()...)
	rules = append(rules, directionRules()...)
	rules = append(rules, navBarRules()...)
	rules = append(rules, bottomBarRules()...)
	rules = append(rules, selectionBarRules()...)
	rules = append(rules, recordListRules()...)
	rules = append(rules, conversationRules()...)
	rules = append(rules, formRules()...)
	rules = append(rules, recordRowLinkRules()...)
	rules = append(rules, motionWaitRule())
	rules = append(rules, disclosureRules()...)
	rules = append(rules, controlRules()...)
	return append(rules, spotlightRings()...)
}

// canvasTokens are the tokens that paint the document element: its background,
// its text colour and the native colour scheme of its scrollbars and forms.
var canvasTokens = []string{"--fw-bg", "--fw-fg", "--fw-color-scheme"}

// canvasVars copies the canvas tokens of one mode to the --w-canvas variables.
func canvasVars(vars []css.VarDecl) []css.VarDecl {
	var out []css.VarDecl
	for _, v := range vars {
		if slices.Contains(canvasTokens, v.Name) {
			v.Name = "--w-canvas-" + strings.TrimPrefix(v.Name, "--fw-")
			out = append(out, v)
		}
	}
	return out
}

// motionWaitRule holds content transparent until it scrolls into view. Only the
// running client sets the marker (kit.Motion), on a component or on the children
// it staggers, so the rule is global. It never applies to a printed page or
// under reduced motion.
func motionWaitRule() css.GlobalRule {
	return css.GlobalMedia(css.LayerBaseState, "screen and (prefers-reduced-motion: no-preference)", `[data-motion-wait="true"]`, css.Decls("opacity: 0"))
}
