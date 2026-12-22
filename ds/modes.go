package ds

import (
	"strconv"
	"strings"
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
	FadeTrans   = anim.Fade(anim.WithDuration(Duration("--fw-duration-base")))
	ScaleTrans  = anim.Scale(anim.WithDuration(Duration("--fw-duration-moderate")))
	DrawerTrans = anim.Slide(anim.SlideLeft, anim.WithDistance(int(Pixels("--fw-motion-slide-md"))), anim.WithDuration(Duration("--fw-duration-slow")))
)

// MotionTransition builds a short, token-based entrance and its reverse.
// Unknown presets produce an empty transition.
func MotionTransition(preset string, duration time.Duration) anim.Transition {
	opts := []anim.PresetOption{anim.WithDuration(duration), anim.WithEasing(Value("--fw-ease"))}
	var dir anim.SlideDirection
	switch preset {
	case "fade":
		return anim.Fade(opts...)
	case "scale":
		tr := anim.Scale(opts...)
		// The framework's subtle 5% change is hard to see on short labels.
		from := Value("--fw-scale-flat")
		if _, ok := tr.Enter[0]["scale"]; ok {
			tr.Enter[0]["scale"], tr.Exit[1]["scale"] = from, from
		} else {
			scale := "scale(" + from + ")"
			tr.Enter[0]["transform"], tr.Exit[1]["transform"] = scale, scale
		}
		return tr
	case "rise":
		dir = anim.SlideUp
	case "drop":
		dir = anim.SlideDown
	case "left":
		dir = anim.SlideLeft
	case "right":
		dir = anim.SlideRight
	default:
		return anim.Transition{}
	}
	return anim.Slide(dir, append(opts, anim.WithDistance(int(Pixels("--fw-motion-slide-sm"))))...)
}

// Shared style primitives. They use design tokens only.
var (
	Muted      = css.Style(css.Decls("margin: 0; font-size: var(--fw-text-md); color: var(--fw-muted)"))
	Soft       = css.Style(css.Decls("font-size: var(--fw-text-md); color: var(--fw-fg-soft)"))
	Strong     = css.Style(css.Decls("font-weight: var(--fw-weight-semibold)"))
	Prose      = css.Style(css.Decls("margin: 0; font-size: var(--fw-text-base); color: var(--fw-fg-soft); max-width: var(--fw-size-measure); line-height: var(--fw-leading-normal)"))
	Status     = css.Style(css.Decls("margin: 0; font-size: var(--fw-text-md); color: var(--fw-fg-soft); min-height: var(--fw-space-lg)"))
	TNum       = css.Style(css.Decls("font-family: var(--fw-font-display); font-variant-numeric: tabular-nums; letter-spacing: var(--fw-tracking-numeric)"))
	Heading    = css.Style(css.Decls("margin: 0; font-family: var(--fw-font-display); font-weight: var(--fw-weight-semibold); font-size: var(--fw-text-2xl); line-height: var(--fw-leading-tight)"))
	PlateTitle = css.Style(css.Decls("margin: 0; font-family: var(--fw-font-display); font-weight: var(--fw-weight-semibold); font-size: var(--fw-text-xl); line-height: var(--fw-leading-tight)"))
	Panel      = css.Style(css.Decls("background: var(--fw-surface); border: var(--fw-border-width) solid var(--fw-border); border-radius: var(--fw-radius-md); padding: var(--fw-space-md)"))
	ColStack   = css.Style(css.Decls("display: flex; flex-direction: column; min-width: 0; gap: var(--fw-space-md)"))
	ColTight   = css.Style(css.Decls("display: flex; flex-direction: column; gap: var(--fw-space-xs)"))
	RowWrap    = css.Style(css.Decls("display: flex; flex-wrap: wrap; align-items: center; gap: var(--fw-space-sm)"))
	RowBetween = css.Style(RowWrap, css.Decls("justify-content: space-between"))
	RuleTop    = css.Style(css.Decls("border-top: var(--fw-border-width) solid var(--fw-fg)"))
	// SrOnly hides text from sight and keeps it for screen readers. Mind the
	// accessible name: in a grid or flex row, a visible child and a hidden one
	// may be joined with no space, so "CashFlux" and a hidden "4,149 commits"
	// read as "CashFlux4,149 commits". Start the hidden text with its own
	// separator (a space or a comma), or describe the element with kit.Description.
	SrOnly = css.Style(css.Decls("position: absolute; width: 1px; height: 1px; margin: -1px; padding: 0; overflow: hidden; clip: rect(0, 0, 0, 0); white-space: nowrap; border: 0"))
)

// Coarse matches touch screens, which get larger targets.
const Coarse = "(pointer: coarse)"

// Breakpoints, read from the --fw-bp-* tokens because a media query cannot use
// var(). The layout goes from a single column on phones, through tablets and
// laptops, to ultrawide screens that get wider pages and more columns.
var (
	BelowMD = "(max-width: " + beside("--fw-bp-md", -0.01) + ")" // phones: one column
	BelowLG = "(max-width: " + beside("--fw-bp-lg", -0.01) + ")" // tablets and below: collapsed bar filters
	AtMD    = "(min-width: " + Value("--fw-bp-md") + ")"         // tablets and up: two columns
	AtLG    = "(min-width: " + Value("--fw-bp-lg") + ")"         // laptops
	AtXL    = "(min-width: " + Value("--fw-bp-xl") + ")"         // large desktops: wider pages
	At2XL   = "(min-width: " + Value("--fw-bp-2xl") + ")"        // ultrawide: widest pages, denser forms

	Short     = "(max-height: " + Value("--fw-bp-short") + ")"                       // landscape phones: little vertical room
	TallPhone = BelowMD + " and (min-height: " + beside("--fw-bp-short", 0.01) + ")" // portrait phones
)

// beside is a rem breakpoint moved just off itself, so that the ranges on the two
// sides of it do not overlap.
func beside(name string, by float64) string {
	rem, err := strconv.ParseFloat(strings.TrimSuffix(Value(name), "rem"), 64)
	if err != nil {
		panic("ds: " + name + " is not a rem length: " + Value(name))
	}
	return strconv.FormatFloat(rem+by, 'f', 2, 64) + "rem"
}

// Touch makes an element at least --fw-touch-target tall for coarse pointers
// (fingers), without changing it for a mouse.
func Touch() css.Rule {
	return css.Media(Coarse, css.Decls("min-height: var(--fw-touch-target)"))
}

// TouchChip is Touch for a small square button that sits inside other content,
// where the full target would swell its row.
func TouchChip() css.Rule {
	return css.Media(Coarse, css.Decls("min-width: var(--fw-control-icon-sm); min-height: var(--fw-control-icon-sm)"))
}

// Calm switches an entrance animation off for people who prefer reduced motion.
func Calm() css.Rule {
	return css.Media("(prefers-reduced-motion: reduce)", css.Decls("animation: none"))
}

// Page returns a centred page column whose width follows the screen: the page
// grows at the XL and 2XL breakpoints and the gutter is fluid.
func Page() css.Sheet {
	return css.Style(css.Decls("max-width: var(--fw-page-max); margin: 0 auto; padding: var(--fw-space-lg) var(--fw-inset-x) var(--fw-space-xl); display: flex; flex-direction: column; gap: var(--fw-space-md); font-family: var(--fw-font-body); color: var(--fw-fg)"),
		css.Media(AtXL, css.Decls("max-width: var(--fw-page-wide)")),
		css.Media(At2XL, css.Decls("max-width: var(--fw-page-ultra)")))
}
