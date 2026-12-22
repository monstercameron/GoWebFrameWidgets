package ds

import (
	"errors"
	"slices"
	"strconv"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
)

// Equal reports whether two configurations set the same things. Pass it to
// rx.NewEqual to keep a Config in a signal.
func (c Config) Equal(o Config) bool {
	return c.Accent == o.Accent && c.Signal == o.Signal && c.Corners == o.Corners && c.Density == o.Density && c.Fonts == o.Fonts &&
		c.Breakpoints == o.Breakpoints && slices.Equal(c.Tokens, o.Tokens) && slices.Equal(c.Extra, o.Extra)
}

// Validate reports everything that is wrong with the configuration: a colour
// that is not a CSS colour, an unknown token, a value that is not safe CSS.
// Overrides and Globals panic on some of these, so check a configuration
// that a person typed before you use it. The errors are joined with
// errors.Join. It checks the form of a colour, not its contrast.
func (c Config) Validate() error {
	var errs []error
	add := func(problem string) {
		if problem != "" {
			errs = append(errs, errors.New(problem))
		}
	}
	for _, p := range []struct {
		field string
		pair  Pair
	}{{"Accent", c.Accent}, {"Signal", c.Signal}} {
		switch {
		case p.pair.IsZero():
			continue
		case p.pair.Light == "":
			add("ds: Config." + p.field + " has a Dark colour but no Light one")
		case !isColour(p.pair.Light):
			add("ds: Config." + p.field + ".Light is " + strconv.Quote(p.pair.Light) + ", which is not a CSS colour")
		}
		if p.pair.Dark != "" && !isColour(p.pair.Dark) {
			add("ds: Config." + p.field + ".Dark is " + strconv.Quote(p.pair.Dark) + ", which is not a CSS colour")
		}
	}
	if c.Corners < CornersSquare || c.Corners > CornersRound {
		add("ds: Config.Corners is not one of the Corners constants")
	}
	if c.Density < DensityStandard || c.Density > DensityTouch {
		add("ds: Config.Density is not one of the Density constants")
	}
	for _, f := range [...]struct{ field, stack string }{{"Display", c.Fonts.Display}, {"Body", c.Fonts.Body}, {"Code", c.Fonts.Code}} {
		add(valueProblem("Config.Fonts."+f.field, f.stack))
	}
	for _, bp := range breakpointFields {
		if v := *bp.field(&c.Breakpoints); v != "" {
			add(remProblem(bp.token, v))
		}
	}
	for _, t := range c.Tokens {
		add(overrideProblem(t))
		if t.Light == "" {
			add("ds: Config.Tokens entry " + t.Name + " has no Light value")
		}
		add(modesProblem("Config.Tokens entry "+t.Name, t))
	}
	seen := map[string]bool{}
	for _, t := range c.Extra {
		add(extraProblem(t, seen[t.Name]))
		add(modesProblem("Config.Extra token "+t.Name, t))
		seen[t.Name] = true
	}
	return errors.Join(errs...)
}

// modesProblem says which value of a token is not safe CSS, or "".
func modesProblem(what string, t Token) string {
	for _, v := range [...]string{t.Light, t.Dark, t.Contrast} {
		if problem := valueProblem(what, v); problem != "" {
			return problem
		}
	}
	return ""
}

// valueProblem says that a value is not safe CSS, or "". An empty value keeps
// the stock one, so it is fine.
func valueProblem(what, value string) string {
	if value == "" || strings.TrimSpace(value) != "" && css.ValidateCSSValue(value) == nil {
		return ""
	}
	return "ds: " + what + " is " + strconv.Quote(value) + ", which is not a safe CSS value"
}

// isColour reports whether v has the form of a CSS colour: hex, a named colour
// or a colour function. The arguments of a function are checked only for being
// safe CSS.
func isColour(v string) bool {
	if css.ValidateCSSValue(v) != nil {
		return false
	}
	v = strings.ToLower(v)
	if hex, ok := strings.CutPrefix(v, "#"); ok {
		return (len(hex) == 3 || len(hex) == 4 || len(hex) == 6 || len(hex) == 8) && strings.Trim(hex, "0123456789abcdef") == ""
	}
	if name, args, ok := strings.Cut(v, "("); ok {
		// The parentheses balance, so the value is one call when the first one
		// closes at the end.
		body, closed := strings.CutSuffix(args, ")")
		return closed && strings.TrimSpace(body) != "" && !closesEarly(body) && slices.Contains(strings.Fields(colourFunctions), name)
	}
	return slices.Contains(strings.Fields(colourNames), v)
}

// closesEarly reports whether body, the inside of a call, closes a parenthesis
// it did not open.
func closesEarly(body string) bool {
	depth := 0
	for _, r := range body {
		switch r {
		case '(':
			depth++
		case ')':
			depth--
		}
		if depth < 0 {
			return true
		}
	}
	return false
}

// Bind applies a configuration to the element it is put on, and to everything
// inside it, and follows the configuration and the colour mode as they change:
//
//	h.Div(append(ds.Bind(cfg.Get, mode.Get), page)...)
//
// Mode is "light", "dark" or "contrast"; anything else is light. Put it on the
// element that carries data-theme, or inside it.
//
// It binds every token the named fields can change, every token built from
// other tokens, and the names that Tokens and Extra list when Bind is called.
// The built ones are bound because a var() resolves where it is declared: left
// at the root, --fw-pad-control-md would keep the root's padding. A name that
// Tokens or Extra lists only later is not applied, and a development build warns
// about it: list it from the start, with its stock value. Breakpoints are fixed
// at start-up and are not applied.
//
// A configuration that Validate rejects is not applied. The last good one stays,
// and a development build warns.
//
// Overlays render into the element with the ID modal-root. Put it inside the
// bound element, or give it a Bind of its own, or dialogs keep the old theme.
func Bind(cfg rx.Getter[Config], mode rx.Getter[string]) []h.Item {
	b := newBinding(cfg, mode)
	items := make([]h.Item, len(b.names))
	for i, name := range b.names {
		items[i] = css.BindProp(name, func(t *rx.Track) string { return b.value(t, name) })
	}
	return items
}

// binding is the state the tokens of one Bind share, so that a change of the
// configuration is worked out once and not once for each token.
type binding struct {
	cfg   rx.Getter[Config]
	mode  rx.Getter[string]
	names []string
	seen  Config // the configuration last given, good or not
	over  map[string]Token
	extra map[string]Token
}

func newBinding(cfg rx.Getter[Config], mode rx.Getter[string]) *binding {
	b := &binding{cfg: cfg, mode: mode, names: Configurable()}
	for _, t := range Derived() {
		b.names = append(b.names, t.Name)
	}
	first := cfg(rx.Untracked())
	for _, t := range slices.Concat(first.Tokens, first.Extra) {
		if customName(t.Name) && !isBreakpoint(t.Name) && !slices.Contains(b.names, t.Name) {
			b.names = append(b.names, t.Name)
		}
	}
	b.apply(Config{})
	return b
}

// use takes the configuration if it differs from the last one and is valid.
func (b *binding) use(c Config) {
	if c.Equal(b.seen) {
		return
	}
	b.seen = c
	if err := c.Validate(); err != nil {
		Warn("ds.Bind keeps the last good configuration, because this one is not valid: " + err.Error())
		return
	}
	b.apply(c)
}

func (b *binding) apply(c Config) {
	b.over, b.extra = map[string]Token{}, map[string]Token{}
	for _, t := range c.Overrides() {
		b.over[t.Name] = t
	}
	for _, t := range c.extra() {
		b.extra[t.Name] = t
	}
	if Dev {
		for _, t := range slices.Concat(c.Tokens, c.Extra) {
			if !slices.Contains(b.names, t.Name) {
				Warn("ds.Bind does not apply " + t.Name + ", because the first configuration did not list it in Tokens or Extra. List it from the start, with its stock value.")
			}
		}
	}
}

// value is a token's value in the current mode. An application token that the
// configuration no longer declares takes the value around the element.
func (b *binding) value(t *rx.Track, name string) string {
	b.use(b.cfg(t))
	mode := "light"
	if b.mode != nil {
		mode = b.mode(t)
	}
	if t, ok := b.extra[name]; ok {
		return pick(t, mode)
	}
	if t, ok := b.over[name]; ok && (mode != "contrast" || t.Contrast != "") {
		return pick(t, mode)
	}
	if t := stock(name); t != nil {
		return pick(*t, mode)
	}
	return "inherit"
}
