package kit

import (
	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
)

// ---- styles ----------------------------------------------------------------

// The global reset is in fw-reset, below component declarations. Gate the
// transitions themselves so later layers cannot re-enable motion by accident.
func motion(rules ...css.Rule) css.Rule {
	return css.Media("(prefers-reduced-motion: no-preference)", rules...)
}

// pointerHover avoids a sticky hover state after a tap.
func pointerHover(rule css.Rule) css.Rule {
	return css.Media("(hover: hover)", css.Hover(rule))
}

// pressFeedback is for small actions with a native disabled state. The
// disabled rule also covers buttons inside a disabled fieldset.
func pressFeedback() css.Rule {
	return motion(css.Transition("var(--fw-transition-control)"),
		css.Active(css.Transform("scale(var(--fw-scale-press))")),
		css.Disabled(css.Transform("none"), css.Transition("none")))
}

var (
	fieldRow = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; align-items: center; gap: var(--fw-space-xs)"))
	}}
	fieldInput = ds.Lazy{Build: func() css.Sheet { return css.Style(css.Decls("flex: 1; min-width: 0")) }}
)

const sizeBase = "--c-pad: var(--fw-pad-control-md); --c-py: var(--fw-control-py-md); --c-px: var(--fw-control-px-md); --c-text: var(--fw-text-base); --c-check: var(--fw-check-size); --c-sw-w: var(--fw-switch-w); --c-sw-h: var(--fw-switch-h); --c-icon: var(--fw-control-icon); "

func sizeRules() []css.Rule {
	coarse := func(sel string) css.Rule {
		return css.Media(ds.Coarse, css.AttrSel(sel, css.Decls("--c-icon: var(--fw-touch-target)")))
	}
	return []css.Rule{
		coarse(`[data-size="sm"]`), coarse(`[data-size="md"]`), coarse(`[data-size="lg"]`),
		css.AttrSel(`[data-size="sm"]`, css.Decls("--c-pad: var(--fw-pad-control-sm); --c-py: var(--fw-control-py-sm); --c-px: var(--fw-control-px-sm); --c-text: var(--fw-text-sm); --c-check: var(--fw-check-size-sm); --c-sw-w: var(--fw-switch-w-sm); --c-sw-h: var(--fw-switch-h-sm); --c-icon: var(--fw-control-icon-sm)")),
		css.AttrSel(`[data-size="lg"]`, css.Decls("--c-pad: var(--fw-pad-control-lg); --c-py: var(--fw-control-py-lg); --c-px: var(--fw-control-px-lg); --c-text: var(--fw-text-lg); --c-check: var(--fw-check-size-lg); --c-sw-w: var(--fw-switch-w-lg); --c-sw-h: var(--fw-switch-h-lg); --c-icon: var(--fw-control-icon-lg)")),
	}
}

// SizedSheet applies the kit size tokens to a control. Supply the base
// declarations with css.Decls or a typed property, followed by optional rules.
// Common.SizeAttr selects the size variants.
func SizedSheet(base css.Rule, extra ...css.Rule) css.Sheet {
	variants := sizeRules()
	rules := make([]css.Rule, 0, 2+len(extra)+len(variants))
	rules = append(rules, css.Decls(sizeBase), base)
	rules = append(rules, extra...)
	return css.Style(append(rules, variants...)...)
}

// ownSize keeps a small control at its own size: a row, column or grid parent
// does not stretch it, and it never grows wider than the space it has.
const ownSize = "width: fit-content; height: fit-content; max-width: 100%; "

const ctlBase = ownSize + "min-height: var(--c-icon); overflow-wrap: break-word; text-decoration: none; display: inline-flex; align-items: center; justify-content: center; gap: var(--fw-space-xs); padding: var(--c-pad); font-family: var(--fw-font-body); font-size: var(--c-text); font-weight: var(--fw-weight-medium); line-height: var(--fw-leading-tight); border-radius: var(--fw-radius-sm); cursor: pointer; border: var(--fw-line-clear); "

const ctlDisabled = "opacity: var(--fw-opacity-disabled); cursor: not-allowed; filter: none; transition: none; transform: none"

// rangeAccent fills the native range inputs with the colour of the primary
// button. The signal colour would make an ordinary value read as a warning.
const rangeAccent = "accent-color: var(--fw-cyan)"

const iconBtn = "flex: none; width: var(--c-icon); height: var(--c-icon); padding: 0; font-size: var(--c-text); line-height: var(--fw-leading-none)"

var (
	pressedRule = css.AttrSel(`[aria-pressed="true"]`, css.Decls("background: var(--fw-fg); color: var(--fw-bg); border-color: var(--fw-fg)"))
	cBtnPrimary = ds.Lazy{Build: func() css.Sheet {
		return buttonSheet(css.Decls(ctlBase+"background: var(--fw-cyan); color: var(--fw-cyan-ink); border-color: var(--fw-cyan); box-shadow: var(--fw-shadow-sm)"),
			pointerHover(css.Decls("filter: var(--fw-filter-hover)")), css.Active(css.Decls("filter: var(--fw-filter-press); box-shadow: var(--fw-shadow-inset)")), ds.FocusRing, css.Disabled(css.Decls(ctlDisabled)),
			css.AttrSel(`[data-flat="true"]`, css.Decls("padding-inline: calc(var(--c-px) + var(--fw-pad-flat-fill))")),
			css.AttrSel(`[data-flat="true"]`, pointerHover(css.Decls("filter: none; background: var(--fw-blue); border-color: var(--fw-blue)"))),
			css.AttrSel(`[data-icon="true"]`, css.Decls(iconBtn)), css.AttrSel(`[data-block="true"]`, css.Decls("display: flex; width: 100%")))
	}}
	cBtnSecondary = ds.Lazy{Build: func() css.Sheet {
		return buttonSheet(css.Decls(ctlBase+"background: var(--fw-surface-elev); color: var(--fw-fg); border: var(--fw-line-default); box-shadow: var(--fw-shadow-sm)"),
			css.AttrSel(`[data-flat="true"]`, css.Decls("border: var(--fw-line-subtle)")),
			css.AttrSel(`[data-flat="true"]`, pointerHover(css.Decls("border-color: var(--fw-border-strong); background: var(--fw-surface)"))),
			pointerHover(css.Decls("background: var(--fw-surface-hover)")), ds.FocusRing, css.Disabled(css.Decls(ctlDisabled)), pressedRule,
			css.AttrSel(`[aria-pressed="true"]`, pointerHover(css.Decls("background: var(--fw-fg); border-color: var(--fw-fg)"))),
			css.AttrSel(`[data-icon="true"]`, css.Decls(iconBtn)), css.AttrSel(`[data-block="true"]`, css.Decls("display: flex; width: 100%")))
	}}
	cBtnGhost = ds.Lazy{Build: func() css.Sheet {
		return buttonSheet(css.Decls(ctlBase+"background: transparent; color: var(--fw-fg)"),
			pointerHover(css.Decls("background: var(--fw-subtle-hover)")), ds.FocusRing, css.Disabled(css.Decls(ctlDisabled)), pressedRule,
			css.AttrSel(`[data-icon="true"]`, css.Decls(iconBtn)), css.AttrSel(`[data-block="true"]`, css.Decls("display: flex; width: 100%")))
	}}
	cBtnDanger = ds.Lazy{Build: func() css.Sheet {
		return buttonSheet(css.Decls(ctlBase+"background: var(--fw-signal); color: var(--fw-red-ink); border-color: var(--fw-signal); box-shadow: var(--fw-shadow-sm)"),
			pointerHover(css.Decls("filter: var(--fw-filter-hover)")), css.Active(css.Decls("filter: var(--fw-filter-press); box-shadow: var(--fw-shadow-inset)")), ds.FocusRing, css.Disabled(css.Decls(ctlDisabled)),
			css.AttrSel(`[data-icon="true"]`, css.Decls(iconBtn)), css.AttrSel(`[data-block="true"]`, css.Decls("display: flex; width: 100%")))
	}}
	cBtnOutline = ds.Lazy{Build: func() css.Sheet {
		return buttonSheet(css.Decls(ctlBase+"background: transparent; color: var(--fw-fg); border: var(--fw-border-width) solid var(--w-outline, var(--fw-border-strong))"),
			pointerHover(css.Decls("background: var(--fw-subtle-hover); border-color: var(--fw-fg)")), ds.FocusRing, css.Disabled(css.Decls(ctlDisabled)), pressedRule,
			css.AttrSel(`[data-icon="true"]`, css.Decls(iconBtn)), css.AttrSel(`[data-block="true"]`, css.Decls("display: flex; width: 100%")))
	}}

	// A segmented group is a connected strip that scrolls when it is too wide,
	// (Wrap) separate chips that flow onto more rows, or (Wrap and Joined) a strip
	// that does.
	cGroup = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls(ownSize + "display: inline-flex; min-width: 0; max-width: 100%; overflow-x: auto; border: var(--fw-line-default); border-radius: var(--fw-radius-sm)"))
	}}
	// The strip's border is part of the height, and its scroll box would cut an
	// outside focus ring off, so the ring is drawn inside.
	cGroupBtn = ds.Lazy{Build: func() css.Sheet {
		return segBtn(css.Decls("white-space: nowrap; min-height: calc(var(--c-icon) - var(--fw-border-width) * 2); border: none; border-inline-end: var(--fw-line-subtle)"),
			css.FocusVisible(css.Decls("outline-offset: calc(-1 * var(--fw-focus-width))")))
	}}
	cChips = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls(ownSize + "display: flex; flex-wrap: wrap; gap: var(--fw-space-2xs)"))
	}}
	cChipBtn = ds.Lazy{Build: func() css.Sheet {
		return segBtn(css.Decls("min-height: var(--c-icon); max-width: 100%; overflow-wrap: break-word; border: var(--fw-line-default); border-radius: var(--fw-radius-sm)"))
	}}
	// The strip's own colour shows through its gaps: the hairlines between the
	// buttons, along the lines as well as across them.
	cJoined = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls(ownSize + "display: flex; flex-wrap: wrap; gap: var(--fw-border-width); min-width: 0; overflow: clip; background: var(--fw-border); border: var(--fw-line-default); border-radius: var(--fw-radius-sm)"))
	}}
	cJoinedBtn = ds.Lazy{Build: func() css.Sheet {
		return segBtn(css.Decls("flex: 1 1 auto; min-width: 0; max-width: 100%; min-height: calc(var(--c-icon) - var(--fw-border-width) * 2); overflow-wrap: break-word; border: none"),
			css.FocusVisible(css.Decls("outline-offset: calc(-1 * var(--fw-focus-width))")))
	}}

	cCheckRow = ds.Lazy{Build: func() css.Sheet {
		return touchSheet(css.Decls(ownSize+"min-height: var(--c-icon); overflow-wrap: break-word; display: inline-flex; align-items: center; gap: var(--fw-space-sm); padding: var(--fw-space-2xs) 0; font: inherit; font-size: var(--c-text); color: var(--fw-fg); background: none; border: none; cursor: pointer; text-align: start"), ds.FocusRing,
			motion(css.Active(css.Decls("--c-check-scale: var(--fw-scale-flat)"))),
			css.Disabled(css.Decls(ctlDisabled+"; --c-check-scale: 1")))
	}}
	cCheckBox = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: inline-grid; place-items: center; flex: none; width: var(--c-check); height: var(--c-check); border: var(--fw-border-width-strong) solid var(--fw-border-strong); border-radius: var(--fw-radius-sm); background: var(--fw-surface-elev); color: var(--fw-bg); font-size: var(--fw-text-sm); font-weight: var(--fw-weight-bold); line-height: var(--fw-leading-none)"),
			motion(css.Transition("var(--fw-transition-fill), var(--fw-transition-spring)"), css.Transform("scale(var(--c-check-scale, 1))")),
			css.AttrSel(`[data-state="false"]`, css.Decls("--c-mark-scale: var(--fw-scale-dot)")),
			css.AttrSel(`[data-state="true"]`, css.Decls("background: var(--fw-fg); border-color: var(--fw-fg)")),
			css.AttrSel(`[data-state="mixed"]`, css.Decls("background: var(--fw-fg); border-color: var(--fw-fg)")),
			css.AttrSel(`[data-invalid="true"]`, css.Decls("border-color: var(--fw-signal)")))
	}}
	// A stable glyph slot lets a newly selected mark grow without playing
	// an entrance animation on a value already selected at first paint.
	cMark = ds.Lazy{Build: func() css.Sheet {
		return css.Style(motion(css.Transition("var(--fw-transition-spring)"), css.Transform("scale(var(--c-mark-scale, 1))")))
	}}
	cReq = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("color: var(--fw-signal); font-weight: var(--fw-weight-bold)"))
	}}

	cRadioRow = ds.Lazy{Build: func() css.Sheet {
		return touchSheet(css.Decls(ownSize+"overflow-wrap: break-word; display: inline-flex; align-items: center; gap: var(--fw-space-sm); padding: var(--fw-space-2xs) 0; cursor: pointer; font-size: var(--c-text)"),
			css.AttrSel(`[data-described="true"]`, css.Decls("align-items: flex-start")))
	}}
	cRadioIn = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("flex: none; width: var(--c-check); height: var(--c-check); margin: 0; accent-color: var(--fw-fg); cursor: pointer"), ds.FocusRing, pressFeedback(), css.Disabled(css.Decls("cursor: not-allowed")))
	}}
	cCardRadio = ds.Lazy{Build: func() css.Sheet {
		return touchSheet(css.Decls("min-width: 0; overflow-wrap: break-word; display: flex; flex-wrap: wrap; align-items: flex-start; gap: var(--fw-space-sm); padding: var(--fw-space-sm) var(--fw-space-md); border: var(--fw-border-width) solid var(--fw-border); border-radius: var(--fw-radius-md); background: var(--fw-surface-elev); cursor: pointer; font-size: var(--c-text)"),
			css.Media(ds.BelowMD, css.Decls("gap: var(--fw-space-xs); padding: var(--fw-space-xs)")),
			motion(css.Transition("var(--fw-transition-fill), var(--fw-transition-shadow)")),
			pointerHover(css.Decls("border-color: var(--c-card-hover, var(--fw-border-strong))")),
			css.FocusWithin(css.Decls("background: var(--fw-surface)")),
			css.AttrSel(`[data-disabled="true"]`, css.Decls("--c-card-hover: var(--fw-border); cursor: not-allowed")),
			css.AttrSel(`[data-checked="true"]`, css.Decls("border-color: var(--fw-fg); box-shadow: inset 0 0 0 var(--fw-border-width) var(--fw-fg)")))
	}}
	cCardText = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("flex: 1 1 var(--fw-size-words); min-width: 0; max-width: 100%"))
	}}
	cFieldset = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("overflow-wrap: break-word; margin: 0; padding: 0; border: none; display: flex; flex-direction: column; gap: var(--fw-space-xs); min-inline-size: 0"),
			css.Disabled(css.Decls("--c-card-hover: var(--fw-border)")))
	}}
	cOptions = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; flex-direction: column; gap: var(--fw-space-2xs)"))
	}}
	cInline = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; flex-wrap: wrap; gap: var(--fw-space-md)"))
	}}
	cLegend = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("box-sizing: border-box; max-width: 100%; padding: 0; margin-bottom: var(--fw-space-xs); font-size: var(--fw-text-md); font-weight: var(--fw-weight-semibold); color: var(--fw-fg-soft)"))
	}}

	cSwitch = ds.Lazy{Build: func() css.Sheet {
		return touchSheet(css.Decls(ownSize+"min-height: var(--c-icon); overflow-wrap: break-word; display: inline-flex; align-items: center; gap: var(--fw-space-sm); padding: var(--fw-space-2xs) 0; font: inherit; font-size: var(--c-text); color: var(--fw-fg); background: none; border: none; cursor: pointer; text-align: start"), ds.FocusRing,
			motion(css.Active(css.Decls("--c-knob-scale: var(--fw-scale-flat)"))),
			css.Disabled(css.Decls(ctlDisabled+"; --c-knob-scale: 1")))
	}}
	cSwTrack = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("position: relative; flex: none; width: var(--c-sw-w); height: var(--c-sw-h); border-radius: var(--fw-radius-full); background: var(--fw-surface-alt); border: var(--fw-border-width) solid var(--fw-border-strong)"),
			motion(css.Transition("var(--fw-transition-fill)")),
			css.AttrSel(`[data-on="true"]`, css.Decls("background: var(--fw-fg); border-color: var(--fw-fg)")))
	}}
	// The knob moves with inset-inline-start so it travels the right way in RTL.
	cSwKnob = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("position: absolute; top: var(--fw-space-2xs); inset-inline-start: var(--fw-space-2xs); width: calc(var(--c-sw-h) - var(--fw-space-xs) - var(--fw-border-width) * 2); height: calc(var(--c-sw-h) - var(--fw-space-xs) - var(--fw-border-width) * 2); border-radius: 50%; background: var(--fw-fg)"),
			css.AttrSel(`[data-on="true"]`, css.Decls("inset-inline-start: calc(100% - var(--fw-space-2xs) - var(--c-sw-h) + var(--fw-space-xs) + var(--fw-border-width) * 2); background: var(--fw-bg)")),
			motion(css.Transition("var(--fw-transition-slide), var(--fw-transition-transform)"), css.Transform("scale(var(--c-knob-scale, 1))")))
	}}

	// cText lets a label inside a flex row shrink, so a long word breaks instead
	// of pushing out of the control.
	cText = ds.Lazy{Build: func() css.Sheet { return css.Style(css.Decls("min-width: 0")) }}

	// cAffix keeps a prefix, suffix or action at its own width. The input beside
	// it gives up the room, so "/blog/" or "Show" never breaks mid-word.
	cAffix = ds.Lazy{Build: func() css.Sheet { return css.Style(css.Decls("flex: none; white-space: nowrap")) }}

	cField = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; flex-direction: column; gap: var(--fw-space-2xs); min-width: 0; max-width: 100%; overflow-wrap: break-word"))
	}}
	cLabel = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("min-width: 0; font-size: var(--fw-text-md); font-weight: var(--fw-weight-semibold); color: var(--fw-fg-soft)"))
	}}
	cHint = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("margin: 0; font-size: var(--fw-text-sm); color: var(--fw-muted)"))
	}}
	cError = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("margin: 0; overflow-wrap: anywhere; white-space: pre-line; font-size: var(--fw-text-sm); font-weight: var(--fw-weight-semibold); color: var(--fw-rose-hi)"))
	}}
	cInput = ds.Lazy{Build: func() css.Sheet {
		return touchSheet(css.Decls("width: 100%; min-width: 0; min-height: var(--c-icon); padding: var(--c-pad); font-family: var(--fw-font-body); font-size: var(--c-text); color: var(--fw-fg); background: var(--fw-surface-elev); border: var(--fw-line-default); border-radius: var(--fw-radius-sm); outline: none"),
			motion(css.Transition("var(--fw-transition-focus)")),
			pointerHover(css.Decls("border-color: var(--fw-fg)")),
			css.Focus(css.Decls("border-color: var(--fw-focus); box-shadow: var(--fw-focus-halo)")),
			css.AttrSel(`[aria-invalid="true"]`, css.Decls("border-color: var(--fw-signal)")),
			css.Disabled(css.Decls(ctlDisabled+"; border-color: var(--fw-border-strong)")),
			// Room for the button that sits over the end of the field.
			css.AttrSel(`[data-trail="clear"]`, css.Decls("padding-inline-end: calc(var(--fw-control-icon-sm) + var(--fw-space-md))")),
			css.AttrSel(`[readonly]`, css.Decls("background: var(--fw-surface-alt)")),
			css.AttrSel(`[data-plain="true"]`, css.Decls("background: transparent; border: none; box-shadow: none")),
			css.AttrSel(`[data-plain="true"]`, pointerHover(css.Decls("border: none"))),
			css.AttrSel(`[data-plain="true"]`, css.Focus(css.Decls("border: none; box-shadow: none"))),
			css.AttrSel(`[data-plain="true"]`, css.AttrSel(`[aria-invalid="true"]`, css.Decls("border: none"))),
			css.AttrSel(`[data-plain="true"]`, css.Disabled(css.Decls("border: none"))),
			css.AttrSel(`[data-plain="true"]`, css.AttrSel(`[readonly]`, css.Decls("background: transparent"))),
			// Phones zoom the page when a focused field's text is under 16px.
			css.Media(ds.Coarse, css.Decls("font-size: var(--fw-text-lg)")))
	}}
	cTextarea = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("resize: vertical"), css.AttrSel(`[data-grow="true"]`, css.Decls("field-sizing: content; resize: none")), css.AttrSel(`[data-size]`, css.Decls("min-height: var(--fw-size-textarea)")))
	}}
	cSelect = ds.Lazy{Build: func() css.Sheet { return css.Style(css.Decls("appearance: auto; cursor: pointer")) }}
	cRange  = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("width: 100%; margin: 0; cursor: pointer; "+rangeAccent), ds.FocusRing,
			motion(css.Transition("var(--fw-transition-shadow)")),
			css.Active(css.Decls("box-shadow: var(--fw-focus-halo)")),
			css.FocusVisible(css.Decls("box-shadow: var(--fw-focus-halo)")),
			css.Disabled(css.Decls(ctlDisabled+"; box-shadow: none")))
	}}
	cFieldRow = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; align-items: center; min-width: 0; gap: var(--fw-space-2xs)"))
	}}
	cWrapRel = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("position: relative; display: flex; align-items: center"))
	}}
	cClear = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("position: absolute; inset-inline-end: var(--fw-space-2xs); display: grid; place-items: center; width: var(--fw-control-icon-sm); height: var(--fw-control-icon-sm); padding: 0; font-size: var(--fw-text-xl); line-height: var(--fw-leading-none); color: var(--fw-muted); background: none; border: none; border-radius: var(--fw-radius-sm); cursor: pointer"),
			pointerHover(css.Decls("color: var(--fw-fg); background: var(--fw-subtle-hover)")), ds.FocusRing, pressFeedback(), ds.TouchArea())
	}}
	cCount = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("margin: 0; font-size: var(--fw-text-xs); color: var(--fw-muted); text-align: end; font-variant-numeric: tabular-nums"))
	}}
	// The keyboard highlight is data-active; it is listed first so a chosen
	// option keeps its own colours and gains only the ring.
	cOption = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("overflow-wrap: break-word; list-style: none; padding: var(--fw-space-xs) var(--fw-space-sm); border-radius: var(--fw-radius-sm); cursor: pointer; font-size: var(--fw-text-base)"),
			motion(css.Transition("var(--fw-transition-fill)")),
			pointerHover(css.Decls("background: var(--fw-subtle-hover)")),
			css.AttrSel(`[data-active="true"]`, css.Decls("background: var(--fw-subtle-hover); outline: var(--fw-line-focus); outline-offset: calc(-1 * var(--fw-focus-width))")),
			css.AttrSel(`[aria-selected="false"]`, css.Decls("--c-mark-scale: var(--fw-scale-dot)")),
			css.AttrSel(`[aria-disabled="true"]`, css.Decls(ctlDisabled+"; background: transparent")),
			css.AttrSel(`[aria-selected="true"]`, css.Decls("background: var(--fw-fg); color: var(--fw-bg)")))
	}}
)

// segBtn is a segmented button with the given borders.
func segBtn(borders css.Rule, extra ...css.Rule) css.Sheet {
	return touchSheet(css.Decls("display: inline-flex; align-items: center; justify-content: center; padding: var(--c-pad); font: inherit; font-size: var(--c-text); flex: none; background: var(--fw-surface-elev); color: var(--fw-fg); cursor: pointer"),
		append([]css.Rule{borders, motion(css.Transition("var(--fw-transition-fill), var(--fw-transition-shadow)")),
			pointerHover(css.Decls("background: var(--fw-surface-hover)")), css.Active(css.Decls("box-shadow: var(--fw-shadow-inset)")),
			ds.FocusRing, css.Disabled(css.Decls(ctlDisabled + "; box-shadow: none")),
			css.AttrSel(`[aria-pressed="true"]`, css.Decls("background: var(--fw-fg); color: var(--fw-bg)")),
			css.Media("(forced-colors: active)",
				css.AttrSel(`[aria-pressed="true"]`, css.Decls("forced-color-adjust: none; background: Highlight; color: HighlightText; border-color: Highlight")))}, extra...)...)
}

func cbState(v bool) string {
	if v {
		return "true"
	}
	return "false"
}

func orFalse(g rx.Getter[bool], t *rx.Track) bool { return g != nil && g(t) }

// cMenuPanel is the popup list of the searchable select. a11y.PositionOverlay
// places it, fixed to the viewport so a scrolling or clipping parent cannot cut
// it off. Bind insets instead of a positioning transform so the entrance
// and exit can use transforms independently (Werks #118).
var cMenuPanel = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("position: fixed; top: var(--c-pop-y, 0); left: var(--c-pop-x, 0); box-sizing: border-box; width: var(--c-pop-w); z-index: var(--fw-z-overlay); margin: 0; padding: var(--fw-space-2xs); max-height: var(--fw-size-popup); overflow-y: auto; list-style: none; background: var(--fw-bg); border: var(--fw-border-width) solid var(--fw-fg); border-radius: var(--fw-radius-sm); box-shadow: var(--fw-shadow-float)"))
}}

// Per-control colour mode stages. The backdrop only appears when a mode is set.
var (
	stageInline = ds.Lazy{Build: func() css.Sheet {
		return css.Style(append([]css.Rule{css.Decls(ownSize + "display: inline-block; vertical-align: top")}, stageModes()...)...)
	}}
	stageBlock = ds.Lazy{Build: func() css.Sheet {
		return css.Style(append([]css.Rule{css.Decls("display: block; min-width: 0; max-width: 100%")}, stageModes()...)...)
	}}
)

func stageModes() []css.Rule {
	const look = "background: var(--fw-bg); color: var(--fw-fg); padding: var(--fw-space-xs) var(--fw-space-sm); border-radius: var(--fw-radius-md); border: var(--fw-border-width) solid var(--fw-border)"
	return []css.Rule{
		css.AttrSel(`[data-theme="light"]`, css.Decls(look)),
		css.AttrSel(`[data-theme="dark"]`, css.Decls(look)),
		css.AttrSel(`[data-theme="contrast"]`, css.Decls(look)),
	}
}

var cReveal = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("flex: none; white-space: nowrap; min-height: var(--fw-control-icon-sm); padding: var(--fw-space-2xs) var(--fw-space-xs); font: inherit; font-size: var(--fw-text-xs); color: var(--fw-fg-soft); background: none; border: none; border-radius: var(--fw-radius-sm); cursor: pointer"),
		pointerHover(css.Decls("color: var(--fw-fg); background: var(--fw-subtle-hover)")), ds.FocusRing, pressFeedback(),
		css.AttrSel(`[aria-pressed="true"]`, css.Decls("color: var(--fw-fg); background: var(--fw-subtle-hover)")), css.Disabled(css.Decls(ctlDisabled)))
}}

// touchSheet enforces the minimum target size on coarse pointers.
func touchSheet(base css.Rule, extra ...css.Rule) css.Sheet {
	rules := make([]css.Rule, 0, len(extra)+1)
	rules = append(rules, extra...)
	return SizedSheet(base, append(rules, ds.Touch())...)
}
