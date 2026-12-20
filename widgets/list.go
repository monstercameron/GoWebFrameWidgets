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
	Icon     string
	Disabled bool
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
	Empty      kit.Text
	NoLoop     bool // the arrow keys stop at the first and last item
	OnSelect   func(ids []string)
	OnActivate func(id string) // Enter or a double click on an item
}

var (
	listStyle = ds.Lazy{Build: func() css.Sheet {
		return sized("display: flex; flex-direction: column; min-width: 0; margin: 0; padding: 0; list-style: none; font-size: var(--c-text); color: var(--fw-fg); --w-cell: var(--fw-space-xs)",
			ds.Attr(`[data-dense="true"]`, "--w-cell: var(--fw-space-2xs)"),
			ds.Attr(`[data-bordered="true"]`, "border: var(--fw-line-subtle); border-radius: var(--fw-radius-md)"))
	}}
	listItem = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("display: flex; align-items: center; gap: var(--fw-space-sm); min-width: 0; padding: var(--w-cell) var(--fw-space-sm); text-align: start; overflow-wrap: break-word",
			motion(css.Transition("var(--fw-transition-fill)")),
			ds.Attr(`[data-divided="true"]`, "border-bottom: var(--fw-line-subtle)"),
			ds.Attr(`[aria-disabled="true"]`, disabledLook), ds.FocusRing,
			css.FocusVisible(ds.Decl("outline-offset: calc(-1 * var(--fw-focus-width))")...), ds.Touch())
	}}
	// listPick is added to the items of a list that can be chosen from.
	listPick = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("cursor: pointer", pointerHover("background: var(--fw-subtle-hover)"), ds.Attr(`[aria-selected="true"]`, "background: var(--fw-accent-tint)"))
	}}
	listMain = ds.Lazy{Build: func() css.Sheet { return ds.SX("display: flex; flex: 1; flex-direction: column; min-width: 0") }}
	listMeta = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("flex: none; font-size: var(--fw-text-sm); color: var(--fw-muted); font-variant-numeric: tabular-nums")
	}}
	listTick = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("flex: none; width: var(--fw-size-badge); text-align: center; font-weight: var(--fw-weight-bold); color: var(--fw-blue)")
	}}
)

// List is a vertical list of items. With Selection or OnActivate it is a
// listbox: one tab stop, the arrow keys, Home and End and a typed letter move
// between items, Space chooses, Enter activates, and Ctrl+A chooses every item
// of a multiple list.
func List(ctx context.Context, o ListOpts) h.Node {
	if ds.Dev {
		warn("List", o.Common, o.problems())
	}
	id := o.ElementID(ctx, "list")
	interactive := o.Selection != SelectNone || o.OnActivate != nil
	selected := sliceSignal(o.Selected)
	n := len(o.Items)
	refs := make([]*h.ElRef, n)
	for i := range refs {
		refs[i] = &h.ElRef{}
	}
	enabled := func(i int) bool { return i >= 0 && i < n && !o.Items[i].Disabled }
	first := slices.IndexFunc(o.Items, func(it ListItem) bool { return !it.Disabled })
	active := rx.New(max(first, 0))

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
				for _, it := range o.Items {
					if !it.Disabled {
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
		if interactive {
			row = append(row, listPick.Sheet(), h.Role("option"), h.Ref(refs[i]), h.Attr("aria-disabled", strconv.FormatBool(it.Disabled)),
				h.BindAttr("tabindex", func(t *rx.Track) string {
					if enabled(i) && active.Get(t) == i {
						return "0"
					}
					return "-1"
				}),
				h.On("click", func(h.Event) {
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
		if it.Icon != "" {
			row = append(row, glyph(it.Icon))
		}
		row = append(row, h.Div(listMain.Sheet(), h.Span(it.Label.Node(ctx)), text(ctx, it.Text, "span", subStyle.Sheet())), text(ctx, it.Meta, "span", listMeta.Sheet()))
		items = append(items, h.Li(row...))
	}
	return o.Themed(h.Div(colTight.Sheet(), h.Ul(items...), hint(ctx, o.Common, id)), true)
}
