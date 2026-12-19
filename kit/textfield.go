package kit

import (
	"context"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
)

// ---- Text field -------------------------------------------------------------

// TextKind is a text field's input type.
type TextKind string

const (
	KindText     TextKind = "text"
	KindEmail    TextKind = "email"
	KindNumber   TextKind = "number"
	KindPassword TextKind = "password"
	KindSearch   TextKind = "search"
	KindTel      TextKind = "tel"
	KindURL      TextKind = "url"
)

// TextFieldOpts parameterises TextField.
type TextFieldOpts struct {
	Common
	Label        Text
	Value        *rx.Signal[string]
	Kind         TextKind
	Multiline    bool
	Rows         int  // Multiline only: visible lines before it scrolls or grows; 0 means the default height
	AutoGrow     bool // Multiline only: grows with its text instead of scrolling
	Placeholder  Text
	Required     bool
	ReadOnly     rx.Getter[bool]
	Clearable    bool // shows a localized clear button while the field has text
	MaxLength    int  // 0 means no limit; shows a live counter
	Autocomplete string
	Pattern      string   // regular expression the value must match
	MinLength    int      // 0 means none
	InputMode    string   // virtual keyboard hint: numeric, decimal, tel, email, url, search
	NoSpellcheck bool     // turn off spellchecking
	Suggestions  []Option // browser autocomplete list, rendered as a datalist
	Revealable   bool     // password only: translated show and hide button
	Invalid      rx.Getter[bool]
	Error        Text
	OnInput      func(string) // every edit, as the user types
	OnChange     func(string) // committed: Enter, leaving the field, or clearing it
}

// TextField renders a labelled input or textarea.
func TextField(ctx context.Context, o TextFieldOpts) h.Node {
	if ds.Dev {
		warn("TextField", o.Common, o.Label, o.problems())
	}
	if o.Value == nil {
		o.Value = rx.New("")
	}
	id := o.ElementID(ctx, "tf")
	kind := o.Kind
	if kind == "" {
		kind = KindText
	}
	label := []h.Item{cLabel.Sheet(), h.HtmlFor(id), o.Label.Node(ctx)}
	if o.Required {
		label = append(label, h.Span(cReq.Sheet(), h.Aria("hidden", "true"), h.T(" *")), h.Span(ds.SrOnly, Msg("kit.required").Node(ctx)))
	}
	in := []h.Item{cInput.Sheet(), h.ID(id), o.SizeAttr(), h.BindValue(o.Value)}
	shown := rx.New(false)
	reveal := o.Revealable && kind == KindPassword && !o.Multiline
	clearable := o.Clearable && !o.Multiline && !reveal
	switch {
	case reveal:
		in = append(in, h.Attr("data-trail", "reveal"))
	case clearable:
		in = append(in, h.Attr("data-trail", "clear"))
	}
	switch {
	case o.Multiline:
		in = append(in, cTextarea.Sheet())
		if o.Rows > 0 {
			in = append(in, h.Attr("rows", strconv.Itoa(o.Rows)))
		}
		if o.AutoGrow {
			in = append(in, h.Attr("data-grow", "true"))
		}
	case reveal:
		in = append(in, h.BindAttr("type", func(t *rx.Track) string {
			if shown.Get(t) {
				return "text"
			}
			return "password"
		}))
	default:
		in = append(in, h.Type(string(kind)))
	}
	if o.Pattern != "" {
		in = append(in, h.Attr("pattern", o.Pattern))
	}
	if o.MinLength > 0 {
		in = append(in, h.Attr("minlength", strconv.Itoa(o.MinLength)))
	}
	if o.InputMode != "" {
		in = append(in, h.Attr("inputmode", o.InputMode))
	}
	if o.NoSpellcheck {
		in = append(in, h.Attr("spellcheck", "false"))
	}
	listID := id + "-list"
	if len(o.Suggestions) > 0 {
		in = append(in, h.Attr("list", listID))
	}
	if !o.Placeholder.Zero() {
		in = append(in, o.Placeholder.Attr(ctx, "placeholder"))
	}
	if !o.AriaLabel.Zero() {
		in = append(in, o.AriaLabel.Attr(ctx, "aria-label"))
	}
	if o.Required {
		in = append(in, h.Required(true))
	}
	if o.ReadOnly != nil {
		in = append(in, h.ReadOnlyIf(o.ReadOnly))
	}
	if o.MaxLength > 0 {
		in = append(in, h.Attr("maxlength", strconv.Itoa(o.MaxLength)))
	}
	if o.Autocomplete != "" {
		in = append(in, h.AutoComplete(o.Autocomplete))
	}
	if o.Invalid != nil {
		in = append(in, h.BindAttr("aria-invalid", boolStr(o.Invalid)))
	}
	var counted []string
	if o.MaxLength > 0 {
		counted = []string{countID(id)}
	}
	in = append(in, describedBy(id, o.Common, o.Invalid != nil && !o.Error.Zero(), counted...))
	in = append(in, o.disabledItems()...)
	in = append(in, valueEvents(o.OnInput, o.OnChange)...)
	in = append(in, o.Attrs...)
	var field h.Node
	if o.Multiline {
		field = h.Textarea(in...)
	} else {
		field = h.Input(in...)
	}
	wrap := []h.Item{cWrapRel.Sheet(), field}
	if len(o.Suggestions) > 0 {
		var opts []h.Item
		for _, s := range o.Suggestions {
			opts = append(opts, h.Option(h.Value(s.Value), s.Label.Attr(ctx, "label")))
		}
		wrap = append(wrap, h.Elem("datalist", append([]h.Item{h.ID(listID)}, opts...)...))
	}
	if reveal {
		showLabel, hideLabel := Msg("kit.show").Getter(ctx), Msg("kit.hide").Getter(ctx)
		toggle := []h.Item{cReveal.Sheet(), h.Type("button"), h.Aria("controls", id),
			h.BindAttr("aria-pressed", func(t *rx.Track) string { return cbState(shown.Get(t)) }),
			h.Click(func() { shown.Update(func(v bool) bool { return !v }) }),
			h.Text(func(t *rx.Track) string {
				if shown.Get(t) {
					return hideLabel(t)
				}
				return showLabel(t)
			})}
		wrap = append(wrap, h.Button(append(toggle, o.disabledItems()...)...))
	}
	if clearable {
		wrap = append(wrap, clearButton(ctx, id, o.Common, o.ReadOnly, func(t *rx.Track) bool { return o.Value.Get(t) != "" }, func() {
			o.Value.Set("")
			emit(o.OnInput, "")
			emit(o.OnChange, "")
		}))
	}
	parts := []h.Item{cField.Sheet(), h.Label(label...), h.Div(wrap...), descNode(ctx, id, o.Common)}
	if o.MaxLength > 0 {
		number := localNumber(ctx)
		counter := filled(ctx, "kit.count", []string{"count", "max"}, func(t *rx.Track) []string {
			return []string{number(t, float64(len([]rune(o.Value.Get(t))))), number(t, float64(o.MaxLength))}
		})
		parts = append(parts, h.P(cCount.Sheet(), h.ID(countID(id)), h.Text(counter)))
	}
	parts = append(parts, errorRegion(ctx, id, o.Invalid, o.Error))
	return o.Themed(h.Div(parts...), true)
}
