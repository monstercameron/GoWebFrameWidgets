package widgets

import (
	"github.com/monstercameron/GoWebFrameWerks/css"

	"gowebframewidgets/ds"
)

// Styles for the gallery. Everything is built from design tokens.
var (
	gridStyle = ds.SX("display: grid; grid-template-columns: repeat(auto-fit, minmax(min(300px, 100%), 1fr)); gap: var(--fw-space-md)")

	// Overlays.
	scrimStyle       = ds.SX("position: fixed; inset: 0; background: var(--fw-scrim); z-index: var(--fw-z-overlay); display: grid; place-items: center; padding: var(--fw-space-md)")
	drawerScrimStyle = ds.SX("position: fixed; inset: 0; background: var(--fw-scrim); z-index: var(--fw-z-overlay)")
	dialogStyle      = ds.SX("width: min(440px, 100%); background: var(--fw-bg); border: var(--fw-border-width) solid var(--fw-fg); border-radius: var(--fw-radius-md); box-shadow: var(--fw-shadow-float); padding: var(--fw-space-lg); display: flex; flex-direction: column; gap: var(--fw-space-md)")
	drawerStyle      = ds.SX("position: fixed; top: 0; bottom: 0; inset-inline-end: 0; width: min(340px, 88vw); background: var(--fw-bg); border-inline-start: var(--fw-border-width) solid var(--fw-fg); box-shadow: var(--fw-shadow-float); padding: var(--fw-space-lg); z-index: var(--fw-z-overlay); display: flex; flex-direction: column; gap: var(--fw-space-sm)")
	logListStyle     = ds.SX("list-style: none; margin: 0; padding: 0", ds.ColTight)

	// Toasts.
	toastRegion = ds.SX("position: fixed; inset-inline-end: var(--fw-space-md); bottom: var(--fw-space-md); z-index: var(--fw-z-toast); display: flex; flex-direction: column; gap: var(--fw-space-xs); width: min(320px, calc(100vw - var(--fw-space-lg) * 2))")
	toastStyle  = ds.SX("display: flex; justify-content: space-between; gap: var(--fw-space-sm); align-items: start; padding: var(--fw-space-sm) var(--fw-space-md); background: var(--fw-surface); color: var(--fw-fg); font-size: var(--fw-text-md); border: var(--fw-border-width) solid var(--fw-border); border-inline-start: calc(var(--fw-border-width) * 4) solid var(--fw-emerald); border-radius: var(--fw-radius-sm); box-shadow: var(--fw-shadow-float)")

	// Accordion.
	accTrigger = ds.SX("display: flex; width: 100%; justify-content: space-between; align-items: center; padding: var(--fw-space-sm) var(--fw-space-2xs); background: none; border: none; border-bottom: var(--fw-border-width) solid var(--fw-border); font: inherit; font-weight: var(--fw-weight-semibold); color: var(--fw-fg); cursor: pointer; text-align: start", ds.FocusRing, ds.Touch())
	accMark    = ds.SX("font-family: var(--fw-font-display); font-size: var(--fw-text-xl); line-height: 1", css.AttrSel(`[data-open="true"]`, css.Transform("rotate(45deg)")))

	// Stepper.
	stepListStyle = ds.SX("display: flex; gap: var(--fw-space-2xs); list-style: none; margin: 0; padding: 0")
	stepStyle     = ds.SX("flex: 1; padding: var(--fw-space-xs); border-top: calc(var(--fw-border-width) * 3) solid var(--fw-border); font-size: var(--fw-text-sm); color: var(--fw-muted); cursor: pointer",
		ds.Attr(`[aria-current="step"]`, "border-top-color: var(--fw-red); color: var(--fw-fg); font-weight: var(--fw-weight-semibold)"),
		ds.Attr(`[data-fw-step-completed="true"]`, "border-top-color: var(--fw-fg); color: var(--fw-fg)"))
	stepFill = ds.SX("height: 100%; width: var(--p, 0%); background: var(--fw-red)")

	// Chips and tree.
	chipBoxStyle = ds.SX("display: flex; flex-wrap: wrap; gap: var(--fw-space-xs); align-items: center; padding: var(--fw-space-xs); border: var(--fw-border-width) solid var(--fw-border-strong); border-radius: var(--fw-radius-sm); background: var(--fw-surface-elev)",
		css.FocusWithin(ds.Decl("outline: var(--fw-focus-width) solid var(--fw-focus); outline-offset: var(--fw-focus-offset)")...))
	tagStyle  = ds.SX("display: inline-flex; align-items: center; gap: var(--fw-space-xs); padding: var(--fw-space-2xs) var(--fw-space-2xs) var(--fw-space-2xs) var(--fw-space-xs); background: var(--fw-surface-alt); border: var(--fw-border-width) solid var(--fw-border); border-radius: var(--fw-radius-sm); font-size: var(--fw-text-sm)")
	tagXStyle = ds.SX("border: none; background: none; color: var(--fw-muted); cursor: pointer; padding: 0 var(--fw-space-2xs); font-size: var(--fw-text-lg); line-height: 1", ds.Hover("color: var(--fw-red)"), ds.FocusRing, ds.TouchChip())
	chipInput = ds.SX("flex: 1; min-width: 8ch; border: none; background: transparent; outline: none; font-size: var(--fw-text-md); padding: var(--fw-space-2xs)", ds.Touch(), css.Media(ds.Coarse, ds.Decl("font-size: var(--fw-text-lg)")...))
	treeItem  = ds.SX("padding: var(--fw-space-2xs) var(--fw-space-xs); border-radius: var(--fw-radius-sm); cursor: pointer; list-style: none; outline: none",
		css.Focus(ds.Decl("box-shadow: inset 0 0 0 var(--fw-focus-width) var(--fw-focus)")...), ds.Attr(`[aria-selected="true"]`, "background: var(--fw-fg); color: var(--fw-bg)"), ds.Touch())
	treeGroup = ds.SX("margin: 0; padding-inline-start: var(--fw-space-md); border-inline-start: var(--fw-border-width) solid var(--fw-border)")
	listNone  = ds.SX("list-style: none")

	// Menu and tooltip.
	menuWrap   = ds.SX("position: relative; display: inline-block")
	menuPanel  = ds.SX("position: absolute; top: calc(100% + var(--fw-space-2xs)); inset-inline-start: 0; z-index: var(--fw-z-overlay); min-width: calc(var(--fw-control-icon) * 4); margin: 0; padding: var(--fw-space-2xs); list-style: none; background: var(--fw-bg); border: var(--fw-border-width) solid var(--fw-fg); border-radius: var(--fw-radius-sm); box-shadow: var(--fw-shadow-float)")
	tipWrap    = ds.SX("position: relative; display: inline-flex")
	tipStyle   = ds.SX("position: absolute; bottom: calc(100% + var(--fw-space-xs)); inset-inline-start: 50%; transform: translateX(-50%); width: max-content; max-width: calc(var(--fw-control-icon) * 6); padding: var(--fw-space-xs) var(--fw-space-sm); background: var(--fw-fg); color: var(--fw-bg); font-size: var(--fw-text-sm); border-radius: var(--fw-radius-sm); pointer-events: none")
	progTrack  = ds.SX("height: var(--fw-space-sm); background: var(--fw-surface-alt); border: var(--fw-border-width) solid var(--fw-border-strong)")
	progFill   = ds.SX("height: 100%; width: var(--p, 0%); background: var(--fw-fg)")
	cardHeader = ds.SX("display: flex; align-items: baseline; justify-content: space-between; gap: var(--fw-space-sm)")
	sinceTag   = ds.SX("font-family: var(--fw-font-code); font-size: var(--fw-text-xs); color: var(--fw-muted); white-space: nowrap",
		ds.Attr(`[data-new="true"]`, "color: var(--fw-red); font-weight: var(--fw-weight-semibold)"))
	hiddenAttr = ds.SX("", ds.Attr(`[data-hidden="true"]`, "display: none"))
)
