package kit

import (
	"context"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
)

var groupCards = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("container-type: inline-size; display: grid; gap: var(--fw-space-2xs); grid-template-columns: repeat(var(--c-card-count), minmax(0, 1fr))"),
		css.Media(ds.BelowMD, css.AttrSel("[data-columns]", css.Decls("grid-template-columns: minmax(0, 1fr)"))))
}}

func choiceGroupLayout(layout RadioLayout, columns int) []h.Item {
	switch {
	case layout == RadioInline:
		return []h.Item{cInline.Sheet()}
	case layout == RadioCards && columns > 0:
		n := strconv.Itoa(min(columns, 6))
		return []h.Item{groupCards.Sheet(), h.Data("columns", n), css.BindProp("--c-card-count", func(*rx.Track) string { return n })}
	default:
		return []h.Item{cOptions.Sheet()}
	}
}

// Static groups avoid list bookkeeping. Live rows retain their native input
// across reorders, so keyboard focus and the browser's radio behavior survive.
func groupRows(ctx context.Context, id string, options []Option, live rx.Getter[[]Option], render func(context.Context, string, Option, rx.Getter[bool]) h.Node) h.Node {
	if live == nil {
		rows := make([]h.Item, 0, len(options))
		for i, op := range options {
			rows = append(rows, render(ctx, id+"-"+strconv.Itoa(i), op, func(*rx.Track) bool { return op.Disabled }))
		}
		return h.Fragment(rows...)
	}
	next := 0
	return h.ForSlice(live, func(op Option) string { return op.Value }, nil,
		func(ctx context.Context, item rx.Read[Option], _ rx.Read[int]) h.Node {
			op := item.Get(rx.Untracked())
			oid := id + "-" + strconv.Itoa(next)
			next++
			op.Label = Fn(func(t *rx.Track) string { return item.Get(t).Label.Getter(ctx)(t) })
			op.Description = Fn(func(t *rx.Track) string { return item.Get(t).Description.Getter(ctx)(t) })
			return render(ctx, oid, op, func(t *rx.Track) bool { return item.Get(t).Disabled })
		})
}

// groupLabel draws one option: a card, or a row with the label beside the mark.
// A described row in a stack is built like a card without its frame. An inline
// row has no room for the description, which unseenDescriptions reports.
func groupLabel(ctx context.Context, c Common, layout RadioLayout, oid string, opt Option, checked, disabled rx.Getter[bool], in []h.Item) h.Node {
	var desc h.Node = h.Fragment()
	described := layout != RadioInline && !opt.Description.Zero()
	if described {
		var attrs []h.Item
		desc, attrs = optionDescription(ctx, oid, opt)
		in = append(in, attrs...)
	}
	in = append(in, opt.Attrs...)
	in = append(in, h.DisabledIf(disabled))
	if layout != RadioCards {
		text := h.Span(cText.Sheet(), opt.Label.Node(ctx))
		if !described {
			return h.Label(cRadioRow.Sheet(), c.SizeAttr(), h.Input(in...), text)
		}
		return h.Label(cRadioRow.Sheet(), c.SizeAttr(), h.BindAttr("data-described", boolStr(hasText(opt.Description.Getter(ctx)))),
			h.Input(in...), h.Span(ds.ColTight, cText.Sheet(), h.Span(opt.Label.Node(ctx)), desc))
	}
	return h.Label(cCardRadio.Sheet(), c.SizeAttr(), h.BindAttr("data-disabled", boolStr(disabled)), h.BindAttr("data-checked", boolStr(checked)),
		h.Input(in...), h.Div(ds.ColTight, cText.Sheet(), h.Strong(ds.Strong, opt.Label.Node(ctx)), desc))
}

func hasText(text rx.Getter[string]) rx.Getter[bool] {
	return func(t *rx.Track) bool { return text(t) != "" }
}

// optionDescription returns the visible description of an option and the
// attributes its input takes while there is one. The description sits inside
// the option's label element so that a click on it chooses the option, which
// also makes it part of the native name; aria-label keeps the name to the label,
// so a screen reader reads the description once. It is aria-label rather than
// aria-labelledby because testkit's queries by name do not follow the latter,
// and so that an aria-label among the option's own Attrs still wins.
// A computed description, which every live option has, may be empty.
func optionDescription(ctx context.Context, oid string, opt Option) (h.Node, []h.Item) {
	label, text := opt.Label.Getter(ctx), opt.Description.Getter(ctx)
	described := hasText(text)
	whenDescribed := func(value rx.Getter[string]) rx.Getter[string] {
		return func(t *rx.Track) string {
			if !described(t) {
				return ""
			}
			return value(t)
		}
	}
	node := h.If(described, func(context.Context) h.Node {
		return h.Span(cHint.Sheet(), h.ID(descID(oid)), h.Text(text))
	})
	return node, []h.Item{
		h.BindAttr("aria-label", whenDescribed(label)),
		h.BindAttr("aria-describedby", whenDescribed(rx.Const(descID(oid)))),
	}
}
