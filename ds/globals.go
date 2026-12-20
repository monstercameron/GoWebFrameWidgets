package ds

import (
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/css"
)

// Globals returns the global CSS of the stock design: the reset, the light
// tokens on :root, one override block per colour mode, and the keyframes. Pass
// it to app.WithGlobalCSS. Config.Globals is the same for a tuned design.
func Globals() []css.GlobalRule { return Config{}.Globals() }

// lamp is the flash of a StatGrid lamp: lit and enlarged, then settling dark.
func lamp(name string) css.GlobalRule {
	return css.Keyframes(name,
		css.KeyframeStop{Offset: "0%", Rules: []css.Rule{css.Opacity(1), css.Transform("scale(var(--fw-scale-lamp))")}},
		css.KeyframeStop{Offset: "100%", Rules: []css.Rule{css.Opacity(Number("--fw-opacity-lamp")), css.Transform("scale(1)")}})
}

// keyframes returns the animations the --fw-anim-* tokens name.
func keyframes() []css.GlobalRule {
	return []css.GlobalRule{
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
		// Two identical keyframes: alternating the name replays the lamp on
		// every change without remounting the element.
		lamp("fw-lamp-a"), lamp("fw-lamp-b"),
		css.Keyframes("fw-dot",
			css.KeyframeStop{Offset: "0%", Rules: []css.Rule{css.Opacity(Number("--fw-opacity-dot")), css.Transform("scale(var(--fw-scale-dot))")}},
			css.KeyframeStop{Offset: "40%", Rules: []css.Rule{css.Opacity(1), css.Transform("scale(1)")}},
			css.KeyframeStop{Offset: "100%", Rules: []css.Rule{css.Opacity(Number("--fw-opacity-dot")), css.Transform("scale(var(--fw-scale-dot))")}}),
	}
}

// Decl compiles a compact declaration list into checked rules, one per
// declaration. Empty segments are ignored. Unknown properties panic.
func Decl(decls string) []css.Rule {
	out := make([]css.Rule, 0, strings.Count(decls, ";")+1)
	for item := range strings.SplitSeq(decls, ";") {
		item = strings.TrimSpace(item)
		if item == "" {
			continue
		}
		prop, value, _ := strings.Cut(item, ":")
		value = strings.TrimSpace(value)
		if value == "" {
			// Keep malformed declarations on the framework's coded error path.
			out = append(out, css.Decls(item))
			continue
		}
		switch strings.TrimSpace(prop) {
		case "field-sizing":
			// Auto-growing text areas. Absent from css.Decls in v1.7 (FW-008).
			out = append(out, css.RawDecl("field-sizing", value))
		case "-webkit-touch-callout":
			// Native touch callouts. Absent from css.Decls in v1.7 (FW-008).
			out = append(out, css.RawDecl("-webkit-touch-callout", value))
		default:
			out = append(out, css.Decls(item))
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
	css.Decls("outline-offset: var(--fw-focus-offset)"))
