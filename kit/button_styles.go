package kit

import (
	"github.com/monstercameron/GoWebFrameWerks/css"

	"gowebframewidgets/ds"
)

// bsx builds a button sheet: the control sheet plus the shape, hover and press
// variants every button variant shares.
func bsx(decls string, extra ...css.Rule) css.Sheet {
	return csx(decls, append(append([]css.Rule{}, extra...), btnFX()...)...)
}

func btnFX() []css.Rule {
	lift := css.Hover(ds.Decl("transform: translateY(var(--fw-motion-lift)); box-shadow: var(--fw-shadow-md)")...)
	grow := css.Hover(ds.Decl("transform: scale(var(--fw-scale-hover))")...)
	glow := css.Hover(ds.Decl("box-shadow: var(--fw-shadow-glow)")...)
	squash := css.Active(ds.Decl("transform: scale(0.96, 0.92); box-shadow: var(--fw-shadow-inset)")...)
	return []css.Rule{
		ds.Touch(),
		ds.Attr(`[data-shape="pill"]`, "border-radius: var(--fw-radius-full)"),
		ds.Attr(`[data-shape="square"]`, "border-radius: 0"),
		css.AttrSel(`[data-hover="lift"]`, lift),
		css.AttrSel(`[data-hover="grow"]`, grow),
		css.AttrSel(`[data-hover="glow"]`, glow),
		css.AttrSel(`[data-press="squash"]`, squash),
		css.Active(ds.Decl("transform: scale(var(--fw-scale-press))")...),
	}
}

// Spinner, badge and shortcut hint.
var (
	btnRing = ds.SX("display: inline-block; flex: none; width: 1em; height: 1em; border: var(--fw-border-width-strong) solid currentColor; border-inline-end-color: transparent; border-radius: 50%; animation: var(--fw-anim-spin)",
		css.Media("(prefers-reduced-motion: reduce)", ds.Decl("animation-duration: calc(var(--fw-duration-spin) * 4)")...))
	btnDots  = ds.SX("display: inline-flex; align-items: center; gap: var(--fw-space-2xs)")
	btnDot   = "display: block; width: 0.35em; height: 0.35em; border-radius: 50%; background: currentColor; animation: fw-dot var(--fw-duration-spin) ease-in-out infinite; "
	btnDot1  = ds.SX(btnDot)
	btnDot2  = ds.SX(btnDot + "animation-delay: calc(var(--fw-duration-spin) * 0.15)")
	btnDot3  = ds.SX(btnDot + "animation-delay: calc(var(--fw-duration-spin) * 0.3)")
	btnBadge = ds.SX("min-width: 1.5em; padding: 0 var(--fw-space-xs); font-size: var(--fw-text-xs); font-weight: var(--fw-weight-bold); line-height: 1.5; text-align: center; border: var(--fw-border-width) solid currentColor; border-radius: var(--fw-radius-full); animation: var(--fw-anim-pop)", calm())
	btnKbd   = ds.SX("padding: 0 var(--fw-space-xs); font-family: var(--fw-font-code); font-size: var(--fw-text-xs); line-height: 1.5; border: var(--fw-border-width) solid currentColor; border-radius: var(--fw-radius-sm); opacity: 0.75")
)
