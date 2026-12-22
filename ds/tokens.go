// Package ds is the design system: the token tables, the generated global CSS,
// the colour modes, and the few style primitives every other package shares.
package ds

import (
	"strconv"
	"strings"
	"time"
)

// Token is one design token with its value in each colour mode.
type Token struct{ Name, Light, Dark, Contrast string }

// Var returns the token as a CSS var() reference.
func (t Token) Var() string { return "var(" + t.Name + ")" }

func parse(table string) []Token {
	var out []Token
	for _, line := range strings.Split(table, "\n") {
		f := strings.Split(line, "|")
		if len(f) < 2 {
			continue
		}
		t := Token{Name: f[0], Light: f[1], Dark: f[1], Contrast: f[1]}
		if len(f) > 2 {
			t.Dark = f[2]
		}
		out = append(out, t)
	}
	return out
}

// Each library area keeps its tokens in its own tables file (tables_kit.go,
// tables_widgets.go, tables_charts.go), so the areas grow without touching one
// another's tables. They are read as if appended to the core tables.
var (
	contrast = contrastValues()
	themed   = withContrast(parse(joinTables(themedTable, kitThemedTable, widgetsThemedTable, chartsThemedTable)))
	fixed    = parse(joinTables(fixedTable, kitFixedTable, widgetsFixedTable, chartsFixedTable))
)

func joinTables(tables ...string) string { return strings.Join(tables, "\n") }

func contrastValues() map[string]string {
	m := map[string]string{}
	for _, line := range strings.Split(joinTables(contrastTable, kitContrastTable, widgetsContrastTable, chartsContrastTable), "\n") {
		if f := strings.SplitN(line, "|", 2); len(f) == 2 {
			m[f[0]] = f[1]
		}
	}
	return m
}

func withContrast(ts []Token) []Token {
	for i := range ts {
		if c, ok := contrast[ts[i].Name]; ok {
			ts[i].Contrast = c
		}
	}
	return ts
}

// Themed returns the colour tokens, which change with the colour mode.
func Themed() []Token { return themed }

// Fixed returns the tokens that are the same in every mode.
func Fixed() []Token { return fixed }

// Value is a token's value in the light mode, for the places a CSS var() cannot
// reach: media queries, Web Animations, popup positioning and timers. Everywhere
// else write var(--fw-name), which follows the colour mode. An unknown name is a
// programming error and panics.
func Value(name string) string {
	if v, ok := installedBreakpoint(name); ok {
		return v
	}
	for _, set := range [][]Token{fixed, themed} {
		for _, t := range set {
			if t.Name == name {
				return t.Light
			}
		}
	}
	panic("ds: there is no token named " + name)
}

// Duration is a time token, such as --fw-duration-base.
func Duration(name string) time.Duration {
	d, err := time.ParseDuration(Value(name))
	if err != nil {
		panic("ds: " + name + " is not a duration: " + Value(name))
	}
	return d
}

// Number is a unitless token, such as --fw-opacity-pulse.
func Number(name string) float64 {
	n, err := strconv.ParseFloat(Value(name), 64)
	if err != nil {
		panic("ds: " + name + " is not a number: " + Value(name))
	}
	return n
}

// Pixels is a px or rem length token in CSS pixels, taking the root font size to
// be the browser's default of 16px.
func Pixels(name string) float64 {
	v, per := Value(name), 1.0
	s, rem := strings.CutSuffix(v, "rem")
	if rem {
		per = 16
	} else {
		s = strings.TrimSuffix(v, "px")
	}
	n, err := strconv.ParseFloat(s, 64)
	if err != nil {
		panic("ds: " + name + " is not a px or rem length: " + v)
	}
	return n * per
}

// WithPrefix filters tokens by name prefix.
func WithPrefix(ts []Token, prefix string) []Token {
	var out []Token
	for _, t := range ts {
		if strings.HasPrefix(t.Name, prefix) {
			out = append(out, t)
		}
	}
	return out
}
