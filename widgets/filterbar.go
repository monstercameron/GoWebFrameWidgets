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

// FacetControl selects the control a FilterFacet is edited with.
type FacetControl string

const (
	// FacetButtons shows one toggle button per option. It is the default.
	FacetButtons FacetControl = ""
	// FacetSelect is a select for a Single facet, and a type-ahead with chips
	// for a facet that takes several values.
	FacetSelect FacetControl = "select"
	// FacetCombobox is a searchable select for a Single facet, and a type-ahead
	// with chips for a facet that takes several values. Use it for long lists.
	FacetCombobox FacetControl = "combobox"
)

// FilterFacetControl is the contract passed to a custom FilterFacet.Render callback.
type FilterFacetControl struct {
	ID     string
	Label  kit.Text
	Values rx.Getter[[]string]
	Set    func([]string)
}

// FilterFacet groups related values, such as owner or date range.
type FilterFacet struct {
	ID      string
	Label   kit.Text
	Options []FilterOption
	// OptionsFn supplies options that load or change and takes precedence over
	// Options. Existing state choices are kept even before their option arrives.
	OptionsFn rx.Getter[[]FilterOption]
	// Single allows at most one value. Choosing another replaces it, and every
	// control has a way back to no value.
	Single bool
	// Control is how the facet is edited; the zero value is a row of buttons.
	Control FacetControl
	// Render replaces the built-in control with a custom one (such as a range),
	// keeping the facet connected to state, drawer counts, chips and reset.
	Render func(context.Context, FilterFacetControl) h.Node
	// ChipLabel formats the chip label for a selected value in this facet.
	// When nil, the matching option's label is used, falling back to the raw value.
	ChipLabel func(context.Context, string) kit.Text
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
	// FilterBarFolded keeps the search field in reach and folds the facets into
	// a drawer behind a button that says how many are on. The search applies on
	// its own; the facets keep a draft until Apply, or apply at once with Live.
	FilterBarFolded FilterBarPreset = "folded"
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
	// Live makes every facet change in a FilterBarFolded drawer apply at once,
	// with no Apply and Cancel buttons.
	Live bool
	// ActiveView is the ID of the saved view in use; its button reads as pressed.
	ActiveView rx.Getter[string]
	// OnSaveView shows a named field and a "Save this view" button. It receives
	// the trimmed, non-empty name; the application reads State, which holds the
	// applied criteria, and stores it.
	OnSaveView func(name string)
	// OnForgetView adds a button beside each saved view, named after the view.
	OnForgetView func(id string)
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

// filterBarFoldedRow holds the search field and the drawer button on one line.
var filterBarFoldedRow = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("display: flex; align-items: end; gap: var(--fw-space-sm); min-width: 0"))
}}

// filterBarGrow lets the search field take the line and shrink below its text.
var filterBarGrow = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("flex: 1 1 0; min-width: 0"))
}}

// filterBarKeep keeps the drawer button at its own width.
var filterBarKeep = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("flex: none; max-width: 100%"))
}}

// filterBarField is the box of a facet edited with a select or type-ahead.
var filterBarField = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("min-width: 0; padding-block-start: var(--fw-space-xs); border-block-start: var(--fw-line-subtle)"))
}}

var filterBarColumn = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("display: flex; flex-direction: column; gap: var(--fw-space-sm); min-width: 0"))
}}

var filterBarView = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("display: inline-flex; align-items: center; gap: var(--fw-space-2xs); min-width: 0"))
}}

// FilterBar composes search, grouped facets, saved views and removable chips.
// Compact edits stay in a local draft until the visitor applies them. Folded
// keeps the search outside the drawer: it applies on its own and never touches
// the drawer's draft.
func FilterBar(ctx context.Context, o FilterBarOpts) h.Node {
	if ds.Dev {
		p := unknownValue("Preset", o.Preset, FilterBarInline, FilterBarCompact, FilterBarFolded)
		ids := make([]string, 0, len(o.Facets))
		for _, facet := range o.Facets {
			ids = append(ids, facet.ID)
			p = append(p, unknownValue("Control", facet.Control, FacetButtons, FacetSelect, FacetCombobox)...)
			if facet.OptionsFn != nil && len(facet.Options) > 0 {
				p = append(p, "facet "+strconv.Quote(facet.ID)+" sets both Options and OptionsFn; OptionsFn wins")
			}
		}
		p = append(p, duplicated("facet ID", ids)...)
		if o.Live && o.Preset != FilterBarFolded {
			p = append(p, "Live only applies to FilterBarFolded; set Preset to FilterBarFolded")
		}
		warn("FilterBar", o.Common, p)
	}
	state := filterBarStateSignal(o.State, FilterBarState{})
	draft := rx.NewEqual(cloneFilterBarState(state.Peek()), filterBarStateEqual)
	open := rx.New(false)
	compact := o.Preset == FilterBarCompact
	folded := o.Preset == FilterBarFolded
	// drafting means facet edits wait in the drawer's draft until Apply.
	drafting := compact || (folded && !o.Live)
	stateGet := func(t *rx.Track) FilterBarState {
		if drafting && open.Get(t) {
			return draft.Get(t)
		}
		return state.Get(t)
	}
	statePeek := func() FilterBarState {
		if drafting && open.Peek() {
			return draft.Peek()
		}
		return state.Peek()
	}
	// An external chip or saved view may prepare a draft before opening
	// the drawer. Only a normal trigger press starts from committed state.
	prepared := false
	change := func(next FilterBarState) {
		if drafting {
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
	search := kit.SearchField(ctx, kit.SearchFieldOpts{
		Common: searchCommon, Label: kit.Msg("wg.filterbar.query"), Value: querySignal, Clearable: true,
		OnInput: func(v string) {
			querySignal.Set(v)
			if folded {
				// The search applies on its own. The draft only learns the new
				// words, so its facet edits are neither lost nor applied.
				next := state.Peek()
				next.Query = v
				state.Set(next)
				if drafting {
					d := draft.Peek()
					d.Query = v
					draft.Set(d)
				}
				if o.OnChange != nil {
					o.OnChange(cloneFilterBarState(next))
				}
				return
			}
			next := statePeek()
			next.Query = v
			change(next)
		},
	})
	facets := func(ctx context.Context) []h.Item {
		var out []h.Item
		for _, facet := range o.Facets {
			if facet.ID != "" {
				out = append(out, filterBarFacetNode(ctx, o, id, facet, stateGet, statePeek, change))
			}
		}
		return out
	}
	views := func(ctx context.Context) h.Node {
		return filterBarViews(ctx, o, func(next FilterBarState) {
			if drafting {
				change(next)
				return
			}
			state.Set(next)
			querySignal.Set(next.Query)
			if o.OnChange != nil {
				o.OnChange(cloneFilterBarState(next))
			}
		})
	}
	hasViews := len(o.SavedViews) > 0 || o.OnSaveView != nil
	var drawer h.Node
	if compact || folded {
		var actions []h.Item
		var onOpenChange func(bool)
		if drafting {
			apply := o.ApplyLabel
			if apply.Zero() {
				apply = kit.Msg("wg.filterbar.apply")
			}
			cancel := o.CancelLabel
			if cancel.Zero() {
				cancel = kit.Msg("wg.filterbar.cancel")
			}
			applied := false
			actions = []h.Item{h.Div(filterBarRow.Sheet(),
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
			)}
			onOpenChange = func(isOpen bool) {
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
			}
		}
		var body func(context.Context) h.Node
		trigger := kit.Msg("wg.filterbar.open")
		drawerCommon := smaller(o.Common)
		drawerCommon.ID = id + "-drawer"
		if folded {
			trigger = filterBarFoldedLabel(ctx, state)
			drawerCommon.Attrs = append(drawerCommon.Attrs, filterBarKeep.Sheet())
			body = func(ctx context.Context) h.Node {
				items := append([]h.Item{filterBarColumn.Sheet()}, facets(ctx)...)
				if hasViews {
					items = append(items, views(ctx))
				}
				return h.Div(append(items, actions...)...)
			}
		} else {
			items := append(append([]h.Item{filterBarRow.Sheet(), search}, facets(ctx)...), actions...)
			body = func(context.Context) h.Node { return h.Div(items...) }
		}
		drawer = Drawer(ctx, DrawerOpts{SurfaceOpts: SurfaceOpts{
			Common: drawerCommon, Open: open, TriggerLabel: trigger, TriggerVariant: kit.Secondary,
			Title: label, Dismissible: true, KeepOnEscape: false, Body: body, OnOpenChange: onOpenChange,
		}})
	}
	switch {
	case folded:
		root = append(root, h.Div(filterBarFoldedRow.Sheet(), h.Div(filterBarGrow.Sheet(), search), drawer))
	case !compact:
		root = append(root, h.Div(append([]h.Item{filterBarRow.Sheet(), search}, facets(ctx)...)...))
	}
	if hasViews && !folded {
		root = append(root, views(ctx))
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
	facetByID := make(map[string]FilterFacet, len(o.Facets))
	for _, facet := range o.Facets {
		if facet.ID != "" {
			facetByID[facet.ID] = facet
		}
	}
	root = append(root, h.ForSlice(func(t *rx.Track) []FilterChoice { return stateGet(t).Choices },
		func(c FilterChoice) string { return c.Facet + "\x00" + c.Value },
		func(a, b FilterChoice) bool { return a == b },
		func(ctx context.Context, row rx.Read[FilterChoice], _ rx.Read[int]) h.Node {
			choice := row.Peek()
			removeLabel := kit.Fn(func(t *rx.Track) string {
				if facet, ok := facetByID[choice.Facet]; ok {
					if facet.ChipLabel != nil {
						return kit.Msg("wg.filterbar.remove", i18n.Str("label", facet.ChipLabel(ctx, choice.Value).Getter(ctx)(t))).Getter(ctx)(t)
					}
					var opts []FilterOption
					if facet.OptionsFn != nil {
						opts = facet.OptionsFn(t)
					} else {
						opts = facet.Options
					}
					for _, opt := range opts {
						if opt.ID == choice.Value {
							if !opt.RemoveLabel.Zero() {
								return opt.RemoveLabel.Getter(ctx)(t)
							}
							return kit.Msg("wg.filterbar.remove", i18n.Str("label", opt.Label.Getter(ctx)(t))).Getter(ctx)(t)
						}
					}
				}
				return kit.Msg("wg.filterbar.remove", i18n.Str("label", choice.Value)).Getter(ctx)(t)
			})
			return kit.Button(ctx, kit.ButtonOpts{Common: smaller(o.Common), Label: removeLabel, Variant: kit.Secondary, OnClick: func() {
				next := statePeek()
				next.Choices = filterBarWithout(next.Choices, choice.Facet, choice.Value)
				change(next)
				focusSearch()
			}})
		}))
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
		root = append(root, drawer)
	}
	return o.Themed(h.Div(root...), true)
}

// filterBarFoldedLabel names the folded bar's drawer button: "Filters", or
// "Filters, 2 on" once facets are applied. The search is not counted, since it
// is always in view.
func filterBarFoldedLabel(ctx context.Context, state *rx.Signal[FilterBarState]) kit.Text {
	none := kit.Msg("wg.filterbar.folded").Getter(ctx)
	count := func(t *rx.Track) int { return len(state.Get(t).Choices) }
	on := i18n.BindPlural(ctx, "wg.filterbar.on", func(t *rx.Track) float64 { return float64(count(t)) })
	return kit.Fn(func(t *rx.Track) string {
		n := count(t)
		if n == 0 {
			return none(t)
		}
		if s := on(t); s != "wg.filterbar.on" {
			return s
		}
		// No catalogue: the same English fallback Msg has.
		forms := Plurals("en")["wg.filterbar.on"]
		form := forms.Other
		if n == 1 {
			form = forms.One
		}
		return strings.ReplaceAll(form, "{count}", strconv.Itoa(n))
	})
}

// filterBarFacetNode renders one facet with its control. Every edit becomes a
// new state handed to change, so the drafting and live paths share one route.
func filterBarFacetNode(ctx context.Context, o FilterBarOpts, barID string, facet FilterFacet, stateGet func(*rx.Track) FilterBarState, statePeek func() FilterBarState, change func(FilterBarState)) h.Node {
	set := func(values []string) {
		next := statePeek()
		if slices.Equal(filterBarValues(next.Choices, facet.ID), values) {
			return
		}
		next.Choices = filterBarWith(next.Choices, facet.ID, values)
		change(next)
	}
	if facet.Render != nil {
		return h.Div(filterBarField.Sheet(), h.Role("group"), facet.Label.Attr(ctx, "aria-label"), facet.Render(ctx, FilterFacetControl{
			ID:     barID + "-facet-" + facet.ID,
			Label:  facet.Label,
			Values: func(t *rx.Track) []string { return filterBarValues(stateGet(t).Choices, facet.ID) },
			Set:    set,
		}))
	}
	liveOptions := func(t *rx.Track) []FilterOption {
		if facet.OptionsFn != nil {
			return facet.OptionsFn(t)
		}
		return facet.Options
	}
	if facet.Control == FacetButtons {
		button := func(ctx context.Context, option FilterOption) h.Node {
			common := smaller(o.Common)
			common.Attrs = []h.Item{h.BindAttr("aria-pressed", func(t *rx.Track) string {
				if filterBarHas(stateGet(t).Choices, facet.ID, option.ID) {
					return "true"
				}
				return "false"
			})}
			return kit.Button(ctx, kit.ButtonOpts{Common: common, Label: option.Label, Variant: kit.Ghost, OnClick: func() {
				next := statePeek()
				switch {
				case filterBarHas(next.Choices, facet.ID, option.ID):
					next.Choices = filterBarWithout(next.Choices, facet.ID, option.ID)
				case facet.Single:
					next.Choices = filterBarWith(next.Choices, facet.ID, []string{option.ID})
				default:
					next.Choices = append(next.Choices, FilterChoice{Facet: facet.ID, Value: option.ID})
				}
				change(next)
			}})
		}
		group := []h.Item{filterBarFacet.Sheet(), h.Role("group"), facet.Label.Attr(ctx, "aria-label")}
		if facet.OptionsFn != nil {
			group = append(group, h.ForSlice(liveOptions, func(opt FilterOption) string { return opt.ID }, nil,
				func(ctx context.Context, row rx.Read[FilterOption], _ rx.Read[int]) h.Node {
					opt := row.Peek()
					opt.Label = kit.Fn(func(t *rx.Track) string { return row.Get(t).Label.Getter(ctx)(t) })
					return button(ctx, opt)
				}))
		} else {
			for _, option := range facet.Options {
				group = append(group, button(ctx, option))
			}
		}
		return h.Div(group...)
	}
	toKitOptions := func(src []FilterOption) []kit.Option {
		out := make([]kit.Option, 0, len(src))
		for _, option := range src {
			out = append(out, kit.Option{Value: option.ID, Label: option.Label})
		}
		return out
	}
	common := smaller(o.Common)
	if facet.Single {
		one := rx.New(filterBarFirst(statePeek().Choices, facet.ID))
		rx.WatchSync(ctx, func(t *rx.Track) {
			if v := filterBarFirst(stateGet(t).Choices, facet.ID); one.Peek() != v {
				one.Set(v)
			}
		})
		sel := kit.SelectOpts{Common: common, Label: facet.Label, Value: one,
			Searchable: facet.Control == FacetCombobox, Clearable: true, Placeholder: kit.Msg("wg.filterbar.any"),
			OnChange: func(v string) {
				if v == "" {
					set(nil)
					return
				}
				set([]string{v})
			}}
		if facet.OptionsFn != nil {
			sel.OptionsFn = func(t *rx.Track) []kit.Option { return toKitOptions(facet.OptionsFn(t)) }
		} else {
			sel.Options = toKitOptions(facet.Options)
		}
		return h.Div(filterBarField.Sheet(), kit.Select(ctx, sel))
	}
	values := kit.NewList(filterBarValues(statePeek().Choices, facet.ID)...)
	rx.WatchSync(ctx, func(t *rx.Track) {
		if v := filterBarValues(stateGet(t).Choices, facet.ID); !slices.Equal(values.Peek(), v) {
			values.Set(v)
		}
	})
	ms := kit.MultiSelectOpts{Common: common, Label: facet.Label, Values: values, OnChange: set}
	if facet.OptionsFn != nil {
		ms.OptionsFn = func(t *rx.Track) []kit.Option { return toKitOptions(facet.OptionsFn(t)) }
	} else {
		ms.Options = toKitOptions(facet.Options)
	}
	return h.Div(filterBarField.Sheet(), kit.MultiSelect(ctx, ms))
}

// filterBarViews renders the saved views, each with an optional forget button,
// and the field that names and saves the current view.
func filterBarViews(ctx context.Context, o FilterBarOpts, restore func(FilterBarState)) h.Node {
	items := []h.Item{filterBarRow.Sheet()}
	if len(o.SavedViews) > 0 {
		items = append(items, h.Span(ds.Muted, kit.Msg("wg.filterbar.saved").Node(ctx)))
	}
	for _, view := range o.SavedViews {
		view := view
		common := smaller(o.Common)
		if o.ActiveView != nil {
			common.Attrs = []h.Item{h.BindAttr("aria-pressed", func(t *rx.Track) string {
				if o.ActiveView(t) == view.ID {
					return "true"
				}
				return "false"
			})}
		}
		button := kit.Button(ctx, kit.ButtonOpts{Common: common, Label: view.Label, Variant: kit.Ghost, OnClick: func() {
			restore(cloneFilterBarState(view.State))
			if o.OnSavedView != nil {
				o.OnSavedView(view.ID)
			}
		}})
		if o.OnForgetView == nil {
			items = append(items, button)
			continue
		}
		viewLabel := view.Label.Getter(ctx)
		forget := kit.Button(ctx, kit.ButtonOpts{Common: smaller(o.Common), Icon: "\u00d7", IconOnly: true, Variant: kit.Ghost,
			Label: kit.Fn(func(t *rx.Track) string {
				return kit.Msg("wg.filterbar.forget", i18n.Str("label", viewLabel(t))).Getter(ctx)(t)
			}),
			OnClick: func() { o.OnForgetView(view.ID) }})
		items = append(items, h.Span(filterBarView.Sheet(), button, forget))
	}
	if o.OnSaveView != nil {
		name, invalid := rx.New(""), rx.New(false)
		items = append(items,
			kit.TextField(ctx, kit.TextFieldOpts{Common: smaller(o.Common), Label: kit.Msg("wg.filterbar.viewname"), Value: name,
				Invalid: invalid.Get, Error: kit.Msg("wg.filterbar.nameerror"),
				OnInput: func(v string) {
					if strings.TrimSpace(v) != "" {
						invalid.Set(false)
					}
				}}),
			kit.Button(ctx, kit.ButtonOpts{Common: smaller(o.Common), Label: kit.Msg("wg.filterbar.save"), Variant: kit.Secondary, OnClick: func() {
				saved := strings.TrimSpace(name.Peek())
				if saved == "" {
					invalid.Set(true)
					return
				}
				invalid.Set(false)
				name.Set("")
				o.OnSaveView(saved)
			}}))
	}
	return h.Div(items...)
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

func filterBarValues(choices []FilterChoice, facet string) []string {
	var out []string
	for _, c := range choices {
		if c.Facet == facet {
			out = append(out, c.Value)
		}
	}
	return out
}

func filterBarFirst(choices []FilterChoice, facet string) string {
	if values := filterBarValues(choices, facet); len(values) > 0 {
		return values[0]
	}
	return ""
}

// filterBarWith replaces every value of one facet with values, keeping the
// other facets as they are.
func filterBarWith(choices []FilterChoice, facet string, values []string) []FilterChoice {
	out := make([]FilterChoice, 0, len(choices)+len(values))
	for _, c := range choices {
		if c.Facet != facet {
			out = append(out, c)
		}
	}
	for _, v := range values {
		out = append(out, FilterChoice{Facet: facet, Value: v})
	}
	return out
}
