package kit

import (
	"context"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/internal/feedback"
)

// ---- Segmented button group -----------------------------------------------

// Option is one choice in a radio group, select or segmented control.
type Option struct {
	Value       string
	Label       Text
	Description Text                         // shown below the label by RadioGroup and CheckboxGroup, except RadioInline; aria-description in Segmented
	Leading     func(context.Context) h.Node // optional structured content before the label
	Disabled    bool
	Group       Text // optional heading; consecutive options with the same group share an optgroup (select only)
	// Attrs are extra attributes of the option's own element (its button, or its
	// <option> in a select), such as a test id or a data attribute.
	Attrs []h.Item
}

// SegmentedOpts parameterises Segmented.
type SegmentedOpts struct {
	Common
	Label       Text // accessible name of the group
	Value       *rx.Signal[string]
	Options     []Option
	OptionsFn   rx.Getter[[]Option]
	OnChange    func(string)
	Wrap        bool // flow onto more rows as separate chips instead of scrolling
	Joined      bool // with Wrap: stay one strip on every row instead of separate chips; EqualWidth has no effect
	Orientation Orientation
	EqualWidth  bool
	RightToLeft bool // reverse horizontal arrow navigation for an RTL group
	focused     *rx.Signal[string]
}

// Segmented renders toggle buttons where exactly one is pressed: a connected
// strip that scrolls when it is too wide, chips that flow onto more rows when Wrap
// is set, or a strip that does when Joined is set too.
func Segmented(ctx context.Context, o SegmentedOpts) h.Node {
	if o.focused == nil {
		o.focused = rx.New("")
	}
	if o.OptionsFn != nil {
		options := rx.NewMemoEqual(ctx, nil, o.OptionsFn)
		version := rx.New(0)
		rx.WatchSync(ctx, func(t *rx.Track) {
			options.Get(t)
			version.Set(version.Peek() + 1)
		})
		return h.ForSlice(func(t *rx.Track) []int { return []int{version.Get(t)} }, func(i int) int { return i }, func(a, b int) bool { return a == b },
			func(ctx context.Context, _ rx.Read[int], _ rx.Read[int]) h.Node {
				copy := o
				copy.Options = options.Peek()
				copy.OptionsFn = nil
				return Segmented(ctx, copy)
			})
	}
	if ds.Dev {
		warn("Segmented", o.Common, o.Label, o.problems())
	}
	if o.Value == nil {
		o.Value = rx.New("")
	}
	focused := o.focused
	if focused == nil {
		focused = rx.New("")
	}
	active := focusedOption(o.Options, focused.Peek())
	if active < 0 {
		active = selectedOption(o.Options, o.Value.Peek())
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
	if !o.Wrap {
		items = append(items, h.Data("seg-group", "true"))
	}
	if o.RightToLeft {
		items = append(items, h.Attr("dir", "rtl"))
	}
	if layout := segmentedToggleLayout(o.Orientation, o.Wrap, o.EqualWidth && !(o.Wrap && o.Joined)); layout != nil {
		items = append(items, layout)
	}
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
	for i, opt := range o.Options {
		opt := opt
		b := []h.Item{button, h.Type("button"), o.SizeAttr(),
			h.Click(func() {
				if opt.Disabled || o.Value.Peek() == opt.Value {
					return
				}
				o.Value.Set(opt.Value)
				focus.Set(i)
				focused.Set(opt.Value)
				if o.OnChange != nil {
					o.OnChange(opt.Value)
				}
			}),
			h.BindAttr("aria-pressed", func(t *rx.Track) string { return cbState(o.Value.Get(t) == opt.Value) }),
			optionContent(ctx, opt)}
		if len(o.Options) <= 12 {
			fx := "scale"
			if !o.Wrap {
				fx = "fade"
			}
			b = append(b, feedback.Enter(o.Common, func(t *rx.Track) bool { return o.Value.Get(t) == opt.Value }, fx))
		}
		if !opt.Description.Zero() {
			b = append(b, opt.Description.Attr(ctx, "aria-description"))
		}
		b = append(b, o.disabledItems()...)
		b = append(b, rovingItems(o.Options, o.Orientation, o.RightToLeft, refs, focus, focused, i)...)
		b = append(b, opt.Attrs...)
		if opt.Disabled {
			b = append(b, h.Disabled(true))
		}
		items = append(items, h.Button(b...))
	}
	items = append(items, o.Attrs...)
	items = append(items, o.MotionItems()...)
	return o.Themed(h.Div(items...), false)
}
