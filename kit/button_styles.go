package kit

import (
	"github.com/monstercameron/GoWebFrameWerks/css"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
)

// buttonSheet adds the shared shape and interaction rules after each variant.
func buttonSheet(base css.Rule, extra ...css.Rule) css.Sheet {
	effects := btnFX()
	rules := make([]css.Rule, 0, len(extra)+len(effects))
	rules = append(rules, extra...)
	return SizedSheet(base, append(rules, effects...)...)
}

func btnFX() []css.Rule {
	lift := pointerHover(css.Decls("transform: translateY(var(--fw-motion-lift)); box-shadow: var(--fw-shadow-md)"))
	grow := pointerHover(css.Decls("transform: scale(var(--fw-scale-hover))"))
	glow := pointerHover(css.Decls("box-shadow: var(--fw-shadow-glow)"))
	squash := css.Active(css.Decls("transform: scale(var(--fw-scale-squash-x), var(--fw-scale-squash-y)); box-shadow: var(--fw-shadow-inset)"))
	return []css.Rule{
		ds.Touch(),
		css.AttrSel(`[data-content-align="start"]`, css.Decls("justify-content: flex-start")),
		css.Media(ds.Coarse, css.AttrSel(`[data-icon="true"]`, css.Decls("min-width: var(--fw-touch-target)"))),
		// A flat button is the compact kind, so it keeps its own size on a touch
		// screen; it is still above the 24 px that WCAG 2.2 asks for.
		css.AttrSel(`[data-flat="true"]`, css.Decls("box-shadow: none; min-width: 0; min-height: 0")),
		css.AttrSel(`[data-shape="pill"]`, css.Decls("border-radius: var(--fw-radius-full)")),
		css.AttrSel(`[data-shape="square"]`, css.Decls("border-radius: 0")),
		motion(css.Transition("var(--fw-transition-control)"),
			css.AttrSel(`[data-hover="lift"]`, lift),
			css.AttrSel(`[data-hover="grow"]`, grow),
			css.AttrSel(`[data-hover="glow"]`, glow),
			css.Active(css.Transform("scale(var(--fw-scale-press))")),
			css.AttrSel(`[data-hover]`, css.Active(css.Transform("scale(var(--fw-scale-press))"))),
			css.AttrSel(`[data-press="squash"]`, squash)),
		// Anchors styled as buttons do not match :disabled.
		css.AttrSel(`[aria-disabled="true"]`, css.Decls(ctlDisabled),
			pointerHover(css.Decls("transform: none; filter: none; box-shadow: none")),
			css.Active(css.Decls("transform: none; filter: none; box-shadow: none"))),
		css.Disabled(css.Decls("box-shadow: none")),
	}
}

// btnSlot keeps caller-provided trailing content aligned with the label using
// the same gap as the button's other content.
var btnSlot = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("display: inline-flex; flex: none; align-items: center"))
}}

// Spinner, badge and shortcut hint.
var (
	btnRing = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: inline-block; flex: none; width: var(--fw-size-spinner); height: var(--fw-size-spinner); border: var(--fw-border-width-strong) solid currentColor; border-inline-end-color: transparent; border-radius: 50%; animation: var(--fw-anim-spin)"),
			ds.Calm())
	}}
	btnDots = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: inline-flex; align-items: center; gap: var(--fw-space-2xs)"))
	}}
	btnDot  = "display: block; width: var(--fw-size-dot); height: var(--fw-size-dot); border-radius: 50%; background: currentColor; animation: fw-dot var(--fw-duration-spin) var(--fw-ease-in-out) infinite; "
	btnDot1 = ds.Lazy{Build: func() css.Sheet { return css.Style(css.Decls(btnDot), ds.Calm()) }}
	btnDot2 = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls(btnDot+"animation-delay: var(--fw-delay-dot)"), ds.Calm())
	}}
	btnDot3 = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls(btnDot+"animation-delay: calc(var(--fw-delay-dot) * 2)"), ds.Calm())
	}}
	btnBadge = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("min-width: var(--fw-size-badge); padding: 0 var(--fw-space-xs); font-size: var(--fw-text-xs); font-weight: var(--fw-weight-bold); line-height: var(--fw-leading-normal); text-align: center; border: var(--fw-border-width) solid currentColor; border-radius: var(--fw-radius-full)"),
			// An empty badge sets hidden; no display rule above may draw it.
			css.AttrSel(`[hidden]`, css.Decls("display: none")))
	}}
	btnKbd = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("padding: 0 var(--fw-space-xs); font-family: var(--fw-font-code); font-size: var(--fw-text-xs); line-height: var(--fw-leading-normal); border: var(--fw-border-width) solid currentColor; border-radius: var(--fw-radius-sm); opacity: var(--fw-opacity-hint)"))
	}}
)

// btnSheet is the sheet of a button variant. It is built on first use, so an
// application pays only for the variants it renders.
func btnSheet(v Variant) css.Sheet {
	switch v {
	case Secondary:
		return cBtnSecondary.Sheet()
	case Ghost:
		return cBtnGhost.Sheet()
	case Danger:
		return cBtnDanger.Sheet()
	case Outline:
		return cBtnOutline.Sheet()
	}
	return cBtnPrimary.Sheet()
}
