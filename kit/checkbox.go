package kit

import (
	"context"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
)

// ---- Checkbox ---------------------------------------------------------------

// CheckboxOpts parameterises Checkbox.
type CheckboxOpts struct {
	Common
	Label         Text
	Checked       *rx.Signal[bool]
	Name          string          // form field name; empty omits the native form value
	Value         string          // submitted when checked; empty defaults to "on"
	Form          string          // optional owning form id, including when rendered elsewhere
	LabelPos      CheckLabelPos   // CheckLabelStart (default) or CheckLabelEnd
	OnMixedChange func()          // called once when activation clears a mixed state
	Mixed         rx.Getter[bool] // non-nil enables the mixed (indeterminate) state
	Required      bool
	Invalid       rx.Getter[bool]
	Error         Text
	OnChange      func(bool)
}

// CheckLabelPos places the visible label relative to the checkbox mark.
type CheckLabelPos uint8

const (
	CheckLabelStart CheckLabelPos = iota
	CheckLabelEnd
)

func checkGlyph(state func(t *rx.Track) string) func(t *rx.Track) string {
	return func(t *rx.Track) string {
		switch state(t) {
		case "true":
			return "\u2713"
		case "mixed":
			return "\u2212"
		}
		return ""
	}
}

// Checkbox renders a role="checkbox" control that supports a mixed state.
func Checkbox(ctx context.Context, o CheckboxOpts) h.Node {
	if ds.Dev {
		warn("Checkbox", o.Common, o.Label, o.problems())
	}
	if o.Checked == nil {
		o.Checked = rx.New(false)
	}
	id := o.ElementID(ctx, "cb")
	state := func(t *rx.Track) string {
		if orFalse(o.Mixed, t) {
			return "mixed"
		}
		return cbState(o.Checked.Get(t))
	}
	toggle := func() {
		wasMixed := o.Mixed != nil && o.Mixed(rx.Untracked())
		next := !o.Checked.Peek()
		if wasMixed {
			next = true
		}
		o.Checked.Set(next)
		if wasMixed && o.OnMixedChange != nil {
			o.OnMixedChange()
		}
		if o.OnChange != nil {
			o.OnChange(next)
		}
	}
	boxItems := []h.Item{cCheckBox.Sheet(), h.Aria("hidden", "true"), h.BindAttr("data-state", state), h.Span(cMark.Sheet(), h.Text(checkGlyph(state)))}
	if o.Invalid != nil {
		boxItems = append(boxItems, h.BindAttr("data-invalid", boolStr(o.Invalid)))
	}
	mark := h.Span(boxItems...)
	label := h.Span(cText.Sheet(), o.Label.Node(ctx))
	contents := []h.Item{mark, label}
	if o.LabelPos == CheckLabelEnd {
		contents = []h.Item{label, mark}
	}
	btn := []h.Item{cCheckRow.Sheet(), h.ID(id), h.Type("button"), h.Role("checkbox"), o.SizeAttr(), h.BindAttr("aria-checked", state), h.Click(toggle)}
	btn = append(btn, contents...)
	if !o.AriaLabel.Zero() {
		btn = append(btn, o.AriaLabel.Attr(ctx, "aria-label"))
	}
	if o.Required {
		btn = append(btn, h.Aria("required", "true"), h.Span(cReq.Sheet(), h.Aria("hidden", "true"), h.T("*")), h.Span(ds.SrOnly, Msg("kit.required").Node(ctx)))
	}
	if o.Invalid != nil {
		btn = append(btn, h.BindAttr("aria-invalid", boolStr(o.Invalid)))
	}
	btn = append(btn, describedBy(id, o.Common, o.Invalid != nil && !o.Error.Zero()))
	btn = append(btn, o.disabledItems()...)
	btn = append(btn, o.Attrs...)
	field := h.Button(btn...)
	if o.Name != "" {
		value := o.Value
		if value == "" {
			value = "on"
		}
		in := []h.Item{h.Type("checkbox"), h.Name(o.Name), h.Value(value), h.BindCheckedFn(func(t *rx.Track) bool { return o.Checked.Get(t) && !orFalse(o.Mixed, t) }, o.Checked.Set), h.Aria("hidden", "true"), h.Attr("tabindex", "-1"), h.Required(o.Required)}
		if o.Form != "" {
			in = append(in, h.Attr("form", o.Form))
		}
		in = append(in, o.disabledItems()...)
		field = h.Fragment(field, h.Input(in...))
	}
	return o.Themed(h.Div(cField.Sheet(), field, descNode(ctx, id, o.Common), errorRegion(ctx, id, o.Invalid, o.Error)), false)
}
