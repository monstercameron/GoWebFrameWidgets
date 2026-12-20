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
	Label       Text
	Values      *rx.Signal[[]string] // the chosen option values, in the order chosen; make it with kit.NewList
	Options     []Option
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
// each change is announced politely.
func MultiSelect(ctx context.Context, o MultiSelectOpts) h.Node {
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

func (o MultiSelectOpts) build(ctx context.Context, id string, common []h.Item) h.Node {
	opts := newComboOptions(ctx, o.Options)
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
	cb = a11y.NewCombobox(ctx, a11y.ComboboxOptions{Options: opts, OnSelect: func(opt a11y.ComboboxOption) {
		toggle(opt.Value)
		// The list stays open for the next choice, with the field emptied and the
		// highlight where it was.
		cb.QuerySignal().Set("")
		cb.Show()
		cb.ActiveIndexSignal().Set(indexOf(opts, opt.Value))
	}})
	list := &comboList{cb: cb, multi: true, noResults: o.NoResults,
		chosen: func(t *rx.Track, v string) bool { return slices.Contains(o.Values.Get(t), v) }}
	query := cb.QuerySignal()

	locked := func(t *rx.Track) bool { return orFalse(o.Disabled, t) }
	chips := h.ForSlice(o.Values.Get, func(v string) string { return v }, func(a, b string) bool { return a == b },
		func(ctx context.Context, item rx.Read[string], _ rx.Read[int]) h.Node {
			v := item.Peek()
			var label Text = Lit(labelFor(v))
			if i := slices.IndexFunc(o.Options, func(op Option) bool { return op.Value == v }); i >= 0 {
				label = o.Options[i].Label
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
		cb.Input(),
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
	box := h.Div(cMultiBox.Sheet(), h.Role("presentation"), h.On("click", func(h.Event) { list.field.Focus() }), chips, h.Input(in...))
	return h.Div(cWrapRel.Sheet(), box, list.panel(ctx, opts), h.Div(ds.SrOnly, h.Aria("live", "polite"), h.Text(status.Get)))
}

var (
	cMultiBox = ds.Lazy{Build: func() css.Sheet {
		return csx("flex: 1; display: flex; flex-wrap: wrap; align-items: center; gap: var(--fw-space-2xs); min-width: 0; min-height: var(--c-icon); padding: var(--fw-space-2xs) var(--fw-space-xs); background: var(--fw-surface-elev); border: var(--fw-line-default); border-radius: var(--fw-radius-sm); cursor: text",
			motion(css.Transition("var(--fw-transition-focus)")),
			css.FocusWithin(ds.Decl("border-color: var(--fw-focus); box-shadow: var(--fw-focus-halo)")...))
	}}
	// The field inside the box has no frame of its own: the box is the frame.
	cMultiIn = ds.Lazy{Build: func() css.Sheet {
		return csx("flex: 1; min-width: var(--fw-size-chip-input); padding: var(--fw-space-2xs); font-family: var(--fw-font-body); font-size: var(--c-text); color: var(--fw-fg); background: none; border: none; outline: none",
			css.Media(ds.Coarse, ds.Decl("font-size: var(--fw-text-lg)")...))
	}}
)
