package widgets

import (
	"context"
	"slices"
	"strconv"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/internal/feedback"
	"github.com/monstercameron/GoWebFrameWidgets/internal/query"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// FilterChoice is one selected value in a grouped FilterBar facet.
type FilterChoice struct {
	Facet string
	Value string
}

// FilterBarState is a typed, serializable snapshot of filter criteria. Scope is
// kept separate from facets so resetting filters never changes the surrounding
// account, workspace or household selection.
type FilterBarState struct {
	Query   string
	Scope   string
	Choices []FilterChoice
}

// NewFilterBarState creates a signal with value equality for the choice slice.
// Use it when callers want a saved filter state they can update in place.
func NewFilterBarState(initial FilterBarState) *rx.Signal[FilterBarState] {
	return rx.NewEqual(cloneFilterBarState(initial), filterBarStateEqual)
}

// EncodeQuery returns a stable query-string representation that applications
// can place in a URL. Repeated facet keys preserve multiple selections.
func (s FilterBarState) EncodeQuery() string {
	parts := make([]string, 0, len(s.Choices)+2)
	if s.Query != "" {
		parts = append(parts, "q="+query.Escape(s.Query))
	}
	if s.Scope != "" {
		parts = append(parts, "scope="+query.Escape(s.Scope))
	}
	choices := slices.Clone(s.Choices)
	slices.SortStableFunc(choices, func(a, b FilterChoice) int {
		if a.Facet < b.Facet {
			return -1
		}
		if a.Facet > b.Facet {
			return 1
		}
		if a.Value < b.Value {
			return -1
		}
		if a.Value > b.Value {
			return 1
		}
		return 0
	})
	for _, choice := range choices {
		if choice.Facet != "" && choice.Value != "" {
			parts = append(parts, query.Escape("facet."+choice.Facet)+"="+query.Escape(choice.Value))
		}
	}
	return strings.Join(parts, "&")
}

// ParseFilterBarQuery decodes a query string produced by EncodeQuery. It
// returns false for malformed escapes or facet entries with empty IDs.
func ParseFilterBarQuery(raw string) (FilterBarState, bool) {
	state := FilterBarState{}
	seenQuery, seenScope := false, false
	for _, part := range strings.Split(strings.TrimPrefix(raw, "?"), "&") {
		if part == "" {
			continue
		}
		rawKey, rawValue, _ := strings.Cut(part, "=")
		key, ok := query.Unescape(rawKey)
		if !ok {
			return FilterBarState{}, false
		}
		value, ok := query.Unescape(rawValue)
		if !ok {
			return FilterBarState{}, false
		}
		switch {
		case key == "q":
			if !seenQuery {
				state.Query, seenQuery = value, true
			}
		case key == "scope":
			if !seenScope {
				state.Scope, seenScope = value, true
			}
		case strings.HasPrefix(key, "facet."):
			facet := strings.TrimPrefix(key, "facet.")
			if facet == "" || value == "" {
				return FilterBarState{}, false
			}
			state.Choices = append(state.Choices, FilterChoice{Facet: facet, Value: value})
		}
	}
	return state, true
}

// FilterOption is a selectable value in a FilterFacet.
type FilterOption struct {
	ID          string
	Label       kit.Text
	RemoveLabel kit.Text
}

// FilterFacet groups related values, such as owner or date range.
type FilterFacet struct {
	ID      string
	Label   kit.Text
	Options []FilterOption
}

// FilterSavedView stores a typed filter snapshot under a stable caller ID.
type FilterSavedView struct {
	ID    string
	Label kit.Text
	State FilterBarState
}

// FilterBarPreset selects whether facets are always visible or collected behind
// a compact disclosure with explicit apply and cancel actions.
type FilterBarPreset string

const (
	// FilterBarInline keeps query and facets visible and applies each change.
	FilterBarInline FilterBarPreset = ""
	// FilterBarCompact keeps edits in a draft until Apply is activated.
	FilterBarCompact FilterBarPreset = "compact"
)

// FilterBarOpts configures a controlled search and facet bar.
type FilterBarOpts struct {
	kit.Common
	Label       kit.Text
	State       *rx.Signal[FilterBarState]
	Facets      []FilterFacet
	SavedViews  []FilterSavedView
	Preset      FilterBarPreset
	ScopeLabel  kit.Text
	ApplyLabel  kit.Text
	CancelLabel kit.Text
	ResetLabel  kit.Text
	OnChange    func(FilterBarState)
	OnApply     func(FilterBarState)
	OnCancel    func()
	OnSavedView func(string)
}

var filterBarStyle = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("display: flex; flex-direction: column; gap: var(--fw-space-sm); min-width: 0; max-width: 100%; padding: var(--fw-space-sm); border: var(--fw-line-subtle); border-radius: var(--fw-radius-md); background: var(--fw-surface)"))
}}

var filterBarRow = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("display: flex; flex-wrap: wrap; align-items: end; gap: var(--fw-space-sm); min-width: 0"))
}}

var filterBarFacet = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("display: flex; flex-wrap: wrap; align-items: center; gap: var(--fw-space-2xs); min-width: 0; padding-block-start: var(--fw-space-xs); border-block-start: var(--fw-line-subtle)"))
}}

// FilterBar composes search, grouped facets, saved views and removable chips.
// Compact edits stay in a local draft until the visitor applies them.
func FilterBar(ctx context.Context, o FilterBarOpts) h.Node {
	if ds.Dev {
		p := unknownValue("Preset", o.Preset, FilterBarInline, FilterBarCompact)
		ids := make([]string, 0, len(o.Facets))
		for _, facet := range o.Facets {
			ids = append(ids, facet.ID)
		}
		p = append(p, duplicated("facet ID", ids)...)
		warn("FilterBar", o.Common, p)
	}
	state := filterBarStateSignal(o.State, FilterBarState{})
	draft := rx.NewEqual(cloneFilterBarState(state.Peek()), filterBarStateEqual)
	open := rx.New(false)
	compact := o.Preset == FilterBarCompact
	stateGet := func(t *rx.Track) FilterBarState {
		if compact && open.Get(t) {
			return draft.Get(t)
		}
		return state.Get(t)
	}
	statePeek := func() FilterBarState {
		if compact && open.Peek() {
			return draft.Peek()
		}
		return state.Peek()
	}
	// An external chip or saved view may prepare a draft before opening
	// the drawer. Only a normal trigger press starts from committed state.
	prepared := false
	change := func(next FilterBarState) {
		if compact {
			draft.Set(cloneFilterBarState(next))
			if !open.Peek() {
				prepared = true
				open.Set(true)
			}
			return
		}
		state.Set(next)
		if o.OnChange != nil {
			o.OnChange(cloneFilterBarState(next))
		}
	}
	label := o.Label
	if label.Zero() {
		label = kit.Msg("wg.filterbar.label")
	}
	id := o.ElementID(ctx, "filterbar")
	root := append(o.MotionItems(), filterBarStyle.Sheet(), h.ID(id), h.Role("group"), label.Attr(ctx, "aria-label"))
	root = append(root, o.Attrs...)
	if !o.ScopeLabel.Zero() {
		root = append(root, h.Span(ds.Muted, o.ScopeLabel.Node(ctx)))
	}
	body := []h.Item{filterBarRow.Sheet()}
	querySignal := rx.New(statePeek().Query)
	queryRef := &h.ElRef{}
	focusOnSearch := false
	focusSearch := func() {
		focusOnSearch = !queryRef.IsConnected()
		if !focusOnSearch {
			queryRef.Focus()
		}
	}
	rx.WatchSync(ctx, func(t *rx.Track) {
		query := stateGet(t).Query
		if querySignal.Peek() != query {
			querySignal.Set(query)
		}
	})
	searchCommon := smaller(o.Common)
	searchCommon.Attrs = append(searchCommon.Attrs, h.Ref(queryRef), h.OnMount(func(context.Context, *h.ElRef) {
		if focusOnSearch {
			queryRef.Focus()
			focusOnSearch = false
		}
	}))
	body = append(body, kit.SearchField(ctx, kit.SearchFieldOpts{
		Common: searchCommon, Label: kit.Msg("wg.filterbar.query"), Value: querySignal, Clearable: true,
		OnInput: func(v string) {
			querySignal.Set(v)
			next := statePeek()
			next.Query = v
			change(next)
		},
	}))
	for _, facet := range o.Facets {
		facet := facet
		if facet.ID == "" {
			continue
		}
		group := []h.Item{filterBarFacet.Sheet(), h.Role("group"), facet.Label.Attr(ctx, "aria-label")}
		for _, option := range facet.Options {
			option := option
			selected := func(t *rx.Track) bool {
				return filterBarHas(stateGet(t).Choices, facet.ID, option.ID)
			}
			common := smaller(o.Common)
			common.Attrs = []h.Item{h.BindAttr("aria-pressed", func(t *rx.Track) string {
				if selected(t) {
					return "true"
				}
				return "false"
			})}
			group = append(group, kit.Button(ctx, kit.ButtonOpts{Common: common, Label: option.Label, Variant: kit.Ghost, OnClick: func() {
				next := statePeek()
				if filterBarHas(next.Choices, facet.ID, option.ID) {
					next.Choices = filterBarWithout(next.Choices, facet.ID, option.ID)
				} else {
					next.Choices = append(next.Choices, FilterChoice{Facet: facet.ID, Value: option.ID})
				}
				change(next)
			}}))
		}
		body = append(body, h.Div(group...))
	}
	if !compact {
		root = append(root, h.Div(body...))
	}
	if len(o.SavedViews) > 0 {
		views := []h.Item{filterBarRow.Sheet(), h.Span(ds.Muted, kit.Msg("wg.filterbar.saved").Node(ctx))}
		for _, view := range o.SavedViews {
			view := view
			views = append(views, kit.Button(ctx, kit.ButtonOpts{Common: smaller(o.Common), Label: view.Label, Variant: kit.Ghost, OnClick: func() {
				next := cloneFilterBarState(view.State)
				if compact {
					change(next)
				} else {
					state.Set(next)
					querySignal.Set(next.Query)
					if o.OnChange != nil {
						o.OnChange(cloneFilterBarState(next))
					}
				}
				if o.OnSavedView != nil {
					o.OnSavedView(view.ID)
				}
			}}))
		}
		root = append(root, h.Div(views...))
	}
	root = append(root, h.Div(filterBarRow.Sheet(), feedback.Enter(o.Common, func(t *rx.Track) bool {
		s := stateGet(t)
		return s.Query != "" || len(s.Choices) > 0
	}, "fade"), h.Span(ds.Muted, h.Text(func(t *rx.Track) string {
		s := stateGet(t)
		n := len(s.Choices)
		if s.Query != "" {
			n++
		}
		key := "wg.filterbar.active.other"
		if n == 1 {
			key = "wg.filterbar.active.one"
		}
		return kit.Msg(key, i18n.Str("n", strconv.Itoa(n))).Getter(ctx)(t)
	}))))
	for _, facet := range o.Facets {
		for _, option := range facet.Options {
			facet, option := facet, option
			root = append(root, h.If(func(t *rx.Track) bool { return filterBarHas(stateGet(t).Choices, facet.ID, option.ID) }, func(ctx context.Context) h.Node {
				removeLabel := option.RemoveLabel
				if removeLabel.Zero() {
					optionLabel := option.Label.Getter(ctx)
					removeLabel = kit.Fn(func(t *rx.Track) string {
						return kit.Msg("wg.filterbar.remove", i18n.Str("label", optionLabel(t))).Getter(ctx)(t)
					})
				}
				return kit.Button(ctx, kit.ButtonOpts{Common: smaller(o.Common), Label: removeLabel, Variant: kit.Secondary, OnClick: func() {
					next := statePeek()
					next.Choices = filterBarWithout(next.Choices, facet.ID, option.ID)
					change(next)
					focusSearch()
				}})
			}))
		}
	}
	reset := o.ResetLabel
	if reset.Zero() {
		reset = kit.Msg("wg.filterbar.reset")
	}
	root = append(root, h.If(func(t *rx.Track) bool {
		s := stateGet(t)
		return s.Query != "" || len(s.Choices) > 0
	}, func(ctx context.Context) h.Node {
		return kit.Button(ctx, kit.ButtonOpts{Common: smaller(o.Common), Label: reset, Variant: kit.Ghost, OnClick: func() {
			next := statePeek()
			next.Query = ""
			next.Choices = nil
			querySignal.Set("")
			change(next)
			focusSearch()
		}})
	}))
	if compact {
		apply := o.ApplyLabel
		if apply.Zero() {
			apply = kit.Msg("wg.filterbar.apply")
		}
		cancel := o.CancelLabel
		if cancel.Zero() {
			cancel = kit.Msg("wg.filterbar.cancel")
		}
		applied := false
		body = append(body, h.Div(filterBarRow.Sheet(),
			kit.Button(ctx, kit.ButtonOpts{Common: smaller(o.Common), Label: cancel, Variant: kit.Ghost, OnClick: func() { open.Set(false) }}),
			kit.Button(ctx, kit.ButtonOpts{Common: smaller(o.Common), Label: apply, OnClick: func() {
				next := cloneFilterBarState(draft.Peek())
				applied = true
				state.Set(next)
				open.Set(false)
				if o.OnApply != nil {
					o.OnApply(cloneFilterBarState(next))
				}
			}}),
		))
		drawerCommon := smaller(o.Common)
		drawerCommon.ID = id + "-drawer"
		root = append(root, Drawer(ctx, DrawerOpts{SurfaceOpts: SurfaceOpts{
			Common: drawerCommon, Open: open, TriggerLabel: kit.Msg("wg.filterbar.open"), TriggerVariant: kit.Secondary,
			Title: label, Dismissible: true, KeepOnEscape: false,
			Body: func(context.Context) h.Node { return h.Div(body...) },
			OnOpenChange: func(isOpen bool) {
				if isOpen {
					if !prepared {
						draft.Set(cloneFilterBarState(state.Peek()))
					}
					prepared = false
					return
				}
				// Close, Escape and Discard all reach this same callback.
				if applied {
					applied = false
					return
				}
				draft.Set(cloneFilterBarState(state.Peek()))
				if o.OnCancel != nil {
					o.OnCancel()
				}
			},
		}}))
	}
	return o.Themed(h.Div(root...), true)
}

func cloneFilterBarState(s FilterBarState) FilterBarState {
	s.Choices = slices.Clone(s.Choices)
	return s
}

func filterBarStateSignal(state *rx.Signal[FilterBarState], initial FilterBarState) *rx.Signal[FilterBarState] {
	if state != nil {
		return state
	}
	return NewFilterBarState(initial)
}

func filterBarStateEqual(a, b FilterBarState) bool {
	return a.Query == b.Query && a.Scope == b.Scope && slices.Equal(a.Choices, b.Choices)
}

func filterBarHas(choices []FilterChoice, facet, value string) bool {
	for _, c := range choices {
		if c.Facet == facet && c.Value == value {
			return true
		}
	}
	return false
}

func filterBarWithout(choices []FilterChoice, facet, value string) []FilterChoice {
	out := make([]FilterChoice, 0, len(choices))
	for _, c := range choices {
		if c.Facet != facet || c.Value != value {
			out = append(out, c)
		}
	}
	return out
}
