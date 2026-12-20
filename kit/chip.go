package kit

import (
	"context"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
)

// ChipOpts parameterises Chip.
type ChipOpts struct {
	Common
	Label     Text
	Icon      string           // decorative glyph before the label, hidden from assistive tech
	Selected  *rx.Signal[bool] // non-nil makes the chip a toggle button with aria-pressed
	Removable bool             // adds a remove button named "Remove <label>"
	OnRemove  func()           // the remove button was used; the caller drops the chip
	OnChange  func(bool)       // a toggle chip was switched
}

// Chip renders a small pill: a tag, a filter that can be switched, or a value
// that can be removed. It is one control with one or two buttons, never a link
// inside a button, so each part has its own name and focus ring.
func Chip(ctx context.Context, o ChipOpts) h.Node {
	if ds.Dev {
		warn("Chip", o.Common, o.Label, o.problems())
	}
	id := o.ElementID(ctx, "ch")
	body := []h.Item{cText.Sheet()}
	if o.Icon != "" {
		body = append(body, h.Span(cChipIcon.Sheet(), h.Aria("hidden", "true"), h.T(o.Icon)))
	}
	body = append(body, h.Span(cText.Sheet(), o.Label.Node(ctx)))

	wrap := append([]h.Item{cChip.Sheet(), h.ID(id), o.SizeAttr()}, o.disabledItems()...)
	if o.Selected != nil {
		sel := o.Selected
		wrap = append(wrap, h.BindAttr("data-selected", func(t *rx.Track) string { return cbState(sel.Get(t)) }))
	}
	var main h.Node
	if o.Selected != nil {
		sel := o.Selected
		btn := []h.Item{cChipMain.Sheet(), h.ID(id + "-toggle"), h.Type("button"), o.SizeAttr(),
			h.BindAttr("aria-pressed", func(t *rx.Track) string { return cbState(sel.Get(t)) }),
			h.Click(func() {
				next := !sel.Peek()
				sel.Set(next)
				emit(o.OnChange, next)
			})}
		if !o.AriaLabel.Zero() {
			btn = append(btn, o.AriaLabel.Attr(ctx, "aria-label"))
		}
		btn = append(btn, describedBy(id+"-toggle", o.Common, false))
		btn = append(btn, o.disabledItems()...)
		main = h.Button(append(btn, body...)...)
	} else {
		main = h.Span(append([]h.Item{cChipMain.Sheet(), cChipStatic.Sheet()}, body...)...)
	}
	parts := append(wrap, main)
	if o.Removable {
		remove := Msg("kit.remove", i18n.Str("label", o.Label.Resolve(ctx)))
		rm := []h.Item{cChipRemove.Sheet(), h.ID(id + "-remove"), h.Type("button"), o.SizeAttr(), remove.Attr(ctx, "aria-label"),
			h.Click(func() { emit0(o.OnRemove) }), h.T("\u00d7")}
		parts = append(parts, h.Button(append(rm, o.disabledItems()...)...))
	}
	if !o.Description.Zero() {
		parts = append(parts, h.Span(ds.SrOnly, h.ID(descID(id)), o.Description.Node(ctx)))
	}
	parts = append(parts, o.Attrs...)
	return o.Themed(h.Span(parts...), false)
}

// emit0 calls a callback without arguments when it is set.
func emit0(fn func()) {
	if fn != nil {
		fn()
	}
}

var (
	cChip = ds.Lazy{Build: func() css.Sheet {
		return csx(ownSize+"display: inline-flex; align-items: stretch; min-height: var(--fw-control-icon-sm); font-size: var(--fw-text-sm); color: var(--fw-fg); background: var(--fw-surface-elev); border: var(--fw-line-default); border-radius: var(--fw-radius-full); overflow-wrap: break-word",
			motion(css.Transition("var(--fw-transition-fill)")),
			ds.Attr(`[data-selected="true"]`, "background: var(--fw-fg); color: var(--fw-bg); border-color: var(--fw-fg)"),
			ds.Attr(`[data-size="lg"]`, "font-size: var(--fw-text-base)"), ds.Attr(`[data-disabled="true"]`, "opacity: var(--fw-opacity-disabled)"), ds.Touch())
	}}
	cChipMain = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("display: inline-flex; align-items: center; gap: var(--fw-space-2xs); min-width: 0; padding: var(--fw-space-2xs) var(--fw-space-sm); font: inherit; color: inherit; background: none; border: none; border-radius: var(--fw-radius-full); cursor: pointer",
			css.AttrSel(`[aria-pressed]`, pressFeedback()),
			css.AttrSel(`[aria-pressed="false"]`, pointerHover("background: var(--fw-subtle-hover)")),
			ds.FocusRing, css.Disabled(ds.Decl("cursor: not-allowed; background: none")...))
	}}
	cChipStatic = ds.Lazy{Build: func() css.Sheet { return ds.SX("cursor: default") }}
	cChipIcon   = ds.Lazy{Build: func() css.Sheet { return ds.SX("flex: none") }}
	cChipRemove = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("display: inline-grid; place-items: center; flex: none; min-width: var(--fw-control-icon-sm); padding: 0 var(--fw-space-xs); font: inherit; font-size: var(--fw-text-lg); line-height: var(--fw-leading-none); color: inherit; background: none; border: none; border-inline-start: var(--fw-line-subtle); border-start-end-radius: var(--fw-radius-full); border-end-end-radius: var(--fw-radius-full); cursor: pointer",
			pressFeedback(), pointerHover("background: var(--fw-subtle-hover)"), ds.FocusRing,
			css.Disabled(ds.Decl("cursor: not-allowed; background: none")...), ds.TouchChip())
	}}
)
