package pages

import (
	"context"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
	"github.com/monstercameron/GoWebFrameWidgets/widgets/glyph"
	"github.com/monstercameron/GoWebFrameWidgets/widgets/glyph/all"
)

// The lab's choices map to the glyph package's values. A choice that is the
// zero value has no entry, so the generated code leaves the field out.
var (
	glyphWeights  = map[string]glyph.Weight{"regular": glyph.Regular, "thin": glyph.Thin, "bold": glyph.Bold}
	glyphTones    = map[string]glyph.Tone{"inherit": glyph.Inherit, "soft": glyph.Soft, "accent": glyph.Accent, "emerald": glyph.Emerald, "cobalt": glyph.Cobalt, "red": glyph.Red, "amber": glyph.Amber}
	glyphAnims    = map[string]glyph.Anim{"none": glyph.NoAnim, "special": glyph.AnimSpecial, "spin": glyph.AnimSpin, "pulse": glyph.AnimPulse, "pop": glyph.AnimPop, "bounce": glyph.AnimBounce, "shake": glyph.AnimShake, "wiggle": glyph.AnimWiggle, "float": glyph.AnimFloat, "draw": glyph.AnimDraw, "fade": glyph.AnimFade}
	glyphTriggers = map[string]glyph.Trigger{"load": glyph.OnLoad, "hover": glyph.OnHover, "loop": glyph.Loop, "active": glyph.OnActive}
	glyphSpeeds   = map[string]glyph.Speed{"normal": glyph.Normal, "fast": glyph.Fast, "slow": glyph.Slow}
)

var (
	glyphWeightCode  = map[string]string{"thin": "glyph.Thin", "bold": "glyph.Bold"}
	glyphToneCode    = map[string]string{"soft": "glyph.Soft", "accent": "glyph.Accent", "emerald": "glyph.Emerald", "cobalt": "glyph.Cobalt", "red": "glyph.Red", "amber": "glyph.Amber"}
	glyphAnimCode    = map[string]string{"special": "glyph.AnimSpecial", "spin": "glyph.AnimSpin", "pulse": "glyph.AnimPulse", "pop": "glyph.AnimPop", "bounce": "glyph.AnimBounce", "shake": "glyph.AnimShake", "wiggle": "glyph.AnimWiggle", "float": "glyph.AnimFloat", "draw": "glyph.AnimDraw", "fade": "glyph.AnimFade"}
	glyphTriggerCode = map[string]string{"hover": "glyph.OnHover", "loop": "glyph.Loop", "active": "glyph.OnActive"}
	glyphSpeedCode   = map[string]string{"fast": "glyph.Fast", "slow": "glyph.Slow"}
)

// glyphVar is the package-level symbol for a glyph name: check-circle is CheckCircle.
func glyphVar(name string) string {
	var b strings.Builder
	for _, part := range strings.Split(name, "-") {
		b.WriteString(strings.ToUpper(part[:1]) + part[1:])
	}
	return b.String()
}

// glyphLab is the Glyph lab: pickers for each option, the code they produce,
// and a gallery of every glyph by category.
func glyphLab() *lab {
	tones := []string{"inherit", "soft", "accent", "emerald", "cobalt", "red", "amber"}
	params := []*param{
		choose("symbol", "Symbol", "menu", all.Names()...),
		content("label", "Label", "Open menu"),
		toggle("decorative", "Decorative", false),
		toggle("inline", "Inline", false),
		choose("weight", "Weight", "regular", "regular", "thin", "bold"),
		choose("tone", "Tone", "inherit", tones...),
		choose("accentTone", "Accent tone", "inherit", tones...),
		choose("anim", "Anim", "special", "special", "none", "spin", "pulse", "pop", "bounce", "shake", "wiggle", "float", "draw", "fade"),
		choose("trigger", "Trigger", "hover", "load", "hover", "loop", "active"),
		choose("speed", "Speed", "normal", "normal", "fast", "slow"),
		toggle("active", "Active", false),
	}
	return widgetLab("feedback", "glyph", "Glyph", events(params),
		func(ctx context.Context, l *lab) h.Node {
			sym, _ := all.Lookup(l.s("symbol"))
			o := glyph.Opts{
				Common: demo(l), Symbol: sym, Label: l.text("label"), Decorative: l.b("decorative"), Inline: l.b("inline"),
				Weight: glyphWeights[l.s("weight")], Tone: glyphTones[l.s("tone")], AccentTone: glyphTones[l.s("accentTone")],
				Anim: glyphAnims[l.s("anim")], Trigger: glyphTriggers[l.s("trigger")], Speed: glyphSpeeds[l.s("speed")],
			}
			if l.b("active") {
				o.Active = rx.Const(true)
			}
			// The same glyph, drawn beside a sentence and inside a button.
			inline := glyph.Opts{Symbol: sym, Decorative: true, Inline: true, Tone: o.Tone, Anim: o.Anim, Trigger: o.Trigger, Active: o.Active}
			inButton := glyph.Opts{Symbol: sym, Decorative: true, Tone: o.Tone, Anim: o.Anim, Trigger: o.Trigger, Speed: o.Speed, Active: o.Active}
			return h.Div(
				glyph.Glyph(ctx, o),
				h.P(glyphRowStyle.Sheet(), kit.Lit("Inline in a sentence: ").Node(ctx), glyph.Glyph(ctx, inline), kit.Lit(" beside the text.").Node(ctx)),
				kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{Size: kit.SizeMd}, Label: kit.Lit("Hover the button"), Leading: func(ctx context.Context) h.Node { return glyph.Glyph(ctx, inButton) }}),
				glyphGallery(ctx),
			)
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.add("Symbol", "glyph."+glyphVar(l.sT(t, "symbol")))
			if !g.has("decorative") {
				g.str("label", "Label")
			}
			g.yes("decorative", "Decorative")
			g.yes("inline", "Inline")
			g.from("weight", "Weight", glyphWeightCode)
			g.from("tone", "Tone", glyphToneCode)
			g.from("accentTone", "AccentTone", glyphToneCode)
			g.from("anim", "Anim", glyphAnimCode)
			g.from("trigger", "Trigger", glyphTriggerCode)
			g.from("speed", "Speed", glyphSpeedCode)
			if g.has("active") {
				g.add("Active", "rx.Const(true)")
			}
			return g.render("glyph.Glyph(ctx, glyph.Opts")
		})
}

// glyphGallery lists every glyph by category, drawn at rest with its name and
// what its special animation does.
func glyphGallery(ctx context.Context) h.Node {
	groups := []h.Item{glyphGalleryStyle.Sheet(), h.H3(glyphHeadStyle.Sheet(), kit.Msg("gl.gallery").Node(ctx))}
	for _, c := range all.Categories {
		var cells []h.Item
		for _, s := range all.In(c) {
			d := s.Describe()
			cells = append(cells, h.Li(glyphCellStyle.Sheet(),
				glyph.Glyph(ctx, glyph.Opts{Symbol: s, Decorative: true}),
				h.Span(glyphNameStyle.Sheet(), kit.Lit(d.Name).Node(ctx)),
				h.P(ds.Muted, kit.Msg("gl.special."+d.Name).Node(ctx))))
		}
		groups = append(groups, h.Section(glyphSectionStyle.Sheet(), h.H4(glyphHeadStyle.Sheet(), kit.Msg("gl.cat."+string(c)).Node(ctx)), h.Ul(glyphListStyle.Sheet(), h.Fragment(cells...))))
	}
	return h.Div(groups...)
}

var (
	glyphRowStyle = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("margin: 0; display: flex; flex-wrap: wrap; align-items: center; gap: var(--fw-space-xs)"))
	}}
	glyphGalleryStyle = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; flex-direction: column; gap: var(--fw-space-md)"))
	}}
	glyphSectionStyle = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; flex-direction: column; gap: var(--fw-space-sm)"))
	}}
	glyphHeadStyle = ds.Lazy{Build: func() css.Sheet { return css.Style(css.Decls("margin: 0")) }}
	glyphListStyle = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: grid; grid-template-columns: var(--fw-cols-cells); gap: var(--fw-space-sm); margin: 0; padding: 0; list-style: none"))
	}}
	glyphCellStyle = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; flex-direction: column; align-items: flex-start; gap: var(--fw-space-xs); min-width: 0"))
	}}
	glyphNameStyle = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("font-family: var(--fw-font-code); font-size: var(--fw-text-sm)"))
	}}
)

// glyphRef documents the options of the glyph and its reactive twins.
func glyphRef() []refRow {
	return []refRow{
		{"Symbol", "*glyph.Symbol", "nil", "The glyph to draw: a package-level symbol such as glyph.Menu, or one from glyph/all.Lookup. A nil symbol draws an empty frame and warns in development.", "symbol"},
		{"Label", "kit.Text", "none", "Accessible name for a glyph that stands alone as an image. Leave it unset when Decorative is true.", "label"},
		{"Decorative", "bool", "false", "Hide the glyph from assistive technology because a nearby text or named control already says it.", "decorative"},
		{"Inline", "bool", "false", "Size the glyph to the surrounding text (--fw-icon-inline) instead of the control icon size, for glyphs inside sentences and labels.", "inline"},
		{"Weight", "glyph.Weight", "Regular", "Stroke weight: Regular, Thin or Bold.", "weight"},
		{"WeightFn", "rx.Getter[glyph.Weight]", "nil", "Reactive Weight; overrides Weight when set.", ""},
		{"Tone", "glyph.Tone", "Inherit", "Colour: the surrounding text colour, or Soft, Accent, Emerald, Cobalt, Red or Amber.", "tone"},
		{"ToneFn", "rx.Getter[glyph.Tone]", "nil", "Reactive Tone; overrides Tone when set.", ""},
		{"AccentTone", "glyph.Tone", "Inherit", "Colour of the accent part, such as the dot of info or the unread dot of a bell.", "accentTone"},
		{"AccentToneFn", "rx.Getter[glyph.Tone]", "nil", "Reactive AccentTone; overrides AccentTone when set.", ""},
		{"Anim", "glyph.Anim", "NoAnim", "AnimSpecial plays the glyph's own animation; the others are the generic ones, such as AnimSpin or AnimPulse.", "anim"},
		{"AnimFn", "rx.Getter[glyph.Anim]", "nil", "Reactive Anim; overrides Anim when set.", ""},
		{"Trigger", "glyph.Trigger", "OnLoad", "When the animation plays: OnLoad once, OnHover, Loop, or OnActive each time Active becomes true.", "trigger"},
		{"TriggerFn", "rx.Getter[glyph.Trigger]", "nil", "Reactive Trigger; overrides Trigger when set.", ""},
		{"Speed", "glyph.Speed", "Normal", "Scales the animation's duration: Normal, Fast or Slow.", "speed"},
		{"SpeedFn", "rx.Getter[glyph.Speed]", "nil", "Reactive Speed; overrides Speed when set.", ""},
		{"Active", "rx.Getter[bool]", "nil", "State of a stateful glyph (Menu becomes a cross, Chevron turns, Play becomes pause, Eye closes), and the OnActive trigger.", "active"},
		{"MirrorRTL", "*bool", "nil", "Mirror a directional glyph in right-to-left locales. Nil uses the symbol's default: arrow-right, external and send mirror.", ""},
	}
}
