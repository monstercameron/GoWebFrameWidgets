package kit

import (
	"context"
	"slices"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
)

// CheckboxGroupOpts parameterises CheckboxGroup.
type CheckboxGroupOpts struct {
	Common
	Legend    Text
	Values    *rx.Signal[[]string] // the checked option values, in the order checked; make it with kit.NewList
	Options   []Option
	Layout    RadioLayout // RadioStack, RadioInline or RadioCards
	SelectAll bool        // adds a "Select all" checkbox that shows the mixed state
	Required  bool        // marks the group; Invalid says whether it is met
	Invalid   rx.Getter[bool]
	Error     Text
	OnChange  func([]string)
}

// CheckboxGroup renders a fieldset of native checkboxes that share one list of
// values, so a form keeps "which of these" in a single signal. The browser
// supplies the keyboard and screen reader behaviour of each box.
func CheckboxGroup(ctx context.Context, o CheckboxGroupOpts) h.Node {
	if ds.Dev {
		warn("CheckboxGroup", o.Common, o.Legend, o.problems())
	}
	o.Values = listSignal(o.Values)
	id := o.ElementID(ctx, "cg")
	set := func(next []string) {
		o.Values.Set(next)
		emit(o.OnChange, next)
	}
	list := []h.Item{cOptions.Sheet()}
	if o.Layout == RadioInline {
		list = []h.Item{cInline.Sheet()}
	}
	enabled := func() []Option {
		out := make([]Option, 0, len(o.Options))
		for _, op := range o.Options {
			if !op.Disabled {
				out = append(out, op)
			}
		}
		return out
	}
	if o.SelectAll {
		all := rx.New(false)
		chosen := func(t *rx.Track) (n, total int) {
			cur := o.Values.Get(t)
			for _, op := range enabled() {
				total++
				if slices.Contains(cur, op.Value) {
					n++
				}
			}
			return
		}
		rx.WatchSync(ctx, func(t *rx.Track) {
			n, total := chosen(t)
			all.Set(total > 0 && n == total)
		})
		mixed := func(t *rx.Track) bool {
			n, total := chosen(t)
			return n > 0 && n < total
		}
		list = append(list, Checkbox(ctx, CheckboxOpts{Common: Common{ID: id + "-all", Size: o.Size, SizeFn: o.SizeFn, Disabled: o.Disabled, Mode: o.Mode},
			Label: Msg("kit.selectall"), Checked: all, Mixed: mixed, OnChange: func(on bool) {
				next := slices.Clone(o.Values.Peek())
				for _, op := range enabled() {
					next = with(next, op.Value, on)
				}
				set(next)
			}}))
	}
	for i, opt := range o.Options {
		opt := opt
		oid := id + "-" + strconv.Itoa(i)
		checked := func(t *rx.Track) bool { return slices.Contains(o.Values.Get(t), opt.Value) }
		in := []h.Item{cRadioIn.Sheet(), h.ID(oid), h.Type("checkbox"), h.Name(id), h.Value(opt.Value), o.SizeAttr(),
			h.BindCheckedFn(checked, func(on bool) { set(with(o.Values.Peek(), opt.Value, on)) })}
		if opt.Disabled {
			in = append(in, h.Disabled(true))
		}
		if o.Invalid != nil {
			in = append(in, h.BindAttr("aria-invalid", boolStr(o.Invalid)))
		}
		if o.Layout == RadioCards {
			var desc h.Node = h.Fragment()
			if !opt.Description.Zero() {
				in = append(in, h.Aria("describedby", oid+"-desc"))
				desc = h.Span(cHint.Sheet(), h.ID(oid+"-desc"), opt.Description.Node(ctx))
			}
			list = append(list, h.Label(cCardRadio.Sheet(), o.SizeAttr(), h.Data("disabled", cbState(opt.Disabled)), h.BindAttr("data-checked", func(t *rx.Track) string { return cbState(checked(t)) }),
				h.Input(in...), h.Div(ds.ColTight, cText.Sheet(), h.Strong(ds.Strong, opt.Label.Node(ctx)), desc)))
			continue
		}
		list = append(list, h.Label(cRadioRow.Sheet(), o.SizeAttr(), h.Input(in...), h.Span(cText.Sheet(), opt.Label.Node(ctx))))
	}
	fs := []h.Item{cFieldset.Sheet(), h.ID(id), legendNode(ctx, o.Legend, o.Required)}
	if !o.AriaLabel.Zero() {
		fs = append(fs, o.AriaLabel.Attr(ctx, "aria-label"))
	}
	fs = append(fs, describedBy(id, o.Common, o.Invalid != nil && !o.Error.Zero()))
	fs = append(fs, o.disabledItems()...)
	fs = append(fs, o.Attrs...)
	fs = append(fs, descNode(ctx, id, o.Common), h.Div(list...), errorRegion(ctx, id, o.Invalid, o.Error))
	return o.Themed(h.Fieldset(fs...), true)
}
