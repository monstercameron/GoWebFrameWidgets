package kit

import (
	"context"
	"slices"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/internal/feedback"
)

// ToggleGroupOpts parameterises ToggleGroup.
type ToggleGroupOpts struct {
	Common
	Label         Text // accessible name of the group
	Values        *rx.Signal[[]string]
	Options       []Option
	Multiple      bool // any number may be pressed; otherwise at most one, and pressing it again releases it
	Wrap          bool // flow onto more rows as separate chips instead of scrolling
	Joined        bool // with Wrap: stay one strip on every row instead of separate chips; EqualWidth has no effect
	OnChange      func([]string)
	MinSelections int
	MaxSelections int
	RequireOne    bool
	Orientation   Orientation
	EqualWidth    bool
	RightToLeft   bool // reverse horizontal arrow navigation for an RTL group
	focused       *rx.Signal[string]
}

// ToggleGroup renders a row of toggle buttons (aria-pressed). Unlike Segmented,
// where one option is always chosen, a ToggleGroup may have none pressed, and
// with Multiple any number, such as bold, italic and underline.
func ToggleGroup(ctx context.Context, o ToggleGroupOpts) h.Node {
	if ds.Dev {
		warn("ToggleGroup", o.Common, o.Label, o.problems())
	}
	o.Values = listSignal(o.Values)
	limitStatus := rx.New("")
	focused := o.focused
	if focused == nil {
		focused = rx.New("")
	}
	active := focusedOption(o.Options, focused.Peek())
	if active < 0 {
		active = selectedOption(o.Options, firstValue(o.Values.Peek()))
	}
	if active < 0 {
		focused.Set("")
	} else if focused.Peek() != o.Options[active].Value {
		focused.Set(o.Options[active].Value)
	}
	focus := rx.New(active)
	refs := make([]*h.ElRef, len(o.Options))
	for i := range refs {
		refs[i] = &h.ElRef{}
	}
	group, button := segmentedSheets(o.Wrap, o.Joined)
	items := []h.Item{group, h.Role("group"), h.Data("orientation", orientationName(o.Orientation))}
	if o.RightToLeft {
		items = append(items, h.Attr("dir", "rtl"))
	}
	if layout := segmentedToggleLayout(o.Orientation, o.Wrap, o.EqualWidth && !(o.Wrap && o.Joined)); layout != nil {
		items = append(items, layout)
	}
	if name := nameOf(o.AriaLabel, o.Label); !name.Zero() {
		items = append(items, name.Attr(ctx, "aria-label"))
	}
	if o.ID != "" {
		items = append(items, h.ID(o.ID))
	}
	for i, opt := range o.Options {
		opt := opt
		pressed := func(t *rx.Track) bool { return slices.Contains(o.Values.Get(t), opt.Value) }
		b := []h.Item{button, h.Type("button"), o.SizeAttr(),
			h.Click(func() {
				cur := o.Values.Peek()
				var next []string
				switch {
				case o.Multiple:
					selected := slices.Contains(cur, opt.Value)
					if selected && (o.RequireOne || o.MinSelections > 0) && len(cur) <= maxInt(1, o.MinSelections) {
						limitStatus.Set(Msg("kit.selection.minimum").Resolve(ctx))
						return
					}
					if !selected && o.MaxSelections > 0 && len(cur) >= o.MaxSelections {
						limitStatus.Set(Msg("kit.selection.maximum").Resolve(ctx))
						return
					}
					next = with(cur, opt.Value, !selected)
				case slices.Contains(cur, opt.Value):
					if o.RequireOne || o.MinSelections > 0 {
						limitStatus.Set(Msg("kit.selection.minimum").Resolve(ctx))
						return
					}
					next = []string{}
				default:
					next = []string{opt.Value}
				}
				o.Values.Set(next)
				if o.OnChange != nil {
					o.OnChange(next)
				}
				focus.Set(i)
				focused.Set(opt.Value)
			}),
			h.BindAttr("aria-pressed", func(t *rx.Track) string { return cbState(pressed(t)) }),
			optionContent(ctx, opt)}
		if len(o.Options) <= 12 {
			b = append(b, feedback.Enter(o.Common, pressed, "scale"))
		}
		b = append(b, o.disabledItems()...)
		b = append(b, rovingItems(o.Options, o.Orientation, o.RightToLeft, refs, focus, focused, i)...)
		b = append(b, opt.Attrs...)
		if opt.Disabled {
			b = append(b, h.Disabled(true))
		}
		items = append(items, h.Button(b...))
	}
	items = append(items, h.Div(ds.SrOnly, h.Aria("live", "polite"), h.Text(limitStatus.Get)))
	items = append(items, o.Attrs...)
	items = append(items, o.MotionItems()...)
	return o.Themed(h.Div(items...), false)
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func firstValue(values []string) string {
	if len(values) == 0 {
		return ""
	}
	return values[0]
}
