package kit

import (
	"context"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/internal/feedback"
)

// ---- Radio group ------------------------------------------------------------

// RadioLayout arranges a radio group's options.
type RadioLayout int

const (
	RadioStack  RadioLayout = iota // one option under the other, each Description below its label
	RadioInline                    // options side by side, with no room for a Description
	RadioCards                     // each option in a frame, with its Description below the label
)

// RadioGroupOpts parameterises RadioGroup.
type RadioGroupOpts struct {
	Common
	Legend      Text
	Name        string
	Value       *rx.Signal[string]
	Options     []Option
	OptionsFn   rx.Getter[[]Option] // replaces Options and clears a removed selection without emitting OnChange
	Layout      RadioLayout
	CardColumns int // one to six tracks on wide screens, zero keeps the stacked layout
	Required    bool
	Invalid     rx.Getter[bool]
	Error       Text
	OnChange    func(string)
}

// RadioGroup renders a fieldset of native radios; arrow keys move the choice.
// The fieldset has the role radiogroup, which carries the required and invalid
// states; a plain fieldset is a group and a single radio supports neither.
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
	list := choiceGroupLayout(o.Layout, o.CardColumns)
	if o.OptionsFn != nil {
		live := rx.NewMemoEqual(ctx, nil, o.OptionsFn)
		o.OptionsFn = live.Get
		rx.WatchSync(ctx, func(t *rx.Track) {
			options := live.Get(t)
			if v := o.Value.Peek(); v != "" && !hasValue(options, v) {
				o.Value.Set("")
			}
		})
	}
	if ds.Dev {
		options := o.OptionsFn
		if options == nil {
			options = rx.Const(o.Options)
		}
		watchDescriptions(ctx, "RadioGroup", o.Common, o.Legend, o.Layout, options)
	}
	list = append(list, groupRows(ctx, id, o.Options, o.OptionsFn, func(ctx context.Context, oid string, opt Option, disabled rx.Getter[bool]) h.Node {
		checked := func(t *rx.Track) bool { return o.Value.Get(t) == opt.Value }
		in := []h.Item{cRadioIn.Sheet(), h.ID(oid), h.Type("radio"), h.Name(name), h.Value(opt.Value), o.SizeAttr(), h.CheckedIf(checked),
			h.OnChange(func(h.Event) {
				if !disabled(rx.Untracked()) {
					set(opt.Value)
				}
			})}
		if o.OptionsFn == nil && len(o.Options) <= 12 {
			in = append(in, feedback.Enter(o.Common, checked, "scale"))
		}
		if o.Required {
			in = append(in, h.Required(true))
		}
		return groupLabel(ctx, o.Common, o.Layout, oid, opt, checked, disabled, in)
	}))
	fs := []h.Item{cFieldset.Sheet(), h.ID(id), h.Role("radiogroup"), legendNode(ctx, id, o.Legend, o.Required)}
	if o.Required {
		fs = append(fs, h.Aria("required", "true"))
	}
	if !o.AriaLabel.Zero() {
		fs = append(fs, o.AriaLabel.Attr(ctx, "aria-label"))
	}
	fs = append(fs, describedBy(id, o.Common, o.Invalid != nil && !o.Error.Zero()))
	if o.Invalid != nil {
		fs = append(fs, h.BindAttr("aria-invalid", boolStr(o.Invalid)))
	}
	fs = append(fs, o.disabledItems()...)
	fs = append(fs, o.Attrs...)
	fs = append(fs, descNode(ctx, id, o.Common), h.Div(list...), errorRegion(ctx, id, o.Invalid, o.Error, o.Common))
	fs = append(fs, o.MotionItems()...)
	return o.Themed(h.Fieldset(fs...), true)
}
