package kit

import (
	"context"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"gowebframewidgets/ds"
)

// fieldLabel is the visible label of a form control, with the required marker
// for sighted users and a spoken hint for screen readers.
func fieldLabel(ctx context.Context, id string, label Text, required bool) h.Node {
	items := []h.Item{cLabel, h.Attr("for", id), label.Node(ctx)}
	if required {
		items = append(items, h.Span(cReq, h.Aria("hidden", "true"), h.T(" *")), h.Span(ds.SrOnly, Msg("kit.required").Node(ctx)))
	}
	return h.Label(items...)
}

// inputBase is the attribute set every native input shares: id, size, accessible
// name, required and invalid state, description wiring, disabled state, extras.
func inputBase(ctx context.Context, id string, c Common, required bool, invalid rx.Getter[bool], hasErr bool) []h.Item {
	items := []h.Item{cInput, h.ID(id), c.sizeItem()}
	if !c.AriaLabel.Zero() {
		items = append(items, c.AriaLabel.Attr(ctx, "aria-label"))
	}
	if required {
		items = append(items, h.Required(true))
	}
	if invalid != nil {
		items = append(items, h.BindAttr("aria-invalid", boolStr(invalid)))
	}
	items = append(items, describedBy(id, c, invalid != nil && hasErr))
	items = append(items, c.disabledItems()...)
	return items
}

// readOnlyItem binds the readonly attribute to a getter.
func readOnlyItem(ro rx.Getter[bool]) h.Item {
	if ro == nil {
		return h.Fragment()
	}
	return h.BindAttr("readonly", func(t *rx.Track) string {
		if ro(t) {
			return "readonly"
		}
		return ""
	})
}

// clearButton is the translated clear button shown while a field has a value.
func clearButton(ctx context.Context, id string, has rx.Getter[bool], clear func()) h.Node {
	return h.If(has, func(context.Context) h.Node {
		return h.Button(cClear, h.Type("button"), Msg("kit.clear").Attr(ctx, "aria-label"), h.Click(clear), h.Aria("controls", id), h.T("\u00d7"))
	})
}
