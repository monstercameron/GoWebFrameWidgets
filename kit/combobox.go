package kit

import (
	"context"
	"slices"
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
	liveQuery     string
	liveOpen      bool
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
	if o.OptionsFn != nil {
		return o.dynamic(ctx)
	}
	if ds.Dev {
		warn("Combobox", o.Common, o.Label, o.problems())
	}
	if o.Value == nil {
		o.Value = rx.New("")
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
	control := rebuildOnLocale(ctx, func(ctx context.Context) h.Node { return o.build(ctx, id, common) })
	return o.Themed(h.Div(cField.Sheet(), fieldLabel(ctx, id, o.Label, o.Required), control, descNode(ctx, id, o.Common), errorRegion(ctx, id, o.Invalid, o.Error)), true)
}

func (o ComboboxOpts) dynamic(ctx context.Context) h.Node {
	options := rx.NewMemoEqual(ctx, func([]Option, []Option) bool { return false }, o.OptionsFn)
	version := rx.New(0)
	focused := rx.New(false)
	refreshing := rx.New(false)
	query := rx.New("")
	open := rx.New(false)
	rx.WatchSync(ctx, func(t *rx.Track) {
		options.Get(t)
		refreshing.Set(true)
		version.Set(version.Peek() + 1)
		rx.After(ctx, 0, func() { refreshing.Set(false) })
	})
	return h.ForSlice(func(t *rx.Track) []int { return []int{version.Get(t)} }, func(i int) int { return i }, func(a, b int) bool { return a == b },
		func(ctx context.Context, _ rx.Read[int], _ rx.Read[int]) h.Node {
			copy := o
			copy.Options, copy.OptionsFn = options.Peek(), nil
			copy.OnInput = func(q string) { query.Set(q); open.Set(true); focused.Set(true); emit(o.OnInput, q) }
			copy.liveQuery = query.Peek()
			copy.liveOpen = open.Peek()
			copy.Attrs = append(slices.Clone(copy.Attrs), h.OnFocus(func(h.Event) { focused.Set(true) }), h.OnBlur(func(h.Event) {
				if !refreshing.Peek() {
					focused.Set(false)
				}
			}),
				h.OnMount(func(_ context.Context, ref *h.ElRef) {
					if focused.Peek() {
						ref.Focus()
					}
				}))
			return copy.static(ctx)
		})
}

func (o ComboboxOpts) static(ctx context.Context) h.Node {
	if ds.Dev {
		warn("Combobox", o.Common, o.Label, o.problems())
	}
	if o.Value == nil {
		o.Value = rx.New("")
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
	control := rebuildOnLocale(ctx, func(ctx context.Context) h.Node { return o.build(ctx, id, common) })
	return o.Themed(h.Div(cField.Sheet(), fieldLabel(ctx, id, o.Label, o.Required), control, descNode(ctx, id, o.Common), errorRegion(ctx, id, o.Invalid, o.Error)), true)
}

// build is the field and popup in the current language.
func (o ComboboxOpts) build(ctx context.Context, id string, common []h.Item) h.Node {
	options := o.Options
	if o.OptionsFn != nil {
		options = o.OptionsFn(rx.Untracked())
	}
	opts := newComboOptions(ctx, options)
	// shown is what the field says for a value: the option's label, or the text
	// itself when custom text is allowed.
	shown := func(v string) string {
		if i := indexOf(opts, v); i >= 0 {
			return opts[i].Label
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
	filter := a11y.ComboboxOptions{}
	if o.Filter {
		filter.Filter = func(a11y.ComboboxOption, string) bool { return true }
	}
	cb := a11y.NewCombobox(ctx, a11y.ComboboxOptions{Options: opts, InitialValue: o.Value.Peek(), InitialQuery: shown(o.Value.Peek()), Filter: filter.Filter,
		OnSelect: func(opt a11y.ComboboxOption) { commit(opt.Value) }})
	list := &comboList{cb: cb, noResults: o.NoResults, loading: o.Loading, loadError: o.LoadError, loadErrorText: o.LoadErrorText, options: options, optionLabel: o.OptionLabel, optionContent: o.OptionContent,
		retry: func() { emit(o.OnInput, cb.QuerySignal().Peek()) }}
	query := cb.QuerySignal()

	syncSelection(ctx, cb, o.Value, shown, o.Disabled)
	if o.liveQuery != "" {
		query.Set(o.liveQuery)
	}
	if o.liveOpen {
		cb.Show()
	}
	// accept turns what is typed into the value: the option with that label, or
	// the text when that is allowed, or nothing when the field was emptied.
	accept := func() {
		q := strings.TrimSpace(query.Peek())
		switch i := slicesIndexLabel(opts, q); {
		case q == "":
			commit("")
		case i >= 0:
			commit(opts[i].Value)
			query.Set(opts[i].Label)
		case o.AllowCustom:
			commit(q)
		default:
			query.Set(shown(o.Value.Peek()))
		}
	}
	leave := func(h.Event) {
		cb.Close()
		cb.ActiveIndexSignal().Set(-1)
		accept()
	}

	in := append([]h.Item{cInput.Sheet(), h.Type("text"), h.Attr("data-trail", "clear"), h.Ref(&list.field),
		// This runs before the model's handler, so it sees whether an option was
		// highlighted when Enter was pressed.
		h.OnKeyDown(func(e h.Event) {
			if e.Key() == "Enter" && !e.IsComposing() && (!cb.OpenSignal().Peek() || cb.ActiveIndexSignal().Peek() < 0) {
				// Text that matches nothing stays in the field, with the "no
				// matches" row showing, until the user edits it or leaves; Enter
				// must not wipe what was typed.
				if q := strings.TrimSpace(query.Peek()); q != "" && !o.AllowCustom && slicesIndexLabel(opts, q) < 0 {
					e.PreventDefault()
					return
				}
				accept()
				cb.Close()
				e.PreventDefault()
			}
		}),
		cb.Input(), h.OnBlur(leave),
		h.OnInput(func(e h.Event) { emit(o.OnInput, e.Value()) })}, common...)
	if !o.Placeholder.Zero() {
		in = append(in, o.Placeholder.Attr(ctx, "placeholder"))
	}
	toggle := []h.Item{cChevron.Sheet(), h.Type("button"), h.TabIndex(-1), h.Aria("controls", cb.ListboxID()), Msg("kit.options").Attr(ctx, "aria-label"),
		h.BindAttr("aria-expanded", func(t *rx.Track) string { return cbState(cb.OpenSignal().Get(t)) }),
		// Pressing the button must not take focus from the field.
		h.On("mousedown", func(h.Event) {}, h.Prevent()),
		h.Click(func() {
			list.field.Focus()
			cb.Toggle()
		}), h.T("\u25be")}
	toggle = append(toggle, o.disabledItems()...)
	return h.Div(cWrapRel.Sheet(), h.Input(in...), h.Button(toggle...), list.panel(ctx, opts))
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
