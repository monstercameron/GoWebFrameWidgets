package widgets

import (
	"context"
	"slices"
	"strconv"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// ListItem is one entry of a List.
type ListItem struct {
	ID       string
	Label    kit.Text
	Text     kit.Text // a second, quieter line
	Meta     kit.Text // at the far end, such as a count or a date
	Icon     string   // a glyph, drawn as text; for a drawn icon use Leading with Icon
	Disabled bool
	Leading  func(context.Context) h.Node // noninteractive content before the label
	Trailing func(context.Context) h.Node // noninteractive content after the label
}

// ListOpts parameterises List.
type ListOpts struct {
	kit.Common
	Label      kit.Text // names the list for screen readers
	Items      []ListItem
	Selection  SelectMode
	Selected   *rx.Signal[[]string] // the chosen items' IDs; nil keeps them inside
	Dense      bool
	Divided    bool // a rule between items
	Bordered   bool // a frame around the list
	ItemGap    *Gap // token spacing between the selection mark, leading content, label and metadata
	Empty      kit.Text
	NoLoop     bool // the arrow keys stop at the first and last item
	OnSelect   func(ids []string)
	OnActivate func(id string)           // Enter or a double click on an item
	Limit      int                       // rows shown while closed; 0 shows every row
	MoreLabel  func(hidden int) kit.Text // nil reads "Show {count} more" in the locale
	LessLabel  kit.Text                  // zero reads "Show less"
	Open       *rx.Signal[bool]          // whether the rows past Limit show; nil keeps it inside
	OnToggle   func(open bool)           // the user opened or closed the rows past Limit
}

var (
	listStyle = ds.Lazy{Build: func() css.Sheet {
		return kit.SizedSheet(css.Decls("display: flex; flex-direction: column; min-width: 0; margin: 0; padding: 0; list-style: none; font-size: var(--c-text); color: var(--fw-fg); --w-cell: var(--fw-space-xs)"),
			css.AttrSel(`[data-dense="true"]`, css.Decls("--w-cell: var(--fw-space-2xs)")),
			css.AttrSel(`[data-bordered="true"]`, css.Decls("border: var(--fw-line-subtle); border-radius: var(--fw-radius-md)")))
	}}
	listItem = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; align-items: center; gap: var(--fw-space-sm); min-width: 0; padding: var(--w-cell) var(--fw-space-sm); text-align: start; overflow-wrap: break-word"),
			css.AttrSel(`[data-item-gap="none"]`, css.Decls("gap: 0")), css.AttrSel(`[data-item-gap="xs"]`, css.Decls("gap: var(--fw-space-xs)")), css.AttrSel(`[data-item-gap="sm"]`, css.Decls("gap: var(--fw-space-sm)")), css.AttrSel(`[data-item-gap="md"]`, css.Decls("gap: var(--fw-space-md)")), css.AttrSel(`[data-item-gap="lg"]`, css.Decls("gap: var(--fw-space-lg)")), css.AttrSel(`[data-item-gap="xl"]`, css.Decls("gap: var(--fw-space-xl)")), css.AttrSel(`[data-item-gap="links"]`, css.Decls("gap: var(--fw-space-links)")),
			motion(css.Transition("var(--fw-transition-fill)")),
			css.AttrSel(`[data-divided="true"]`, css.Decls("border-bottom: var(--fw-line-subtle)")),
			css.AttrSel(`[aria-disabled="true"]`, css.Decls(disabledLook)), ds.FocusRing,
			css.FocusVisible(css.Decls("outline-offset: calc(-1 * var(--fw-focus-width))")), ds.Touch())
	}}
	// listCapped is added to the rows past a limit, so the hidden attribute wins over the row's display.
	listCapped = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.AttrSel(`[hidden]`, css.Decls("display: none")))
	}}
	// listPick is added to the items of a list that can be chosen from.
	listPick = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("cursor: pointer"), pointerHover(css.Decls("background: var(--fw-subtle-hover)")), css.AttrSel(`[aria-selected="true"]`, css.Decls("background: var(--fw-accent-tint)")))
	}}
	listMain = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; flex: 1; flex-direction: column; min-width: 0"))
	}}
	listMeta = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("flex: none; font-size: var(--fw-text-sm); color: var(--fw-muted); font-variant-numeric: tabular-nums"))
	}}
	listTick = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("flex: none; width: var(--fw-size-badge); text-align: center; font-weight: var(--fw-weight-bold); color: var(--fw-blue)"))
	}}
	listLeading = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: inline-flex; flex: none; align-items: center; min-width: 0"))
	}}
	listTrailing = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: inline-flex; flex: none; align-items: center; min-width: 0; justify-content: flex-end"))
	}}
)

// List is a vertical list of items. With Selection or OnActivate it is a
// listbox: one tab stop, the arrow keys, Home and End and a typed letter move
// between items, Space chooses, Enter activates, and Ctrl+A chooses every item
// of a multiple list.
func List(ctx context.Context, o ListOpts) h.Node {
	if ds.Dev {
		p := o.problems()
		if o.ItemGap != nil {
			p = append(p, unknownValue("ItemGap", *o.ItemGap, GapMD, GapNone, GapXS, GapSM, GapLG, GapXL, GapLinks)...)
		}
		warn("List", o.Common, p)
	}
	id := o.ElementID(ctx, "list")
	interactive := o.Selection != SelectNone || o.OnActivate != nil
	selected := sliceSignal(o.Selected)
	n := len(o.Items)
	refs := make([]*h.ElRef, n)
	for i := range refs {
		refs[i] = &h.ElRef{}
	}
	more := newShowMore(o.Open, o.Limit, o.OnToggle)
	reachable := func(i int) bool { return i >= 0 && i < n && !o.Items[i].Disabled }
	enabled := func(i int) bool { return reachable(i) && more.shown(i, rx.Untracked()) }
	first := slices.IndexFunc(o.Items, func(it ListItem) bool { return !it.Disabled })
	active := rx.New(max(first, 0))
	more.watch(ctx, func() {
		// The tab stop moves to the last row still shown.
		last := min(more.limit, n) - 1
		for last > 0 && !enabled(last) {
			last--
		}
		if active.Peek() >= more.limit {
			active.Set(max(last, 0))
		}
	})

	pick := func(ids []string) {
		selected.Set(ids)
		if o.OnSelect != nil {
			o.OnSelect(ids)
		}
	}
	choose := func(i int) {
		if o.IsDisabled(rx.Untracked()) || !enabled(i) {
			return
		}
		k := o.Items[i].ID
		now := selected.Peek()
		has := slices.Contains(now, k)
		switch {
		case o.Selection == SelectSingle && has:
		case o.Selection == SelectSingle:
			pick([]string{k})
		case o.Selection == SelectMultiple && has:
			pick(slices.DeleteFunc(slices.Clone(now), func(s string) bool { return s == k }))
		case o.Selection == SelectMultiple:
			pick(append(slices.Clone(now), k))
		}
	}
	activate := func(i int) {
		if o.OnActivate != nil && enabled(i) && !o.IsDisabled(rx.Untracked()) {
			o.OnActivate(o.Items[i].ID)
		}
	}
	move := func(from, step int) {
		for at, tried := from, 0; tried < n; tried++ {
			at += step
			if at < 0 || at >= n {
				if o.NoLoop {
					return
				}
				at = (at + n) % n
			}
			if enabled(at) {
				active.Set(at)
				refs[at].Focus()
				return
			}
		}
	}
	jump := func(i int) {
		if enabled(i) {
			active.Set(i)
			refs[i].Focus()
		}
	}
	typeahead := func(key string) bool {
		if len([]rune(key)) != 1 {
			return false
		}
		key = strings.ToLower(key)
		for step := 1; step <= n; step++ {
			at := (active.Peek() + step) % n
			if enabled(at) && strings.HasPrefix(strings.ToLower(o.Items[at].Label.Resolve(ctx)), key) {
				jump(at)
				return true
			}
		}
		return false
	}
	keys := h.OnKeyDown(func(e h.Event) {
		if e.CtrlKey() || e.MetaKey() || e.AltKey() {
			if o.Selection == SelectMultiple && (e.Key() == "a" || e.Key() == "A") && !o.IsDisabled(rx.Untracked()) {
				e.PreventDefault()
				var all []string
				for i, it := range o.Items {
					if enabled(i) {
						all = append(all, it.ID)
					}
				}
				pick(all)
			}
			return
		}
		handled := true
		switch e.Key() {
		case "ArrowDown":
			move(active.Peek(), 1)
		case "ArrowUp":
			move(active.Peek(), -1)
		case "Home":
			move(-1, 1)
		case "End":
			move(n, -1)
		case " ", "Spacebar":
			choose(active.Peek())
		case "Enter":
			choose(active.Peek())
			activate(active.Peek())
		default:
			handled = typeahead(e.Key())
		}
		if handled {
			e.PreventDefault()
		}
	})

	items := box(ctx, o.Common, id, listStyle.Sheet())
	items = append(items, h.Attr("data-dense", strconv.FormatBool(o.Dense)), h.Attr("data-bordered", strconv.FormatBool(o.Bordered)))
	items = append(items, more.rowsFocus()...)
	if o.ItemGap != nil {
		items = append(items, h.Attr("data-item-gap", string(*o.ItemGap)))
	}
	name := o.Label
	if !o.AriaLabel.Zero() {
		name = o.AriaLabel
	}
	if !name.Zero() {
		items = append(items, name.Attr(ctx, "aria-label"))
	}
	if interactive {
		items = append(items, h.Role("listbox"), keys)
		if o.Selection == SelectMultiple {
			items = append(items, h.Aria("multiselectable", "true"))
		}
	}
	if n == 0 {
		empty := o.Empty
		if empty.Zero() {
			empty = kit.Msg("wg.nodata")
		}
		items = append(items, h.Li(listItem.Sheet(), h.Role("presentation"), empty.Node(ctx)))
	}
	for i, it := range o.Items {
		i, it := i, it
		row := []h.Item{listItem.Sheet(), h.Attr("data-divided", strconv.FormatBool(o.Divided && i < n-1))}
		if o.ItemGap != nil {
			gap := string(*o.ItemGap)
			if gap == "" {
				gap = "md"
			}
			row = append(row, h.Attr("data-item-gap", gap))
		}
		if interactive {
			row = append(row, listPick.Sheet(), h.Role("option"), h.Ref(refs[i]), h.Attr("aria-disabled", strconv.FormatBool(it.Disabled)),
				h.BindAttr("tabindex", func(t *rx.Track) string {
					if reachable(i) && more.shown(i, t) && active.Get(t) == i {
						return "0"
					}
					return "-1"
				}),
				h.On("click", func(h.Event) {
					if !enabled(i) || o.IsDisabled(rx.Untracked()) {
						return
					}
					active.Set(i)
					if o.Selection != SelectNone {
						choose(i)
					} else {
						activate(i)
					}
				}),
				h.On("dblclick", func(h.Event) {
					if o.Selection != SelectNone {
						activate(i)
					}
				}),
				h.OnFocus(func(h.Event) {
					if enabled(i) {
						active.Set(i)
					}
				}))
			if o.Selection != SelectNone {
				row = append(row, h.BindAttr("aria-selected", flag(func(t *rx.Track) bool { return slices.Contains(selected.Get(t), it.ID) })))
			}
		}
		if o.Selection != SelectNone {
			row = append(row, h.Span(listTick.Sheet(), h.Aria("hidden", "true"), h.Text(func(t *rx.Track) string {
				if slices.Contains(selected.Get(t), it.ID) {
					return "✓"
				}
				return ""
			})))
		}
		if it.Leading == nil && it.Icon != "" {
			row = append(row, glyph(it.Icon))
		}
		if it.Leading != nil {
			row = append(row, h.Span(listLeading.Sheet(), it.Leading(ctx)))
		}
		row = append(row, h.Div(listMain.Sheet(), h.Span(it.Label.Node(ctx)), text(ctx, it.Text, "span", subStyle.Sheet())))
		if it.Trailing != nil {
			row = append(row, h.Span(listTrailing.Sheet(), it.Trailing(ctx)))
		} else {
			row = append(row, text(ctx, it.Meta, "span", listMeta.Sheet()))
		}
		if more.limit > 0 && i >= more.limit {
			row = append(row, listCapped.Sheet(), h.HiddenIf(func(t *rx.Track) bool { return !more.shown(i, t) }))
		}
		items = append(items, h.Li(row...))
	}
	moreButton := h.Fragment()
	if hidden := n - more.limit; more.limit > 0 && hidden > 0 {
		moreButton = more.control(ctx, o.Common, id, id, func(*rx.Track) int { return hidden }, o.MoreLabel, o.LessLabel)
	}
	return o.Themed(h.Div(colTight.Sheet(), h.Ul(items...), moreButton, hint(ctx, o.Common, id)), true)
}
