package widgets

import (
	"context"
	"slices"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// SortableListOpts controls a list whose order is owned by the caller. The
// callback reports a proposed move; callers commit by rendering the new order.
type SortableListOpts[T any] struct {
	kit.Common
	Label       kit.Text
	Items       []T
	Empty       kit.Text
	Key         func(T) string
	Card        func(context.Context, T) h.Node
	HandleLabel func(T) kit.Text
	OnMove      func(from, to int)
	Announce    func(item T, position, total int) kit.Text
}

var sortableListStyle = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("display: flex; flex-direction: column; gap: var(--fw-space-xs); min-width: 0; margin: 0; padding: 0; list-style: none"))
}}

var sortableRowStyle = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("display: flex; align-items: center; gap: var(--fw-space-sm); min-width: 0; padding: var(--fw-space-xs) var(--fw-space-sm); border: var(--fw-line-subtle); border-radius: var(--fw-radius-md); background: var(--fw-surface); color: var(--fw-fg); overflow-wrap: break-word"), ds.FocusRing, ds.Touch(), motion(css.Transition("var(--fw-transition-fill)")), css.AttrSel(`[data-moving="true"]`, css.Decls("border-color: var(--fw-focus); background: var(--fw-accent-tint)")))
}}

var sortableHandleStyle = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("display: inline-flex; flex: none; align-items: center; justify-content: center; min-width: var(--fw-touch-target); min-height: var(--fw-touch-target); padding: 0 var(--fw-space-xs); border: var(--fw-line-subtle); border-radius: var(--fw-radius-sm); background: var(--fw-surface); color: var(--fw-fg); cursor: grab; touch-action: none"), ds.FocusRing, css.AttrSel(`[aria-pressed="true"]`, css.Decls("background: var(--fw-accent-tint); color: var(--fw-blue)")), css.AttrSel(`[aria-disabled="true"]`, css.Decls(disabledLook)))
}}

// SortableList renders reorder handles that work with pointer and keyboard.
// Space starts a keyboard move, arrows choose a position, Enter commits, and
// Escape or pointer cancellation restores the original order and focus.
func SortableList[T any](ctx context.Context, o SortableListOpts[T]) h.Node {
	if ds.Dev {
		warn("SortableList", o.Common, sortableListProblems(o))
	}
	active := rx.New(-1)
	target := rx.New(-1)
	pointer := rx.New(-1)
	refs := make([]*h.ElRef, len(o.Items))
	for i := range refs {
		refs[i] = &h.ElRef{}
	}
	announce := rx.New("")
	id := o.ElementID(ctx, "sortable-list")
	cancel := func(from int) {
		active.Set(-1)
		target.Set(-1)
		pointer.Set(-1)
		if from >= 0 && from < len(refs) {
			refs[from].Focus()
		}
	}
	commit := func(from, to int) {
		if from < 0 || from >= len(o.Items) || to < 0 || to >= len(o.Items) || from == to {
			cancel(from)
			return
		}
		if o.OnMove != nil {
			o.OnMove(from, to)
		}
		message := kit.Msg("wg.board.announceList", i18n.Str("item", sortableKey(o, o.Items[from])), i18n.Int("position", to+1), i18n.Int("total", len(o.Items)))
		if o.Announce != nil {
			message = o.Announce(o.Items[from], to+1, len(o.Items))
		}
		announce.Set(message.Resolve(ctx))
		active.Set(-1)
		target.Set(-1)
		pointer.Set(-1)
		if to >= 0 && to < len(refs) {
			refs[to].Focus()
		}
	}
	list := []h.Item{sortableListStyle.Sheet(), h.Role("list"), o.Label.Attr(ctx, "aria-label")}
	list = append(list, h.OnPointerCancel(func(h.Event) { cancel(active.Peek()) }))
	if len(o.Items) == 0 {
		empty := o.Empty
		if empty.Zero() {
			empty = kit.Msg("wg.nodata")
		}
		list = append(list, h.Li(empty.Node(ctx)))
	}
	for i, item := range o.Items {
		i, item := i, item
		itemName := ""
		if o.Key != nil {
			itemName = o.Key(item)
		}
		label := kit.Msg("wg.board.moveItem", i18n.Str("item", itemName))
		if o.HandleLabel != nil {
			label = o.HandleLabel(item)
		}
		handle := []h.Item{sortableHandleStyle.Sheet(), h.Type("button"), h.ID(id + "-item-" + strconv.Itoa(i) + "-move"), h.Ref(refs[i]), label.Attr(ctx, "aria-label"), h.DisabledIf(o.IsDisabled),
			h.OnPointerDown(func(e h.Event) {
				if o.IsDisabled(rx.Untracked()) || e.Button() != 0 {
					return
				}
				e.PreventDefault()
				active.Set(i)
				target.Set(i)
				pointer.Set(e.PointerID())
				refs[i].SetPointerCapture(e.PointerID())
			}), h.T("⠿"),
			h.OnPointerMove(func(e h.Event) {
				if active.Peek() < 0 || pointer.Peek() != e.PointerID() {
					return
				}
				at := len(refs) - 1
				for j, ref := range refs {
					r := ref.BoundingRect()
					if e.ClientY() < r.Top+r.Height/2 {
						at = j
						break
					}
				}
				target.Set(at)
			}),
			h.OnPointerUp(func(e h.Event) {
				if active.Peek() >= 0 && pointer.Peek() == e.PointerID() {
					commit(active.Peek(), target.Peek())
				}
			}),
			h.OnPointerCancel(func(h.Event) { cancel(active.Peek()) }),
			h.OnKeyDown(func(e h.Event) {
				if o.IsDisabled(rx.Untracked()) {
					return
				}
				from := active.Peek()
				if from < 0 && (e.Key() == " " || e.Key() == "Spacebar") {
					e.PreventDefault()
					active.Set(i)
					target.Set(i)
					return
				}
				if from < 0 {
					return
				}
				switch e.Key() {
				case "ArrowDown", "ArrowRight":
					e.PreventDefault()
					target.Set(sortableMoveIndex(len(o.Items), target.Peek(), 1))
				case "ArrowUp", "ArrowLeft":
					e.PreventDefault()
					target.Set(sortableMoveIndex(len(o.Items), target.Peek(), -1))
				case "Enter":
					e.PreventDefault()
					commit(from, target.Peek())
				case "Escape":
					e.PreventDefault()
					cancel(from)
				}
			}),
			h.BindAttr("aria-pressed", func(t *rx.Track) string { return strconv.FormatBool(active.Get(t) == i) }),
		}
		card := h.Fragment()
		if o.Card != nil {
			card = o.Card(ctx, item)
		}
		list = append(list, h.Li(sortableRowStyle.Sheet(), h.OnPointerUp(func(h.Event) {
			if active.Peek() >= 0 {
				commit(active.Peek(), i)
			}
		}), h.BindAttr("data-moving", func(t *rx.Track) string {
			if target.Get(t) == i {
				return "true"
			}
			return "false"
		}), h.Button(handle...), h.Div(card)))
	}
	list = append(list, h.Li(ds.SrOnly, h.Attr("aria-live", "polite"), h.Text(func(t *rx.Track) string { return announce.Get(t) })))
	return o.Themed(h.Ul(append(box(ctx, o.Common, id, sortableListStyle.Sheet()), list...)...), true)
}

func sortableListProblems[T any](o SortableListOpts[T]) []string {
	p := named(o.Label, o.AriaLabel)
	if o.Key == nil {
		p = append(p, "Key is nil")
	}
	if o.Card == nil {
		p = append(p, "Card is nil")
	}
	if o.HandleLabel == nil {
		p = append(p, "HandleLabel is nil")
	}
	if o.OnMove == nil {
		p = append(p, "OnMove is nil")
	}
	if o.Key != nil {
		ids := make([]string, len(o.Items))
		for i, item := range o.Items {
			ids[i] = o.Key(item)
		}
		p = append(p, duplicated("SortableList item", ids)...)
	}
	return p
}

func sortableMoveIndex(n, from, delta int) int {
	if n <= 0 || from < 0 || from >= n {
		return -1
	}
	return max(0, min(n-1, from+delta))
}

func sortableKey[T any](o SortableListOpts[T], item T) string {
	if o.Key == nil {
		return ""
	}
	return o.Key(item)
}

func sortableMoved[T any](items []T, from, to int) []T {
	if from < 0 || from >= len(items) || to < 0 || to >= len(items) || from == to {
		return slices.Clone(items)
	}
	out := slices.Clone(items)
	item := out[from]
	out = slices.Delete(out, from, from+1)
	out = slices.Insert(out, to, item)
	return out
}
