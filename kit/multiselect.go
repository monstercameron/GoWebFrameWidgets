package kit

import (
	"context"
	"slices"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/a11y"
	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
)

// MultiSelectOpts parameterises MultiSelect.
type MultiSelectOpts struct {
	Common
	Label   Text
	Values  *rx.Signal[[]string] // the chosen option values, in the order chosen; make it with kit.NewList
	Options []Option
	// OptionsFn supplies live suggestions and takes precedence over Options.
	// It must read reactive state; publish a response only while its query is current.
	OptionsFn func(*rx.Track) []Option
	// OnInput is called for every query edit.
	OnInput func(string)
	// Loading reports whether suggestions are pending.
	Loading rx.Getter[bool]
	// LoadError reports that loading the current query failed.
	LoadError rx.Getter[bool]
	// LoadErrorText is the localized failure message.
	LoadErrorText Text
	// DropMissing removes selected values omitted by a refreshed option snapshot.
	DropMissing bool
	// Filter disables local filtering when OptionsFn already returns query matches.
	Filter bool
	// ChipLimit bounds visible chips; zero shows every selected value.
	ChipLimit   int
	liveQuery   string
	liveOpen    bool
	liveOptions bool
	Placeholder Text
	Max         int // 0 means no limit
	Required    bool
	Invalid     rx.Getter[bool]
	Error       Text
	NoResults   Text           // shown when nothing matches; default "No matches"
	OnChange    func([]string) // a value was added or removed
}

// MultiSelect renders the chosen values as removable chips in front of a
// type-ahead field. Choosing an option in the list adds or removes it and
// leaves the list open, Backspace in an empty field removes the last chip, and
// each change is announced politely. Select visible adds matching enabled options
// in source order, up to Max, and reports the batch with one OnChange call.
func MultiSelect(ctx context.Context, o MultiSelectOpts) h.Node {
	o.Values = listSignal(o.Values)
	if o.OptionsFn != nil {
		return o.dynamic(ctx)
	}
	if ds.Dev {
		warn("MultiSelect", o.Common, o.Label, o.problems())
	}
	o.Values = listSignal(o.Values)
	if o.NoResults.Zero() {
		o.NoResults = Msg("kit.nomatches")
	}
	id := o.ElementID(ctx, "ms")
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

func (o MultiSelectOpts) dynamic(ctx context.Context) h.Node {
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
			copy.liveOptions = true
			copy.OnInput = func(q string) { query.Set(q); open.Set(true); focused.Set(true); emit(o.OnInput, q) }
			copy.liveQuery = query.Peek()
			copy.liveOpen = open.Peek()
			if copy.DropMissing {
				current := copy.Values.Peek()
				keep := make([]string, 0, len(current))
				for _, v := range current {
					if hasValue(copy.Options, v) {
						keep = append(keep, v)
					}
				}
				if !slices.Equal(current, keep) {
					copy.Values.Set(keep)
					emit(copy.OnChange, keep)
				}
			}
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

func (o MultiSelectOpts) static(ctx context.Context) h.Node {
	if ds.Dev {
		problems := o.problems()
		if o.liveOptions && !o.DropMissing {
			filtered := problems[:0]
			for _, problem := range problems {
				if !strings.Contains(problem, "which matches no option") {
					filtered = append(filtered, problem)
				}
			}
			problems = filtered
		}
		warn("MultiSelect", o.Common, o.Label, problems)
	}
	o.Values = listSignal(o.Values)
	if o.NoResults.Zero() {
		o.NoResults = Msg("kit.nomatches")
	}
	id := o.ElementID(ctx, "ms")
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

func (o MultiSelectOpts) build(ctx context.Context, id string, common []h.Item) h.Node {
	options := o.Options
	if o.OptionsFn != nil {
		options = o.OptionsFn(rx.Untracked())
	}
	opts := newComboOptions(ctx, options)
	status := rx.New("")
	announce := func(key, label string) { status.Set(Msg(key, i18n.Str("label", label)).Resolve(ctx)) }
	labelFor := func(v string) string {
		if i := indexOf(opts, v); i >= 0 {
			return opts[i].Label
		}
		return v
	}
	set := func(next []string) {
		o.Values.Set(next)
		emit(o.OnChange, next)
	}
	toggle := func(v string) {
		cur := o.Values.Peek()
		if slices.Contains(cur, v) {
			set(with(cur, v, false))
			announce("kit.removed", labelFor(v))
			return
		}
		if o.Max > 0 && len(cur) >= o.Max {
			status.Set(Msg("kit.maxreached", i18n.Int("max", o.Max)).Resolve(ctx))
			return
		}
		set(with(cur, v, true))
		announce("kit.added", labelFor(v))
	}

	var cb *a11y.Combobox
	var filter func(a11y.ComboboxOption, string) bool
	if o.Filter {
		filter = func(a11y.ComboboxOption, string) bool { return true }
	}
	cb = a11y.NewCombobox(ctx, a11y.ComboboxOptions{Options: opts, Filter: filter, OnSelect: func(opt a11y.ComboboxOption) {
		toggle(opt.Value)
		// The list stays open for the next choice, with the field emptied and the
		// highlight where it was.
		cb.QuerySignal().Set("")
		cb.Show()
		cb.ActiveIndexSignal().Set(indexOf(opts, opt.Value))
	}})
	list := &comboList{cb: cb, multi: true, noResults: o.NoResults, loading: o.Loading, loadError: o.LoadError, loadErrorText: o.LoadErrorText, options: options,
		retry:  func() { emit(o.OnInput, cb.QuerySignal().Peek()) },
		chosen: func(t *rx.Track, v string) bool { return slices.Contains(o.Values.Get(t), v) }}
	query := cb.QuerySignal()
	if o.liveQuery != "" {
		query.Set(o.liveQuery)
	}
	if o.liveOpen {
		cb.Show()
	}

	locked := func(t *rx.Track) bool { return orFalse(o.Disabled, t) }
	expanded := rx.New(false)
	visibleValues := func(t *rx.Track) []string {
		values := o.Values.Get(t)
		if o.ChipLimit > 0 && !expanded.Get(t) && len(values) > o.ChipLimit {
			return values[:o.ChipLimit]
		}
		return values
	}
	chips := h.ForSlice(visibleValues, func(v string) string { return v }, func(a, b string) bool { return a == b },
		func(ctx context.Context, item rx.Read[string], _ rx.Read[int]) h.Node {
			v := item.Peek()
			var label Text = Lit(labelFor(v))
			if i := slices.IndexFunc(options, func(op Option) bool { return op.Value == v }); i >= 0 {
				label = options[i].Label
			}
			return Chip(ctx, ChipOpts{Common: Common{Size: SizeSm, Disabled: locked},
				Label: label, Removable: true, OnRemove: func() {
					toggle(v)
					list.field.Focus()
				}})
		})

	in := append([]h.Item{cMultiIn.Sheet(), h.Type("text"), h.Ref(&list.field),
		h.OnKeyDown(func(e h.Event) {
			cur := o.Values.Peek()
			if e.Key() == "Backspace" && query.Peek() == "" && len(cur) > 0 && !locked(rx.Untracked()) {
				toggle(cur[len(cur)-1])
			}
		}),
		cb.Input(), h.OnInput(func(e h.Event) { emit(o.OnInput, e.Value()) }),
		h.OnBlur(func(h.Event) {
			cb.Close()
			cb.ActiveIndexSignal().Set(-1)
			query.Set("")
		})}, common...)
	if !o.Placeholder.Zero() {
		in = append(in, h.BindAttr("placeholder", func(t *rx.Track) string {
			if len(o.Values.Get(t)) > 0 {
				return ""
			}
			return o.Placeholder.Getter(ctx)(t)
		}))
	}
	// Presentational: the click only moves focus to the input, which has the keyboard.
	batch := func() {
		cur := o.Values.Peek()
		next := slices.Clone(cur)
		for _, idx := range cb.Filtered(rx.Untracked()) {
			if idx < 0 || idx >= len(opts) || opts[idx].Disabled || slices.Contains(next, opts[idx].Value) {
				continue
			}
			if o.Max > 0 && len(next) >= o.Max {
				break
			}
			next = append(next, opts[idx].Value)
		}
		if !slices.Equal(cur, next) {
			set(next)
			status.Set(Msg("kit.addedcount", i18n.Int("count", len(next)-len(cur))).Resolve(ctx))
		}
	}
	box := h.Div(cMultiBox.Sheet(), h.Role("presentation"), h.On("click", func(h.Event) { list.field.Focus() }), chips,
		h.If(func(t *rx.Track) bool { return o.ChipLimit > 0 && len(o.Values.Get(t)) > o.ChipLimit }, func(context.Context) h.Node {
			label := Fn(func(t *rx.Track) string {
				if expanded.Get(t) {
					return Msg("kit.lessselected").Resolve(ctx)
				}
				return Msg("kit.moreselected", i18n.Int("count", len(o.Values.Get(t))-o.ChipLimit)).Resolve(ctx)
			})
			return Button(ctx, ButtonOpts{Common: Common{Size: SizeSm}, Label: label, Variant: Ghost, OnClick: func() { expanded.Set(!expanded.Peek()) }})
		}), h.Input(in...))
	actions := h.Div(ds.RowWrap, Button(ctx, ButtonOpts{Common: Common{Size: SizeSm}, Label: Msg("kit.selectvisible"), Variant: Ghost, OnClick: batch}),
		Button(ctx, ButtonOpts{Common: Common{Size: SizeSm, Disabled: func(t *rx.Track) bool { return len(o.Values.Get(t)) == 0 || locked(t) }}, Label: Msg("kit.clearall"), Variant: Ghost, OnClick: func() {
			if len(o.Values.Peek()) > 0 {
				set([]string{})
				status.Set(Msg("kit.cleared").Resolve(ctx))
			}
		}}))
	return h.Div(cWrapRel.Sheet(), box, actions, list.panel(ctx, opts), h.Div(ds.SrOnly, h.Aria("live", "polite"), h.Text(status.Get)))
}

var (
	cMultiBox = ds.Lazy{Build: func() css.Sheet {
		return SizedSheet(css.Decls("flex: 1; display: flex; flex-wrap: wrap; align-items: center; gap: var(--fw-space-2xs); min-width: 0; min-height: var(--c-icon); padding: var(--fw-space-2xs) var(--fw-space-xs); background: var(--fw-surface-elev); border: var(--fw-line-default); border-radius: var(--fw-radius-sm); cursor: text"),
			motion(css.Transition("var(--fw-transition-focus)")),
			css.FocusWithin(css.Decls("border-color: var(--fw-focus); box-shadow: var(--fw-focus-halo)")))
	}}
	// The field inside the box has no frame of its own: the box is the frame.
	cMultiIn = ds.Lazy{Build: func() css.Sheet {
		return SizedSheet(css.Decls("flex: 1; min-width: var(--fw-size-chip-input); padding: var(--fw-space-2xs); font-family: var(--fw-font-body); font-size: var(--c-text); color: var(--fw-fg); background: none; border: none; outline: none"),
			css.Media(ds.Coarse, css.Decls("font-size: var(--fw-text-lg)")))
	}}
)
