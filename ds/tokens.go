// Package ds is the design system: the token tables, the generated global CSS,
// the colour modes, and the few style primitives every other package shares.
package ds

import (
	"strings"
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

var (
	contrast = contrastValues()
	themed   = withContrast(parse(themedTable))
	fixed    = parse(fixedTable)
)

func contrastValues() map[string]string {
	m := map[string]string{}
	for _, line := range strings.Split(contrastTable, "\n") {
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
