package kit

import (
	"context"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/internal/feedback"
)

// ---- Switch -----------------------------------------------------------------

// SwitchOpts parameterises Switch.
type SwitchOpts struct {
	Common
	Label    Text
	LabelPos CheckLabelPos // CheckLabelEnd places the label before the track
	On       *rx.Signal[bool]
	Name     string          // form field name; empty omits the native form value
	Value    string          // submitted when on; empty defaults to "on"
	Form     string          // optional owning form id, including when rendered elsewhere
	Pending  rx.Getter[bool] // marks an in-flight update and prevents another toggle
	ReadOnly rx.Getter[bool] // shows the state without allowing changes
	Invalid  rx.Getter[bool]
	Error    Text
	OnText   Text // optional state text shown when on
	OffText  Text // optional state text shown when off
	OnChange func(bool)
}

// Switch renders an immediate on or off control (role="switch").
func Switch(ctx context.Context, o SwitchOpts) h.Node {
	if ds.Dev {
		warn("Switch", o.Common, o.Label, o.problems())
	}
	if o.On == nil {
		o.On = rx.New(false)
	}
	id := o.ElementID(ctx, "sw")
	st := func(t *rx.Track) string { return cbState(o.On.Get(t)) }
	locked := func(t *rx.Track) bool { return o.IsDisabled(t) || orFalse(o.Pending, t) || orFalse(o.ReadOnly, t) }
	items := []h.Item{cSwitch.Sheet(), h.ID(id), h.Type("button"), h.Role("switch"), o.SizeAttr(), h.BindAttr("aria-checked", st),
		h.BindAttr("aria-busy", boolStr(func(t *rx.Track) bool { return orFalse(o.Pending, t) })), h.BindAttr("aria-readonly", boolStr(func(t *rx.Track) bool { return orFalse(o.ReadOnly, t) })),
		h.Click(func() {
			if locked(rx.Untracked()) {
				return
			}
			next := !o.On.Peek()
			o.On.Set(next)
			if o.OnChange != nil {
				o.OnChange(next)
			}
		}),
		h.Span(cSwTrack.Sheet(), h.Aria("hidden", "true"), h.BindAttr("data-on", st), h.Span(cSwKnob.Sheet(), h.BindAttr("data-on", st), feedback.Change(o.Common, st, "scale"))),
		h.Span(cText.Sheet(), o.Label.Node(ctx))}
	if o.LabelPos == CheckLabelEnd {
		track, label := len(items)-2, len(items)-1
		items[track], items[label] = items[label], items[track]
	}
	if !o.OnText.Zero() || !o.OffText.Zero() {
		on, off := o.OnText.Getter(ctx), o.OffText.Getter(ctx)
		items = append(items, h.Span(cHint.Sheet(), h.Text(func(t *rx.Track) string {
			if o.On.Get(t) {
				return on(t)
			}
			return off(t)
		})))
	}
	if !o.AriaLabel.Zero() {
		items = append(items, o.AriaLabel.Attr(ctx, "aria-label"))
	}
	if o.Invalid != nil {
		items = append(items, h.BindAttr("aria-invalid", boolStr(o.Invalid)))
	}
	items = append(items, describedBy(id, o.Common, o.Invalid != nil && !o.Error.Zero()))
	items = append(items, o.disabledItems()...)
	items = append(items, o.Attrs...)
	field := h.Button(items...)
	if o.Name != "" {
		field = h.Fragment(field, toggleInput(o.Common, o.Name, o.Value, o.Form, o.On, nil, false))
	}
	return o.Themed(h.Div(append([]h.Item{cField.Sheet(), field, descNode(ctx, id, o.Common), errorRegion(ctx, id, o.Invalid, o.Error, o.Common)}, o.MotionItems()...)...), false)
}
