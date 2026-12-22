package kit

import (
	"context"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/a11y"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
)

// ComboboxOpts parameterises Combobox.
type ComboboxOpts struct {
	Common
	Label   Text
	Value   *rx.Signal[string] // the chosen option's value; with AllowCustom, the text as typed
	Options []Option           // suggestions, filtered as the user types
	// OptionsFn supplies live suggestions and takes precedence over Options.
	// It must read reactive state; publish a response only while its query is current.
	OptionsFn func(*rx.Track) []Option
	// Loading reports whether the current query is waiting for suggestions.
	Loading rx.Getter[bool]
	// LoadError reports that loading the current query failed.
	LoadError rx.Getter[bool]
	// LoadErrorText is the localized failure message.
	LoadErrorText Text
	// Filter disables local filtering when OptionsFn already returns query matches.
	Filter bool
	// OptionLabel supplies the accessible name for a rich option row.
	OptionLabel func(Option) string
	// OptionContent renders extra visual content inside each option row. OptionLabel
	// supplies that row's accessible name when the visual content needs one.
	OptionContent func(context.Context, Option) h.Node
	Placeholder   Text
	AllowCustom   bool // text that matches no option is a valid value
	Required      bool
	Invalid       rx.Getter[bool]
	Error         Text
	NoResults     Text         // shown when nothing matches; default "No matches"
	OnInput       func(string) // every edit of the text, for suggestions that load as the user types
	OnChange      func(string) // a value was committed: an option chosen, or text accepted
}

// Combobox renders a text field with a popup list of suggestions that narrows
// as the user types (WAI-ARIA combobox with a listbox). Without AllowCustom it
// is a searchable select; with it, a text field that offers suggestions.
// Arrow keys move through the list, Enter chooses, Escape closes.
func Combobox(ctx context.Context, o ComboboxOpts) h.Node {
	if o.Value == nil {
		o.Value = rx.New("")
	}
	if ds.Dev {
		warn("Combobox", o.Common, o.Label, o.problems())
	}
	if o.NoResults.Zero() {
		o.NoResults = Msg("kit.nomatches")
	}
	id := o.ElementID(ctx, "cbx")
	common := []h.Item{h.ID(id), o.SizeAttr(), h.AutoComplete("off")}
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
	return o.Themed(h.Div(append([]h.Item{cField.Sheet(), fieldLabel(ctx, id, o.Label, o.Required), o.build(ctx, common), descNode(ctx, id, o.Common), errorRegion(ctx, id, o.Invalid, o.Error, o.Common)}, o.MotionItems()...)...), true)
}

// build is the field and popup.
func (o ComboboxOpts) build(ctx context.Context, common []h.Item) h.Node {
	list := &comboList{common: o.Common, value: o.Value, keep: func() []string { return []string{o.Value.Peek()} },
		noResults: o.NoResults, loading: o.Loading, loadError: o.LoadError, loadErrorText: o.LoadErrorText, optionLabel: o.OptionLabel, optionContent: o.OptionContent}
	if list.source = rx.Const(o.Options); o.OptionsFn != nil {
		list.source = liveOptions("Combobox", o.Common, o.Label, o.OptionsFn)
	}
	if o.Filter {
		list.filter = func(a11y.ComboboxOption, string) bool { return true }
	}
	// shown is what the field says for a value: the option's label, or the text
	// itself when custom text is allowed.
	shown := func(v string) string {
		if label, ok := list.label(rx.Untracked(), v); ok {
			return label.Resolve(ctx)
		}
		if o.AllowCustom {
			return v
		}
		return ""
	}
	commit := func(v string) {
		if o.Value.Peek() == v {
			return
		}
		o.Value.Set(v)
		emit(o.OnChange, v)
	}
	list.shown = shown
	list.choose = func(op a11y.ComboboxOption) { commit(op.Value) }
	list.retry = func() { emit(o.OnInput, list.query()) }
	list.start(ctx)

	// accept turns what is typed into the value: the option with that label, or
	// the text when that is allowed, or nothing when the field was emptied.
	accept := func() {
		// A closed field can display a selected value outside the current
		// result set. A blur alone must never clear it or turn its label into custom text.
		if typed, _, _ := list.noted(); !typed {
			return
		}
		if list.query() == shown(o.Value.Peek()) {
			list.revert()
			return
		}
		opts := list.view.Peek().opts
		q := strings.TrimSpace(list.query())
		switch i := slicesIndexLabel(opts, q); {
		case q == "":
			commit("")
		case i >= 0 && !list.unavailable(rx.Untracked()):
			commit(opts[i].Value)
		case o.AllowCustom:
			commit(q)
		}
		list.revert()
	}
	leave := func(h.Event) {
		list.close()
		accept()
	}

	in := append([]h.Item{cInput.Sheet(), h.Type("text"), h.Attr("data-trail", "clear"), h.Ref(&list.field),
		// This runs before the model's handler, so it sees whether an option was
		// highlighted when Enter was pressed.
		h.OnKeyDown(func(e h.Event) {
			if e.Key() == "Escape" && !e.IsComposing() && list.isOpen(rx.Untracked()) {
				list.revert()
			}
			if e.Key() == "Enter" && !e.IsComposing() && (!list.isOpen(rx.Untracked()) || list.now().ActiveIndexSignal().Peek() < 0) {
				// Text that matches nothing stays in the field, with the "no
				// matches" row showing, until the user edits it or leaves; Enter
				// must not wipe what was typed.
				if q := strings.TrimSpace(list.query()); q != "" && !o.AllowCustom && (list.unavailable(rx.Untracked()) || slicesIndexLabel(list.view.Peek().opts, q) < 0) {
					e.PreventDefault()
					return
				}
				accept()
				list.now().Close()
				e.PreventDefault()
			}
		}),
		list.input(), h.OnBlur(leave),
		h.OnInput(func(e h.Event) { emit(o.OnInput, e.Value()) })}, common...)
	if !o.Placeholder.Zero() {
		in = append(in, o.Placeholder.Attr(ctx, "placeholder"))
	}
	toggle := []h.Item{cChevron.Sheet(), h.Type("button"), h.TabIndex(-1), h.Aria("controls", list.listID), Msg("kit.options").Attr(ctx, "aria-label"),
		h.BindAttr("aria-expanded", func(t *rx.Track) string { return cbState(list.isOpen(t)) }),
		// Pressing the button must not take focus from the field.
		h.On("mousedown", func(h.Event) {}, h.Prevent()),
		h.Click(func() {
			list.field.Focus()
			list.now().Toggle()
		}), h.T("\u25be")}
	toggle = append(toggle, o.disabledItems()...)
	return h.Div(cWrapRel.Sheet(), h.Input(in...), h.Button(toggle...), list.panel(ctx))
}

// slicesIndexLabel finds the option whose label equals text, ignoring case.
func slicesIndexLabel(options []a11y.ComboboxOption, text string) int {
	for i, o := range options {
		if !o.Disabled && strings.EqualFold(o.Label, text) {
			return i
		}
	}
	return -1
}
