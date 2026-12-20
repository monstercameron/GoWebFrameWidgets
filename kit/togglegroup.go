package kit

import (
	"context"
	"slices"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
)

// ToggleGroupOpts parameterises ToggleGroup.
type ToggleGroupOpts struct {
	Common
	Label    Text // accessible name of the group
	Values   *rx.Signal[[]string]
	Options  []Option
	Multiple bool // any number may be pressed; otherwise at most one, and pressing it again releases it
	Wrap     bool // flow onto more rows as separate chips instead of scrolling
	OnChange func([]string)
}

// ToggleGroup renders a row of toggle buttons (aria-pressed). Unlike Segmented,
// where one option is always chosen, a ToggleGroup may have none pressed, and
// with Multiple any number, such as bold, italic and underline.
func ToggleGroup(ctx context.Context, o ToggleGroupOpts) h.Node {
	if ds.Dev {
		warn("ToggleGroup", o.Common, o.Label, o.problems())
	}
	o.Values = listSignal(o.Values)
	group, button := cGroup.Sheet(), cGroupBtn.Sheet()
	if o.Wrap {
		group, button = cChips.Sheet(), cChipBtn.Sheet()
	}
	items := []h.Item{group, h.Role("group")}
	if name := nameOf(o.AriaLabel, o.Label); !name.Zero() {
		items = append(items, name.Attr(ctx, "aria-label"))
	}
	if o.ID != "" {
		items = append(items, h.ID(o.ID))
	}
	for _, opt := range o.Options {
		opt := opt
		pressed := func(t *rx.Track) bool { return slices.Contains(o.Values.Get(t), opt.Value) }
		b := []h.Item{button, h.Type("button"), o.SizeAttr(),
			h.Click(func() {
				cur := o.Values.Peek()
				var next []string
				switch {
				case o.Multiple:
					next = with(cur, opt.Value, !slices.Contains(cur, opt.Value))
				case slices.Contains(cur, opt.Value):
					next = []string{}
				default:
					next = []string{opt.Value}
				}
				o.Values.Set(next)
				if o.OnChange != nil {
					o.OnChange(next)
				}
			}),
			h.BindAttr("aria-pressed", func(t *rx.Track) string { return cbState(pressed(t)) }),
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
