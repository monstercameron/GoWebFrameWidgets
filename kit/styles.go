package kit

import (
	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"gowebframewidgets/ds"
)

// ---- styles ----------------------------------------------------------------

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

const ctlBase = "text-decoration: none; display: inline-flex; align-items: center; justify-content: center; gap: var(--fw-space-xs); padding: var(--c-pad); font-family: var(--fw-font-body); font-size: var(--c-text); font-weight: var(--fw-weight-medium); line-height: var(--fw-leading-tight); border-radius: var(--fw-radius-sm); cursor: pointer; border: var(--fw-line-clear); transition: var(--fw-transition-control); "

const ctlDisabled = "opacity: var(--fw-opacity-disabled); cursor: not-allowed; filter: none"

const iconBtn = "width: var(--c-icon); height: var(--c-icon); padding: 0; font-size: var(--fw-text-xl)"

var (
	pressedRule = ds.Attr(`[aria-pressed="true"]`, "background: var(--fw-fg); color: var(--fw-bg); border-color: var(--fw-fg)")
	cBtnPrimary = bsx(ctlBase+"background: var(--fw-cyan); color: var(--fw-cyan-ink); border-color: var(--fw-cyan); box-shadow: var(--fw-shadow-sm)",
		ds.Hover("filter: var(--fw-filter-hover)"), css.Active(ds.Decl("filter: var(--fw-filter-press); box-shadow: var(--fw-shadow-inset)")...), ds.FocusRing, css.Disabled(ds.Decl(ctlDisabled)...),
		ds.Attr(`[data-icon="true"]`, iconBtn), ds.Attr(`[data-block="true"]`, "display: flex; width: 100%"))
	cBtnSecondary = bsx(ctlBase+"background: var(--fw-surface-elev); color: var(--fw-fg); border: var(--fw-line-default); box-shadow: var(--fw-shadow-sm)",
		ds.Hover("background: var(--fw-surface-hover)"), ds.FocusRing, css.Disabled(ds.Decl(ctlDisabled)...), pressedRule,
		ds.Attr(`[data-icon="true"]`, iconBtn), ds.Attr(`[data-block="true"]`, "display: flex; width: 100%"))
	cBtnGhost = bsx(ctlBase+"background: transparent; color: var(--fw-fg)",
		ds.Hover("background: var(--fw-subtle-hover)"), ds.FocusRing, css.Disabled(ds.Decl(ctlDisabled)...), pressedRule,
		ds.Attr(`[data-icon="true"]`, iconBtn), ds.Attr(`[data-block="true"]`, "display: flex; width: 100%"))
	cBtnDanger = bsx(ctlBase+"background: var(--fw-red); color: var(--fw-red-ink); border-color: var(--fw-red); box-shadow: var(--fw-shadow-sm)",
		ds.Hover("filter: var(--fw-filter-hover)"), css.Active(ds.Decl("filter: var(--fw-filter-press); box-shadow: var(--fw-shadow-inset)")...), ds.FocusRing, css.Disabled(ds.Decl(ctlDisabled)...),
		ds.Attr(`[data-icon="true"]`, iconBtn), ds.Attr(`[data-block="true"]`, "display: flex; width: 100%"))
	btnSheets = []css.Sheet{cBtnPrimary, cBtnSecondary, cBtnGhost, cBtnDanger}

	// A segmented group is either a connected strip that scrolls when it is too
	// wide, or (Wrap) separate chips that flow onto more rows.
	cGroup    = ds.SX("display: inline-flex; max-width: 100%; overflow-x: auto; border: var(--fw-line-default); border-radius: var(--fw-radius-sm)")
	cGroupBtn = segBtn("border: none; border-inline-end: var(--fw-line-subtle)")
	cChips    = ds.SX("display: flex; flex-wrap: wrap; gap: var(--fw-space-2xs); max-width: 100%")
	cChipBtn  = segBtn("border: var(--fw-line-default); border-radius: var(--fw-radius-sm)")

	cCheckRow = tcsx("display: inline-flex; align-items: center; gap: var(--fw-space-sm); padding: var(--fw-space-2xs) 0; font: inherit; font-size: var(--c-text); color: var(--fw-fg); background: none; border: none; cursor: pointer; text-align: start", ds.FocusRing,
		css.Disabled(ds.Decl(ctlDisabled)...))
	cCheckBox = ds.SX("display: inline-grid; place-items: center; flex: none; width: var(--c-check); height: var(--c-check); border: var(--fw-border-width-strong) solid var(--fw-border-strong); border-radius: var(--fw-radius-sm); background: var(--fw-surface-elev); color: var(--fw-bg); font-size: var(--fw-text-sm); font-weight: var(--fw-weight-bold); line-height: 1; transition: var(--fw-transition-fill)",
		ds.Attr(`[data-state="true"]`, "background: var(--fw-fg); border-color: var(--fw-fg); animation: var(--fw-anim-pop)"),
		ds.Attr(`[data-state="mixed"]`, "background: var(--fw-fg); border-color: var(--fw-fg); animation: var(--fw-anim-pop)"),
		calm(),
		ds.Attr(`[data-invalid="true"]`, "border-color: var(--fw-red)"))
	cReq = ds.SX("color: var(--fw-red); font-weight: var(--fw-weight-bold)")

	cRadioRow  = tcsx("display: inline-flex; align-items: center; gap: var(--fw-space-sm); padding: var(--fw-space-2xs) 0; cursor: pointer; font-size: var(--c-text)")
	cRadioIn   = ds.SX("width: var(--c-check); height: var(--c-check); margin: 0; accent-color: var(--fw-fg); cursor: pointer; transition: var(--fw-transition-spring)", ds.FocusRing, css.Active(ds.Decl("transform: scale(var(--fw-scale-press))")...))
	cCardRadio = tcsx("display: flex; align-items: flex-start; gap: var(--fw-space-sm); padding: var(--fw-space-sm) var(--fw-space-md); border: var(--fw-border-width) solid var(--fw-border); border-radius: var(--fw-radius-md); background: var(--fw-surface-elev); cursor: pointer; font-size: var(--c-text); transition: var(--fw-transition-fill), var(--fw-transition-shadow)",
		ds.Hover("border-color: var(--fw-border-strong)"), ds.Attr(`[data-checked="true"]`, "border-color: var(--fw-fg); box-shadow: inset 0 0 0 var(--fw-border-width) var(--fw-fg)"))
	cFieldset = ds.SX("margin: 0; padding: 0; border: none; display: flex; flex-direction: column; gap: var(--fw-space-xs); min-inline-size: 0")
	cOptions  = ds.SX("display: flex; flex-direction: column; gap: var(--fw-space-2xs)")
	cInline   = ds.SX("display: flex; flex-wrap: wrap; gap: var(--fw-space-md)")
	cLegend   = ds.SX("padding: 0; margin-bottom: var(--fw-space-xs); font-size: var(--fw-text-md); font-weight: var(--fw-weight-semibold); color: var(--fw-fg-soft)")

	cSwitch = tcsx("display: inline-flex; align-items: center; gap: var(--fw-space-sm); padding: var(--fw-space-2xs) 0; font: inherit; font-size: var(--c-text); color: var(--fw-fg); background: none; border: none; cursor: pointer", ds.FocusRing,
		css.Disabled(ds.Decl(ctlDisabled)...))
	cSwTrack = ds.SX("position: relative; flex: none; width: var(--c-sw-w); height: var(--c-sw-h); border-radius: var(--fw-radius-full); background: var(--fw-surface-alt); border: var(--fw-border-width) solid var(--fw-border-strong); transition: var(--fw-transition-fill)",
		ds.Attr(`[data-on="true"]`, "background: var(--fw-fg); border-color: var(--fw-fg)"))
	// The knob moves with inset-inline-start so it travels the right way in RTL.
	cSwKnob = ds.SX("position: absolute; top: var(--fw-space-2xs); inset-inline-start: var(--fw-space-2xs); width: calc(var(--c-sw-h) - var(--fw-space-xs) - var(--fw-border-width) * 2); height: calc(var(--c-sw-h) - var(--fw-space-xs) - var(--fw-border-width) * 2); border-radius: 50%; background: var(--fw-fg); transition: var(--fw-transition-slide)",
		ds.Attr(`[data-on="true"]`, "inset-inline-start: calc(100% - var(--fw-space-2xs) - var(--c-sw-h) + var(--fw-space-xs) + var(--fw-border-width) * 2); background: var(--fw-bg)"),
		css.Media("(prefers-reduced-motion: reduce)", ds.Decl("transition: none")...))

	cField = ds.SX("display: flex; flex-direction: column; gap: var(--fw-space-2xs)")
	cLabel = ds.SX("font-size: var(--fw-text-md); font-weight: var(--fw-weight-semibold); color: var(--fw-fg-soft)")
	cHint  = ds.SX("margin: 0; font-size: var(--fw-text-sm); color: var(--fw-muted)")
	cError = ds.SX("margin: 0; font-size: var(--fw-text-sm); font-weight: var(--fw-weight-semibold); color: var(--fw-red); animation: var(--fw-anim-rise)", calm())
	cInput = tcsx("width: 100%; padding: var(--c-pad); font-family: var(--fw-font-body); font-size: var(--c-text); color: var(--fw-fg); background: var(--fw-surface-elev); border: var(--fw-line-default); border-radius: var(--fw-radius-sm); outline: none; transition: var(--fw-transition-focus)",
		css.Focus(ds.Decl("border-color: var(--fw-focus); box-shadow: var(--fw-focus-halo)")...),
		ds.Attr(`[aria-invalid="true"]`, "border-color: var(--fw-red)"),
		css.Disabled(ds.Decl("opacity: var(--fw-opacity-disabled); cursor: not-allowed")...),
		ds.Attr(`[readonly]`, "background: var(--fw-surface-alt)"),
		// Phones zoom the page when a focused field's text is under 16px.
		css.Media(ds.Coarse, ds.Decl("font-size: var(--fw-text-lg)")...))
	cTextarea = ds.SX("min-height: calc(var(--fw-control-icon) * 2.25); resize: vertical")
	cSelect   = ds.SX("appearance: auto; cursor: pointer")
	cRange    = ds.SX("width: 100%; accent-color: var(--fw-red); cursor: pointer", ds.FocusRing)
	cWrapRel  = ds.SX("position: relative; display: flex; align-items: center")
	cClear    = ds.SX("position: absolute; inset-inline-end: var(--fw-space-2xs); display: grid; place-items: center; width: var(--fw-control-icon-sm); height: var(--fw-control-icon-sm); padding: 0; font-size: var(--fw-text-xl); line-height: 1; color: var(--fw-muted); background: none; border: none; border-radius: var(--fw-radius-sm); cursor: pointer; transition: var(--fw-transition-fill); animation: var(--fw-anim-pop)",
		ds.Hover("color: var(--fw-fg); background: var(--fw-subtle-hover)"), ds.FocusRing, calm())
	cCount  = ds.SX("margin: 0; font-size: var(--fw-text-xs); color: var(--fw-muted); text-align: end; font-variant-numeric: tabular-nums")
	cOption = ds.SX("list-style: none; padding: var(--fw-space-xs) var(--fw-space-sm); border-radius: var(--fw-radius-sm); cursor: pointer; font-size: var(--fw-text-base); transition: var(--fw-transition-fill)",
		ds.Hover("background: var(--fw-subtle-hover)"), ds.Attr(`[aria-selected="true"]`, "background: var(--fw-fg); color: var(--fw-bg)"),
		ds.Attr(`[aria-disabled="true"]`, "opacity: var(--fw-opacity-disabled); cursor: not-allowed"))
)

// segBtn is a segmented button with the given borders.
func segBtn(border string) css.Sheet {
	return tcsx("padding: var(--c-pad); font: inherit; font-size: var(--c-text); flex: none; white-space: nowrap; background: var(--fw-surface-elev); color: var(--fw-fg); cursor: pointer; transition: var(--fw-transition-fill); "+border,
		ds.Hover("background: var(--fw-surface-hover)"), ds.FocusRing, css.Disabled(ds.Decl(ctlDisabled)...),
		ds.Attr(`[aria-pressed="true"]`, "background: var(--fw-fg); color: var(--fw-bg)"))
}

func cbState(v bool) string {
	if v {
		return "true"
	}
	return "false"
}

func orFalse(g rx.Getter[bool], t *rx.Track) bool { return g != nil && g(t) }

// cMenuPanel is the popup list of the searchable select.
var cMenuPanel = ds.SX("position: absolute; top: calc(100% + var(--fw-space-2xs)); inset-inline-start: 0; inset-inline-end: 0; z-index: var(--fw-z-overlay); margin: 0; padding: var(--fw-space-2xs); max-height: calc(var(--fw-control-icon) * 5); overflow-y: auto; list-style: none; background: var(--fw-bg); border: var(--fw-border-width) solid var(--fw-fg); border-radius: var(--fw-radius-sm); box-shadow: var(--fw-shadow-float); animation: var(--fw-anim-rise)", calm())

// Per-control colour mode stages. The backdrop only appears when a mode is set.
var (
	stageInline = ds.SX("display: inline-block; max-width: 100%; vertical-align: top", stageModes()...)
	stageBlock  = ds.SX("display: block", stageModes()...)
)

func stageModes() []css.Rule {
	const look = "background: var(--fw-bg); color: var(--fw-fg); padding: var(--fw-space-xs) var(--fw-space-sm); border-radius: var(--fw-radius-md); border: var(--fw-border-width) solid var(--fw-border)"
	return []css.Rule{
		ds.Attr(`[data-theme="light"]`, look),
		ds.Attr(`[data-theme="dark"]`, look),
		ds.Attr(`[data-theme="contrast"]`, look),
	}
}

var cReveal = ds.SX("position: absolute; inset-inline-end: var(--fw-space-2xs); padding: var(--fw-space-2xs) var(--fw-space-xs); font: inherit; font-size: var(--fw-text-xs); color: var(--fw-fg-soft); background: none; border: none; border-radius: var(--fw-radius-sm); cursor: pointer", ds.Hover("color: var(--fw-fg); background: var(--fw-subtle-hover)"), ds.FocusRing)

// calm switches an entrance animation off for people who prefer reduced motion.
func calm() css.Rule {
	return css.Media("(prefers-reduced-motion: reduce)", ds.Decl("animation: none")...)
}

// tcsx is csx for controls a finger has to hit.
func tcsx(decls string, extra ...css.Rule) css.Sheet {
	return csx(decls, append(append([]css.Rule{}, extra...), ds.Touch())...)
}
