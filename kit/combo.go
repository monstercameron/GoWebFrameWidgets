package kit

import (
	"context"
	"runtime"
	"slices"

	"github.com/monstercameron/GoWebFrameWerks/a11y"
	"github.com/monstercameron/GoWebFrameWerks/anim"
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
	common        Common
	cb            *a11y.Combobox
	field         h.ElRef  // the text input, and the box the popup hangs from unless box is set
	box           *h.ElRef // the frame whose edges the popup takes, when the input is only a part of it
	under         *h.ElRef // what the popup opens below or above, when that is more than box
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
	// moves reads whatever resizes the box while the popup is open.
	moves func(*rx.Track)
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

// comboSnapshots replaces the immutable headless model when results change.
// Keep the field ID, draft and form state outside the replaceable subtree.
func comboSnapshots(ctx context.Context, options *rx.Memo[[]Option], build func(context.Context, []Option, *rx.Signal[selectDraft]) h.Node) h.Node {
	version := rx.New(0)
	draft := rx.New(selectDraft{})
	rx.WatchSync(ctx, func(t *rx.Track) {
		options.Get(t)
		version.Set(version.Peek() + 1)
	})
	return h.ForSlice(func(t *rx.Track) []int { return []int{version.Get(t)} },
		func(i int) int { return i }, func(a, b int) bool { return a == b },
		func(ctx context.Context, _ rx.Read[int], _ rx.Read[int]) h.Node {
			return build(ctx, options.Peek(), draft)
		})
}

// preserveDraft follows the actual popup state, including Escape, Tab and a
// completed selection. Late results must never reopen a dismissed popup.
func (l *comboList) preserveDraft(ctx context.Context, draft *rx.Signal[selectDraft], disabled rx.Getter[bool], items []h.Item) []h.Item {
	if draft == nil {
		return items
	}
	cb := l.cb
	prev := draft.Peek()
	if !orFalse(disabled, rx.Untracked()) {
		if prev.open || l.multi {
			cb.QuerySignal().Set(prev.query)
		}
		if prev.open {
			cb.Show()
			if idx := slices.IndexFunc(l.options, func(op Option) bool { return op.Value == prev.active }); prev.active != "" && idx >= 0 && !l.options[idx].Disabled && slices.Contains(cb.Filtered(rx.Untracked()), idx) {
				cb.ActiveIndexSignal().Set(idx)
			}
		}
		if prev.focused {
			items = append(items, h.OnMount(func(_ context.Context, ref *h.ElRef) { ref.Focus() }))
		}
	}
	focus := func(v bool) {
		d := draft.Peek()
		d.focused = v
		draft.Set(d)
	}
	rx.WatchSync(ctx, func(t *rx.Track) {
		d := selectDraft{query: cb.Query(t), open: cb.OpenSignal().Get(t), focused: draft.Peek().focused && !orFalse(disabled, t)}
		if idx := cb.ActiveIndex(t); idx >= 0 && idx < len(l.options) {
			d.active = l.options[idx].Value
		}
		draft.Set(d)
	})
	return append(items, h.OnFocus(func(h.Event) { focus(true) }), h.OnBlur(func(h.Event) { focus(false) }),
		h.OnInput(func(h.Event) { focus(true) }))
}

func (l *comboList) unavailable(t *rx.Track) bool {
	return orFalse(l.loading, t) || orFalse(l.loadError, t)
}

// panel is the popup list and the status text that announces an empty result.
func (l *comboList) panel(ctx context.Context, options []a11y.ComboboxOption) h.Node {
	cb := l.cb
	width := rx.New(0.0)
	rx.WatchSync(ctx, func(t *rx.Track) {
		// Input and arrow keys can highlight an option even after a request
		// started. Only mounted options may be active descendants.
		if l.unavailable(t) && cb.ActiveIndex(t) >= 0 {
			cb.ActiveIndexSignal().Set(-1)
		}
	})
	hang := func(anchor *h.ElRef) *a11y.PositionedOverlay {
		return a11y.PositionOverlay(ctx, anchor, &l.popup, a11y.PositionOptions{Placement: a11y.BottomStart, Offset: ds.Pixels("--fw-space-2xs"), Padding: ds.Pixels("--fw-space-sm"), Flip: true, Shift: true})
	}
	box := &l.field
	if l.box != nil {
		box = l.box
	}
	across := hang(box)
	down := across
	if l.under != nil {
		down = hang(l.under)
	}
	place := func() {
		across.Update()
		if down != across {
			down.Update()
		}
	}
	// Typing changes the popup's height, and the arrow keys can leave the
	// highlighted option outside its scroll box.
	follow := func(run func()) { rx.After(ctx, 0, run) }
	rx.WatchSync(ctx, func(t *rx.Track) {
		cb.Filtered(t)
		if l.moves != nil {
			l.moves(t)
		}
		follow(place)
	})
	rx.WatchSync(ctx, func(t *rx.Track) {
		if i := cb.ActiveIndex(t); i >= 0 {
			follow(func() { l.popup.Find("#" + cb.OptionID(i)).ScrollIntoView(h.ScrollOpts{Block: "nearest"}) })
		}
	})
	empty := func(t *rx.Track) bool {
		return cb.OpenSignal().Get(t) && len(cb.Filtered(t)) == 0 && !l.unavailable(t)
	}
	filtered := func(t *rx.Track) []int {
		if l.unavailable(t) {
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
	tr := l.common.Transition(ds.FadeTrans)
	// Native rendering has no visual exit. A closed popup must disappear
	// synchronously for headless consumers.
	if runtime.GOOS != "js" {
		tr = anim.Transition{}
	}
	list := anim.Presence(cb.OpenSignal().Get, tr, func(_ context.Context, phase rx.Read[anim.Phase]) h.Node {
		items := []h.Item{cMenuPanel.Sheet(), cb.Listbox(), h.Ref(&l.popup), css.BindPx("--c-pop-x", across.X), css.BindPx("--c-pop-y", down.Y), css.BindPx("--c-pop-w", width.Get),
			// A press in the list must not move focus, or the field would close it
			// before the click lands.
			h.On("mousedown", func(h.Event) {}, h.Prevent()),
			h.OnMount(func(mountCtx context.Context, _ *h.ElRef) {
				width.Set(box.BoundingRect().Width)
				place()
				rx.WatchSync(mountCtx, func(t *rx.Track) {
					if phase.Get(t) == anim.PhaseEntered {
						place()
					}
				})
			})}
		if l.multi {
			items = append(items, h.Aria("multiselectable", "true"))
		}
		items = append(items, h.If(func(t *rx.Track) bool { return l.loading != nil && l.loading(t) }, func(context.Context) h.Node {
			return h.Li(cOptNone.Sheet(), h.Role("presentation"), Msg("kit.searching").Node(ctx))
		}), h.If(func(t *rx.Track) bool { return !orFalse(l.loading, t) && orFalse(l.loadError, t) }, func(context.Context) h.Node {
			return h.Li(cOptNone.Sheet(), h.Role("presentation"), l.loadErrorText.Node(ctx), Button(ctx, ButtonOpts{Common: Common{Size: SizeSm}, Label: Msg("kit.retry"), Variant: Ghost, OnClick: l.retry}))
		}))
		items = append(items, h.ForSlice(filtered, func(i int) int { return i }, func(a, b int) bool { return a == b }, row),
			h.If(empty, func(context.Context) h.Node {
				return h.Li(cOptNone.Sheet(), h.Role("presentation"), l.noResults.Node(ctx))
			}))
		return h.Ul(append(items, h.BindBoolAttr("inert", func(t *rx.Track) bool { return phase.Get(t) == anim.PhaseExiting }), h.BindAttr("aria-hidden", func(t *rx.Track) string {
			if phase.Get(t) == anim.PhaseExiting {
				return "true"
			}
			return ""
		}))...)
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
