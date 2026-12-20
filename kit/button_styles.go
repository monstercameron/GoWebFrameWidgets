package kit

import (
	"github.com/monstercameron/GoWebFrameWerks/css"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
)

// bsx builds a button sheet: the control sheet plus the shape, hover and press
// variants every button variant shares.
func bsx(decls string, extra ...css.Rule) css.Sheet {
	return csx(decls, append(append([]css.Rule{}, extra...), btnFX()...)...)
}

func btnFX() []css.Rule {
	lift := pointerHover("transform: translateY(var(--fw-motion-lift)); box-shadow: var(--fw-shadow-md)")
	grow := pointerHover("transform: scale(var(--fw-scale-hover))")
	glow := pointerHover("box-shadow: var(--fw-shadow-glow)")
	squash := css.Active(ds.Decl("transform: scale(var(--fw-scale-squash-x), var(--fw-scale-squash-y)); box-shadow: var(--fw-shadow-inset)")...)
	return []css.Rule{
		ds.Touch(),
		// A flat button is the compact kind, so it keeps its own height on a touch
		// screen; it is still above the 24 px that WCAG 2.2 asks for.
		ds.Attr(`[data-flat="true"]`, "box-shadow: none; min-height: 0"),
		ds.Attr(`[data-shape="pill"]`, "border-radius: var(--fw-radius-full)"),
		ds.Attr(`[data-shape="square"]`, "border-radius: 0"),
		motion(css.Transition("var(--fw-transition-control)"),
			css.AttrSel(`[data-hover="lift"]`, lift),
			css.AttrSel(`[data-hover="grow"]`, grow),
			css.AttrSel(`[data-hover="glow"]`, glow),
			css.Active(css.Transform("scale(var(--fw-scale-press))")),
			css.AttrSel(`[data-hover]`, css.Active(css.Transform("scale(var(--fw-scale-press))"))),
			css.AttrSel(`[data-press="squash"]`, squash)),
		// Anchors styled as buttons do not match :disabled.
		css.AttrSel(`[aria-disabled="true"]`, css.Decls(ctlDisabled),
			pointerHover("transform: none; filter: none; box-shadow: none"),
			css.Active(ds.Decl("transform: none; filter: none; box-shadow: none")...)),
		css.Disabled(ds.Decl("box-shadow: none")...),
	}
}

// Spinner, badge and shortcut hint.
var (
	btnRing = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("display: inline-block; flex: none; width: var(--fw-size-spinner); height: var(--fw-size-spinner); border: var(--fw-border-width-strong) solid currentColor; border-inline-end-color: transparent; border-radius: 50%; animation: var(--fw-anim-spin)",
			ds.Calm())
	}}
	btnDots  = ds.Lazy{Build: func() css.Sheet { return ds.SX("display: inline-flex; align-items: center; gap: var(--fw-space-2xs)") }}
	btnDot   = "display: block; width: var(--fw-size-dot); height: var(--fw-size-dot); border-radius: 50%; background: currentColor; animation: fw-dot var(--fw-duration-spin) var(--fw-ease-in-out) infinite; "
	btnDot1  = ds.Lazy{Build: func() css.Sheet { return ds.SX(btnDot, ds.Calm()) }}
	btnDot2  = ds.Lazy{Build: func() css.Sheet { return ds.SX(btnDot+"animation-delay: var(--fw-delay-dot)", ds.Calm()) }}
	btnDot3  = ds.Lazy{Build: func() css.Sheet { return ds.SX(btnDot+"animation-delay: calc(var(--fw-delay-dot) * 2)", ds.Calm()) }}
	btnBadge = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("min-width: var(--fw-size-badge); padding: 0 var(--fw-space-xs); font-size: var(--fw-text-xs); font-weight: var(--fw-weight-bold); line-height: var(--fw-leading-normal); text-align: center; border: var(--fw-border-width) solid currentColor; border-radius: var(--fw-radius-full)")
	}}
	btnKbd = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("padding: 0 var(--fw-space-xs); font-family: var(--fw-font-code); font-size: var(--fw-text-xs); line-height: var(--fw-leading-normal); border: var(--fw-border-width) solid currentColor; border-radius: var(--fw-radius-sm); opacity: var(--fw-opacity-hint)")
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
