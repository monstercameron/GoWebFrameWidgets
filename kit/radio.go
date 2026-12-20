package kit

import (
	"context"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
)

// ---- Radio group ------------------------------------------------------------

// RadioLayout arranges a radio group's options.
type RadioLayout int

const (
	RadioStack RadioLayout = iota
	RadioInline
	RadioCards
)

// RadioGroupOpts parameterises RadioGroup.
type RadioGroupOpts struct {
	Common
	Legend   Text
	Name     string
	Value    *rx.Signal[string]
	Options  []Option
	Layout   RadioLayout
	Required bool
	OnChange func(string)
}

// RadioGroup renders a fieldset of native radios; arrow keys move the choice.
func RadioGroup(ctx context.Context, o RadioGroupOpts) h.Node {
	if ds.Dev {
		warn("RadioGroup", o.Common, o.Legend, o.problems())
	}
	if o.Value == nil {
		o.Value = rx.New("")
	}
	id := o.ElementID(ctx, "rg")
	name := o.Name
	if name == "" {
		name = id
	}
	set := func(v string) {
		o.Value.Set(v)
		if o.OnChange != nil {
			o.OnChange(v)
		}
	}
	list := []h.Item{cOptions.Sheet()}
	if o.Layout == RadioInline {
		list = []h.Item{cInline.Sheet()}
	}
	for i, opt := range o.Options {
		opt := opt
		oid := id + "-" + strconv.Itoa(i)
		in := []h.Item{cRadioIn.Sheet(), h.ID(oid), h.Type("radio"), h.Name(name), h.Value(opt.Value), o.SizeAttr(),
			h.CheckedIf(func(t *rx.Track) bool { return o.Value.Get(t) == opt.Value }),
			h.OnChange(func(h.Event) { set(opt.Value) })}
		in = append(in, opt.Attrs...)
		if opt.Disabled {
			in = append(in, h.Disabled(true))
		}
		if o.Required {
			in = append(in, h.Required(true))
		}
		if o.Layout == RadioCards {
			var desc h.Node = h.Fragment()
			if !opt.Description.Zero() {
				in = append(in, h.Aria("describedby", oid+"-desc"))
				desc = h.Span(cHint.Sheet(), h.ID(oid+"-desc"), opt.Description.Node(ctx))
			}
			list = append(list, h.Label(cCardRadio.Sheet(), o.SizeAttr(), h.Data("disabled", cbState(opt.Disabled)), h.BindAttr("data-checked", func(t *rx.Track) string { return cbState(o.Value.Get(t) == opt.Value) }),
				h.Input(in...), h.Div(ds.ColTight, cText.Sheet(), h.Strong(ds.Strong, opt.Label.Node(ctx)), desc)))
			continue
		}
		list = append(list, h.Label(cRadioRow.Sheet(), o.SizeAttr(), h.Input(in...), h.Span(cText.Sheet(), opt.Label.Node(ctx))))
	}
	fs := []h.Item{cFieldset.Sheet(), h.ID(id), h.Legend(cLegend.Sheet(), o.Legend.Node(ctx))}
	if o.Required {
		fs = append(fs, h.Aria("required", "true"))
	}
	if !o.AriaLabel.Zero() {
		fs = append(fs, o.AriaLabel.Attr(ctx, "aria-label"))
	}
	fs = append(fs, describedBy(id, o.Common, false))
	fs = append(fs, o.disabledItems()...)
	fs = append(fs, o.Attrs...)
	fs = append(fs, descNode(ctx, id, o.Common), h.Div(list...))
	return o.Themed(h.Fieldset(fs...), true)
}
