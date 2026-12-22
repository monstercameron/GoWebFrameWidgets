package widgets

import (
	"context"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// GridItem is a content block in a Grid. A nil Body omits the block.
type GridItem struct {
	Body func(context.Context) h.Node
	Span int  // columns to occupy, clamped to the available tracks, one by default
	Full bool // take a whole row, regardless of Span
}

// GridOpts configures a responsive grid in the space provided by its parent.
type GridOpts struct {
	kit.Common
	Columns int // maximum of one to four columns, zero fits as many cards as possible
	Gap     Gap
	Items   []GridItem
}

var (
	gridContainer = ds.Lazy{Build: func() css.Sheet {
		return kit.SizedSheet(css.Decls("container-type: inline-size; min-width: 0; width: 100%; overflow-wrap: anywhere"))
	}}
	gridTracks = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: grid; grid-template-columns: var(--fw-cols-one); gap: var(--fw-space-md)"),
			css.AttrSel(`[data-gap="none"]`, css.Decls("gap: 0")), css.AttrSel(`[data-gap="xs"]`, css.Decls("gap: var(--fw-space-xs)")),
			css.AttrSel(`[data-gap="sm"]`, css.Decls("gap: var(--fw-space-sm)")), css.AttrSel(`[data-gap="lg"]`, css.Decls("gap: var(--fw-space-lg)")),
			css.AttrSel(`[data-gap="xl"]`, css.Decls("gap: var(--fw-space-xl)")), css.AttrSel(`[data-gap="links"]`, css.Decls("gap: var(--fw-space-links)")),
			css.AttrSel(`[data-columns="0"]`, css.Decls("grid-template-columns: var(--fw-cols-cards)")),
			css.Container(atLeast("--fw-bp-sm"),
				css.AttrSel(`[data-columns="2"]`, css.Decls("grid-template-columns: var(--fw-cols-two)")),
				css.AttrSel(`[data-columns="3"]`, css.Decls("grid-template-columns: var(--fw-cols-two)")),
				css.AttrSel(`[data-columns="4"]`, css.Decls("grid-template-columns: var(--fw-cols-two)"))),
			css.Container(ds.AtMD,
				css.AttrSel(`[data-columns="3"]`, css.Decls("grid-template-columns: var(--fw-cols-three)")),
				css.AttrSel(`[data-columns="4"]`, css.Decls("grid-template-columns: var(--fw-cols-stats)"))))
	}}
	gridCell = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: grid; min-width: 0; grid-template-columns: var(--fw-cols-one)"),
			css.AttrSel(`[data-span="full"]`, css.Decls("grid-column: 1 / -1")),
			css.Container(atLeast("--fw-bp-sm"),
				css.AttrSel(`[data-span="2"]`, css.Decls("grid-column: span 2")),
				css.AttrSel(`[data-span="3"]`, css.Decls("grid-column: span 2")),
				css.AttrSel(`[data-span="4"]`, css.Decls("grid-column: span 2"))),
			css.Container(ds.AtMD,
				css.AttrSel(`[data-span="3"]`, css.Decls("grid-column: span 3")),
				css.AttrSel(`[data-span="4"]`, css.Decls("grid-column: span 4"))))
	}}
)

// Grid arranges content in source order. Fixed grids grow from one track to
// two and then the requested width as their container grows. Auto-fit grids
// accept Full but ignore numeric spans to avoid creating implicit columns.
func Grid(ctx context.Context, o GridOpts) h.Node {
	if ds.Dev {
		p := unknownValue("Gap", o.Gap, GapMD, GapNone, GapXS, GapSM, GapLG, GapXL, GapLinks)
		if o.Columns < 0 || o.Columns > 4 {
			p = append(p, "Columns must be between 0 and 4")
		}
		warn("Grid", o.Common, p)
	}
	cols := min(max(o.Columns, 0), 4)
	id := o.ElementID(ctx, "grid")
	outer := box(ctx, o.Common, id, gridContainer.Sheet())
	if !o.AriaLabel.Zero() {
		outer = append(outer, h.Role("group"))
	}
	items := []h.Item{gridTracks.Sheet(), h.Attr("data-motion-items", ""), h.Attr("data-columns", strconv.Itoa(cols)), h.Attr("data-gap", string(o.Gap))}
	for _, item := range o.Items {
		if item.Body == nil {
			continue
		}
		span := strconv.Itoa(max(1, min(item.Span, cols)))
		if item.Full {
			span = "full"
		}
		items = append(items, h.Div(gridCell.Sheet(), h.Attr("data-span", span), item.Body(ctx)))
	}
	return o.Themed(h.Div(append(outer, h.Div(items...), hint(ctx, o.Common, id))...), true)
}
