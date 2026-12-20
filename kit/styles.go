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
func pointerHover(decls string) css.Rule {
	return css.Media("(hover: hover)", ds.Hover(decls))
}

// pressFeedback is for small actions with a native disabled state. The
// disabled rule also covers buttons inside a disabled fieldset.
func pressFeedback() css.Rule {
	return motion(css.Transition("var(--fw-transition-control)"),
		css.Active(css.Transform("scale(var(--fw-scale-press))")),
		css.Disabled(css.Transform("none"), css.Transition("none")))
}

var (
	fieldRow   = ds.Lazy{Build: func() css.Sheet { return ds.SX("display: flex; align-items: center; gap: var(--fw-space-xs)") }}
	fieldInput = ds.Lazy{Build: func() css.Sheet { return ds.SX("flex: 1; min-width: 0") }}
)

const sizeBase = "--c-pad: var(--fw-pad-control-md); --c-py: var(--fw-control-py-md); --c-px: var(--fw-control-px-md); --c-text: var(--fw-text-base); --c-check: var(--fw-check-size); --c-sw-w: var(--fw-switch-w); --c-sw-h: var(--fw-switch-h); --c-icon: var(--fw-control-icon); "

func sizeRules() []css.Rule {
	coarse := func(sel string) css.Rule {
		return css.Media(ds.Coarse, css.AttrSel(sel, ds.Decl("--c-icon: var(--fw-touch-target)")...))
	}
	return []css.Rule{
		coarse(`[data-size="sm"]`), coarse(`[data-size="md"]`), coarse(`[data-size="lg"]`),
		ds.Attr(`[data-size="sm"]`, "--c-pad: var(--fw-pad-control-sm); --c-py: var(--fw-control-py-sm); --c-px: var(--fw-control-px-sm); --c-text: var(--fw-text-sm); --c-check: var(--fw-check-size-sm); --c-sw-w: var(--fw-switch-w-sm); --c-sw-h: var(--fw-switch-h-sm); --c-icon: var(--fw-control-icon-sm)"),
		ds.Attr(`[data-size="lg"]`, "--c-pad: var(--fw-pad-control-lg); --c-py: var(--fw-control-py-lg); --c-px: var(--fw-control-px-lg); --c-text: var(--fw-text-lg); --c-check: var(--fw-check-size-lg); --c-sw-w: var(--fw-switch-w-lg); --c-sw-h: var(--fw-switch-h-lg); --c-icon: var(--fw-control-icon-lg)"),
	}
}

// csx builds a control sheet: size scope defaults plus the size variants.
func csx(decls string, extra ...css.Rule) css.Sheet {
	return ds.SX(sizeBase+decls, append(append([]css.Rule{}, extra...), sizeRules()...)...)
}

// SizedSheet is a style sheet whose --c-* variables follow the data-size
// attribute of [Common.SizeAttr], so anything built on the kit sizes like it.
func SizedSheet(decls string, extra ...css.Rule) css.Sheet { return csx(decls, extra...) }

// ownSize keeps a small control at its own size: a row, column or grid parent
// does not stretch it, and it never grows wider than the space it has.
const ownSize = "width: fit-content; height: fit-content; max-width: 100%; "

const ctlBase = ownSize + "min-height: var(--c-icon); overflow-wrap: break-word; text-decoration: none; display: inline-flex; align-items: center; justify-content: center; gap: var(--fw-space-xs); padding: var(--c-pad); font-family: var(--fw-font-body); font-size: var(--c-text); font-weight: var(--fw-weight-medium); line-height: var(--fw-leading-tight); border-radius: var(--fw-radius-sm); cursor: pointer; border: var(--fw-line-clear); "

const ctlDisabled = "opacity: var(--fw-opacity-disabled); cursor: not-allowed; filter: none; transition: none; transform: none"

const iconBtn = "flex: none; width: var(--c-icon); height: var(--c-icon); padding: 0; font-size: var(--fw-text-xl)"

var (
	pressedRule = ds.Attr(`[aria-pressed="true"]`, "background: var(--fw-fg); color: var(--fw-bg); border-color: var(--fw-fg)")
	cBtnPrimary = ds.Lazy{Build: func() css.Sheet {
		return bsx(ctlBase+"background: var(--fw-cyan); color: var(--fw-cyan-ink); border-color: var(--fw-cyan); box-shadow: var(--fw-shadow-sm)",
			pointerHover("filter: var(--fw-filter-hover)"), css.Active(ds.Decl("filter: var(--fw-filter-press); box-shadow: var(--fw-shadow-inset)")...), ds.FocusRing, css.Disabled(ds.Decl(ctlDisabled)...),
			ds.Attr(`[data-flat="true"]`, "padding-inline: calc(var(--c-px) + var(--fw-pad-flat-fill))"),
			css.AttrSel(`[data-flat="true"]`, pointerHover("filter: none; background: var(--fw-blue); border-color: var(--fw-blue)")),
			ds.Attr(`[data-icon="true"]`, iconBtn), ds.Attr(`[data-block="true"]`, "display: flex; width: 100%"))
	}}
	cBtnSecondary = ds.Lazy{Build: func() css.Sheet {
		return bsx(ctlBase+"background: var(--fw-surface-elev); color: var(--fw-fg); border: var(--fw-line-default); box-shadow: var(--fw-shadow-sm)",
			ds.Attr(`[data-flat="true"]`, "border: var(--fw-line-subtle)"),
			css.AttrSel(`[data-flat="true"]`, pointerHover("border-color: var(--fw-border-strong); background: var(--fw-surface)")),
			pointerHover("background: var(--fw-surface-hover)"), ds.FocusRing, css.Disabled(ds.Decl(ctlDisabled)...), pressedRule,
			css.AttrSel(`[aria-pressed="true"]`, pointerHover("background: var(--fw-fg); border-color: var(--fw-fg)")),
			ds.Attr(`[data-icon="true"]`, iconBtn), ds.Attr(`[data-block="true"]`, "display: flex; width: 100%"))
	}}
	cBtnGhost = ds.Lazy{Build: func() css.Sheet {
		return bsx(ctlBase+"background: transparent; color: var(--fw-fg)",
			pointerHover("background: var(--fw-subtle-hover)"), ds.FocusRing, css.Disabled(ds.Decl(ctlDisabled)...), pressedRule,
			ds.Attr(`[data-icon="true"]`, iconBtn), ds.Attr(`[data-block="true"]`, "display: flex; width: 100%"))
	}}
	cBtnDanger = ds.Lazy{Build: func() css.Sheet {
		return bsx(ctlBase+"background: var(--fw-red); color: var(--fw-red-ink); border-color: var(--fw-red); box-shadow: var(--fw-shadow-sm)",
			pointerHover("filter: var(--fw-filter-hover)"), css.Active(ds.Decl("filter: var(--fw-filter-press); box-shadow: var(--fw-shadow-inset)")...), ds.FocusRing, css.Disabled(ds.Decl(ctlDisabled)...),
			ds.Attr(`[data-icon="true"]`, iconBtn), ds.Attr(`[data-block="true"]`, "display: flex; width: 100%"))
	}}
	cBtnOutline = ds.Lazy{Build: func() css.Sheet {
		return bsx(ctlBase+"background: transparent; color: var(--fw-fg); border: var(--fw-border-width) solid var(--w-outline, var(--fw-border-strong))",
			pointerHover("background: var(--fw-subtle-hover); border-color: var(--fw-fg)"), ds.FocusRing, css.Disabled(ds.Decl(ctlDisabled)...), pressedRule,
			ds.Attr(`[data-icon="true"]`, iconBtn), ds.Attr(`[data-block="true"]`, "display: flex; width: 100%"))
	}}

	// A segmented group is either a connected strip that scrolls when it is too
	// wide, or (Wrap) separate chips that flow onto more rows.
	cGroup = ds.Lazy{Build: func() css.Sheet {
		return ds.SX(ownSize + "display: inline-flex; min-width: 0; overflow-x: auto; border: var(--fw-line-default); border-radius: var(--fw-radius-sm)")
	}}
	// The strip's border is part of the height, and its scroll box would cut an
	// outside focus ring off, so the ring is drawn inside.
	cGroupBtn = ds.Lazy{Build: func() css.Sheet {
		return segBtn("white-space: nowrap; min-height: calc(var(--c-icon) - var(--fw-border-width) * 2); border: none; border-inline-end: var(--fw-line-subtle)",
			css.FocusVisible(ds.Decl("outline-offset: calc(-1 * var(--fw-focus-width))")...))
	}}
	cChips   = ds.Lazy{Build: func() css.Sheet { return ds.SX(ownSize + "display: flex; flex-wrap: wrap; gap: var(--fw-space-2xs)") }}
	cChipBtn = ds.Lazy{Build: func() css.Sheet {
		return segBtn("min-height: var(--c-icon); max-width: 100%; overflow-wrap: break-word; border: var(--fw-line-default); border-radius: var(--fw-radius-sm)")
	}}

	cCheckRow = ds.Lazy{Build: func() css.Sheet {
		return tcsx(ownSize+"min-height: var(--c-icon); overflow-wrap: break-word; display: inline-flex; align-items: center; gap: var(--fw-space-sm); padding: var(--fw-space-2xs) 0; font: inherit; font-size: var(--c-text); color: var(--fw-fg); background: none; border: none; cursor: pointer; text-align: start", ds.FocusRing,
			motion(css.Active(ds.Decl("--c-check-scale: var(--fw-scale-flat)")...)),
			css.Disabled(ds.Decl(ctlDisabled+"; --c-check-scale: 1")...))
	}}
	cCheckBox = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("display: inline-grid; place-items: center; flex: none; width: var(--c-check); height: var(--c-check); border: var(--fw-border-width-strong) solid var(--fw-border-strong); border-radius: var(--fw-radius-sm); background: var(--fw-surface-elev); color: var(--fw-bg); font-size: var(--fw-text-sm); font-weight: var(--fw-weight-bold); line-height: var(--fw-leading-none)",
			motion(css.Transition("var(--fw-transition-fill), var(--fw-transition-spring)"), css.Transform("scale(var(--c-check-scale, 1))")),
			ds.Attr(`[data-state="false"]`, "--c-mark-scale: var(--fw-scale-dot)"),
			ds.Attr(`[data-state="true"]`, "background: var(--fw-fg); border-color: var(--fw-fg)"),
			ds.Attr(`[data-state="mixed"]`, "background: var(--fw-fg); border-color: var(--fw-fg)"),
			ds.Attr(`[data-invalid="true"]`, "border-color: var(--fw-red)"))
	}}
	// A stable glyph slot lets a newly selected mark grow without playing
	// an entrance animation on a value already selected at first paint.
	cMark = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("", motion(css.Transition("var(--fw-transition-spring)"), css.Transform("scale(var(--c-mark-scale, 1))")))
	}}
	cReq = ds.Lazy{Build: func() css.Sheet { return ds.SX("color: var(--fw-red); font-weight: var(--fw-weight-bold)") }}

	cRadioRow = ds.Lazy{Build: func() css.Sheet {
		return tcsx(ownSize + "overflow-wrap: break-word; display: inline-flex; align-items: center; gap: var(--fw-space-sm); padding: var(--fw-space-2xs) 0; cursor: pointer; font-size: var(--c-text)")
	}}
	cRadioIn = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("width: var(--c-check); height: var(--c-check); margin: 0; accent-color: var(--fw-fg); cursor: pointer", ds.FocusRing, pressFeedback(), css.Disabled(ds.Decl("cursor: not-allowed")...))
	}}
	cCardRadio = ds.Lazy{Build: func() css.Sheet {
		return tcsx("min-width: 0; overflow-wrap: break-word; display: flex; align-items: flex-start; gap: var(--fw-space-sm); padding: var(--fw-space-sm) var(--fw-space-md); border: var(--fw-border-width) solid var(--fw-border); border-radius: var(--fw-radius-md); background: var(--fw-surface-elev); cursor: pointer; font-size: var(--c-text)",
			motion(css.Transition("var(--fw-transition-fill), var(--fw-transition-shadow)")),
			pointerHover("border-color: var(--c-card-hover, var(--fw-border-strong))"),
			css.FocusWithin(ds.Decl("background: var(--fw-surface)")...),
			ds.Attr(`[data-disabled="true"]`, "--c-card-hover: var(--fw-border); cursor: not-allowed"),
			ds.Attr(`[data-checked="true"]`, "border-color: var(--fw-fg); box-shadow: inset 0 0 0 var(--fw-border-width) var(--fw-fg)"))
	}}
	cFieldset = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("overflow-wrap: break-word; margin: 0; padding: 0; border: none; display: flex; flex-direction: column; gap: var(--fw-space-xs); min-inline-size: 0",
			css.Disabled(ds.Decl("--c-card-hover: var(--fw-border)")...))
	}}
	cOptions = ds.Lazy{Build: func() css.Sheet { return ds.SX("display: flex; flex-direction: column; gap: var(--fw-space-2xs)") }}
	cInline  = ds.Lazy{Build: func() css.Sheet { return ds.SX("display: flex; flex-wrap: wrap; gap: var(--fw-space-md)") }}
	cLegend  = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("box-sizing: border-box; max-width: 100%; padding: 0; margin-bottom: var(--fw-space-xs); font-size: var(--fw-text-md); font-weight: var(--fw-weight-semibold); color: var(--fw-fg-soft)")
	}}

	cSwitch = ds.Lazy{Build: func() css.Sheet {
		return tcsx(ownSize+"min-height: var(--c-icon); overflow-wrap: break-word; display: inline-flex; align-items: center; gap: var(--fw-space-sm); padding: var(--fw-space-2xs) 0; font: inherit; font-size: var(--c-text); color: var(--fw-fg); background: none; border: none; cursor: pointer", ds.FocusRing,
			motion(css.Active(ds.Decl("--c-knob-scale: var(--fw-scale-flat)")...)),
			css.Disabled(ds.Decl(ctlDisabled+"; --c-knob-scale: 1")...))
	}}
	cSwTrack = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("position: relative; flex: none; width: var(--c-sw-w); height: var(--c-sw-h); border-radius: var(--fw-radius-full); background: var(--fw-surface-alt); border: var(--fw-border-width) solid var(--fw-border-strong)",
			motion(css.Transition("var(--fw-transition-fill)")),
			ds.Attr(`[data-on="true"]`, "background: var(--fw-fg); border-color: var(--fw-fg)"))
	}}
	// The knob moves with inset-inline-start so it travels the right way in RTL.
	cSwKnob = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("position: absolute; top: var(--fw-space-2xs); inset-inline-start: var(--fw-space-2xs); width: calc(var(--c-sw-h) - var(--fw-space-xs) - var(--fw-border-width) * 2); height: calc(var(--c-sw-h) - var(--fw-space-xs) - var(--fw-border-width) * 2); border-radius: 50%; background: var(--fw-fg)",
			ds.Attr(`[data-on="true"]`, "inset-inline-start: calc(100% - var(--fw-space-2xs) - var(--c-sw-h) + var(--fw-space-xs) + var(--fw-border-width) * 2); background: var(--fw-bg)"),
			motion(css.Transition("var(--fw-transition-slide), var(--fw-transition-transform)"), css.Transform("scale(var(--c-knob-scale, 1))")))
	}}

	// cText lets a label inside a flex row shrink, so a long word breaks instead
	// of pushing out of the control.
	cText = ds.Lazy{Build: func() css.Sheet { return ds.SX("min-width: 0") }}

	cField = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("display: flex; flex-direction: column; gap: var(--fw-space-2xs); min-width: 0; max-width: 100%; overflow-wrap: break-word")
	}}
	cLabel = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("min-width: 0; font-size: var(--fw-text-md); font-weight: var(--fw-weight-semibold); color: var(--fw-fg-soft)")
	}}
	cHint  = ds.Lazy{Build: func() css.Sheet { return ds.SX("margin: 0; font-size: var(--fw-text-sm); color: var(--fw-muted)") }}
	cError = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("margin: 0; font-size: var(--fw-text-sm); font-weight: var(--fw-weight-semibold); color: var(--fw-red)")
	}}
	cInput = ds.Lazy{Build: func() css.Sheet {
		return tcsx("width: 100%; min-height: var(--c-icon); padding: var(--c-pad); font-family: var(--fw-font-body); font-size: var(--c-text); color: var(--fw-fg); background: var(--fw-surface-elev); border: var(--fw-line-default); border-radius: var(--fw-radius-sm); outline: none",
			motion(css.Transition("var(--fw-transition-focus)")),
			pointerHover("border-color: var(--fw-fg)"),
			css.Focus(ds.Decl("border-color: var(--fw-focus); box-shadow: var(--fw-focus-halo)")...),
			ds.Attr(`[aria-invalid="true"]`, "border-color: var(--fw-red)"),
			css.Disabled(ds.Decl(ctlDisabled+"; border-color: var(--fw-border-strong)")...),
			// Room for the button that sits over the end of the field.
			ds.Attr(`[data-trail="clear"]`, "padding-inline-end: calc(var(--fw-control-icon-sm) + var(--fw-space-md))"),
			ds.Attr(`[data-trail="reveal"]`, "padding-inline-end: var(--fw-size-reveal)"),
			ds.Attr(`[readonly]`, "background: var(--fw-surface-alt)"),
			// Phones zoom the page when a focused field's text is under 16px.
			css.Media(ds.Coarse, ds.Decl("font-size: var(--fw-text-lg)")...))
	}}
	cTextarea = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("resize: vertical", ds.Attr(`[data-grow="true"]`, "field-sizing: content; resize: none"), ds.Attr(`[data-size]`, "min-height: var(--fw-size-textarea)"))
	}}
	cSelect = ds.Lazy{Build: func() css.Sheet { return ds.SX("appearance: auto; cursor: pointer") }}
	cRange  = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("width: 100%; margin: 0; accent-color: var(--fw-red); cursor: pointer", ds.FocusRing,
			motion(css.Transition("var(--fw-transition-shadow)")),
			css.Active(ds.Decl("box-shadow: var(--fw-focus-halo)")...),
			css.FocusVisible(ds.Decl("box-shadow: var(--fw-focus-halo)")...),
			css.Disabled(ds.Decl(ctlDisabled+"; box-shadow: none")...))
	}}
	cWrapRel = ds.Lazy{Build: func() css.Sheet { return ds.SX("position: relative; display: flex; align-items: center") }}
	cClear   = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("position: absolute; inset-inline-end: var(--fw-space-2xs); display: grid; place-items: center; width: var(--fw-control-icon-sm); height: var(--fw-control-icon-sm); padding: 0; font-size: var(--fw-text-xl); line-height: var(--fw-leading-none); color: var(--fw-muted); background: none; border: none; border-radius: var(--fw-radius-sm); cursor: pointer",
			pointerHover("color: var(--fw-fg); background: var(--fw-subtle-hover)"), ds.FocusRing, pressFeedback())
	}}
	cCount = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("margin: 0; font-size: var(--fw-text-xs); color: var(--fw-muted); text-align: end; font-variant-numeric: tabular-nums")
	}}
	// The keyboard highlight is data-active; it is listed first so a chosen
	// option keeps its own colours and gains only the ring.
	cOption = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("overflow-wrap: break-word; list-style: none; padding: var(--fw-space-xs) var(--fw-space-sm); border-radius: var(--fw-radius-sm); cursor: pointer; font-size: var(--fw-text-base)",
			motion(css.Transition("var(--fw-transition-fill)")),
			pointerHover("background: var(--fw-subtle-hover)"),
			ds.Attr(`[data-active="true"]`, "background: var(--fw-subtle-hover); outline: var(--fw-line-focus); outline-offset: calc(-1 * var(--fw-focus-width))"),
			ds.Attr(`[aria-selected="false"]`, "--c-mark-scale: var(--fw-scale-dot)"),
			ds.Attr(`[aria-disabled="true"]`, ctlDisabled+"; background: transparent"),
			ds.Attr(`[aria-selected="true"]`, "background: var(--fw-fg); color: var(--fw-bg)"))
	}}
)

// segBtn is a segmented button with the given borders.
func segBtn(decls string, extra ...css.Rule) css.Sheet {
	return tcsx("padding: var(--c-pad); font: inherit; font-size: var(--c-text); flex: none; background: var(--fw-surface-elev); color: var(--fw-fg); cursor: pointer; "+decls,
		append([]css.Rule{motion(css.Transition("var(--fw-transition-fill), var(--fw-transition-shadow)")),
			pointerHover("background: var(--fw-surface-hover)"), css.Active(ds.Decl("box-shadow: var(--fw-shadow-inset)")...),
			ds.FocusRing, css.Disabled(ds.Decl(ctlDisabled + "; box-shadow: none")...),
			ds.Attr(`[aria-pressed="true"]`, "background: var(--fw-fg); color: var(--fw-bg)")}, extra...)...)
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
// it off; --c-pop-w is the width of its field. It fades rather than rises,
// because the position is a transform.
var cMenuPanel = ds.Lazy{Build: func() css.Sheet {
	return ds.SX("box-sizing: border-box; width: var(--c-pop-w); z-index: var(--fw-z-overlay); margin: 0; padding: var(--fw-space-2xs); max-height: var(--fw-size-popup); overflow-y: auto; list-style: none; background: var(--fw-bg); border: var(--fw-border-width) solid var(--fw-fg); border-radius: var(--fw-radius-sm); box-shadow: var(--fw-shadow-float); animation: var(--fw-anim-fade)", ds.Calm())
}}

// Per-control colour mode stages. The backdrop only appears when a mode is set.
var (
	stageInline = ds.Lazy{Build: func() css.Sheet { return ds.SX(ownSize+"display: inline-block; vertical-align: top", stageModes()...) }}
	stageBlock  = ds.Lazy{Build: func() css.Sheet { return ds.SX("display: block; min-width: 0; max-width: 100%", stageModes()...) }}
)

func stageModes() []css.Rule {
	const look = "background: var(--fw-bg); color: var(--fw-fg); padding: var(--fw-space-xs) var(--fw-space-sm); border-radius: var(--fw-radius-md); border: var(--fw-border-width) solid var(--fw-border)"
	return []css.Rule{
		ds.Attr(`[data-theme="light"]`, look),
		ds.Attr(`[data-theme="dark"]`, look),
		ds.Attr(`[data-theme="contrast"]`, look),
	}
}

var cReveal = ds.Lazy{Build: func() css.Sheet {
	return ds.SX("position: absolute; inset-inline-end: var(--fw-space-2xs); padding: var(--fw-space-2xs) var(--fw-space-xs); font: inherit; font-size: var(--fw-text-xs); color: var(--fw-fg-soft); background: none; border: none; border-radius: var(--fw-radius-sm); cursor: pointer",
		pointerHover("color: var(--fw-fg); background: var(--fw-subtle-hover)"), ds.FocusRing, pressFeedback(),
		ds.Attr(`[aria-pressed="true"]`, "color: var(--fw-fg); background: var(--fw-subtle-hover)"), css.Disabled(ds.Decl(ctlDisabled)...))
}}

// tcsx is csx for controls a finger has to hit.
func tcsx(decls string, extra ...css.Rule) css.Sheet {
	return csx(decls, append(append([]css.Rule{}, extra...), ds.Touch())...)
}
