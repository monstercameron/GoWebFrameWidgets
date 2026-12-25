package kit

import (
	"context"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/internal/feedback"
)

// ChipOpts parameterises Chip.
type ChipOpts struct {
	Common
	Label       Text
	Icon        string           // decorative glyph before the label, hidden from assistive tech
	Selected    *rx.Signal[bool] // non-nil makes the chip a toggle button with aria-pressed
	Removable   bool             // adds a remove button named "Remove <label>"
	OnRemove    func()           // the remove button was used; the caller drops the chip
	OnChange    func(bool)       // a toggle chip was switched
	Tone        ChipTone
	Emphasis    ChipEmphasis
	NoMark      bool // suppresses the automatic status prefix mark (✓, !, ×) on non-neutral tones
	Leading     func(context.Context) h.Node
	Trailing    func(context.Context) h.Node
	RemoveLabel Text
	MaxText     int // maximum visible runes; zero keeps the full label
}

// ChipTone adds a semantic status cue without changing selection behavior.
type ChipTone string

const (
	ChipNeutral ChipTone = "neutral"
	ChipInfo    ChipTone = "info"
	ChipSuccess ChipTone = "success"
	ChipWarning ChipTone = "warning"
	ChipError   ChipTone = "error"
)

// ChipEmphasis selects the visual weight of a chip.
type ChipEmphasis string

const (
	ChipSubtle ChipEmphasis = "subtle"
	ChipSolid  ChipEmphasis = "solid"
)

// Chip renders a small pill: a tag, a filter that can be switched, or a value
// that can be removed. It is one control with one or two buttons, never a link
// inside a button, so each part has its own name and focus ring.
func Chip(ctx context.Context, o ChipOpts) h.Node {
	if ds.Dev {
		warn("Chip", o.Common, o.Label, o.problems())
	}
	id := o.ElementID(ctx, "ch")
	body := []h.Item{cText.Sheet()}
	if o.Tone != "" && !o.NoMark {
		mark := map[ChipTone]string{ChipSuccess: "✓", ChipWarning: "!", ChipError: "×"}[o.Tone]
		if mark != "" {
			body = append(body, h.Span(cChipIcon.Sheet(), h.Aria("hidden", "true"), h.T(mark)))
		}
	}
	if o.Leading != nil {
		body = append(body, h.Span(cChipIcon.Sheet(), h.Aria("hidden", "true"), o.Leading(ctx)))
	}
	if o.Icon != "" {
		body = append(body, h.Span(cChipIcon.Sheet(), h.Aria("hidden", "true"), h.T(o.Icon)))
	}
	label := o.Label.Resolve(ctx)
	display := label
	if o.MaxText > 0 {
		runes := []rune(display)
		if len(runes) > o.MaxText {
			display = string(runes[:o.MaxText]) + "…"
		}
	}
	if display == label {
		body = append(body, h.Span(cText.Sheet(), o.Label.Node(ctx)))
	} else {
		body = append(body, h.Span(cText.Sheet(), h.Aria("hidden", "true"), h.Attr("title", label), h.T(display)), h.Span(ds.SrOnly, o.Label.Node(ctx)))
	}
	if o.Trailing != nil {
		body = append(body, h.Span(cChipIcon.Sheet(), h.Aria("hidden", "true"), o.Trailing(ctx)))
	}

	wrap := append([]h.Item{cChip.Sheet(), h.ID(id), o.SizeAttr()}, o.disabledItems()...)
	if o.Selected != nil {
		sel := o.Selected
		wrap = append(wrap, feedback.Change(o.Common, sel.Get, "scale"), h.BindAttr("data-selected", func(t *rx.Track) string { return cbState(sel.Get(t)) }))
	}
	if o.Tone != "" {
		wrap = append(wrap, h.Attr("data-tone", string(o.Tone)))
	}
	if o.Emphasis != "" {
		wrap = append(wrap, h.Attr("data-emphasis", string(o.Emphasis)))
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
		remove := o.RemoveLabel
		if remove.Zero() {
			remove = Msg("kit.remove", i18n.Str("label", label))
		}
		rm := []h.Item{cChipRemove.Sheet(), h.ID(id + "-remove"), h.Type("button"), o.SizeAttr(), remove.Attr(ctx, "aria-label"),
			h.Click(func() { emit0(o.OnRemove) }), h.T("\u00d7")}
		parts = append(parts, h.Button(append(rm, o.disabledItems()...)...))
	}
	if !o.Description.Zero() {
		parts = append(parts, h.Span(ds.SrOnly, h.ID(descID(id)), o.Description.Node(ctx)))
	}
	parts = append(parts, o.Attrs...)
	parts = append(parts, o.MotionItems()...)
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
		return SizedSheet(css.Decls(ownSize+"display: inline-flex; align-items: stretch; min-height: var(--fw-control-icon-sm); font-size: var(--fw-text-sm); color: var(--fw-fg); background: var(--fw-surface-elev); border: var(--fw-line-default); border-radius: var(--fw-radius-full); overflow-wrap: break-word"),
			css.AttrSel(`[data-tone="info"]`, css.Decls("color: var(--fw-blue); border-color: var(--fw-blue); background: var(--fw-surface-alt)")),
			css.AttrSel(`[data-tone="success"]`, css.Decls("color: var(--fw-emerald-hi); border-color: var(--fw-emerald); background: var(--fw-emerald-tint)")), css.AttrSel(`[data-tone="warning"]`, css.Decls("color: var(--fw-amber-hi); border-color: var(--fw-amber); background: var(--fw-amber-tint)")), css.AttrSel(`[data-tone="error"]`, css.Decls("color: var(--fw-rose-hi); border-color: var(--fw-rose); background: var(--fw-rose-tint)")),
			css.AttrSel(`[data-emphasis="solid"]`, css.Decls("font-weight: var(--fw-weight-bold)")),
			motion(css.Transition("var(--fw-transition-fill)")),
			css.AttrSel(`[data-selected="true"]`, css.Decls("background: var(--fw-fg); color: var(--fw-bg); border-color: var(--fw-fg)")),
			css.AttrSel(`[data-size="lg"]`, css.Decls("font-size: var(--fw-text-base)")), css.AttrSel(`[data-disabled="true"]`, css.Decls("opacity: var(--fw-opacity-disabled)")), ds.Touch())
	}}
	cChipMain = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: inline-flex; align-items: center; gap: var(--fw-space-2xs); min-width: 0; padding: var(--fw-space-2xs) var(--fw-space-sm); font: inherit; color: inherit; background: none; border: none; border-radius: var(--fw-radius-full); cursor: pointer"),
			css.AttrSel(`[aria-pressed]`, pressFeedback()),
			css.AttrSel(`[aria-pressed="false"]`, pointerHover(css.Decls("background: var(--fw-subtle-hover)"))),
			ds.FocusRing, css.Disabled(css.Decls("cursor: not-allowed; background: none")))
	}}
	cChipStatic = ds.Lazy{Build: func() css.Sheet { return css.Style(css.Decls("cursor: default")) }}
	cChipIcon   = ds.Lazy{Build: func() css.Sheet { return css.Style(css.Decls("flex: none")) }}
	cChipRemove = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: inline-grid; place-items: center; flex: none; min-width: var(--fw-control-icon-sm); padding: 0 var(--fw-space-xs); font: inherit; font-size: var(--fw-text-lg); line-height: var(--fw-leading-none); color: inherit; background: none; border: none; border-inline-start: var(--fw-line-subtle); position: relative; border-start-end-radius: var(--fw-radius-full); border-end-end-radius: var(--fw-radius-full); cursor: pointer"),
			pressFeedback(), pointerHover(css.Decls("background: var(--fw-subtle-hover)")), ds.FocusRing,
			css.Disabled(css.Decls("cursor: not-allowed; background: none")), ds.TouchChip(),
			// The press area grows into the chip only: the next chip begins right after it.
			css.Media(ds.Coarse, css.After(css.Decls("content: ''; position: absolute; inset-block: calc(-1 * var(--fw-border-width)); inset-inline: min(0px, 100% - var(--fw-touch-target)) 0"))))
	}}
)
