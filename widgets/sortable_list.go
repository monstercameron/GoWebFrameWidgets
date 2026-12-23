package widgets

import (
	"context"
	"slices"
	"strconv"
	"sync"
	"sync/atomic"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// SortableListOpts controls a list whose order is owned by the caller. The
// callback reports a proposed move; callers commit by rendering the new order,
// or by publishing it through ItemsFn.
type SortableListOpts[T any] struct {
	kit.Common
	Label kit.Text
	// Items is the order to draw. The list is drawn again when the caller renders
	// a new order, so the focus and the live region do not survive it; use
	// ItemsFn for that.
	Items []T
	// ItemsFn overrides Items. Rows are keyed by Key, so a new order moves the
	// rows instead of drawing them again: the focused handle or button, and the
	// live region that announces the move, stay where they are, also when the
	// order arrives some time after OnMove. A grab that is under way follows its
	// item to the new position, and ends when the item is gone. Key is required.
	ItemsFn rx.Getter[[]T]
	Empty   kit.Text
	Key     func(T) string
	Card    func(context.Context, T) h.Node
	// HandleLabel names each move handle.
	HandleLabel func(T) kit.Text
	// MoveButtons adds a "Move up" and a "Move down" button beside each handle,
	// for people who cannot drag (WCAG 2.5.7). A button at an end of the list is
	// aria-disabled, and the focus moves to the other button when it gets there.
	MoveButtons bool
	// UpLabel and DownLabel name the buttons. The defaults name the item, in
	// every language of the catalogue.
	UpLabel   func(T) kit.Text
	DownLabel func(T) kit.Text
	OnMove    func(from, to int)
	Announce  func(item T, position, total int) kit.Text
}

var sortableListStyle = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("display: flex; flex-direction: column; gap: var(--fw-space-xs); min-width: 0; margin: 0; padding: 0; list-style: none"))
}}

var sortableRowStyle = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("display: flex; align-items: center; gap: var(--fw-space-sm); min-width: 0; padding: var(--fw-space-xs) var(--fw-space-sm); border: var(--fw-line-subtle); border-radius: var(--fw-radius-md); background: var(--fw-surface); color: var(--fw-fg); overflow-wrap: break-word"), ds.FocusRing, ds.Touch(), motion(css.Transition("var(--fw-transition-fill)")), css.AttrSel(`[data-moving="true"]`, css.Decls("border-color: var(--fw-focus); background: var(--fw-accent-tint)")), css.AttrSel(`[data-moves="true"]`, css.Decls("flex-wrap: wrap")))
}}

var sortableHandleStyle = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("display: inline-flex; flex: none; align-items: center; justify-content: center; min-width: var(--fw-touch-target); min-height: var(--fw-touch-target); padding: 0 var(--fw-space-xs); border: var(--fw-line-subtle); border-radius: var(--fw-radius-sm); background: var(--fw-surface); color: var(--fw-fg); cursor: grab; touch-action: none"), ds.FocusRing, css.AttrSel(`[aria-pressed="true"]`, css.Decls("background: var(--fw-accent-tint); color: var(--fw-blue)")), css.AttrSel(`[aria-disabled="true"]`, css.Decls(disabledLook)))
}}

// sortableMoveStyle is a move button: the handle's look, with a pointer instead
// of a grab and the browser's own touch handling.
var sortableMoveStyle = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("display: inline-flex; flex: none; align-items: center; justify-content: center; min-width: var(--fw-touch-target); min-height: var(--fw-touch-target); padding: 0 var(--fw-space-xs); border: var(--fw-line-subtle); border-radius: var(--fw-radius-sm); background: var(--fw-surface); color: var(--fw-fg); cursor: pointer"), ds.FocusRing, css.AttrSel(`[aria-disabled="true"]`, css.Decls(disabledLook)))
}}

// sortableCardStyle is a card in a row that wraps. Its basis does not follow the
// text, so all rows of a list have the same shape.
var sortableCardStyle = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("flex: 1 1 var(--fw-size-words); min-width: 0"))
}}

// The parts of a row that take the focus.
const (
	sortableHandle = iota
	sortableUp
	sortableDown
)

// sortableRow holds the elements of one row.
type sortableRow struct{ row, handle, up, down h.ElRef }

func (r *sortableRow) part(p int) *h.ElRef {
	switch p {
	case sortableUp:
		return &r.up
	case sortableDown:
		return &r.down
	}
	return &r.handle
}

// sortableFocus is the control that the focus belongs to: the item's key, and
// which part of its row.
type sortableFocus struct {
	key  string
	part int
}

// sortableEndPart is the part that takes the focus when part would be disabled
// at position at of n: the other move button, or the handle in a list of one.
func sortableEndPart(part, at, n int) int {
	switch {
	case part == sortableUp && at == 0, part == sortableDown && at == n-1:
		if n < 2 {
			return sortableHandle
		}
		return sortableUp + sortableDown - part
	}
	return part
}

// SortableList renders reorder handles that work with pointer and keyboard.
// Space starts a keyboard move, arrows choose a position, Enter commits, and
// Escape or pointer cancellation restores the original order and focus. With
// MoveButtons each row also has buttons that move it by one place. A drag near
// the edge of the nearest scrolling container, or of the window, scrolls it.
func SortableList[T any](ctx context.Context, o SortableListOpts[T]) h.Node {
	if ds.Dev {
		warn("SortableList", o.Common, sortableListProblems(o))
	}
	fn := o.ItemsFn != nil
	if fn && o.Key == nil {
		return h.Fragment()
	}
	items := func() []T { return o.Items }
	if fn {
		items = func() []T { return o.ItemsFn(rx.Untracked()) }
	}
	active := rx.New(-1)
	target := rx.New(-1)
	pointer := rx.New(-1)
	var rows []*sortableRow
	// On a server ItemsFn can report a new list on another goroutine while the rows
	// are drawn, and both sides use byKey.
	var keyed sync.Mutex
	byKey := map[string]*sortableRow{}
	if !fn {
		rows = make([]*sortableRow, len(o.Items))
		for i := range rows {
			rows[i] = &sortableRow{}
		}
	}
	rowFor := func(key string) *sortableRow {
		keyed.Lock()
		defer keyed.Unlock()
		r := byKey[key]
		if r == nil {
			r = &sortableRow{}
			byKey[key] = r
		}
		return r
	}
	rowAt := func(i int) *sortableRow {
		if !fn {
			return rows[i]
		}
		return rowFor(o.Key(items()[i]))
	}
	announce := rx.New("")
	id := o.ElementID(ctx, "sortable-list")
	scroll := newEdgeScroll(ctx)
	// Events write these two, and a new order reads them, which can come on the
	// goroutine that loaded the items.
	var grabbed atomic.Pointer[string]     // the key of the item being moved, with ItemsFn
	var want atomic.Pointer[sortableFocus] // the part that has the focus, or gets it back
	lastY := 0.0
	reset := func() {
		scroll.Stop()
		active.Set(-1)
		target.Set(-1)
		pointer.Set(-1)
	}
	// focusPart moves the focus to a part of the row at i, in a list that is
	// drawn again with each order.
	focusPart := func(i, part int) {
		if i < 0 || i >= len(rows) {
			return
		}
		if !o.MoveButtons {
			part = sortableHandle
		}
		rows[i].part(sortableEndPart(part, i, len(rows))).Focus()
	}
	cancel := func(from int) {
		reset()
		if from >= 0 && from < len(items()) {
			rowAt(from).handle.Focus()
		}
	}
	commit := func(from, to, part int) {
		list := items()
		if from < 0 || from >= len(list) || to < 0 || to >= len(list) || from == to {
			cancel(from)
			return
		}
		key := sortableKey(o, list[from])
		message := kit.Msg("wg.board.announceList", i18n.Str("item", key), i18n.Int("position", to+1), i18n.Int("total", len(list)))
		if o.Announce != nil {
			message = o.Announce(list[from], to+1, len(list))
		}
		reset()
		if fn {
			want.Store(&sortableFocus{key, part})
		}
		if o.OnMove != nil {
			o.OnMove(from, to)
		}
		announce.Set(message.Resolve(ctx))
		if !fn {
			focusPart(to, part)
		}
	}
	// retarget chooses the position under the pointer.
	retarget := func() {
		at := len(items()) - 1
		for j := range items() {
			r := rowAt(j).handle.BoundingRect()
			if lastY < r.Top+r.Height/2 {
				at = j
				break
			}
		}
		target.Set(at)
	}
	if fn {
		// Follow a new order: the grab stays with its item, rows that are gone
		// are forgotten, and the focus is put back when the move took it away.
		rx.WatchSync(ctx, func(t *rx.Track) {
			list := o.ItemsFn(t)
			at := make(map[string]int, len(list))
			for i, item := range list {
				at[o.Key(item)] = i
			}
			keyed.Lock()
			for key := range byKey {
				if _, ok := at[key]; !ok {
					delete(byKey, key)
				}
			}
			keyed.Unlock()
			if active.Peek() >= 0 {
				i, ok := 0, false
				if key := grabbed.Load(); key != nil {
					i, ok = at[*key]
				}
				if ok {
					target.Set(max(0, min(len(list)-1, target.Peek()+i-active.Peek())))
					active.Set(i)
				} else {
					reset()
				}
			}
			if want := want.Load(); want != nil {
				rx.AfterCommit(ctx, func() {
					i, ok := at[want.key]
					if !ok {
						return
					}
					r := rowFor(want.key)
					if !(focusLost() || holdsFocus(&r.row)) {
						return
					}
					r.part(sortableEndPart(want.part, i, len(at))).Focus()
				})
			}
		})
	}
	list := []h.Item{sortableListStyle.Sheet(), h.Role("list"), o.Label.Attr(ctx, "aria-label")}
	list = append(list, h.OnPointerCancel(func(h.Event) { cancel(active.Peek()) }))
	// build draws one row. pos is its position, now and after a new order.
	build := func(r *sortableRow, pos rx.Read[int], item func() T, label func(func(T) kit.Text) h.Item, card h.Node) h.Node {
		key := ""
		if o.Key != nil {
			key = o.Key(item())
		}
		partID := func(part string) h.Item {
			if !fn {
				return h.ID(id + "-item-" + strconv.Itoa(pos.Peek()) + "-" + part)
			}
			return h.BindAttr("id", func(t *rx.Track) string { return id + "-item-" + strconv.Itoa(pos.Get(t)) + "-" + part })
		}
		// remember notes where the focus is, so that a new order can give it back.
		remember := func(part int) []h.Item {
			if !fn {
				return nil
			}
			return []h.Item{h.OnFocus(func(h.Event) { want.Store(&sortableFocus{key, part}) })}
		}
		grab := func() {
			grabbed.Store(&key) // first, as a new order looks for it once active is set
			active.Set(pos.Peek())
			target.Set(pos.Peek())
		}
		handleLabel := func(v T) kit.Text {
			if o.HandleLabel != nil {
				return o.HandleLabel(v)
			}
			return kit.Msg("wg.board.moveItem", i18n.Str("item", sortableKey(o, v)))
		}
		handle := []h.Item{sortableHandleStyle.Sheet(), h.Type("button"), partID("move"), h.Ref(&r.handle), label(handleLabel), h.DisabledIf(o.IsDisabled),
			h.OnPointerDown(func(e h.Event) {
				if o.IsDisabled(rx.Untracked()) || e.Button() != 0 {
					return
				}
				e.PreventDefault()
				grab()
				pointer.Set(e.PointerID())
				r.handle.SetPointerCapture(e.PointerID())
			}), h.T("⠿"),
			h.OnPointerMove(func(e h.Event) {
				if active.Peek() < 0 || pointer.Peek() != e.PointerID() {
					return
				}
				lastY = e.ClientY()
				retarget()
				scroll.Move(&r.handle, lastY, retarget)
			}),
			h.OnPointerUp(func(e h.Event) {
				if active.Peek() >= 0 && pointer.Peek() == e.PointerID() {
					commit(active.Peek(), target.Peek(), sortableHandle)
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
					grab()
					return
				}
				if from < 0 {
					return
				}
				switch e.Key() {
				case "ArrowDown", "ArrowRight":
					e.PreventDefault()
					target.Set(sortableMoveIndex(len(items()), target.Peek(), 1))
				case "ArrowUp", "ArrowLeft":
					e.PreventDefault()
					target.Set(sortableMoveIndex(len(items()), target.Peek(), -1))
				case "Enter":
					e.PreventDefault()
					commit(from, target.Peek(), sortableHandle)
				case "Escape":
					e.PreventDefault()
					cancel(from)
				}
			}),
			h.BindAttr("aria-pressed", func(t *rx.Track) string { return strconv.FormatBool(active.Get(t) == pos.Get(t)) }),
		}
		handle = append(handle, remember(sortableHandle)...)
		// moveButton is a button that moves the row by delta. At an end of the list
		// it is aria-disabled, not disabled, so that it keeps the focus it has.
		moveButton := func(part int, name string, delta int, glyphText string, text func(T) kit.Text) h.Node {
			atEnd := func(t *rx.Track) bool {
				n := len(o.Items)
				if fn {
					n = len(o.ItemsFn(t))
				}
				at := pos.Get(t) + delta
				return at < 0 || at >= n
			}
			button := []h.Item{sortableMoveStyle.Sheet(), h.Type("button"), partID(name), h.Ref(r.part(part)), label(text), h.DisabledIf(o.IsDisabled),
				h.BindAttr("aria-disabled", func(t *rx.Track) string { return strconv.FormatBool(atEnd(t)) }),
				h.Click(func() {
					at := pos.Peek()
					if o.IsDisabled(rx.Untracked()) || active.Peek() >= 0 || at+delta < 0 || at+delta >= len(items()) {
						return
					}
					commit(at, at+delta, part)
				}), glyph(glyphText)}
			return h.Button(append(button, remember(part)...)...)
		}
		controls := []h.Item{h.Ref(&r.row), sortableRowStyle.Sheet(), h.OnPointerUp(func(h.Event) {
			if active.Peek() >= 0 {
				commit(active.Peek(), pos.Peek(), sortableHandle)
			}
		}), h.BindAttr("data-moving", func(t *rx.Track) string {
			if target.Get(t) == pos.Get(t) {
				return "true"
			}
			return "false"
		}), h.Button(handle...)}
		if o.MoveButtons {
			up := func(v T) kit.Text {
				if o.UpLabel != nil {
					return o.UpLabel(v)
				}
				return kit.Msg("wg.board.moveUp", i18n.Str("item", sortableKey(o, v)))
			}
			down := func(v T) kit.Text {
				if o.DownLabel != nil {
					return o.DownLabel(v)
				}
				return kit.Msg("wg.board.moveDown", i18n.Str("item", sortableKey(o, v)))
			}
			controls = append(controls, h.Data("moves", "true"), moveButton(sortableUp, "up", -1, "\u25b2", up), moveButton(sortableDown, "down", 1, "\u25bc", down))
		}
		if o.MoveButtons {
			return h.Li(append(controls, h.Div(sortableCardStyle.Sheet(), card))...)
		}
		return h.Li(append(controls, h.Div(card))...)
	}
	if fn {
		list = append(list, h.If(func(t *rx.Track) bool { return len(o.ItemsFn(t)) == 0 }, func(ctx context.Context) h.Node { return sortableEmpty(ctx, o.Empty) }))
		list = append(list, h.ForSlice(o.ItemsFn, o.Key, sameItem[T], func(_ context.Context, item rx.Read[T], pos rx.Read[int]) h.Node {
			label := func(text func(T) kit.Text) h.Item {
				return h.BindAttr("aria-label", func(t *rx.Track) string { return text(item.Get(t)).Getter(ctx)(t) })
			}
			var card h.Node = h.Fragment()
			if o.Card != nil {
				card = redrawn(item, o.Card)
			}
			return build(rowFor(o.Key(item.Peek())), pos, item.Peek, label, card)
		}))
	} else {
		if len(o.Items) == 0 {
			list = append(list, sortableEmpty(ctx, o.Empty))
		}
		for i, item := range o.Items {
			label := func(text func(T) kit.Text) h.Item { return text(item).Attr(ctx, "aria-label") }
			card := h.Fragment()
			if o.Card != nil {
				card = o.Card(ctx, item)
			}
			list = append(list, build(rows[i], rx.New(i), func() T { return item }, label, card))
		}
	}
	list = append(list, h.Li(ds.SrOnly, h.Attr("aria-live", "polite"), h.Text(func(t *rx.Track) string { return announce.Get(t) })))
	return o.Themed(h.Ul(append(box(ctx, o.Common, id, sortableListStyle.Sheet()), list...)...), true)
}

// sortableEmpty is the row of an empty list.
func sortableEmpty(ctx context.Context, empty kit.Text) h.Node {
	if empty.Zero() {
		empty = kit.Msg("wg.nodata")
	}
	return h.Li(empty.Node(ctx))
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
	if o.ItemsFn != nil && len(o.Items) > 0 {
		p = append(p, "Items is ignored while ItemsFn is set")
	}
	if (o.UpLabel != nil || o.DownLabel != nil) && !o.MoveButtons {
		p = append(p, "UpLabel or DownLabel is set but MoveButtons is false, so no button is drawn")
	}
	if o.Key != nil {
		items := o.Items
		if o.ItemsFn != nil {
			items = o.ItemsFn(rx.Untracked())
		}
		ids := make([]string, len(items))
		for i, item := range items {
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
