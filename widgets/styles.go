package widgets

import (
	"github.com/monstercameron/GoWebFrameWerks/css"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// motion keeps state changes immediate when the user prefers reduced motion.
// The global reset alone has lower precedence than a component's own rules.
func motion(rules ...css.Rule) css.Rule {
	return css.Media("(prefers-reduced-motion: no-preference)", rules...)
}

// pointerHover avoids leaving a hover highlight behind after a tap.
func pointerHover(rule css.Rule) css.Rule {
	return css.Media("(hover: hover)", css.Hover(rule))
}

// toneRules point --w-tone and --w-tint at the colours of the data-tone.
func toneRules() []css.Rule {
	return []css.Rule{
		css.AttrSel(`[data-tone="neutral"]`, css.Decls("--w-tone: var(--fw-border-strong); --w-tint: var(--fw-surface-alt); --w-solid: var(--fw-fg)")),
		css.AttrSel(`[data-tone="info"]`, css.Decls("--w-tone: var(--fw-blue); --w-tint: var(--fw-accent-tint); --w-solid: var(--fw-blue)")),
		css.AttrSel(`[data-tone="success"]`, css.Decls("--w-tone: var(--fw-emerald); --w-tint: var(--fw-emerald-tint); --w-solid: var(--fw-emerald)")),
		css.AttrSel(`[data-tone="warning"]`, css.Decls("--w-tone: var(--fw-amber); --w-tint: var(--fw-amber-tint); --w-solid: var(--fw-amber)")),
		css.AttrSel(`[data-tone="danger"]`, css.Decls("--w-tone: var(--fw-rose); --w-tint: var(--fw-rose-tint); --w-solid: var(--fw-rose)")),
	}
}

// Shared pieces. A widget sets no margin around itself: whatever lays it out
// spaces it.
var (
	hintStyle = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("margin: 0; font-size: var(--fw-text-sm); color: var(--fw-muted)"))
	}}

	// root is a widget that fills its container.
	root = ds.Lazy{Build: func() css.Sheet {
		return kit.SizedSheet(css.Decls("display: flex; flex-direction: column; gap: var(--fw-space-xs); min-width: 0; max-width: 100%; overflow-wrap: break-word; font-size: var(--c-text); color: var(--fw-fg)"))
	}}
	// fit is a widget that keeps its own size.
	fit = ds.Lazy{Build: func() css.Sheet {
		return kit.SizedSheet(css.Decls("display: inline-flex; width: fit-content; height: fit-content; max-width: 100%; min-width: 0; font-size: var(--c-text); color: var(--fw-fg)"))
	}}

	rowWrap = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; flex-wrap: wrap; align-items: center; gap: var(--fw-space-xs)"))
	}}
	rowEnd   = ds.Lazy{Build: func() css.Sheet { return css.Style(rowWrap.Sheet(), css.Decls("justify-content: flex-end")) }}
	rowSplit = ds.Lazy{Build: func() css.Sheet {
		return css.Style(rowWrap.Sheet(), css.Decls("justify-content: space-between; flex-wrap: nowrap; align-items: flex-start"))
	}}
	colTight = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; flex-direction: column; gap: var(--fw-space-2xs); min-width: 0"))
	}}
	grow = ds.Lazy{Build: func() css.Sheet { return css.Style(css.Decls("flex: 1; min-width: 0")) }}
	// words is the text beside something in a row that wraps. It keeps the width of
	// its longest word, so what stands beside it wraps before a word breaks.
	words = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("flex: 1 1 var(--fw-size-words); max-width: 100%"))
	}}

	// atEnd keeps a small button at the end of a row, also of one it wrapped to.
	atEnd = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; flex: none; margin-inline-start: auto"))
	}}

	titleStyle = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("margin: 0; font-family: var(--fw-font-display); font-weight: var(--fw-weight-semibold); font-size: var(--fw-text-xl); line-height: var(--fw-leading-tight); overflow-wrap: break-word"))
	}}
	subStyle = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("margin: 0; font-size: var(--fw-text-sm); color: var(--fw-muted)"))
	}}
	bodyStyle = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("margin: 0; color: var(--fw-fg-soft); line-height: var(--fw-leading-normal)"))
	}}

	// floating is a popup placed by a11y.PositionOverlay, fixed to the viewport
	// so a scrolling or clipping parent cannot cut it off.
	floating = ds.Lazy{Build: func() css.Sheet {
		return kit.SizedSheet(css.Decls("z-index: var(--fw-z-overlay); box-sizing: border-box; max-width: var(--fw-size-drawer); background: var(--fw-bg); color: var(--fw-fg); border: var(--fw-border-width) solid var(--fw-fg); border-radius: var(--fw-radius-md); box-shadow: var(--fw-shadow-float); font-family: var(--fw-font-body); font-size: var(--c-text); text-align: start"))
	}}

	disabledLook = "opacity: var(--fw-opacity-disabled); cursor: not-allowed; transition: none"
)

// plainButton is a button that looks like its text, for triggers inside rows.
func plainButton(base css.Rule, extra ...css.Rule) css.Sheet {
	return kit.SizedSheet(css.Decls("font: inherit; font-size: var(--c-text); color: inherit; background: none; border: none; cursor: pointer; text-align: start"),
		append([]css.Rule{base, motion(css.Transition("var(--fw-transition-fill)")), ds.FocusRing, css.Disabled(css.Decls(disabledLook)), css.AttrSel(`[aria-disabled="true"]`, css.Decls(disabledLook)), ds.Touch()}, extra...)...)
}
