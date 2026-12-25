package kit

import (
	"context"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/internal/feedback"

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
	Label           Text
	HideLabel       bool   // visually hides Label (sr-only) while keeping it accessible
	Plain           bool   // borderless, transparent input without focus halo for embedded containers
	Name            string // submitted form name; adornments are never part of the value
	Prefix          Text
	Suffix          Text
	LeadingActions  []TextFieldAction
	TrailingActions []TextFieldAction
	Counter         func(count, max int) Text // nil uses the localized count/max format
	Value           *rx.Signal[string]
	Kind            TextKind
	Multiline       bool
	Rows            int  // Multiline only: visible lines before it scrolls or grows; 0 means the default height
	AutoGrow        bool // Multiline only: grows with its text instead of scrolling
	// TabIndents, on a Multiline field, makes Tab insert a tab (or indent every
	// selected line) and Shift+Tab remove one. Escape, then Tab, leaves the field,
	// so the keyboard is never trapped (WCAG 2.1.2). The field is described to
	// assistive technology as doing so.
	TabIndents bool
	// Selection gives the app the caret and selected text, so a toolbar can wrap
	// or insert text at the caret. Create it with NewTextSelection.
	Selection    *TextSelection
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

// TextFieldAction describes a button placed beside a text field.
type TextFieldAction struct {
	Label   Text
	OnClick func()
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
	sel := o.Selection
	if sel == nil && o.TabIndents && o.Multiline {
		sel = NewTextSelection()
	}
	tab := o.TabIndents && o.Multiline
	tabID := id + "-tab"
	kind := o.Kind
	if kind == "" {
		kind = KindText
	}
	in := []h.Item{cInput.Sheet(), h.ID(id), o.SizeAttr(), h.BindValue(o.Value)}
	if o.Plain {
		in = append(in, h.Attr("data-plain", "true"))
	}
	if sel != nil {
		sel.bind(selectionField{ctx: ctx, value: o.Value, onInput: o.OnInput, maxLength: o.MaxLength, readOnly: o.ReadOnly, disabled: o.Disabled})
		in = append(in, sel.attach()...)
	}
	if tab {
		in = append(in, h.OnKeyDown(sel.tabKey))
	}
	if o.Name != "" {
		in = append(in, h.Attr("name", o.Name))
	}
	shown := rx.New(false)
	reveal := o.Revealable && kind == KindPassword && !o.Multiline
	clearable := o.Clearable && !o.Multiline
	if clearable {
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
	var described []string
	if o.MaxLength > 0 {
		described = []string{countID(id)}
	}
	if tab {
		described = append(described, tabID)
	}
	in = append(in, describedBy(id, o.Common, o.Invalid != nil && !o.Error.Zero(), described...))
	in = append(in, o.disabledItems()...)
	in = append(in, valueEvents(o.OnInput, o.OnChange)...)
	in = append(in, o.Attrs...)
	var field h.Node
	if o.Multiline {
		field = h.Textarea(in...)
	} else {
		field = h.Input(in...)
	}
	wrap := []h.Item{cFieldRow.Sheet()}
	for _, a := range o.LeadingActions {
		wrap = append(wrap, textFieldAction(ctx, o, a))
	}
	if !o.Prefix.Zero() {
		wrap = append(wrap, h.Span(cAffix.Sheet(), o.Prefix.Node(ctx)))
	}
	if clearable {
		field = h.Div(cWrapRel.Sheet(), cSearchGrow.Sheet(), feedback.Enter(o.Common, func(t *rx.Track) bool { return o.Value.Get(t) == "" }, "fade"), field, clearButton(ctx, id, o.Common, o.ReadOnly, func(t *rx.Track) bool { return o.Value.Get(t) != "" }, func() {
			o.Value.Set("")
			emit(o.OnInput, "")
			emit(o.OnChange, "")
		}))
	}
	wrap = append(wrap, field)
	if !o.Suffix.Zero() {
		wrap = append(wrap, h.Span(cAffix.Sheet(), o.Suffix.Node(ctx)))
	}
	if len(o.Suggestions) > 0 {
		var opts []h.Item
		for _, s := range o.Suggestions {
			opts = append(opts, h.Option(h.Value(s.Value), s.Label.Attr(ctx, "label")))
		}
		wrap = append(wrap, h.Datalist(append([]h.Item{h.ID(listID)}, opts...)...))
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
			}), feedback.Change(o.Common, shown.Get, "scale")}
		wrap = append(wrap, h.Button(append(toggle, o.disabledItems()...)...))
	}
	for _, a := range o.TrailingActions {
		wrap = append(wrap, textFieldAction(ctx, o, a))
	}
	parts := []h.Item{cField.Sheet(), fieldLabelHidden(ctx, id, o.Label, o.Required, o.HideLabel), h.Div(wrap...), descNode(ctx, id, o.Common)}
	if tab {
		parts = append(parts, h.Span(ds.SrOnly, h.ID(tabID), Msg("kit.tabindents").Node(ctx)))
	}
	if o.MaxLength > 0 {
		number := localNumber(ctx)
		counter := filled(ctx, "kit.count", []string{"count", "max"}, func(t *rx.Track) []string {
			return []string{number(t, float64(len([]rune(o.Value.Get(t))))), number(t, float64(o.MaxLength))}
		})
		if o.Counter == nil {
			parts = append(parts, h.P(cCount.Sheet(), h.ID(countID(id)), h.Text(counter)))
		} else {
			parts = append(parts, h.P(cCount.Sheet(), h.ID(countID(id)), o.counterNode(ctx)))
		}
	}
	parts = append(parts, errorRegion(ctx, id, o.Invalid, o.Error, o.Common))
	parts = append(parts, o.MotionItems()...)
	return o.Themed(h.Div(parts...), true)
}

func textFieldAction(ctx context.Context, o TextFieldOpts, a TextFieldAction) h.Node {
	return h.Button(cReveal.Sheet(), h.Type("button"), a.Label.Attr(ctx, "aria-label"), h.DisabledIf(o.IsDisabled), h.Click(func() {
		if !o.IsDisabled(rx.Untracked()) && a.OnClick != nil {
			a.OnClick()
		}
	}), a.Label.Node(ctx))
}

func (o TextFieldOpts) counterNode(ctx context.Context) h.Node {
	return h.Text(func(t *rx.Track) string { return o.Counter(len([]rune(o.Value.Get(t))), o.MaxLength).Getter(ctx)(t) })
}
