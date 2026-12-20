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

// The type-ahead popup Combobox and MultiSelect share. a11y.Combobox keeps the
// query, the filtered options, the highlighted one and the keyboard; this adds
// the popup: placed against the field so no scrolling or clipping parent cuts
// it off, with a message when nothing matches.

// comboList is the popup of one type-ahead control.
type comboList struct {
	cb            *a11y.Combobox
	field         h.ElRef // the box the popup hangs from
	popup         h.ElRef
	multi         bool
	noResults     Text
	chosen        func(t *rx.Track, value string) bool // marks the chosen options
	loading       rx.Getter[bool]
	loadError     rx.Getter[bool]
	loadErrorText Text
	options       []Option
	optionLabel   func(Option) string
	optionContent func(context.Context, Option) h.Node
	retry         func()
}

// newComboOptions turns kit options into the a11y model's options, in the
// current language.
func newComboOptions(ctx context.Context, options []Option) []a11y.ComboboxOption {
	out := make([]a11y.ComboboxOption, len(options))
	for i, op := range options {
		out[i] = a11y.ComboboxOption{Value: op.Value, Label: op.Label.Resolve(ctx), Disabled: op.Disabled}
	}
	return out
}

// localeKey is the list that rebuilds a control when the language changes: the
// a11y model copies its option labels, so it cannot follow a switch itself.
func localeKey(ctx context.Context) func(t *rx.Track) []string {
	locale := i18n.Locale(ctx)
	return func(t *rx.Track) []string { return []string{locale(t)} }
}

func rebuildOnLocale(ctx context.Context, build func(ctx context.Context) h.Node) h.Node {
	return h.ForSlice(localeKey(ctx),
		func(code string) string { return code },
		func(a, b string) bool { return a == b },
		func(ctx context.Context, _ rx.Read[string], _ rx.Read[int]) h.Node { return build(ctx) })
}

// syncSelection keeps a committed value separate from the user's in-progress
// query. Only a change to the external selection should replace the query.
func syncSelection(ctx context.Context, cb *a11y.Combobox, value *rx.Signal[string], shown func(string) string, disabled rx.Getter[bool]) {
	rx.WatchSync(ctx, func(t *rx.Track) {
		v := value.Get(t)
		cb.SelectedSignal().Set(v)
		cb.QuerySignal().Set(shown(v))
	})
	if disabled != nil {
		rx.WatchSync(ctx, func(t *rx.Track) {
			if disabled(t) {
				cb.Close()
				cb.ActiveIndexSignal().Set(-1)
				cb.QuerySignal().Set(shown(value.Peek()))
			}
		})
	}
}

// panel is the popup list and the status text that announces an empty result.
func (l *comboList) panel(ctx context.Context, options []a11y.ComboboxOption) h.Node {
	cb := l.cb
	width := rx.New(0.0)
	rx.WatchSync(ctx, func(t *rx.Track) {
		if l.loading != nil && l.loading(t) || l.loadError != nil && l.loadError(t) {
			cb.ActiveIndexSignal().Set(-1)
		}
	})
	place := a11y.PositionOverlay(ctx, &l.field, &l.popup, a11y.PositionOptions{Placement: a11y.BottomStart, Offset: ds.Pixels("--fw-space-2xs"), Padding: ds.Pixels("--fw-space-sm"), Flip: true, Shift: true})
	// Typing changes the popup's height, and the arrow keys can leave the
	// highlighted option outside its scroll box.
	follow := func(run func()) { rx.After(ctx, 0, run) }
	rx.WatchSync(ctx, func(t *rx.Track) {
		cb.Filtered(t)
		follow(place.Update)
	})
	rx.WatchSync(ctx, func(t *rx.Track) {
		if i := cb.ActiveIndex(t); i >= 0 {
			follow(func() { l.popup.Find("#" + cb.OptionID(i)).ScrollIntoView(h.ScrollOpts{Block: "nearest"}) })
		}
	})
	empty := func(t *rx.Track) bool {
		return cb.OpenSignal().Get(t) && len(cb.Filtered(t)) == 0 && (l.loading == nil || !l.loading(t)) && (l.loadError == nil || !l.loadError(t))
	}
	filtered := func(t *rx.Track) []int {
		if l.loading != nil && l.loading(t) || l.loadError != nil && l.loadError(t) {
			return nil
		}
		return cb.Filtered(t)
	}
	row := func(_ context.Context, item rx.Read[int], _ rx.Read[int]) h.Node {
		idx := item.Peek()
		opt := options[idx]
		isChosen := func(t *rx.Track) bool {
			if l.chosen != nil {
				return l.chosen(t, opt.Value)
			}
			return opt.Value != "" && cb.Selected(t) == opt.Value
		}
		li := []h.Item{cOption.Sheet(), h.ID(cb.OptionID(idx)), h.Role("option"),
			h.BindAttr("aria-selected", func(t *rx.Track) string { return cbState(isChosen(t)) }),
			h.BindAttr("data-active", func(t *rx.Track) string { return cbState(cb.ActiveIndex(t) == idx) })}
		if opt.Disabled {
			li = append(li, h.Aria("disabled", "true"))
		} else {
			li = append(li, h.On("click", func(h.Event) { cb.SelectOption(idx) }))
		}
		if l.multi {
			li = append(li, cOptRow.Sheet(), h.Span(cOptMark.Sheet(), h.Aria("hidden", "true"), h.Text(func(t *rx.Track) string {
				if isChosen(t) {
					return "\u2713"
				}
				return ""
			})))
		}
		body := []h.Item{h.Span(cText.Sheet(), h.T(opt.Label))}
		if idx < len(l.options) {
			if l.optionContent != nil {
				body = append([]h.Item{l.optionContent(ctx, l.options[idx])}, body...)
			}
			if l.optionLabel != nil {
				li = append(li, h.Aria("label", l.optionLabel(l.options[idx])))
			}
		}
		return h.Li(append(li, body...)...)
	}
	list := h.If(cb.OpenSignal().Get, func(context.Context) h.Node {
		items := []h.Item{cMenuPanel.Sheet(), cb.Listbox(), h.Ref(&l.popup), place.Style(), css.BindPx("--c-pop-w", width.Get),
			// A press in the list must not move focus, or the field would close it
			// before the click lands.
			h.On("mousedown", func(h.Event) {}, h.Prevent()),
			h.OnMount(func(context.Context, *h.ElRef) {
				width.Set(l.field.BoundingRect().Width)
				place.Update()
			})}
		if l.multi {
			items = append(items, h.Aria("multiselectable", "true"))
		}
		items = append(items, h.If(func(t *rx.Track) bool { return l.loading != nil && l.loading(t) }, func(context.Context) h.Node {
			return h.Li(cOptNone.Sheet(), h.Role("presentation"), Msg("kit.searching").Node(ctx))
		}), h.If(func(t *rx.Track) bool { return l.loadError != nil && l.loadError(t) }, func(context.Context) h.Node {
			return h.Li(cOptNone.Sheet(), h.Role("presentation"), l.loadErrorText.Node(ctx), Button(ctx, ButtonOpts{Common: Common{Size: SizeSm}, Label: Msg("kit.retry"), Variant: Ghost, OnClick: l.retry}))
		}))
		items = append(items, h.ForSlice(filtered, func(i int) int { return i }, func(a, b int) bool { return a == b }, row),
			h.If(empty, func(context.Context) h.Node {
				return h.Li(cOptNone.Sheet(), h.Role("presentation"), l.noResults.Node(ctx))
			}))
		return h.Ul(items...)
	})
	return h.Fragment(list, h.Div(ds.SrOnly, h.Aria("live", "polite"), h.If(empty, func(context.Context) h.Node { return l.noResults.Node(ctx) })))
}

// indexOf finds an option by value; -1 when there is none.
func indexOf(options []a11y.ComboboxOption, value string) int {
	return slices.IndexFunc(options, func(o a11y.ComboboxOption) bool { return o.Value == value })
}

var (
	cOptRow = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; align-items: baseline; gap: var(--fw-space-xs)"))
	}}
	cOptMark = ds.Lazy{Build: func() css.Sheet {
		return css.Style(cMark.Sheet(), css.Decls("display: inline-block; flex: none; inline-size: var(--fw-text-base); text-align: center"))
	}}
	cOptNone = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("list-style: none; padding: var(--fw-space-xs) var(--fw-space-sm); font-size: var(--fw-text-base); color: var(--fw-muted)"))
	}}
	// cChevron is the button at the end of a type-ahead field. It is not in the
	// tab order: the field itself opens the list from the keyboard.
	cChevron = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("position: absolute; inset-inline-end: var(--fw-space-2xs); display: grid; place-items: center; width: var(--fw-control-icon-sm); height: var(--fw-control-icon-sm); padding: 0; font-size: var(--fw-text-md); color: var(--fw-muted); background: none; border: none; border-radius: var(--fw-radius-sm); cursor: pointer"),
			motion(css.Transition("var(--fw-transition-control)")),
			pointerHover(css.Decls("color: var(--fw-fg); background: var(--fw-subtle-hover)")),
			css.AttrSel(`[aria-expanded="true"]`, css.Decls("color: var(--fw-fg); transform: rotate(calc(360deg / 2))")),
			ds.FocusRing, ds.TouchChip(), css.Disabled(css.Decls(ctlDisabled+"; background: none; color: var(--fw-muted)")))
	}}
)
