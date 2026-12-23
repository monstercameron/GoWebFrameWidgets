package kit

import (
	"context"
	"runtime"
	"slices"
	"sync"

	"github.com/monstercameron/GoWebFrameWerks/a11y"
	"github.com/monstercameron/GoWebFrameWerks/anim"
	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
)

// The type-ahead field and popup that Combobox, MultiSelect and the searchable
// Select share. a11y.Combobox keeps the query, the filtered options, the
// highlighted one and the keyboard. This adds options that change while the
// field is in use, and the popup: placed against the field so no scrolling or
// clipping parent cuts it off, with a message when nothing matches.

// comboView is one snapshot of the options and the a11y model made of them. Its
// fields do not change once the snapshot is published in comboList.view, so any
// goroutine that has it can read it.
type comboView struct {
	cb      *a11y.Combobox
	options []Option
	opts    []a11y.ComboboxOption // options in the language of the snapshot
	byValue map[string]int        // the first option with a value
	known   map[string]Text       // labels of chosen values that options no longer has
	stop    func()
}

// index finds an option by value; -1 when there is none.
func (v *comboView) index(value string) int {
	if i, ok := v.byValue[value]; ok {
		return i
	}
	return -1
}

// label is the name of a value: from the options, or for a chosen value from the
// options it was in before.
func (v *comboView) label(value string) (Text, bool) {
	if i := v.index(value); i >= 0 {
		return v.options[i].Label, true
	}
	label, ok := v.known[value]
	return label, ok
}

// comboList is one type-ahead control. The model copies its options (FW-064),
// so a new list means a new model. The control keeps the input element and the
// open popup in the document and only moves them to the new model: replacing a
// focused input would drop the focus, the caret and a composition.
//
// On a server and in tests a new list can arrive on another goroutine, also
// while the control is still being built. The options before view are set before
// start and never change, view holds immutable snapshots, and mu guards what the
// field follows.
type comboList struct {
	common  Common
	source  rx.Getter[[]Option]
	labels  func(context.Context, []Option) []a11y.ComboboxOption // nil is newComboOptions
	filter  func(a11y.ComboboxOption, string) bool
	choose  func(a11y.ComboboxOption)
	keep    func() []string     // the chosen values, whose labels outlive their options
	shown   func(string) string // the text for a value; nil when the query is only a filter
	value   *rx.Signal[string]  // with shown, the committed value
	multi   bool
	chosen  func(t *rx.Track, value string) bool // marks the chosen options
	loading rx.Getter[bool]

	loadError     rx.Getter[bool]
	loadErrorText Text
	noResults     Text
	optionLabel   func(Option) string
	optionContent func(context.Context, Option) h.Node
	retry         func()

	view *rx.Signal[*comboView]

	// Setting a signal can run a refresh on another goroutine, and callbacks can
	// come back here, so mu is never held during either.
	mu     sync.Mutex
	typed  bool   // the query is the user's, not the text of the value
	text   string // what the user typed, when typed
	edits  int    // counts the changes of typed and text
	synced string // the committed value the field last followed

	listID string
	field  h.ElRef  // the text input, and the box the popup hangs from unless box is set
	box    *h.ElRef // the frame whose edges the popup takes, when the input is only a part of it
	under  *h.ElRef // what the popup opens below or above, when that is more than box
	popup  h.ElRef
	moves  func(*rx.Track) // reads whatever resizes the box while the popup is open
}

// start makes the first model and follows the options and the language.
func (l *comboList) start(ctx context.Context) {
	if l.labels == nil {
		l.labels = newComboOptions
	}
	if l.shown != nil {
		l.follow(l.value.Peek())
	}
	locale := i18n.Locale(ctx)
	rx.WatchSync(ctx, func(t *rx.Track) {
		locale(t)
		l.refresh(ctx, l.source(t))
	})
	if l.shown != nil {
		l.settle()
		// Only a change of the committed value replaces the query, never a new
		// list of options.
		rx.WatchSync(ctx, func(t *rx.Track) {
			if l.follow(l.value.Get(t)) {
				l.revert()
			} else {
				l.settle()
			}
		})
	}
	if l.common.Disabled != nil {
		rx.WatchSync(ctx, func(t *rx.Track) {
			if l.common.Disabled(t) {
				l.close()
				l.revert()
			}
		})
	}
}

// refresh swaps the model for one with the new options. An open popup stays
// open and a closed one stays closed, so late results never reopen it.
func (l *comboList) refresh(ctx context.Context, options []Option) {
	next := &comboView{options: options, opts: l.labels(ctx, options), byValue: make(map[string]int, len(options)), stop: func() {}}
	for i, op := range options {
		if _, ok := next.byValue[op.Value]; !ok {
			next.byValue[op.Value] = i
		}
	}
	if owner, ok := rx.OwnerFromContext(ctx); ok {
		child := owner.NewChild()
		ctx, next.stop = rx.WithOwner(ctx, child), child.Dispose
	}
	next.cb = a11y.NewCombobox(ctx, a11y.ComboboxOptions{Options: next.opts, Filter: l.filter, OnSelect: func(op a11y.ComboboxOption) {
		l.note(false, "")
		l.choose(op)
		l.settle()
	}})
	if l.view == nil {
		l.listID = next.cb.ListboxID()
		l.view = rx.New(next)
		return
	}
	prev := l.view.Peek()
	if l.keep != nil {
		next.known = map[string]Text{}
		for _, v := range l.keep() {
			if label, ok := prev.label(v); ok {
				next.known[v] = label
			}
		}
	}
	next.cb.SelectedSignal().Set(prev.cb.SelectedSignal().Peek())
	next.cb.QuerySignal().Set(prev.cb.QuerySignal().Peek())
	next.cb.OpenSignal().Set(prev.cb.OpenSignal().Peek())
	l.view.Set(next)
	l.settle() // the value may have a new label
	if i := prev.cb.ActiveIndexSignal().Peek(); i >= 0 && i < len(prev.opts) {
		if i = next.index(prev.opts[i].Value); i >= 0 && !next.opts[i].Disabled && slices.Contains(next.cb.Filtered(rx.Untracked()), i) {
			next.cb.ActiveIndexSignal().Set(i)
		}
	}
	prev.stop()
}

// now is the current model.
func (l *comboList) now() *a11y.Combobox { return l.view.Peek().cb }

// at is the current model, followed by t.
func (l *comboList) at(t *rx.Track) *a11y.Combobox { return l.view.Get(t).cb }

func (l *comboList) isOpen(t *rx.Track) bool { return l.at(t).OpenSignal().Get(t) }

// query is the text in the field.
func (l *comboList) query() string { return l.now().QuerySignal().Peek() }

// label is the name of a value in the current snapshot.
func (l *comboList) label(t *rx.Track, value string) (Text, bool) {
	return l.view.Get(t).label(value)
}

// note records whether the query is the user's, and which text it is.
func (l *comboList) note(typed bool, text string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.typed, l.text = typed, text
	l.edits++
}

// noted is what note recorded last, with the number of that record.
func (l *comboList) noted() (typed bool, text string, edits int) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.typed, l.text, l.edits
}

// follow records the committed value that the field shows, and reports whether
// it is another one than before.
func (l *comboList) follow(value string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	changed := l.synced != value
	l.synced = value
	return changed
}

// settle puts the text that the field should have in the current model: what was
// typed, else the text of the value, or nothing when the query is only a filter.
// A new model, value or edit can come from another goroutine between the reads
// and the writes. Then it starts again, so the last one to finish leaves the
// field right.
func (l *comboList) settle() {
	for {
		view := l.view.Peek()
		typed, text, edits := l.noted()
		value := ""
		if l.shown != nil {
			value = l.value.Peek()
			view.cb.SelectedSignal().Set(value)
			if !typed {
				text = l.shown(value)
			}
		}
		view.cb.QuerySignal().Set(text)
		_, _, now := l.noted()
		if now == edits && view == l.view.Peek() && (l.shown == nil || value == l.value.Peek()) {
			return
		}
	}
}

// edit is text from the user.
func (l *comboList) edit(text string) {
	l.note(true, text)
	l.settle()
}

// revert drops what was typed: the field shows its value again, or nothing when
// the query is only a filter and the control was locked.
func (l *comboList) revert() {
	l.note(false, "")
	l.settle()
}

func (l *comboList) close() {
	l.now().Close()
	l.now().ActiveIndexSignal().Set(-1)
}

// input is a11y.Combobox.Input for a model that is swapped under it.
func (l *comboList) input() h.Item {
	return h.Items(h.Role("combobox"), h.Aria("autocomplete", "list"), h.Aria("controls", l.listID),
		h.BindAttr("aria-expanded", func(t *rx.Track) string { return cbState(l.isOpen(t)) }),
		h.BindAttr("aria-activedescendant", func(t *rx.Track) string {
			cb := l.at(t)
			if i := cb.ActiveIndex(t); i >= 0 && cb.OpenSignal().Get(t) && slices.Contains(cb.Filtered(t), i) {
				return cb.OptionID(i)
			}
			return ""
		}),
		h.BindValueFn(func(t *rx.Track) string { return l.at(t).Query(t) }, func(v string) {
			// Only the element writes here. Hydration does it without an input
			// event, for text typed before the client started.
			if v != l.query() {
				l.edit(v)
			}
		}),
		h.OnInput(func(e h.Event) {
			l.edit(e.Value())
			cb := l.now()
			cb.Show()
			cb.HandleKeyDown("Home") // highlight the first match
		}),
		h.OnKeyDown(func(e h.Event) {
			if !e.IsComposing() && !e.CtrlKey() && !e.MetaKey() && !e.AltKey() && l.now().HandleKeyDown(e.Key()) {
				e.PreventDefault()
			}
		}))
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

// liveOptions is an OptionsFn that reports mistakes in every new list.
func liveOptions(name string, c Common, label Text, get rx.Getter[[]Option]) rx.Getter[[]Option] {
	if !ds.Dev {
		return get
	}
	return func(t *rx.Track) []Option {
		rows := get(t)
		if len(rows) > 0 {
			warn(name, c, label, optionProblems(rows))
		}
		return rows
	}
}

func (l *comboList) unavailable(t *rx.Track) bool {
	return orFalse(l.loading, t) || orFalse(l.loadError, t)
}

// panel is the popup list and the status text that announces an empty result.
func (l *comboList) panel(ctx context.Context) h.Node {
	width := rx.New(0.0)
	rx.WatchSync(ctx, func(t *rx.Track) {
		// Input and arrow keys can highlight an option even after a request
		// started. Only mounted options may be active descendants.
		if l.unavailable(t) && l.at(t).ActiveIndex(t) >= 0 {
			l.now().ActiveIndexSignal().Set(-1)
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
		l.at(t).Filtered(t)
		if l.moves != nil {
			l.moves(t)
		}
		follow(place)
	})
	rx.WatchSync(ctx, func(t *rx.Track) {
		cb := l.at(t)
		if i := cb.ActiveIndex(t); i >= 0 {
			follow(func() { l.popup.Find("#" + cb.OptionID(i)).ScrollIntoView(h.ScrollOpts{Block: "nearest"}) })
		}
	})
	empty := func(t *rx.Track) bool {
		return l.isOpen(t) && len(l.at(t).Filtered(t)) == 0 && !l.unavailable(t)
	}
	// An option may carry content and listeners that cannot be compared, so a
	// new snapshot draws its rows again: the element ID in the key names both.
	type option struct {
		view  *comboView
		index int
	}
	matches := func(t *rx.Track) []option {
		if l.unavailable(t) {
			return nil
		}
		view := l.view.Get(t)
		filtered := view.cb.Filtered(t)
		out := make([]option, len(filtered))
		for i, idx := range filtered {
			out[i] = option{view, idx}
		}
		return out
	}
	row := func(ctx context.Context, item rx.Read[option], _ rx.Read[int]) h.Node {
		view, idx := item.Peek().view, item.Peek().index
		cb, opt := view.cb, view.opts[idx]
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
		if l.optionContent != nil {
			body = append([]h.Item{l.optionContent(ctx, view.options[idx])}, body...)
		}
		if l.optionLabel != nil {
			li = append(li, h.Aria("label", l.optionLabel(view.options[idx])))
		}
		return h.Li(append(li, body...)...)
	}
	tr := l.common.Transition(ds.FadeTrans)
	// Native rendering has no visual exit. A closed popup must disappear
	// synchronously for headless consumers.
	if runtime.GOOS != "js" {
		tr = anim.Transition{}
	}
	list := anim.Presence(l.isOpen, tr, func(_ context.Context, phase rx.Read[anim.Phase]) h.Node {
		items := []h.Item{cMenuPanel.Sheet(), h.ID(l.listID), h.Role("listbox"), h.Ref(&l.popup), css.BindPx("--c-pop-x", across.X), css.BindPx("--c-pop-y", down.Y), css.BindPx("--c-pop-w", width.Get),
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
		items = append(items, h.ForSlice(matches, func(o option) string { return o.view.cb.OptionID(o.index) }, func(a, b option) bool { return a == b }, row),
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
			ds.FocusRing, ds.TouchChip(), ds.TouchArea(), css.Disabled(css.Decls(ctlDisabled+"; background: none; color: var(--fw-muted)")))
	}}
)
