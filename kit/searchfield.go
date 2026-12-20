package kit

import (
	"context"
	"strconv"
	"time"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/internal/feedback"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
)

// SearchFieldOpts parameterises SearchField.
type SearchFieldOpts struct {
	Common
	Label          Text
	Value          *rx.Signal[string]
	Placeholder    Text
	Clearable      bool            // shows a translated clear button while there is text; Escape clears too
	Submit         bool            // shows a Search button beside the field
	Loading        rx.Getter[bool] // true while results are on their way: shows a spinner, sets aria-busy and announces it
	Debounce       time.Duration   // 0 searches only on Enter or the button; otherwise also after typing pauses this long
	MinLength      int             // searches below this rune count are suppressed; 0 preserves the current behavior
	OnInput        func(string)    // every edit, as the user types
	OnSearch       func(string)    // a search was asked for: Enter, the button, a typing pause, or clearing
	OnSearchReason func(string, SearchTrigger)
}

// SearchTrigger identifies the interaction that requested a search.
type SearchTrigger string

const (
	// SearchEnter means the user pressed Enter.
	SearchEnter SearchTrigger = "enter"
	// SearchButton means the user activated the submit button.
	SearchButton SearchTrigger = "button"
	// SearchDebounce means typing paused for the configured duration.
	SearchDebounce SearchTrigger = "debounce"
	// SearchClear means the user cleared the query.
	SearchClear SearchTrigger = "clear"
)

// SearchField renders a labelled search box in a search landmark. Typing,
// Enter, the optional button and the clear button all end in OnSearch, so the
// caller writes one handler.
func SearchField(ctx context.Context, o SearchFieldOpts) h.Node {
	if ds.Dev {
		warn("SearchField", o.Common, o.Label, o.problems())
	}
	if o.Value == nil {
		o.Value = rx.New("")
	}
	id := o.ElementID(ctx, "sr")
	// dirty is true while typing has not been searched yet, so a typing pause
	// that follows an Enter does not search the same words twice.
	dirty, composing := false, false
	search := func(reason SearchTrigger) {
		if composing || o.IsDisabled(rx.Untracked()) {
			return
		}
		dirty = false
		q := o.Value.Peek()
		if reason != SearchClear && len([]rune(q)) < o.MinLength {
			return
		}
		emit(o.OnSearch, q)
		if o.OnSearchReason != nil {
			o.OnSearchReason(q, reason)
		}
	}
	var pause func()
	if o.Debounce > 0 && (o.OnSearch != nil || o.OnSearchReason != nil) {
		pause = rx.Debounce(ctx, o.Debounce, func() {
			if dirty && !composing && !o.IsDisabled(rx.Untracked()) {
				search(SearchDebounce)
			}
		})
	}
	clear := func() {
		o.Value.Set("")
		emit(o.OnInput, "")
		search(SearchClear)
	}

	in := append(inputBase(ctx, id, o.Common, false, nil, false), h.Type("text"), h.Role("searchbox"), h.BindValue(o.Value),
		h.Attr("inputmode", "search"), h.Attr("enterkeyhint", "search"), h.AutoComplete("off"),
		h.OnInput(func(e h.Event) {
			emit(o.OnInput, e.Value())
			dirty = true
			if pause != nil && !e.IsComposing() && !composing && !o.IsDisabled(rx.Untracked()) {
				pause()
			}
		}),
		h.On("compositionstart", func(h.Event) { composing = true }),
		h.On("compositionend", func(h.Event) {
			composing = false
			dirty = true
			if pause != nil && !o.IsDisabled(rx.Untracked()) {
				pause()
			}
		}),
		h.OnKeyDown(func(e h.Event) {
			if composing || e.IsComposing() || o.IsDisabled(rx.Untracked()) {
				return
			}
			switch {
			case e.Key() == "Enter":
				if pause != nil {
					pause()
				}
				search(SearchEnter)
			case e.Key() == "Escape" && o.Clearable && o.Value.Peek() != "":
				e.PreventDefault()
				if pause != nil {
					pause()
				}
				clear()
			}
		}))
	if o.Clearable || o.Loading != nil {
		in = append(in, h.Attr("data-trail", "clear"))
	}
	if !o.Placeholder.Zero() {
		in = append(in, o.Placeholder.Attr(ctx, "placeholder"))
	}
	if o.Loading != nil {
		in = append(in, h.BindAttr("aria-busy", boolStr(o.Loading)))
	}
	in = append(in, o.Attrs...)

	loading := func(t *rx.Track) bool { return orFalse(o.Loading, t) }
	wrap := []h.Item{cWrapRel.Sheet(), cSearchGrow.Sheet(), feedback.Enter(o.Common, func(t *rx.Track) bool { return o.Value.Get(t) == "" }, "fade"), h.Input(in...)}
	if o.Loading != nil {
		wrap = append(wrap, h.If(loading, func(context.Context) h.Node {
			return h.Span(cSearchBusy.Sheet(), h.Aria("hidden", "true"), spinnerNode(SpinnerRing))
		}))
	}
	if o.Clearable {
		wrap = append(wrap, clearButton(ctx, id, o.Common, nil, func(t *rx.Track) bool { return o.Value.Get(t) != "" && !loading(t) }, clear))
	}
	row := []h.Item{cSearchRow.Sheet(), h.Div(wrap...)}
	if o.Submit {
		row = append(row, Button(ctx, ButtonOpts{Common: Common{ID: id + "-go", Size: o.Size, SizeFn: o.SizeFn, Disabled: o.Disabled, Mode: o.Mode},
			Label: Msg("kit.search"), Variant: Secondary, Busy: o.Loading, OnClick: func() {
				if pause != nil {
					pause()
				}
				search(SearchButton)
			}}))
	}
	parts := []h.Item{cField.Sheet(), h.Role("search")}
	if name := nameOf(o.AriaLabel, o.Label); !name.Zero() {
		parts = append(parts, name.Attr(ctx, "aria-label"))
	}
	parts = append(parts, fieldLabel(ctx, id, o.Label, false), h.Div(row...), descNode(ctx, id, o.Common))
	if o.MinLength > 0 {
		parts = append(parts, h.P(ds.Muted, h.Aria("live", "polite"), h.If(func(t *rx.Track) bool { q := o.Value.Get(t); return q != "" && len([]rune(q)) < o.MinLength }, func(context.Context) h.Node {
			return Msg("kit.search.short", i18n.Str("min", strconv.Itoa(o.MinLength))).Node(ctx)
		})))
	}
	if o.Loading != nil {
		// The spinner is silent, so the wait is announced politely.
		parts = append(parts, h.Div(ds.SrOnly, h.Aria("live", "polite"), h.If(loading, func(context.Context) h.Node { return Msg("kit.searching").Node(ctx) })))
	}
	parts = append(parts, feedback.Enter(o.Common, loading, "fade"))
	parts = append(parts, o.MotionItems()...)
	return o.Themed(h.Div(parts...), true)
}

var (
	cSearchRow = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; align-items: stretch; gap: var(--fw-space-xs)"))
	}}
	cSearchGrow = ds.Lazy{Build: func() css.Sheet { return css.Style(css.Decls("flex: 1; min-width: 0")) }}
	cSearchBusy = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("position: absolute; inset-inline-end: var(--fw-space-sm); display: grid; place-items: center; color: var(--fw-muted); pointer-events: none"))
	}}
)
