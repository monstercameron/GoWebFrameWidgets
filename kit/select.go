package kit

import (
	"context"

	"github.com/monstercameron/GoWebFrameWerks/a11y"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
)

// ---- Select (native or searchable) ----------------------------------------

// SelectOpts parameterises Select.
type SelectOpts struct {
	Common
	Label   Text
	Value   *rx.Signal[string]
	Options []Option
	// OptionsFn is the list when it changes while the select is on screen, such
	// as the items still available. It is read reactively, takes the place of
	// Options, and does not group or search.
	OptionsFn   rx.Getter[[]Option]
	Placeholder Text
	Required    bool
	Searchable  bool // true renders an a11y.Combobox with type-ahead filtering
	Clearable   bool // offer a button to reset the selection to the empty value
	Invalid     rx.Getter[bool]
	Error       Text
	OnChange    func(string)
}

// Select renders a native select, or a searchable combobox when Searchable.
func Select(ctx context.Context, o SelectOpts) h.Node {
	if ds.Dev {
		warn("Select", o.Common, o.Label, o.problems())
	}
	if o.Value == nil {
		o.Value = rx.New("")
	}
	id := o.ElementID(ctx, "sel")
	label := []h.Item{cLabel.Sheet(), h.HtmlFor(id), o.Label.Node(ctx)}
	if o.Required {
		label = append(label, h.Span(cReq.Sheet(), h.Aria("hidden", "true"), h.T(" *")), h.Span(ds.SrOnly, Msg("kit.required").Node(ctx)))
	}
	common := []h.Item{h.ID(id), o.SizeAttr()}
	if !o.AriaLabel.Zero() {
		common = append(common, o.AriaLabel.Attr(ctx, "aria-label"))
	}
	if o.Required {
		common = append(common, h.Aria("required", "true"))
	}
	if o.Invalid != nil {
		common = append(common, h.BindAttr("aria-invalid", boolStr(o.Invalid)))
	}
	common = append(common, describedBy(id, o.Common, o.Invalid != nil && !o.Error.Zero()))
	common = append(common, o.disabledItems()...)
	common = append(common, o.Attrs...)

	var control h.Node
	if o.Searchable {
		control = rebuildOnLocale(ctx, func(ctx context.Context) h.Node { return o.combobox(ctx, common) })
	} else {
		sel := append([]h.Item{cInput.Sheet(), cSelect.Sheet(), h.BindSelect(o.Value)}, common...)
		if o.OnChange != nil {
			sel = append(sel, h.OnChange(func(e h.Event) { o.OnChange(e.Value()) }))
		}
		if !o.Placeholder.Zero() {
			sel = append(sel, h.Option(h.Value(""), h.Disabled(true), o.Placeholder.Node(ctx)))
		} else if o.Clearable && !hasValue(o.Options, "") {
			sel = append(sel, h.Option(h.Value(""), h.Disabled(true), h.T("")))
		}
		if o.OptionsFn != nil {
			sel = append(sel, h.ForSlice(o.OptionsFn, func(op Option) string { return op.Value },
				func(a, b Option) bool { return a.Value == b.Value && a.Disabled == b.Disabled && a.Label.same(b.Label) },
				func(ctx context.Context, row rx.Read[Option], _ rx.Read[int]) h.Node {
					op := row.Peek()
					opt := append([]h.Item{h.Value(op.Value), op.Label.Node(ctx)}, op.Attrs...)
					if op.Disabled {
						opt = append(opt, h.Disabled(true))
					}
					return h.Option(opt...)
				}))
		}
		var group []h.Item
		var heading Text
		open := false
		flush := func() {
			if open {
				sel = append(sel, h.OptGroup(append([]h.Item{heading.Attr(ctx, "label")}, group...)...))
				group, open = nil, false
			}
		}
		for _, op := range o.Options {
			opt := append([]h.Item{h.Value(op.Value), op.Label.Node(ctx)}, op.Attrs...)
			if op.Disabled {
				opt = append(opt, h.Disabled(true))
			}
			node := h.Option(opt...)
			if op.Group.Zero() {
				flush()
				sel = append(sel, node)
				continue
			}
			if !open || !op.Group.same(heading) {
				flush()
				heading, open = op.Group, true
			}
			group = append(group, node)
		}
		flush()
		control = h.Select(sel...)
	}
	if o.Clearable {
		disabled := func(t *rx.Track) bool { return o.IsDisabled(t) || o.Value.Get(t) == "" }
		clear := Button(ctx, ButtonOpts{
			Common: Common{ID: id + "-clear", Size: o.Size, SizeFn: o.SizeFn, Disabled: disabled},
			Label:  Msg("kit.clear"), Icon: "\u00d7", IconOnly: true, Variant: Ghost,
			OnClick: func() {
				o.Value.Set("")
				emit(o.OnChange, "")
			},
		})
		control = h.Div(fieldRow.Sheet(), h.Div(fieldInput.Sheet(), control), clear)
	}
	return o.Themed(h.Div(cField.Sheet(), h.Label(label...), control, descNode(ctx, id, o.Common), errorRegion(ctx, id, o.Invalid, o.Error)), true)
}

// combobox is the searchable form of Select in the current locale.
func (o SelectOpts) combobox(ctx context.Context, common []h.Item) h.Node {
	opts := newComboOptions(ctx, o.Options)
	shown := func(value string) string {
		if i := indexOf(opts, value); i >= 0 {
			return opts[i].Label
		}
		return ""
	}
	selected := o.Value.Peek()
	cb := a11y.NewCombobox(ctx, a11y.ComboboxOptions{Options: opts, InitialValue: selected, InitialQuery: shown(selected), OnSelect: func(opt a11y.ComboboxOption) {
		o.Value.Set(opt.Value)
		if o.OnChange != nil {
			o.OnChange(opt.Value)
		}
	}})
	syncSelection(ctx, cb, o.Value, shown, o.Disabled)
	list := &comboList{cb: cb, noResults: Msg("kit.nomatches")}
	// Leaving the field closes the popup and puts the chosen label back.
	leave := func(h.Event) {
		cb.Close()
		cb.ActiveIndexSignal().Set(-1)
		cb.QuerySignal().Set(shown(o.Value.Peek()))
	}
	in := append([]h.Item{cInput.Sheet(), h.Type("text"), cb.Input(), h.Ref(&list.field), h.OnBlur(leave)}, common...)
	if !o.Placeholder.Zero() {
		in = append(in, o.Placeholder.Attr(ctx, "placeholder"))
	}
	return h.Div(cWrapRel.Sheet(), h.Input(in...), list.panel(ctx, opts))
}
