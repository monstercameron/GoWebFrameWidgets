package kit

import (
	"context"
	"slices"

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
	Placeholder Text
	Max         int // 0 means no limit
	Required    bool
	Invalid     rx.Getter[bool]
	Error       Text
	NoResults   Text           // shown when nothing matches; default "No matches"
	OnChange    func([]string) // a value was added or removed
	// NoBatch leaves out the Select visible and Clear all buttons, which a short
	// list does not need.
	NoBatch bool
}

// MultiSelect renders the chosen values as removable chips in front of a
// type-ahead field. Choosing an option in the list adds or removes it and
// leaves the list open, Backspace in an empty field removes the last chip, and
// each change is announced politely. Select visible adds matching enabled options
// in source order, up to Max, and reports the batch with one OnChange call.
// The filter stays in the field when focus moves to the batch actions. The
// actions stand beside the box, or below it when their container is too narrow
// for both; NoBatch leaves them out.
func MultiSelect(ctx context.Context, o MultiSelectOpts) h.Node {
	o.Values = listSignal(o.Values)
	state := multiState{expanded: rx.New(false), status: rx.New("")}
	if o.OptionsFn == nil {
		return o.static(ctx, &state)
	}
	o.ID = o.ElementID(ctx, "ms")
	source := rx.NewMemoEqual(ctx, nil, o.OptionsFn)
	if o.DropMissing {
		// Observe both signals outside the replaceable view. A response can
		// publish its rows and clear Loading in the same reactive batch.
		rx.WatchSync(ctx, func(t *rx.Track) {
			if orFalse(o.Loading, t) || orFalse(o.LoadError, t) {
				return
			}
			rows := source.Get(t)
			current := o.Values.Peek()
			if len(current) == 0 {
				return
			}
			available := make(map[string]bool, len(rows))
			for _, op := range rows {
				available[op.Value] = true
			}
			keep := make([]string, 0, len(current))
			for _, v := range current {
				if available[v] {
					keep = append(keep, v)
				}
			}
			if len(keep) != len(current) {
				o.Values.Set(keep)
				emit(o.OnChange, keep)
			}
		})
	}
	return comboSnapshots(ctx, source, func(ctx context.Context, rows []Option, draft *rx.Signal[selectDraft]) h.Node {
		copy := o
		copy.Options = rows
		state.draft = draft
		return copy.static(ctx, &state)
	})
}

// Only labels for selected values survive result replacement. A retained chip
// must still have a human-readable name when the server omits its row.
type multiState struct {
	expanded *rx.Signal[bool]
	status   *rx.Signal[string]
	draft    *rx.Signal[selectDraft]
	labels   map[string]Text
}

func (o MultiSelectOpts) static(ctx context.Context, state *multiState) h.Node {
	if ds.Dev {
		warn("MultiSelect", o.Common, o.Label, o.problems())
	}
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
	control := rebuildOnLocale(ctx, func(ctx context.Context) h.Node { return o.build(ctx, common, state) })
	return o.Themed(h.Div(append([]h.Item{cField.Sheet(), fieldLabel(ctx, id, o.Label, o.Required), control, descNode(ctx, id, o.Common), errorRegion(ctx, id, o.Invalid, o.Error, o.Common)}, o.MotionItems()...)...), true)
}

func (o MultiSelectOpts) build(ctx context.Context, common []h.Item, state *multiState) h.Node {
	options := o.Options
	opts := newComboOptions(ctx, options)
	status := state.status
	announce := func(key, label string) { status.Set(Msg(key, i18n.Str("label", label)).Resolve(ctx)) }
	labels := make(map[string]Text, len(options))
	for _, op := range options {
		labels[op.Value] = op.Label
	}
	if o.OptionsFn != nil {
		rx.WatchSync(ctx, func(t *rx.Track) {
			values := o.Values.Get(t)
			retained := make(map[string]Text, len(values))
			for _, v := range values {
				if label, ok := labels[v]; ok {
					retained[v] = label
				} else if label, ok := state.labels[v]; ok {
					retained[v] = label
				}
			}
			state.labels = retained
		})
	}
	labelFor := func(v string) Text {
		if label, ok := labels[v]; ok {
			return label
		}
		if label, ok := state.labels[v]; ok {
			return label
		}
		return Lit(v)
	}
	set := func(next []string) {
		o.Values.Set(next)
		emit(o.OnChange, next)
	}
	toggle := func(v string) {
		if o.IsDisabled(rx.Untracked()) {
			return
		}
		cur := o.Values.Peek()
		label := labelFor(v).Resolve(ctx)
		if slices.Contains(cur, v) {
			set(with(cur, v, false))
			announce("kit.removed", label)
			return
		}
		if o.Max > 0 && len(cur) >= o.Max {
			status.Set(Msg("kit.maxreached", i18n.Int("max", o.Max)).Resolve(ctx))
			return
		}
		set(with(cur, v, true))
		announce("kit.added", label)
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
	selected := rx.NewMemoEqual(ctx, nil, func(t *rx.Track) map[string]bool {
		values := o.Values.Get(t)
		set := make(map[string]bool, len(values))
		for _, v := range values {
			set[v] = true
		}
		return set
	})
	// The popup takes the edges of the box, not of the input behind the chips. It
	// opens past the batch actions, so they can be reached while it is open.
	var frame, whole h.ElRef
	list := &comboList{common: o.Common, cb: cb, multi: true, box: &frame, under: &whole,
		moves:     func(t *rx.Track) { o.Values.Get(t) },
		noResults: o.NoResults, loading: o.Loading, loadError: o.LoadError, loadErrorText: o.LoadErrorText, options: options,
		retry:  func() { emit(o.OnInput, cb.QuerySignal().Peek()) },
		chosen: func(t *rx.Track, v string) bool { return selected.Get(t)[v] }}
	query := cb.QuerySignal()
	locked := o.IsDisabled
	expanded := state.expanded
	if o.Disabled != nil {
		rx.WatchSync(ctx, func(t *rx.Track) {
			if locked(t) {
				cb.Close()
				cb.ActiveIndexSignal().Set(-1)
				query.Set("")
			}
		})
	}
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
			label := labelFor(v)
			return Chip(ctx, ChipOpts{Common: Common{Size: SizeSm, Disabled: locked},
				Label: label, Removable: true, OnRemove: func() {
					toggle(v)
					list.field.Focus()
				}})
		})

	in := append([]h.Item{cMultiIn.Sheet(), h.Type("text"), h.Ref(&list.field),
		h.OnKeyDown(func(e h.Event) {
			cur := o.Values.Peek()
			if e.Key() == "Backspace" && !e.IsComposing() && query.Peek() == "" && len(cur) > 0 && !locked(rx.Untracked()) {
				toggle(cur[len(cur)-1])
			}
		}),
		cb.Input(), h.OnInput(func(e h.Event) { emit(o.OnInput, e.Value()) }),
		// Tab and pointer activation blur the field before Select visible
		// runs. Close the popup but preserve the displayed filter.
		h.OnBlur(func(h.Event) {
			cb.Close()
			cb.ActiveIndexSignal().Set(-1)
		})}, common...)
	in = list.preserveDraft(ctx, state.draft, o.Disabled, in)
	if !o.Placeholder.Zero() {
		in = append(in, h.BindAttr("placeholder", func(t *rx.Track) string {
			if len(o.Values.Get(t)) > 0 {
				return ""
			}
			return o.Placeholder.Getter(ctx)(t)
		}))
	}
	batchDisabled := func(t *rx.Track) bool { return locked(t) || list.unavailable(t) }
	batch := func() {
		if batchDisabled(rx.Untracked()) {
			return
		}
		cur := o.Values.Peek()
		visible := cb.Filtered(rx.Untracked())
		if len(visible) == 0 || o.Max > 0 && len(cur) >= o.Max {
			return
		}
		limit := len(cur) + len(visible)
		if o.Max > 0 {
			limit = min(limit, o.Max)
		}
		seen := make(map[string]bool, limit)
		for _, v := range cur {
			seen[v] = true
		}
		next := make([]string, len(cur), limit)
		copy(next, cur)
		for _, idx := range visible {
			if idx < 0 || idx >= len(opts) || opts[idx].Disabled || seen[opts[idx].Value] {
				continue
			}
			if o.Max > 0 && len(next) >= o.Max {
				break
			}
			seen[opts[idx].Value] = true
			next = append(next, opts[idx].Value)
		}
		if len(cur) != len(next) {
			set(next)
			status.Set(Msg("kit.addedcount", i18n.Int("count", len(next)-len(cur))).Resolve(ctx))
		}
	}
	box := h.Div(cMultiBox.Sheet(), h.Ref(&frame), h.Role("presentation"), h.On("click", func(h.Event) { list.field.Focus() }), chips,
		h.If(func(t *rx.Track) bool { return o.ChipLimit > 0 && len(o.Values.Get(t)) > o.ChipLimit }, func(context.Context) h.Node {
			label := Fn(func(t *rx.Track) string {
				if expanded.Get(t) {
					return Msg("kit.lessselected").Resolve(ctx)
				}
				return Msg("kit.moreselected", i18n.Int("count", len(o.Values.Get(t))-o.ChipLimit)).Resolve(ctx)
			})
			return Button(ctx, ButtonOpts{Common: Common{Size: SizeSm, Disabled: locked, Attrs: []h.Item{h.BindAttr("aria-expanded", boolStr(expanded.Get))}}, Label: label, Variant: Ghost, OnClick: func() { expanded.Set(!expanded.Peek()) }})
		}), h.Input(in...))
	wrap := []h.Item{cWrapRel.Sheet(), cMultiWrap.Sheet(), h.Ref(&whole), box}
	if !o.NoBatch {
		wrap = append(wrap, h.Div(ds.RowWrap, Button(ctx, ButtonOpts{Common: Common{Size: SizeSm, Disabled: batchDisabled}, Label: Msg("kit.selectvisible"), Variant: Ghost, OnClick: batch}),
			Button(ctx, ButtonOpts{Common: Common{Size: SizeSm, Disabled: func(t *rx.Track) bool { return len(o.Values.Get(t)) == 0 || locked(t) }}, Label: Msg("kit.clearall"), Variant: Ghost, OnClick: func() {
				if len(o.Values.Peek()) > 0 {
					set([]string{})
					status.Set(Msg("kit.cleared").Resolve(ctx))
				}
			}})))
	}
	return h.Div(append(wrap, list.panel(ctx, opts), h.Div(ds.SrOnly, h.Aria("live", "polite"), h.Text(status.Get)))...)
}

var (
	// The actions wrap below the box when it would get less than its flex basis
	// beside them. Wrapping follows the container without a container query, whose
	// size containment would collapse the control in a parent that fits its content.
	cMultiWrap = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("flex-wrap: wrap; row-gap: var(--fw-space-2xs)"))
	}}
	cMultiBox = ds.Lazy{Build: func() css.Sheet {
		return SizedSheet(css.Decls("flex: 1 1 var(--fw-size-col-form); display: flex; flex-wrap: wrap; align-items: center; gap: var(--fw-space-2xs); min-width: 0; min-height: var(--c-icon); padding: var(--fw-space-2xs) var(--fw-space-xs); background: var(--fw-surface-elev); border: var(--fw-line-default); border-radius: var(--fw-radius-sm); cursor: text"),
			motion(css.Transition("var(--fw-transition-focus)")),
			css.FocusWithin(css.Decls("border-color: var(--fw-focus); box-shadow: var(--fw-focus-halo)")))
	}}
	// The field inside the box has no frame of its own: the box is the frame.
	cMultiIn = ds.Lazy{Build: func() css.Sheet {
		return SizedSheet(css.Decls("flex: 1; min-width: var(--fw-size-chip-input); padding: var(--fw-space-2xs); font-family: var(--fw-font-body); font-size: var(--c-text); color: var(--fw-fg); background: none; border: none; outline: none"),
			css.Media(ds.Coarse, css.Decls("font-size: var(--fw-text-lg)")))
	}}
)
