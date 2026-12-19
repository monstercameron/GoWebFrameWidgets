package ds

import (
	"time"

	"github.com/monstercameron/GoWebFrameWerks/anim"
	"github.com/monstercameron/GoWebFrameWerks/css"
)

// Mode is one of the colour modes the tokens ship in.
type Mode struct{ ID, Label, Note string }

// Modes lists the colour modes. "contrast" is the special mode: pure black and
// white with yellow accents and hard white rules.
var Modes = []Mode{
	{"light", "Light", "Day dial: cool enamel with graphite ink."},
	{"dark", "Dark", "Night dial: lume-white engraving on gunmetal."},
	{"contrast", "Contrast", "High contrast: pure black and white, yellow accents, hard white rules."},
}

// Shared motion presets, all built from the native anim package.
var (
	FadeTrans   = anim.Fade(anim.WithDuration(160 * time.Millisecond))
	ScaleTrans  = anim.Scale(anim.WithDuration(180 * time.Millisecond))
	DrawerTrans = anim.Slide(anim.SlideLeft, anim.WithDistance(28), anim.WithDuration(220*time.Millisecond))
)

// Shared style primitives. They use design tokens only.
var (
	Muted      = SX("margin: 0; font-size: var(--fw-text-md); color: var(--fw-muted)")
	Soft       = SX("font-size: var(--fw-text-md); color: var(--fw-fg-soft)")
	Strong     = SX("font-weight: var(--fw-weight-semibold)")
	Prose      = SX("margin: 0; font-size: var(--fw-text-base); color: var(--fw-fg-soft); max-width: 64ch; line-height: var(--fw-leading-normal)")
	Status     = SX("margin: 0; font-size: var(--fw-text-md); color: var(--fw-fg-soft); min-height: var(--fw-space-lg)")
	TNum       = SX("font-family: var(--fw-font-display); font-variant-numeric: tabular-nums; letter-spacing: 0.01em")
	Heading    = SX("margin: 0; font-family: var(--fw-font-display); font-weight: var(--fw-weight-semibold); font-size: var(--fw-text-2xl); line-height: var(--fw-leading-tight)")
	PlateTitle = SX("margin: 0; font-family: var(--fw-font-display); font-weight: var(--fw-weight-semibold); font-size: var(--fw-text-xl); line-height: var(--fw-leading-tight)")
	Panel      = SX("background: var(--fw-surface); border: var(--fw-border-width) solid var(--fw-border); border-radius: var(--fw-radius-md); padding: var(--fw-space-md)")
	ColStack   = SX("display: flex; flex-direction: column; gap: var(--fw-space-md)")
	ColTight   = SX("display: flex; flex-direction: column; gap: var(--fw-space-xs)")
	RowWrap    = SX("display: flex; flex-wrap: wrap; align-items: center; gap: var(--fw-space-sm)")
	RowBetween = SX("justify-content: space-between", RowWrap)
	RuleTop    = SX("border-top: var(--fw-border-width) solid var(--fw-fg)")
	SrOnly     = SX("position: absolute; width: 1px; height: 1px; margin: -1px; padding: 0; overflow: hidden; clip: rect(0, 0, 0, 0); white-space: nowrap; border: 0")
)

// Breakpoints. Media queries cannot read custom properties, so these mirror the
// --fw-bp-* tokens. The layout goes from a single column on phones, through
// tablets and laptops, to ultrawide screens that get wider pages and more columns.
const (
	BelowMD = "(max-width: 47.99rem)" // phones: one column
	BelowLG = "(max-width: 63.99rem)" // tablets and below: collapsed bar filters
	AtMD    = "(min-width: 48rem)"    // tablets and up: two columns
	AtLG    = "(min-width: 64rem)"    // laptops
	AtXL    = "(min-width: 90rem)"    // large desktops: wider pages
	At2XL   = "(min-width: 120rem)"   // ultrawide: widest pages, denser forms
	Coarse  = "(pointer: coarse)"     // touch: larger targets

	Short     = "(max-height: 36rem)"                              // landscape phones: little vertical room
	TallPhone = "(max-width: 47.99rem) and (min-height: 36.01rem)" // portrait phones
)

// Touch makes an element at least --fw-touch-target tall for coarse pointers
// (fingers), without changing it for a mouse.
func Touch() css.Rule {
	return css.Media(Coarse, Decl("min-height: var(--fw-touch-target)")...)
}

// TouchChip is Touch for a small square button that sits inside other content,
// where the full target would swell its row.
func TouchChip() css.Rule {
	return css.Media(Coarse, Decl("min-width: var(--fw-control-icon-sm); min-height: var(--fw-control-icon-sm)")...)
}

// Page returns a centred page column whose width follows the screen: the page
// grows at the XL and 2XL breakpoints and the gutter is fluid.
func Page() css.Sheet {
	return SX("max-width: var(--fw-page-max); margin: 0 auto; padding: var(--fw-space-lg) var(--fw-inset-x) var(--fw-space-xl); display: flex; flex-direction: column; gap: var(--fw-space-md); font-family: var(--fw-font-body); color: var(--fw-fg)",
		css.Media(AtXL, Decl("max-width: var(--fw-page-wide)")...),
		css.Media(At2XL, Decl("max-width: var(--fw-page-ultra)")...))
}
