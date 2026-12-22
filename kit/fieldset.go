package kit

import (
	"context"
	"github.com/monstercameron/GoWebFrameWerks/css"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
)

// FieldsetLayout arranges what a Fieldset holds.
type FieldsetLayout string

// The layouts. FieldsetStack is the default.
const (
	FieldsetStack  FieldsetLayout = ""     // one control under another
	FieldsetInline FieldsetLayout = "row"  // controls side by side, wrapping onto more rows
	FieldsetGrid   FieldsetLayout = "grid" // columns that fit the width, for a form with many short fields
)

// FieldsetOpts parameterises Fieldset.
type FieldsetOpts struct {
	Common
	Legend   Text
	Body     func(context.Context) h.Node // the controls
	Layout   FieldsetLayout
	Columns  int
	Gap      FieldsetGap
	Required bool            // marks the legend as required
	Invalid  rx.Getter[bool] // shows Error; the controls inside carry their own invalid state
	Error    Text
}

// FieldsetGap selects spacing between grouped controls.
type FieldsetGap uint8

const (
	FieldsetGapDefault FieldsetGap = iota
	FieldsetGapCompact
	FieldsetGapRoomy
)

// FieldsetSpan wraps controls that span columns in a grid layout.
func FieldsetSpan(columns int, children ...h.Item) h.Node {
	if columns < 1 {
		columns = 1
	}
	items := []h.Item{cSpan.Sheet(), h.Attr("data-fieldset-span", strconv.Itoa(min(4, columns)))}
	items = append(items, children...)
	return h.Div(items...)
}

// Fieldset groups related controls under a legend, with a description and an
// error for the whole group. Disabling it disables every control inside, which
// the browser does itself. It spaces its contents with a gap, so the controls
// carry no margins of their own.
func Fieldset(ctx context.Context, o FieldsetOpts) h.Node {
	if ds.Dev {
		warn("Fieldset", o.Common, o.Legend, o.problems())
	}
	id := o.ElementID(ctx, "fs")
	body := []h.Item{cFsBody.Sheet()}
	switch o.Layout {
	case FieldsetInline:
		body = append(body, h.Attr("data-layout", "row"))
	case FieldsetGrid:
		body = append(body, h.Attr("data-layout", "grid"))
		if o.Columns >= 2 && o.Columns <= 4 {
			body = append(body, h.Attr("data-columns", strconv.Itoa(o.Columns)))
		}
	}
	if o.Gap == FieldsetGapCompact {
		body = append(body, h.Attr("data-gap", "compact"))
	}
	if o.Gap == FieldsetGapRoomy {
		body = append(body, h.Attr("data-gap", "roomy"))
	}
	body = append(body, slot(ctx, o.Body))
	fs := []h.Item{cFieldset.Sheet(), h.ID(id), o.SizeAttr(), legendNode(ctx, id, o.Legend, o.Required)}
	if !o.AriaLabel.Zero() {
		fs = append(fs, o.AriaLabel.Attr(ctx, "aria-label"))
	}
	if o.Invalid != nil {
		// ARIA gives a group no invalid state: Error describes the group, and the
		// controls inside carry their own state.
		fs = append(fs, h.BindAttr("data-invalid", boolStr(o.Invalid)))
	}
	fs = append(fs, describedBy(id, o.Common, o.Invalid != nil && !o.Error.Zero(), requiredHint(id, o.Common, o.Required)...))
	fs = append(fs, o.disabledItems()...)
	fs = append(fs, o.Attrs...)
	fs = append(fs, descNode(ctx, id, o.Common), h.Div(body...), errorRegion(ctx, id, o.Invalid, o.Error, o.Common))
	fs = append(fs, o.MotionItems()...)
	return o.Themed(h.Fieldset(fs...), true)
}

var cSpan = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("min-width: 0"),
		css.AttrSel(`[data-fieldset-span="2"]`, css.Decls("grid-column: span 2")),
		css.AttrSel(`[data-fieldset-span="3"]`, css.Decls("grid-column: span 3")),
		css.AttrSel(`[data-fieldset-span="4"]`, css.Decls("grid-column: span 4")),
		css.Media(ds.BelowMD, css.AttrSel(`[data-fieldset-span]`, css.Decls("grid-column: 1 / -1"))))
}}

var cFsBody = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("display: flex; flex-direction: column; gap: var(--fw-space-sm); min-width: 0"),
		css.AttrSel(`[data-layout="row"]`, css.Decls("flex-direction: row; flex-wrap: wrap; align-items: flex-start")),
		css.AttrSel(`[data-layout="grid"]`, css.Decls("display: grid; grid-template-columns: repeat(auto-fit, minmax(min(100%, var(--fw-size-col-form)), 1fr)); align-items: start")),
		css.AttrSel(`[data-columns="2"]`, css.Decls("grid-template-columns: repeat(2, minmax(0, 1fr))")),
		css.AttrSel(`[data-columns="3"]`, css.Decls("grid-template-columns: repeat(3, minmax(0, 1fr))")),
		css.AttrSel(`[data-columns="4"]`, css.Decls("grid-template-columns: repeat(4, minmax(0, 1fr))")),
		css.Media(ds.BelowMD, css.AttrSel(`[data-columns]`, css.Decls("grid-template-columns: minmax(0, 1fr)"))),
		css.AttrSel(`[data-gap="compact"]`, css.Decls("gap: var(--fw-space-xs)")), css.AttrSel(`[data-gap="roomy"]`, css.Decls("gap: var(--fw-space-md)")))
}}
