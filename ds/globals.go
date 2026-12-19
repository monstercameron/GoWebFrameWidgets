package ds

import (
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/css"
)

// Globals returns the global CSS: the reset, the light tokens on :root, and one
// override block per colour mode. Pass it to app.WithGlobalCSS.
func Globals() []css.GlobalRule {
	var day, night, high []css.VarDecl
	for _, t := range themed {
		day = append(day, css.VarDecl{Name: t.Name, Value: t.Light})
		night = append(night, css.VarDecl{Name: t.Name, Value: t.Dark})
		if _, ok := contrast[t.Name]; ok {
			high = append(high, css.VarDecl{Name: t.Name, Value: t.Contrast})
		}
	}
	for _, t := range fixed {
		day = append(day, css.VarDecl{Name: t.Name, Value: t.Light})
	}
	return []css.GlobalRule{
		css.Reset(css.BoxSizing("border-box"), css.ReducedMotion(css.Transition("none"))),
		css.RootVars(day...),
		css.Theme(`[data-theme="light"]`, day...),
		css.Theme(`[data-theme="dark"]`, night...),
		css.Theme(`[data-theme="contrast"]`, high...),
		css.Keyframes("fw-spin",
			css.KeyframeStop{Offset: "0%", Rules: []css.Rule{css.Transform("rotate(0deg)")}},
			css.KeyframeStop{Offset: "100%", Rules: []css.Rule{css.Transform("rotate(360deg)")}}),
		css.Keyframes("fw-pop",
			css.KeyframeStop{Offset: "0%", Rules: []css.Rule{css.Opacity(0), css.Transform("scale(var(--fw-scale-from))")}},
			css.KeyframeStop{Offset: "60%", Rules: []css.Rule{css.Opacity(1), css.Transform("scale(var(--fw-scale-pop))")}},
			css.KeyframeStop{Offset: "100%", Rules: []css.Rule{css.Opacity(1), css.Transform("scale(1)")}}),
		css.Keyframes("fw-rise",
			css.KeyframeStop{Offset: "0%", Rules: []css.Rule{css.Opacity(0), css.Transform("translateY(var(--fw-motion-rise))")}},
			css.KeyframeStop{Offset: "100%", Rules: []css.Rule{css.Opacity(1), css.Transform("translateY(0)")}}),
		css.Keyframes("fw-fade",
			css.KeyframeStop{Offset: "0%", Rules: []css.Rule{css.Opacity(0)}},
			css.KeyframeStop{Offset: "100%", Rules: []css.Rule{css.Opacity(1)}}),
		css.Keyframes("fw-pulse",
			css.KeyframeStop{Offset: "0%", Rules: []css.Rule{css.Opacity(1)}},
			css.KeyframeStop{Offset: "50%", Rules: []css.Rule{css.Opacity(Number("--fw-opacity-pulse"))}},
			css.KeyframeStop{Offset: "100%", Rules: []css.Rule{css.Opacity(1)}}),
		css.Keyframes("fw-dot",
			css.KeyframeStop{Offset: "0%", Rules: []css.Rule{css.Opacity(Number("--fw-opacity-dot")), css.Transform("scale(var(--fw-scale-dot))")}},
			css.KeyframeStop{Offset: "40%", Rules: []css.Rule{css.Opacity(1), css.Transform("scale(1)")}},
			css.KeyframeStop{Offset: "100%", Rules: []css.Rule{css.Opacity(Number("--fw-opacity-dot")), css.Transform("scale(var(--fw-scale-dot))")}}),
	}
}

// Decl compiles a compact declaration list ("prop: value; prop: value") into
// typed css rules. Every declaration still passes css.RawDecl's validation, so
// the output is the same layered, content-hashed, Strict-CSP class as a
// hand-written css.Style call.
func Decl(decls string) []css.Rule {
	parts := strings.Split(decls, ";")
	out := make([]css.Rule, 0, len(parts))
	for _, d := range parts {
		if i := strings.IndexByte(d, ':'); i > 0 {
			if p, v := strings.TrimSpace(d[:i]), strings.TrimSpace(d[i+1:]); p != "" && v != "" {
				out = append(out, css.RawDecl(p, v))
			}
		}
	}
	return out
}

// SX builds a style sheet from a declaration list plus optional typed rules
// (variants such as Hover, Attr or css.Media, or other sheets).
//
// Other sheets passed in extra act as the base: they are applied first, so the
// declaration list can override them.
func SX(decls string, extra ...css.Rule) css.Sheet {
	rules := make([]css.Rule, 0, len(extra)+8)
	var variants []css.Rule
	for _, r := range extra {
		if base, ok := r.(css.Sheet); ok {
			rules = append(rules, base)
		} else {
			variants = append(variants, r)
		}
	}
	rules = append(rules, Decl(decls)...)
	return css.Style(append(rules, variants...)...)
}

// Hover applies a declaration list on :hover.
func Hover(d string) css.Rule { return css.Hover(Decl(d)...) }

// Attr applies a declaration list when the attribute selector matches.
func Attr(sel string, d string) css.Rule { return css.AttrSel(sel, Decl(d)...) }

// FocusRing is the visible keyboard focus indicator, built from focus tokens.
var FocusRing = css.FocusVisible(
	css.Outline("var(--fw-focus-width) solid var(--fw-focus)"),
	css.RawDecl("outline-offset", "var(--fw-focus-offset)"))
