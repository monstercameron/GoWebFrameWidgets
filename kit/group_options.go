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
	return css.Style(css.Decls("display: grid; gap: var(--fw-space-2xs); grid-template-columns: repeat(var(--c-card-count), minmax(0, 1fr))"),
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

func groupLabel(ctx context.Context, c Common, layout RadioLayout, oid string, opt Option, checked, disabled rx.Getter[bool], in []h.Item) h.Node {
	in = append(in, opt.Attrs...)
	in = append(in, h.DisabledIf(disabled))
	if layout != RadioCards {
		return h.Label(cRadioRow.Sheet(), c.SizeAttr(), h.Input(in...), h.Span(cText.Sheet(), opt.Label.Node(ctx)))
	}
	var desc h.Node = h.Fragment()
	if !opt.Description.Zero() {
		in = append(in, h.Aria("describedby", oid+"-desc"))
		desc = h.Span(cHint.Sheet(), h.ID(oid+"-desc"), opt.Description.Node(ctx))
	}
	return h.Label(cCardRadio.Sheet(), c.SizeAttr(), h.BindAttr("data-disabled", boolStr(disabled)), h.BindAttr("data-checked", boolStr(checked)),
		h.Input(in...), h.Div(ds.ColTight, cText.Sheet(), h.Strong(ds.Strong, opt.Label.Node(ctx)), desc))
}
