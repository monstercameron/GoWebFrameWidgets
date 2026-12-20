package kit

import (
	"context"
	"github.com/monstercameron/GoWebFrameWerks/css"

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
	Required bool // marks the legend as required
	Invalid  rx.Getter[bool]
	Error    Text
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
	}
	body = append(body, slot(ctx, o.Body))
	fs := []h.Item{cFieldset.Sheet(), h.ID(id), o.SizeAttr(), legendNode(ctx, o.Legend, o.Required)}
	if !o.AriaLabel.Zero() {
		fs = append(fs, o.AriaLabel.Attr(ctx, "aria-label"))
	}
	if o.Invalid != nil {
		fs = append(fs, h.BindAttr("aria-invalid", boolStr(o.Invalid)))
	}
	fs = append(fs, describedBy(id, o.Common, o.Invalid != nil && !o.Error.Zero()))
	fs = append(fs, o.disabledItems()...)
	fs = append(fs, o.Attrs...)
	fs = append(fs, descNode(ctx, id, o.Common), h.Div(body...), errorRegion(ctx, id, o.Invalid, o.Error))
	return o.Themed(h.Fieldset(fs...), true)
}

var cFsBody = ds.Lazy{Build: func() css.Sheet {
	return ds.SX("display: flex; flex-direction: column; gap: var(--fw-space-sm); min-width: 0",
		ds.Attr(`[data-layout="row"]`, "flex-direction: row; flex-wrap: wrap; align-items: flex-start"),
		ds.Attr(`[data-layout="grid"]`, "display: grid; grid-template-columns: repeat(auto-fit, minmax(min(100%, var(--fw-size-col-form)), 1fr)); align-items: start"))
}}
