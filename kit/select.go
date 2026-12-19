package kit

import (
	"context"

	"github.com/monstercameron/GoWebFrameWerks/a11y"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"gowebframewidgets/ds"
)

// ---- Select (native or searchable) ----------------------------------------

// SelectOpts parameterises Select.
type SelectOpts struct {
	Common
	Label       Text
	Value       *rx.Signal[string]
	Options     []Option
	Placeholder Text
	Required    bool
	Searchable  bool // true renders an a11y.Combobox with type-ahead filtering
	Invalid     rx.Getter[bool]
	Error       Text
	OnChange    func(string)
}

// Select renders a native select, or a searchable combobox when Searchable.
func Select(ctx context.Context, o SelectOpts) h.Node {
	id := o.id("sel", o.Label)
	label := []h.Item{cLabel, h.Attr("for", id), o.Label.Node(ctx)}
	if o.Required {
		label = append(label, h.Span(cReq, h.Aria("hidden", "true"), h.T(" *")), h.Span(ds.SrOnly, Msg("kit.required").Node(ctx)))
	}
	common := []h.Item{h.ID(id), o.sizeItem()}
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
		opts := make([]a11y.ComboboxOption, len(o.Options))
		for i, op := range o.Options {
			opts[i] = a11y.ComboboxOption{Value: op.Value, Label: op.Label.Resolve(ctx), Disabled: op.Disabled}
		}
		cb := a11y.NewCombobox(ctx, a11y.ComboboxOptions{Options: opts, InitialValue: o.Value.Peek(), OnSelect: func(opt a11y.ComboboxOption) {
			o.Value.Set(opt.Value)
			if o.OnChange != nil {
				o.OnChange(opt.Value)
			}
		}})
		in := append([]h.Item{cInput, h.Type("text"), cb.Input()}, common...)
		if !o.Placeholder.Zero() {
			in = append(in, o.Placeholder.Attr(ctx, "placeholder"))
		}
		control = h.Div(cWrapRel, h.Input(in...), cb.Panel(func(idx int, opt a11y.ComboboxOption) h.Node {
			item := []h.Item{cOption, cb.Option(idx), h.T(opt.Label)}
			if opt.Disabled {
				item = append(item, h.Aria("disabled", "true"))
			}
			return h.Li(item...)
		}, cMenuPanel))
	} else {
		sel := append([]h.Item{cInput, cSelect, h.BindSelect(o.Value)}, common...)
		if o.OnChange != nil {
			sel = append(sel, h.OnChange(func(e h.Event) { o.OnChange(e.Value()) }))
		}
		if !o.Placeholder.Zero() {
			sel = append(sel, h.Option(h.Value(""), h.Disabled(true), o.Placeholder.Node(ctx)))
		}
		var group []h.Item
		var heading Text
		open := false
		flush := func() {
			if open {
				sel = append(sel, h.Elem("optgroup", append([]h.Item{heading.Attr(ctx, "label")}, group...)...))
				group, open = nil, false
			}
		}
		for _, op := range o.Options {
			opt := []h.Item{h.Value(op.Value), op.Label.Node(ctx)}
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
	return o.themed(h.Div(cField, h.Label(label...), control, descNode(ctx, id, o.Common), errorRegion(ctx, id, o.Invalid, o.Error)), true)
}
