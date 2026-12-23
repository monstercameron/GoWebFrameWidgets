// Package glyph is a set of current-colour SVG glyphs in the GoWebFrameWidgets
// style: drawn on a 24-unit grid with round strokes, sized by kit.Size, named
// for assistive technology or marked decorative, and coloured, weighted and
// animated through options rather than CSS.
//
// Each glyph is an exported symbol, such as Trash or Menu. A symbol is a
// package-level value whose drawing and CSS are reachable only when a program
// refers to it, so an application's binary holds the glyphs it draws and no
// others. The catalogue of every glyph, with names for pickers and docs, is
// the opt-in package glyph/all.
//
// Every glyph has two kinds of motion. The generic animations (AnimSpin,
// AnimPulse, ...) work on any glyph. Each glyph also has a special animation of
// its own, chosen with AnimSpecial: the trash lid lifts, the bell swings, the
// tick draws itself. Trigger says when either plays: once on load, on hover of
// the glyph or of the link or button around it, in a loop, or while Active is
// true. Stateful glyphs (Menu, Chevron, Play, Eye) also change shape while
// Active is true. Readers who ask for reduced motion get every state change at
// once and no animation.
//
// The only app-side wiring is appending Globals to the app's global CSS, with
// the symbols the app draws.
//
// A glyph goes inside a control through the control's slots. A button takes
// its icon as a Leading func, not as a name, because the kit cannot import
// this package:
//
//	kit.Button(ctx, kit.ButtonOpts{
//		Label:   kit.Msg("trash.label"),
//		Leading: func(ctx context.Context) h.Node { return glyph.Glyph(ctx, glyph.Opts{Symbol: glyph.Trash, Decorative: true}) },
//	})
//
// A NavLink takes one after its label through Trailing, which is hidden from
// assistive technology; a link that leaves the site can use glyph.External
// there in place of the CSS mark:
//
//	widgets.NavLink{Label: kit.Msg("nav.services"), Href: "/services",
//		Trailing: func(ctx context.Context) h.Node { return glyph.Glyph(ctx, glyph.Opts{Symbol: glyph.External, Decorative: true}) }}
package glyph

import (
	"context"
	"strconv"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// Category groups glyphs by what they are for.
type Category string

// The categories, in catalogue order.
const (
	CatNavigation    Category = "navigation"
	CatActions       Category = "actions"
	CatStatus        Category = "status"
	CatDisplay       Category = "display"
	CatCommunication Category = "communication"
	CatMedia         Category = "media"
	CatCode          Category = "code"
	CatFiles         Category = "files"
	CatFinance       Category = "finance"
)

// Categories lists every category in catalogue order.
var Categories = []Category{CatNavigation, CatActions, CatStatus, CatDisplay, CatCommunication, CatMedia, CatCode, CatFiles, CatFinance}

// Weight is the stroke weight.
type Weight string

// The weights. Regular (the zero value) suits body text; Thin suits large
// display sizes and Bold small ones.
const (
	Regular Weight = ""
	Thin    Weight = "thin"
	Bold    Weight = "bold"
)

// Tone is the glyph's colour: the surrounding text colour by default, or a
// palette token.
type Tone string

// The tones. Accent and Cobalt are the interaction colour; Red is the palette
// red, not the signal colour of destructive actions.
const (
	Inherit Tone = ""
	Soft    Tone = "soft"
	Accent  Tone = "accent"
	Emerald Tone = "emerald"
	Cobalt  Tone = "cobalt"
	Red     Tone = "red"
	Amber   Tone = "amber"
)

// Anim is an animation: one of the generic ones, or the glyph's own.
type Anim string

// The animations.
const (
	NoAnim      Anim = ""
	AnimSpecial Anim = "special" // the glyph's own animation
	AnimSpin    Anim = "spin"
	AnimPulse   Anim = "pulse"
	AnimPop     Anim = "pop"
	AnimBounce  Anim = "bounce"
	AnimShake   Anim = "shake"
	AnimWiggle  Anim = "wiggle"
	AnimFloat   Anim = "float"
	AnimDraw    Anim = "draw" // strokes draw themselves in
	AnimFade    Anim = "fade"
)

// Trigger says when the animation plays.
type Trigger string

// The triggers.
const (
	OnLoad   Trigger = ""       // once, when the glyph mounts
	OnHover  Trigger = "hover"  // while the glyph, or the link or button around it, is hovered or focused
	Loop     Trigger = "loop"   // continuously
	OnActive Trigger = "active" // each time Active becomes true
)

// Speed scales the animation's duration.
type Speed string

// The speeds.
const (
	Normal Speed = ""
	Fast   Speed = "fast"
	Slow   Speed = "slow"
)

// Symbol is one glyph: its name, category and drawing, and the CSS for its
// special animation and states. Symbols are the exported values of this
// package, such as Menu and Trash; a symbol is used through Opts.Symbol.
type Symbol struct {
	name     string
	cat      Category
	mirror   bool   // flips in right-to-left locales by default
	stateful bool   // changes shape while Active
	special  string // what its own animation does, for docs and pickers
	shapes   func() []h.Item
	rules    func() []css.GlobalRule
}

// Description describes a symbol for docs and pickers.
type Description struct {
	Name     string
	Category Category
	Special  string
	Stateful bool
	Mirrors  bool
}

// Describe returns the symbol's description. A nil symbol has the zero one.
func (s *Symbol) Describe() Description {
	if s == nil {
		return Description{}
	}
	return Description{Name: s.name, Category: s.cat, Special: s.special, Stateful: s.stateful, Mirrors: s.mirror}
}

// Opts parameterises a glyph. Give Label for a glyph that stands alone as an
// image, or set Decorative when it sits beside text or inside a named control.
// Each option has a reactive twin (WeightFn, ToneFn, ...) that overrides it.
type Opts struct {
	kit.Common
	Symbol     *Symbol
	Label      kit.Text
	Decorative bool
	// Inline sizes the glyph to the surrounding text (--fw-icon-inline) instead
	// of the control icon size, for glyphs inside sentences, links and labels.
	Inline bool

	Weight   Weight
	WeightFn rx.Getter[Weight]
	Tone     Tone
	ToneFn   rx.Getter[Tone]
	// AccentTone colours the glyph's accent part (the dot of info, the spark
	// of a sparkle, the unread dot of a bell), a splash against Tone.
	AccentTone   Tone
	AccentToneFn rx.Getter[Tone]

	Anim      Anim
	AnimFn    rx.Getter[Anim]
	Trigger   Trigger
	TriggerFn rx.Getter[Trigger]
	Speed     Speed
	SpeedFn   rx.Getter[Speed]

	// Active is the state of a stateful glyph (Menu becomes a cross, Chevron
	// turns, Play becomes pause, Eye closes) and the OnActive trigger.
	Active rx.Getter[bool]
	// MirrorRTL flips a directional glyph in right-to-left locales. Nil uses
	// the symbol's own default: arrows and send mirror, others do not.
	MirrorRTL *bool
}

// Glyph renders a glyph. A nil Symbol renders an empty frame and, in
// development builds, a warning.
func Glyph(ctx context.Context, o Opts) h.Node {
	s := o.Symbol
	if s == nil {
		s = &Symbol{}
		ds.Warn("glyph.Glyph: Symbol is nil; pass a symbol such as glyph.Menu")
	}
	if ds.Dev && !o.Decorative && o.Label.Zero() {
		ds.Warn("glyph.Glyph " + s.name + ": set Label for a glyph that stands alone, or Decorative beside text")
	}
	items := []h.Item{
		glyphStyle.Sheet(),
		h.Attr("data-glyph", s.name), h.Attr("data-cat", string(s.cat)),
		h.Attr("viewBox", "0 0 24 24"), h.Attr("focusable", "false"),
		attr("data-weight", o.Weight, o.WeightFn),
		attr("data-tone", o.Tone, o.ToneFn),
		attr("data-accent", o.AccentTone, o.AccentToneFn),
		attr("data-anim", o.Anim, o.AnimFn),
		attr("data-trigger", o.Trigger, o.TriggerFn),
		attr("data-speed", o.Speed, o.SpeedFn),
	}
	if o.Inline {
		// No size attribute, so the coarse-pointer control size cannot win.
		items = append(items, h.Attr("data-inline", ""))
	} else {
		items = append(items, o.SizeAttr())
	}
	if o.Active != nil {
		active := o.Active
		items = append(items, h.BindAttr("data-active", func(t *rx.Track) string { return strconv.FormatBool(active(t)) }))
	}
	mirror := s.mirror
	if o.MirrorRTL != nil {
		mirror = *o.MirrorRTL
	}
	if mirror {
		locale := i18n.Locale(ctx)
		items = append(items, h.BindAttr("data-mirror", func(t *rx.Track) string { return strconv.FormatBool(i18n.Dir(locale(t)) == "rtl") }))
	}
	if o.Decorative || o.Label.Zero() {
		items = append(items, h.Aria("hidden", "true"))
	} else {
		items = append(items, h.Role("img"), o.Label.Attr(ctx, "aria-label"))
	}
	if o.ID != "" {
		items = append(items, h.ID(o.ID))
	}
	items = append(items, o.MotionItems()...)
	items = append(items, o.Attrs...)
	if s.shapes != nil {
		items = append(items, s.shapes()...)
	}
	return o.Themed(h.Elem("svg", items...), false)
}

// attr is a static or reactive data attribute; an empty static value is left out.
func attr[T ~string](name string, v T, fn rx.Getter[T]) h.Item {
	if fn != nil {
		return h.BindAttr(name, func(t *rx.Track) string { return string(fn(t)) })
	}
	if v == "" {
		return h.Group()
	}
	return h.Attr(name, string(v))
}

var glyphStyle = ds.Lazy{Build: func() css.Sheet {
	return kit.SizedSheet(css.Decls("--glyph-stroke: var(--fw-glyph-stroke); display: inline-block; flex: none; inline-size: var(--c-icon); block-size: var(--c-icon); vertical-align: middle; overflow: visible; color: currentColor; stroke: currentColor; stroke-width: var(--glyph-stroke); stroke-linecap: round; stroke-linejoin: round; fill: none"),
		css.AttrSel(`[data-weight="thin"]`, css.Decls("--glyph-stroke: var(--fw-glyph-stroke-thin)")),
		css.AttrSel(`[data-weight="bold"]`, css.Decls("--glyph-stroke: var(--fw-glyph-stroke-bold)")),
		css.AttrSel(`[data-tone="soft"]`, css.Decls("color: var(--fw-fg-soft)")),
		css.AttrSel(`[data-tone="accent"]`, css.Decls("color: var(--fw-blue)")),
		css.AttrSel(`[data-tone="cobalt"]`, css.Decls("color: var(--fw-cobalt)")),
		css.AttrSel(`[data-tone="emerald"]`, css.Decls("color: var(--fw-emerald)")),
		css.AttrSel(`[data-tone="red"]`, css.Decls("color: var(--fw-red)")),
		css.AttrSel(`[data-tone="amber"]`, css.Decls("color: var(--fw-amber)")),
		css.AttrSel(`[data-accent="soft"]`, css.Decls("--glyph-accent: var(--fw-fg-soft)")),
		css.AttrSel(`[data-accent="accent"]`, css.Decls("--glyph-accent: var(--fw-blue)")),
		css.AttrSel(`[data-accent="cobalt"]`, css.Decls("--glyph-accent: var(--fw-cobalt)")),
		css.AttrSel(`[data-accent="emerald"]`, css.Decls("--glyph-accent: var(--fw-emerald)")),
		css.AttrSel(`[data-accent="red"]`, css.Decls("--glyph-accent: var(--fw-red)")),
		css.AttrSel(`[data-accent="amber"]`, css.Decls("--glyph-accent: var(--fw-amber)")),
		css.AttrSel(`[data-speed="fast"]`, css.Decls("--glyph-speed: var(--fw-glyph-speed-fast)")),
		css.AttrSel(`[data-speed="slow"]`, css.Decls("--glyph-speed: var(--fw-glyph-speed-slow)")),
		css.AttrSel(`[data-trigger="loop"]`, css.Decls("--glyph-iter: infinite")),
		css.AttrSel(`[data-inline]`, css.Decls("--c-icon: var(--fw-icon-inline); vertical-align: var(--fw-glyph-drop)")),
	)
}}

// ---- Shapes ----------------------------------------------------------------
//
// Every shape carries pathLength="1", so stroke-dash animations (Draw, and the
// special animations that draw a part) are the same at any size. A part name
// lets a glyph's CSS move one piece of it. Coordinates are on the 24-unit grid.

// opt sets an attribute on a shape.
type opt func(*[]h.Item)

// part names a piece of the glyph for its animation.
func part(n string) opt { return func(i *[]h.Item) { *i = append(*i, h.Attr("data-p", n)) } }

// accent draws the shape in the accent tone.
func accent() opt { return func(i *[]h.Item) { *i = append(*i, h.Attr("data-accent-part", "")) } }

// filled fills the shape instead of stroking it.
func filled() opt { return func(i *[]h.Item) { *i = append(*i, h.Attr("data-fill", "")) } }

func shape(tag string, attrs []h.Item, opts []opt) h.Item {
	items := append([]h.Item{h.Attr("pathLength", "1")}, attrs...)
	for _, o := range opts {
		o(&items)
	}
	return h.Elem(tag, items...)
}

// p is a path.
func p(d string, opts ...opt) h.Item { return shape("path", []h.Item{h.Attr("d", d)}, opts) }

// c is a circle.
func c(cx, cy, radius float64, opts ...opt) h.Item {
	return shape("circle", []h.Item{n("cx", cx), n("cy", cy), n("r", radius)}, opts)
}

// r is a rectangle with rounded corners.
func r(x, y, w, ht, radius float64, opts ...opt) h.Item {
	return shape("rect", []h.Item{n("x", x), n("y", y), n("width", w), n("height", ht), n("rx", radius)}, opts)
}

// g groups shapes into one part.
func g(name string, items ...h.Item) h.Item {
	return h.Elem("g", append([]h.Item{h.Attr("data-p", name)}, items...)...)
}

// ---- Custom symbols --------------------------------------------------------

// PartOpt configures a shape passed to New.
type PartOpt func(*[]h.Item)

// WithPart names a piece of a custom glyph so CSS rules can target it.
func WithPart(name string) PartOpt { return PartOpt(part(name)) }

// WithAccent draws the shape in the glyph's accent tone.
func WithAccent() PartOpt { return PartOpt(accent()) }

// WithFill fills the shape instead of stroking it.
func WithFill() PartOpt { return PartOpt(filled()) }

func convertPartOpts(opts []PartOpt) []opt {
	if len(opts) == 0 {
		return nil
	}
	out := make([]opt, len(opts))
	for i, o := range opts {
		out[i] = opt(o)
	}
	return out
}

// Path creates an SVG path on the 24-unit grid with pathLength="1", so
// stroke-dash animations behave the same as on built-in symbols.
func Path(d string, opts ...PartOpt) h.Item { return p(d, convertPartOpts(opts)...) }

// Circle creates an SVG circle on the 24-unit grid with pathLength="1".
func Circle(cx, cy, radius float64, opts ...PartOpt) h.Item {
	return c(cx, cy, radius, convertPartOpts(opts)...)
}

// Rect creates a rounded SVG rectangle on the 24-unit grid with pathLength="1".
func Rect(x, y, w, ht, radius float64, opts ...PartOpt) h.Item {
	return r(x, y, w, ht, radius, convertPartOpts(opts)...)
}

// Group groups shapes into one named part.
func Group(name string, items ...h.Item) h.Item { return g(name, items...) }

// New defines a custom Symbol from caller-supplied shapes on the 24-unit grid.
// It supports the same animations, triggers, weights, tones and active states
// as built-in symbols.
func New(name string, shapes ...h.Item) *Symbol {
	items := append([]h.Item(nil), shapes...)
	return &Symbol{
		name:    name,
		special: "the strokes draw themselves",
		shapes:  func() []h.Item { return items },
		rules: func() []css.GlobalRule {
			return []css.GlobalRule{
				drawable(name, ":is(path, circle, rect):not([data-fill])"),
				play(name, ":is(path, circle, rect):not([data-fill])", "glyph-draw-part", durSteady, easeOut, "both"),
			}
		},
	}
}

func n(k string, v float64) h.Item { return h.Attr(k, strconv.FormatFloat(v, 'f', -1, 64)) }

// ---- Tokens the glyph CSS reads ---------------------------------------------
//
// The values are in ds/tables_widgets.go. Each animation takes one of a few
// durations, delays and distances, so the timing and motion of the glyphs are
// one scale, not a set of numbers.

const (
	durQuick  = "var(--fw-duration-glyph-quick)"
	durBrisk  = "var(--fw-duration-glyph-brisk)"
	durSteady = "var(--fw-duration-glyph-steady)"
	durSlow   = "var(--fw-duration-glyph-slow)"
	durLoop   = "var(--fw-duration-glyph-loop)"
	durSpin   = "var(--fw-duration-spin)"

	delayStep = "var(--fw-delay-glyph-step)"
	delayBeat = "var(--fw-delay-glyph-beat)"
	delayLate = "var(--fw-delay-glyph-late)"

	nudge   = "var(--fw-glyph-nudge)"
	shift   = "var(--fw-glyph-shift)"
	throw   = "var(--fw-glyph-throw)"
	reach   = "var(--fw-glyph-reach)"
	turn    = "var(--fw-motion-turn)"
	quarter = "var(--fw-glyph-quarter)"
	half    = "var(--fw-glyph-half)"
	tilt    = "var(--fw-glyph-tilt)"
	tiltSm  = "var(--fw-glyph-tilt-sm)"
	tiltXs  = "var(--fw-glyph-tilt-xs)"
	shrink  = "var(--fw-glyph-shrink)"
	grow    = "var(--fw-glyph-grow)"
	swell   = "var(--fw-glyph-swell)"
	flap    = "var(--fw-glyph-flap)"
	faint   = "var(--fw-glyph-faint)"
	dim     = "var(--fw-glyph-dim)"
	arc     = "var(--fw-glyph-arc)"
	arcShrt = "var(--fw-glyph-arc-short)"
	arcLong = "var(--fw-glyph-arc-long)"
	leg     = "var(--fw-glyph-leg)"
	hand    = "var(--fw-glyph-hand)"
	lid     = "var(--fw-glyph-lid)"
	easeOut = "var(--fw-ease-out)"
	easeIn  = "var(--fw-ease-in-out)"
	spring  = "var(--fw-ease-spring)"
)

// neg is a token negated, which the token guard allows.
func neg(token string) string { return "calc(" + token + " * -1)" }

// origin converts a point on the grid to the percentages transform-origin takes
// with transform-box: view-box, so a part turns about its own joint.
func origin(x, y float64) string { return pct(x) + " " + pct(y) }

func pct(v float64) string { return strconv.FormatFloat(v/24*100, 'f', 3, 64) + "%" }

// ---- Selectors and animation helpers ----------------------------------------

// motionOK gates all movement; state changes still apply under reduced motion.
const motionOK = "(prefers-reduced-motion: no-preference)"

// hosts are the elements whose hover or focus plays an OnHover glyph inside them.
const hosts = `:is(a, button, summary, label, [data-glyph-host]):is(:hover, :focus-visible)`

// playing selects part (empty for the glyph itself) of the glyphs matching base
// while their animation should run, under each trigger.
func playing(base, part string) string {
	sp := ""
	if part != "" {
		sp = " " + part
	}
	return base + `:is(:not([data-trigger]), [data-trigger=""], [data-trigger="loop"], [data-trigger="hover"]:hover, [data-trigger="active"][data-active="true"])` + sp +
		", " + hosts + " " + base + `[data-trigger="hover"]` + sp
}

// own selects a glyph whose special animation is chosen.
func own(name string) string { return `svg[data-glyph="` + name + `"][data-anim="special"]` }

// state selects a glyph while Active is true.
func state(name string) string { return `svg[data-glyph="` + name + `"][data-active="true"]` }

// glyphSel selects a glyph by name, whatever its options.
func glyphSel(name string) string { return `svg[data-glyph="` + name + `"]` }

// anim is an animation shorthand over a duration token, scaled by the glyph's
// speed and repeated by its trigger.
func anim(keyframes, dur, easing string, extra ...string) string {
	s := keyframes + " calc(" + dur + " * var(--glyph-speed, 1)) " + easing + " var(--glyph-iter, 1)"
	if len(extra) > 0 {
		s += " " + strings.Join(extra, " ")
	}
	return s
}

// play runs keyframes on part of the named glyph when its special animation plays.
func play(name, part, keyframes, dur, easing string, extra ...string) css.GlobalRule {
	return css.GlobalMedia(css.LayerBaseState, motionOK, playing(own(name), part), css.Decls("animation: "+anim(keyframes, dur, easing, extra...)))
}

// playMany runs several animations at once on part of the named glyph.
func playMany(name, part string, spans ...string) css.GlobalRule {
	return css.GlobalMedia(css.LayerBaseState, motionOK, playing(own(name), part), css.Decls("animation: "+strings.Join(spans, ", ")))
}

// span is one animation of a playMany list.
func span(keyframes, dur, easing string, extra ...string) string {
	return anim(keyframes, dur, easing, extra...)
}

// origins sets where a part turns or scales from, in grid units.
func origins(name, part string, x, y float64) css.GlobalRule {
	return css.Global(css.LayerBaseState, glyphSel(name)+" "+part, css.Decls("transform-box: view-box; transform-origin: "+origin(x, y)))
}

// rest sets a part's resting style, whatever the glyph's options.
func rest(name, part, decls string) css.GlobalRule {
	return css.Global(css.LayerBaseState, glyphSel(name)+" "+part, css.Decls(decls))
}

// drawable lets a part be drawn in with stroke-dashoffset; with pathLength 1 a
// dash of 1 is the whole stroke, so nothing changes at rest.
func drawable(name, part string) css.GlobalRule {
	return rest(name, part, "stroke-dasharray: 1")
}

// whenActive applies decls to part of the named glyph while Active is true,
// with a transition when motion is welcome.
func whenActive(name, part, decls, transition string) []css.GlobalRule {
	sp := ""
	if part != "" {
		sp = " " + part
	}
	return []css.GlobalRule{
		css.Global(css.LayerBaseState, state(name)+sp, css.Decls(decls)),
		css.GlobalMedia(css.LayerBaseState, motionOK, glyphSel(name)+sp, css.Decls("transition: "+transition)),
	}
}

// kf is a keyframes rule from offset and declaration pairs.
func kf(name string, stops ...string) css.GlobalRule {
	ks := make([]css.KeyframeStop, 0, len(stops)/2)
	for i := 0; i+1 < len(stops); i += 2 {
		ks = append(ks, css.KeyframeStop{Offset: stops[i], Rules: []css.Rule{css.Decls(stops[i+1])}})
	}
	return css.Keyframes(name, ks...)
}

// ---- Globals ----------------------------------------------------------------

// Globals is the CSS for the given symbols, with the base rules and the generic
// animations that every glyph uses. Append it to the app's global CSS. A glyph
// left out still draws, weights, tones and plays the generic animations; only
// its own special animation and Active states are missing.
func Globals(symbols ...*Symbol) []css.GlobalRule {
	out := append(baseRules(), genericRules()...)
	for _, s := range symbols {
		if s != nil && s.rules != nil {
			out = append(out, s.rules()...)
		}
	}
	return out
}

func baseRules() []css.GlobalRule {
	return []css.GlobalRule{
		css.Global(css.LayerBaseState, `svg[data-glyph] [data-fill]`, css.Decls("fill: currentColor; stroke: none")),
		css.Global(css.LayerBaseState, `svg[data-glyph] [data-accent-part]`, css.Decls("stroke: var(--glyph-accent, currentColor)")),
		css.Global(css.LayerBaseState, `svg[data-glyph] [data-accent-part][data-fill]`, css.Decls("fill: var(--glyph-accent, currentColor); stroke: none")),
		css.Global(css.LayerBaseState, `svg[data-glyph] [data-p]`, css.Decls("transform-box: view-box; transform-origin: 50% 50%")),
		// scale and not transform, which the generic animations set: a mirrored
		// glyph stays mirrored while it plays.
		css.Global(css.LayerBaseState, `svg[data-glyph][data-mirror="true"]`, css.Decls("scale: -1 1")),
		// Keyframes that several glyphs share are always present, so Globals of
		// any set of symbols defines each name once.
		kf("glyph-draw-part", "from", "stroke-dashoffset: 1"),
		kf("glyph-pop-part", "from", "transform: scale(0)", "70%", "transform: scale(var(--fw-glyph-swell))"),
		kf("glyph-twinkle", "0%, 100%", "transform: scale(1); opacity: 1", "40%", "transform: scale("+shrink+") rotate("+tiltSm+"); opacity: "+faint),
	}
}

func genericRules() []css.GlobalRule {
	gen := []css.GlobalRule{
		kf("glyph-spin", "to", "transform: rotate(360deg)"),
		kf("glyph-pulse", "50%", "transform: scale("+grow+"); opacity: "+dim),
		kf("glyph-pop", "from", "transform: scale("+shrink+"); opacity: 0", "60%", "transform: scale("+grow+"); opacity: 1", "to", "transform: none"),
		kf("glyph-bounce", "0%, 100%", "transform: none", "35%", "transform: translateY("+neg(throw)+")", "55%", "transform: translateY("+nudge+")", "75%", "transform: translateY("+neg(shift)+")"),
		kf("glyph-shake", "0%, 100%", "transform: none", "20%, 60%", "transform: translateX("+neg(shift)+")", "40%, 80%", "transform: translateX("+shift+")"),
		kf("glyph-wiggle", "0%, 100%", "transform: none", "25%", "transform: rotate("+neg(tilt)+")", "75%", "transform: rotate("+tilt+")"),
		kf("glyph-float", "0%, 100%", "transform: none", "50%", "transform: translateY("+neg(shift)+")"),
		kf("glyph-draw", "from", "stroke-dashoffset: 1"),
		kf("glyph-fill-in", "from", "opacity: 0"),
		kf("glyph-fade", "from", "opacity: 0"),
	}
	g := func(a Anim, part, decl string) css.GlobalRule {
		return css.GlobalMedia(css.LayerBaseState, motionOK, playing(`svg[data-glyph][data-anim="`+string(a)+`"]`, part), css.Decls(decl))
	}
	return append(gen,
		g(AnimSpin, "", "animation: "+anim("glyph-spin", durSpin, "linear")),
		g(AnimPulse, "", "animation: "+anim("glyph-pulse", durSteady, easeIn)),
		g(AnimPop, "", "animation: "+anim("glyph-pop", durBrisk, spring, "both")),
		g(AnimBounce, "", "animation: "+anim("glyph-bounce", durSteady, easeOut)),
		g(AnimShake, "", "animation: "+anim("glyph-shake", durBrisk, easeIn)),
		g(AnimWiggle, "", "animation: "+anim("glyph-wiggle", durBrisk, easeIn)),
		g(AnimFloat, "", "animation: "+anim("glyph-float", durLoop, easeIn)),
		g(AnimDraw, ":is(path, circle, rect, line, polyline):not([data-fill])", "stroke-dasharray: 1; animation: "+anim("glyph-draw", durSteady, easeOut, "both")),
		g(AnimDraw, "[data-fill]", "animation: "+anim("glyph-fill-in", durSteady, easeOut, "both")),
		g(AnimFade, "", "animation: "+anim("glyph-fade", durBrisk, easeOut, "both")),
	)
}
