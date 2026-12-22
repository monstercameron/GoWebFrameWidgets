package kit

import (
	"context"
	"slices"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/internal/feedback"
)

// CheckboxGroupOpts parameterises CheckboxGroup.
type CheckboxGroupOpts struct {
	Common
	Legend    Text
	Values    *rx.Signal[[]string] // the checked option values, in the order checked; make it with kit.NewList
	Name      string               // submitted form name; defaults to the group's ID
	Options   []Option
	OptionsFn rx.Getter[[]Option] // replaces Options, preserving values while choices are filtered out
	Layout    RadioLayout         // RadioStack, RadioInline (which shows no Description) or RadioCards
	SelectAll bool                // fills to Max in display order, then clears down to Min, preserving disabled choices
	Required  bool                // marks the group; Invalid says whether it is met
	Min       int
	Max       int  // zero means unbounded
	CountHint Text // optional hint shown with a bounded selection
	Invalid   rx.Getter[bool]
	Error     Text
	OnChange  func([]string)
}

// CheckboxGroup renders a fieldset of native checkboxes that share one list of
// values, so a form keeps "which of these" in a single signal. The browser
// supplies the keyboard and screen reader behaviour of each box. To reset,
// prevent the form’s default reset and set Values to the initial list in h.OnReset.
func CheckboxGroup(ctx context.Context, o CheckboxGroupOpts) h.Node {
	if ds.Dev {
		warn("CheckboxGroup", o.Common, o.Legend, o.problems())
	}
	o.Values = listSignal(o.Values)
	id := o.ElementID(ctx, "cg")
	name := o.Name
	if name == "" {
		name = id
	}
	options := func(*rx.Track) []Option { return o.Options }
	if o.OptionsFn != nil {
		live := rx.NewMemoEqual(ctx, nil, o.OptionsFn)
		o.OptionsFn = live.Get
		options = live.Get
		if ds.Dev {
			rx.WatchSync(ctx, func(t *rx.Track) {
				warn("CheckboxGroup", o.Common, o.Legend, unseenDescriptions(o.Layout, live.Get(t)))
			})
		}
	}
	set := func(next []string) {
		cur := o.Values.Peek()
		if (len(next) < o.Min && len(next) < len(cur)) || (o.Max > 0 && len(next) > o.Max && len(next) > len(cur)) || slices.Equal(cur, next) {
			return
		}
		o.Values.Set(next)
		emit(o.OnChange, slices.Clone(next))
	}
	list := choiceGroupLayout(o.Layout, 0)
	if o.SelectAll {
		all := rx.New(false)
		chosen := func(t *rx.Track) (n, total int) {
			values := o.Values.Get(t)
			for _, op := range options(t) {
				if !op.Disabled {
					total++
					if slices.Contains(values, op.Value) {
						n++
					}
				}
			}
			return
		}
		rx.WatchSync(ctx, func(t *rx.Track) { n, total := chosen(t); all.Set(total > 0 && n == total) })
		mixed := func(t *rx.Track) bool { n, total := chosen(t); return n > 0 && n < total }
		list = append(list, Checkbox(ctx, CheckboxOpts{Common: Common{ID: id + "-all", Size: o.Size, SizeFn: o.SizeFn, Disabled: o.Disabled, Mode: o.Mode},
			Label: Msg("kit.selectall"), Checked: all, Mixed: mixed, OnChange: func(on bool) {
				next := slices.Clone(o.Values.Peek())
				if o.Max > 0 && len(next) >= o.Max {
					on = false
				}
				for _, op := range options(rx.Untracked()) {
					if op.Disabled {
						continue
					}
					if on && o.Max > 0 && len(next) >= o.Max || !on && len(next) <= o.Min {
						break
					}
					next = with(next, op.Value, on)
				}
				set(next)
				n, total := chosen(rx.Untracked())
				all.Set(total > 0 && n == total)
			}}))
	}
	list = append(list, groupRows(ctx, id, o.Options, o.OptionsFn, func(ctx context.Context, oid string, opt Option, disabled rx.Getter[bool]) h.Node {
		checked := func(t *rx.Track) bool { return slices.Contains(o.Values.Get(t), opt.Value) }
		limited := func(t *rx.Track) bool {
			return disabled(t) || o.Max > 0 && !checked(t) && len(o.Values.Get(t)) >= o.Max
		}
		in := []h.Item{cRadioIn.Sheet(), h.ID(oid), h.Type("checkbox"), h.Name(name), h.Value(opt.Value), o.SizeAttr(),
			h.BindCheckedFn(checked, func(on bool) {
				if !disabled(rx.Untracked()) {
					set(with(o.Values.Peek(), opt.Value, on))
				}
			}),
			h.On("click", func(e h.Event) {
				if checked(rx.Untracked()) && len(o.Values.Peek()) <= o.Min {
					e.PreventDefault()
				}
			})}
		if o.OptionsFn == nil && len(o.Options) <= 12 {
			in = append(in, feedback.Change(o.Common, checked, "scale"))
		}
		if o.Invalid != nil {
			in = append(in, h.BindAttr("aria-invalid", boolStr(o.Invalid)))
		}
		return groupLabel(ctx, o.Common, o.Layout, oid, opt, checked, limited, in)
	}))
	fs := []h.Item{cFieldset.Sheet(), h.ID(id), legendNode(ctx, o.Legend, o.Required)}
	if !o.AriaLabel.Zero() {
		fs = append(fs, o.AriaLabel.Attr(ctx, "aria-label"))
	}
	fs = append(fs, describedBy(id, o.Common, o.Invalid != nil && !o.Error.Zero()))
	fs = append(fs, o.disabledItems()...)
	fs = append(fs, o.Attrs...)
	fs = append(fs, descNode(ctx, id, o.Common), h.Div(list...))
	if o.CountHint.Zero() && o.Max > 0 {
		format := localNumber(ctx)
		o.CountHint = Fn(filled(ctx, "kit.count", []string{"count", "max"}, func(t *rx.Track) []string {
			return []string{format(t, float64(len(o.Values.Get(t)))), format(t, float64(o.Max))}
		}))
	}
	if !o.CountHint.Zero() {
		fs = append(fs, h.Span(cHint.Sheet(), h.Aria("live", "polite"), o.CountHint.Node(ctx)))
	}
	fs = append(fs, errorRegion(ctx, id, o.Invalid, o.Error, o.Common))
	fs = append(fs, o.MotionItems()...)
	return o.Themed(h.Fieldset(fs...), true)
}
