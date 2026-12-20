package kit

import (
	"context"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
)

// ---- Segmented button group -----------------------------------------------

// Option is one choice in a radio group, select or segmented control.
type Option struct {
	Value       string
	Label       Text
	Description Text
	Disabled    bool
	Group       Text // optional heading; consecutive options with the same group share an optgroup (select only)
	// Attrs are extra attributes of the option's own element (its button, or its
	// <option> in a select), such as a test id or a data attribute.
	Attrs []h.Item
}

// SegmentedOpts parameterises Segmented.
type SegmentedOpts struct {
	Common
	Label    Text // accessible name of the group
	Value    *rx.Signal[string]
	Options  []Option
	OnChange func(string)
	Wrap     bool // flow onto more rows as separate chips instead of scrolling
}

// Segmented renders toggle buttons where exactly one is pressed: a connected
// strip, or chips when Wrap is set.
func Segmented(ctx context.Context, o SegmentedOpts) h.Node {
	if ds.Dev {
		warn("Segmented", o.Common, o.Label, o.problems())
	}
	if o.Value == nil {
		o.Value = rx.New("")
	}
	group, button := cGroup.Sheet(), cGroupBtn.Sheet()
	if o.Wrap {
		group, button = cChips.Sheet(), cChipBtn.Sheet()
	}
	items := []h.Item{group, h.Role("group")}
	name := o.AriaLabel
	if name.Zero() {
		name = o.Label
	}
	if !name.Zero() {
		items = append(items, name.Attr(ctx, "aria-label"))
	}
	if o.ID != "" {
		items = append(items, h.ID(o.ID))
	}
	for _, opt := range o.Options {
		opt := opt
		b := []h.Item{button, h.Type("button"), o.SizeAttr(),
			h.Click(func() {
				o.Value.Set(opt.Value)
				if o.OnChange != nil {
					o.OnChange(opt.Value)
				}
			}),
			h.BindAttr("aria-pressed", func(t *rx.Track) string { return cbState(o.Value.Get(t) == opt.Value) }),
			h.Span(cText.Sheet(), opt.Label.Node(ctx))}
		b = append(b, o.disabledItems()...)
		b = append(b, opt.Attrs...)
		if opt.Disabled {
			b = append(b, h.Disabled(true))
		}
		items = append(items, h.Button(b...))
	}
	return o.Themed(h.Div(append(items, o.Attrs...)...), false)
}
