package kit

import (
	"context"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
)

// fieldLabel is the visible label of a form control, with the required marker
// for sighted users and a spoken hint for screen readers.
func fieldLabel(ctx context.Context, id string, label Text, required bool) h.Node {
	return fieldLabelHidden(ctx, id, label, required, false)
}

// fieldLabelHidden renders a form control's label, hiding it visually with
// ds.SrOnly when hidden is true while preserving its accessible association.
func fieldLabelHidden(ctx context.Context, id string, label Text, required, hidden bool) h.Node {
	if label.Zero() {
		return h.Fragment()
	}
	style := cLabel.Sheet()
	if hidden {
		style = ds.SrOnly
	}
	items := []h.Item{style, h.ID(id + "-label"), h.HtmlFor(id), label.Node(ctx)}
	if required {
		items = append(items, h.Span(cReq.Sheet(), h.Aria("hidden", "true"), h.T(" *")), h.Span(ds.SrOnly, Msg("kit.required").Node(ctx)))
	}
	return h.Label(items...)
}

// inputBase is the attribute set every native input shares: id, size, accessible
// name, required and invalid state, description wiring, disabled state, extras.
// The extra ids join aria-describedby after the description and the error.
func inputBase(ctx context.Context, id string, c Common, required bool, invalid rx.Getter[bool], hasErr bool, extra ...string) []h.Item {
	items := []h.Item{cInput.Sheet(), h.ID(id), c.SizeAttr()}
	if !c.AriaLabel.Zero() {
		items = append(items, c.AriaLabel.Attr(ctx, "aria-label"))
	}
	if required {
		items = append(items, h.Required(true))
	}
	if invalid != nil {
		items = append(items, h.BindAttr("aria-invalid", boolStr(invalid)))
	}
	items = append(items, describedBy(id, c, invalid != nil && hasErr, extra...))
	items = append(items, c.disabledItems()...)
	return items
}

// readOnlyItem binds the readonly attribute to a getter.
func readOnlyItem(ro rx.Getter[bool]) h.Item {
	if ro == nil {
		return h.Fragment()
	}
	return h.ReadOnlyIf(ro)
}

// clearButton is the translated clear button shown over the end of a field
// while it has a value that can be changed: a disabled or read-only field has
// none. The field needs data-trail="clear" so its text stops short of it.
func clearButton(ctx context.Context, id string, c Common, readOnly, has rx.Getter[bool], clear func()) h.Node {
	show := func(t *rx.Track) bool { return !orFalse(c.Disabled, t) && !orFalse(readOnly, t) && has(t) }
	return h.If(show, func(context.Context) h.Node {
		return h.Button(cClear.Sheet(), h.Type("button"), Msg("kit.clear").Attr(ctx, "aria-label"), h.Click(clear), h.Aria("controls", id), h.T("\u00d7"))
	})
}
