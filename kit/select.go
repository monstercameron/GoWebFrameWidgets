package kit

import (
	"context"
	"slices"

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
	// as the items still available. It is read reactively and takes the place of
	// Options. Native selects retain option groups; searchable selects retain
	// group context in their filtered list.
	OptionsFn rx.Getter[[]Option]
	// NoResults replaces the searchable popup message when no choice matches.
	NoResults Text
	// Loading reports that OptionsFn is fetching a replacement list.
	Loading rx.Getter[bool]
	// LoadingText replaces NoResults while Loading is true.
	LoadingText Text
	// ClearMissing clears Value when an OptionsFn snapshot no longer contains it.
	ClearMissing bool
	Placeholder  Text
	Required     bool
	Searchable   bool // true renders an a11y.Combobox with type-ahead filtering
	Clearable    bool // offer a button to reset the selection to the empty value
	Invalid      rx.Getter[bool]
	Error        Text
	OnChange     func(string)
}

// Select renders a native select, or a searchable combobox when Searchable.
func Select(ctx context.Context, o SelectOpts) h.Node {
	if ds.Dev {
		warn("Select", o.Common, o.Label, o.problems())
	}
	if o.Value == nil {
		o.Value = rx.New("")
	}
	if o.OptionsFn != nil {
		o.Options = nil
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
		common = append(common, h.Aria("required", "true"), h.Required(true))
	}
	if o.Invalid != nil {
		common = append(common, h.BindAttr("aria-invalid", boolStr(o.Invalid)))
	}
	common = append(common, describedBy(id, o.Common, o.Invalid != nil && !o.Error.Zero()))
	common = append(common, o.disabledItems()...)
	common = append(common, o.Attrs...)

	var control h.Node
	if o.Searchable {
		if o.OptionsFn == nil {
			control = rebuildOnLocale(ctx, func(ctx context.Context) h.Node { return o.combobox(ctx, common, nil) })
		} else {
			control = o.dynamicSearchable(ctx, common)
		}
	} else {
		sel := append([]h.Item{cInput.Sheet(), cSelect.Sheet(), h.BindSelect(o.Value)}, common...)
		if o.OnChange != nil {
			sel = append(sel, h.OnChange(func(e h.Event) { o.OnChange(e.Value()) }))
		}
		if !o.Placeholder.Zero() {
			sel = append(sel, h.Option(h.Value(""), h.Disabled(true), o.Placeholder.Node(ctx)))
		} else if o.Clearable && o.OptionsFn == nil && !hasValue(o.Options, "") {
			sel = append(sel, h.Option(h.Value(""), h.Disabled(true), h.T("")))
		}
		if o.OptionsFn != nil {
			sel = append(sel, o.dynamicOptions(ctx))
		}
		sel = append(sel, nativeSelectOptions(ctx, o.Options, "", false)...)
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
	return o.Themed(h.Div(append([]h.Item{cField.Sheet(), h.Label(label...), control, descNode(ctx, id, o.Common), errorRegion(ctx, id, o.Invalid, o.Error, o.Common)}, o.MotionItems()...)...), true)
}

// selectDraft belongs to one mounted Select. Only an open query survives a
// refresh. A closed field must pick up the latest label for its selected ID.
type selectDraft struct {
	query, active string
	open, focused bool
}

// dynamicSearchable rebuilds the combobox controller for each option snapshot.
// The controller owns an immutable option slice, so replacing it also resets
// stale active descendants before the new popup can be used.
func (o SelectOpts) dynamicSearchable(ctx context.Context, common []h.Item) h.Node {
	options := rx.NewMemoEqual(ctx, nil, o.OptionsFn)
	version := rx.New(0)
	loading := rx.New(false)
	draft := rx.New(selectDraft{})
	rx.WatchSync(ctx, func(t *rx.Track) {
		rows := options.Get(t)
		localeKey(ctx)(t)
		if o.Loading != nil {
			loading.Set(o.Loading(t))
		}
		if o.ClearMissing && o.Value.Peek() != "" && !hasValue(rows, o.Value.Peek()) {
			o.Value.Set("")
		}
		version.Set(version.Peek() + 1)
	})
	return h.ForSlice(func(t *rx.Track) []int { return []int{version.Get(t)} },
		func(i int) int { return i }, func(a, b int) bool { return a == b },
		func(ctx context.Context, _ rx.Read[int], _ rx.Read[int]) h.Node {
			copy := o
			copy.Options = options.Peek()
			copy.OptionsFn = nil
			if loading.Peek() && !copy.LoadingText.Zero() {
				copy.NoResults = copy.LoadingText
			}
			copy.Loading = nil
			return copy.combobox(ctx, common, draft)
		})
}

// dynamicOptions keeps the select mounted when its options change. An option
// can have opaque attributes or listeners, even when its value is unchanged.
// Replace just the options on a new snapshot and reapply the chosen value.
func (o SelectOpts) dynamicOptions(ctx context.Context) h.Node {
	options := rx.NewMemoEqual(ctx, nil, o.OptionsFn)
	version := rx.New(0)
	rx.WatchSync(ctx, func(t *rx.Track) {
		rows := options.Get(t)
		localeKey(ctx)(t)
		if o.ClearMissing && o.Value.Peek() != "" && !hasValue(rows, o.Value.Peek()) {
			o.Value.Set("")
		}
		version.Set(version.Peek() + 1)
	})
	return h.ForSlice(func(t *rx.Track) []int { return []int{version.Get(t)} },
		func(i int) int { return i }, func(a, b int) bool { return a == b },
		func(ctx context.Context, _ rx.Read[int], _ rx.Read[int]) h.Node {
			opts := options.Peek()
			selected := o.Value.Peek()
			rows := make([]h.Item, 0, len(opts)+1)
			if o.Placeholder.Zero() && o.Clearable && !hasValue(opts, "") {
				rows = append(rows, h.Option(h.Value(""), h.Disabled(true), h.Selected(selected == ""), h.T("")))
			}
			rows = append(rows, nativeSelectOptions(ctx, opts, selected, true)...)
			return h.Fragment(rows...)
		})
}

// nativeSelectOptions renders grouped options for both the static select and
// its reactive replacement path. Dynamic rows mark selection explicitly after
// replacing their previous DOM nodes; static rows use BindSelect instead.
func nativeSelectOptions(ctx context.Context, options []Option, selected string, markSelected bool) []h.Item {
	rows := make([]h.Item, 0, len(options))
	var group []h.Item
	var heading Text
	open := false
	flush := func() {
		if open {
			rows = append(rows, h.OptGroup(append([]h.Item{heading.Attr(ctx, "label")}, group...)...))
			group, open = nil, false
		}
	}
	for _, op := range options {
		items := []h.Item{h.Value(op.Value), op.Label.Node(ctx)}
		if op.Disabled {
			items = append(items, h.Disabled(true))
		}
		if markSelected {
			items = append(items, h.Selected(op.Value == selected))
		}
		option := h.Option(append(items, op.Attrs...)...)
		if op.Group.Zero() {
			flush()
			rows = append(rows, option)
			continue
		}
		if !open || !op.Group.same(heading) {
			flush()
			heading, open = op.Group, true
		}
		group = append(group, option)
	}
	flush()
	return rows
}

// combobox is the searchable form of Select in the current locale.
func (o SelectOpts) combobox(ctx context.Context, common []h.Item, draft *rx.Signal[selectDraft]) h.Node {
	opts := selectComboOptions(ctx, o.Options)
	shown := func(value string) string {
		if i := indexOf(opts, value); i >= 0 {
			return o.Options[i].Label.Resolve(ctx)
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
	restoreFocus := false
	if draft != nil {
		prev := draft.Peek()
		enabled := !o.IsDisabled(rx.Untracked())
		restoreFocus = prev.focused && enabled
		if prev.open && enabled {
			cb.QuerySignal().Set(prev.query)
			cb.Show()
			if idx := indexOf(opts, prev.active); prev.active != "" && idx >= 0 && !opts[idx].Disabled && slices.Contains(cb.Filtered(rx.Untracked()), idx) {
				cb.ActiveIndexSignal().Set(idx)
			}
		}
		rx.WatchSync(ctx, func(t *rx.Track) {
			d := selectDraft{query: cb.Query(t), open: cb.OpenSignal().Get(t), focused: draft.Peek().focused}
			if idx := cb.ActiveIndex(t); idx >= 0 && idx < len(opts) && !opts[idx].Disabled {
				d.active = opts[idx].Value
			}
			draft.Set(d)
		})
	}
	noResults := o.NoResults
	if noResults.Zero() {
		noResults = Msg("kit.nomatches")
	}
	list := &comboList{common: o.Common, cb: cb, noResults: noResults}
	// Leaving the field closes the popup and puts the chosen label back.
	leave := func(h.Event) {
		cb.Close()
		cb.ActiveIndexSignal().Set(-1)
		cb.QuerySignal().Set(shown(o.Value.Peek()))
		if draft != nil {
			draft.Set(selectDraft{})
		}
	}
	in := append([]h.Item{cInput.Sheet(), h.Type("text"), cb.Input(), h.Ref(&list.field), h.OnBlur(leave)}, common...)
	if draft != nil {
		in = append(in, h.OnFocus(func(h.Event) {
			d := draft.Peek()
			d.focused = true
			draft.Set(d)
		}))
		if restoreFocus {
			in = append(in, h.OnMount(func(_ context.Context, ref *h.ElRef) { ref.Focus() }))
		}
	}
	if !o.Placeholder.Zero() {
		in = append(in, o.Placeholder.Attr(ctx, "placeholder"))
	}
	return h.Div(cWrapRel.Sheet(), h.Input(in...), list.panel(ctx, opts))
}

// selectComboOptions keeps group context in each searchable option because an
// ARIA listbox cannot contain native optgroup elements. The group remains part
// of the option's accessible and searchable name.
func selectComboOptions(ctx context.Context, options []Option) []a11y.ComboboxOption {
	out := newComboOptions(ctx, options)
	for i, op := range options {
		if op.Group.Zero() {
			continue
		}
		out[i].Label = op.Group.Resolve(ctx) + " · " + out[i].Label
	}
	return out
}
