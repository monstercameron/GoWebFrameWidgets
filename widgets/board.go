package widgets

import (
	"context"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// BoardLane is a named, keyed group of cards in a Board.
type BoardLane[T any] struct {
	ID    string
	Label kit.Text
	Items []T
}

// BoardMove describes a proposed move. ToIndex is the card's zero-based
// position after insertion into the destination lane.
type BoardMove struct {
	CardID    string
	FromLane  string
	FromIndex int
	ToLane    string
	ToIndex   int
}

// BoardOpts controls a board with caller-owned lanes and card order.
type BoardOpts[T any] struct {
	kit.Common
	Label       kit.Text
	Lanes       []BoardLane[T]
	Active      *rx.Signal[string] // active card key; retain this signal to keep focus identity across regrouping
	Key         func(T) string
	Card        func(context.Context, T) h.Node
	HandleLabel func(T) kit.Text
	Empty       kit.Text
	Stacked     bool // use one column at every width
	RTL         bool // reverse horizontal arrow movement for right-to-left lane order
	AllowMove   func(BoardMove) bool
	OnMove      func(BoardMove)
	Announce    func(item T, lane kit.Text, position, total int) kit.Text
}

var boardStyle = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("display: grid; grid-template-columns: repeat(auto-fit, minmax(min(100%, var(--fw-size-panel)), 1fr)); gap: var(--fw-space-md); min-width: 0"), css.AttrSel(`[data-stacked="true"]`, css.Decls("grid-template-columns: 1fr")))
}}

var boardLaneStyle = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("display: flex; flex-direction: column; gap: var(--fw-space-sm); min-width: 0; padding: var(--fw-space-sm); border: var(--fw-line-default); border-radius: var(--fw-radius-md); background: var(--fw-surface-alt)"))
}}

var boardLaneHeadStyle = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("display: flex; align-items: baseline; justify-content: space-between; gap: var(--fw-space-sm); min-width: 0; font-family: var(--fw-font-display); font-size: var(--fw-text-lg); font-weight: var(--fw-weight-bold); overflow-wrap: break-word"))
}}

var boardCardsStyle = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("display: flex; flex-direction: column; gap: var(--fw-space-xs); min-height: var(--fw-touch-target); min-width: 0; margin: 0; padding: 0; list-style: none"), css.AttrSel(`[data-drop="true"]`, css.Decls("background: var(--fw-accent-tint); outline: var(--fw-focus-width) solid var(--fw-focus)")))
}}

var boardCardStyle = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("display: flex; align-items: center; gap: var(--fw-space-sm); min-width: 0; padding: var(--fw-space-xs) var(--fw-space-sm); border: var(--fw-line-subtle); border-radius: var(--fw-radius-md); background: var(--fw-surface); color: var(--fw-fg); overflow-wrap: break-word"), ds.FocusRing, ds.Touch(), motion(css.Transition("var(--fw-transition-fill)")), css.AttrSel(`[data-moving="true"]`, css.Decls("border-color: var(--fw-focus); background: var(--fw-accent-tint)")))
}}

// Board renders grouped cards with pointer and keyboard move handles. Space
// starts a move; arrows select a lane and position; Enter commits; Escape and
// pointer cancellation discard it. Empty lanes remain drop targets.
func Board[T any](ctx context.Context, o BoardOpts[T]) h.Node {
	if ds.Dev {
		warn("Board", o.Common, boardProblems(o))
	}
	activeLane, activeIndex := rx.New(-1), rx.New(-1)
	targetLane, targetIndex := rx.New(-1), rx.New(-1)
	activeKey := o.Active
	if activeKey == nil {
		activeKey = rx.New("")
	}
	if o.Key != nil {
		loc := boardFindCard(o.Lanes, o.Key, activeKey.Peek())
		activeLane.Set(loc.lane)
		activeIndex.Set(loc.index)
		targetLane.Set(loc.lane)
		targetIndex.Set(loc.index)
	}
	pointer := rx.New(-1)
	laneRefs := make([]*h.ElRef, len(o.Lanes))
	refs := make([][]*h.ElRef, len(o.Lanes))
	for li, lane := range o.Lanes {
		laneRefs[li] = &h.ElRef{}
		refs[li] = make([]*h.ElRef, len(lane.Items))
		for i := range refs[li] {
			refs[li][i] = &h.ElRef{}
		}
	}
	announce := rx.New("")
	id := o.ElementID(ctx, "board")
	clear := func(focus bool) {
		li, i := activeLane.Peek(), activeIndex.Peek()
		activeLane.Set(-1)
		activeIndex.Set(-1)
		activeKey.Set("")
		targetLane.Set(-1)
		targetIndex.Set(-1)
		pointer.Set(-1)
		if focus && li >= 0 && li < len(refs) && i >= 0 && i < len(refs[li]) {
			refs[li][i].Focus()
		}
	}
	commit := func(toLane, toIndex int) {
		fromLane, fromIndex := activeLane.Peek(), activeIndex.Peek()
		if fromLane < 0 || fromLane >= len(o.Lanes) || fromIndex < 0 || fromIndex >= len(o.Lanes[fromLane].Items) || toLane < 0 || toLane >= len(o.Lanes) {
			clear(true)
			return
		}
		toIndex = max(0, min(len(o.Lanes[toLane].Items), toIndex))
		cardID := ""
		if o.Key != nil {
			cardID = o.Key(o.Lanes[fromLane].Items[fromIndex])
		}
		move := BoardMove{CardID: cardID, FromLane: o.Lanes[fromLane].ID, FromIndex: fromIndex, ToLane: o.Lanes[toLane].ID, ToIndex: toIndex}
		if fromLane == toLane && (fromIndex == toIndex || fromIndex+1 == toIndex) {
			clear(true)
			return
		}
		if o.AllowMove != nil && !o.AllowMove(move) {
			clear(true)
			return
		}
		if o.OnMove != nil {
			o.OnMove(move)
		}
		item := o.Lanes[fromLane].Items[fromIndex]
		message := kit.Msg("wg.board.announceCard", i18n.Str("item", cardID), i18n.Str("lane", o.Lanes[toLane].Label.Resolve(ctx)), i18n.Int("position", toIndex+1), i18n.Int("total", len(o.Lanes[toLane].Items)+boolInt(fromLane != toLane)))
		if o.Announce != nil {
			message = o.Announce(item, o.Lanes[toLane].Label, toIndex+1, len(o.Lanes[toLane].Items)+boolInt(fromLane != toLane))
		}
		announce.Set(message.Resolve(ctx))
		clear(false)
	}
	root := []h.Item{boardStyle.Sheet(), h.Attr("data-stacked", strconv.FormatBool(o.Stacked)), h.Role("region"), o.Label.Attr(ctx, "aria-label")}
	for li, lane := range o.Lanes {
		li, lane := li, lane
		empty := o.Empty
		if empty.Zero() {
			empty = kit.Msg("wg.board.empty")
		}
		cards := []h.Item{boardCardsStyle.Sheet(), h.Ref(laneRefs[li]), h.Role("list"), lane.Label.Attr(ctx, "aria-label"),
			h.BindAttr("data-drop", func(t *rx.Track) string {
				if activeLane.Get(t) >= 0 && targetLane.Get(t) == li {
					return "true"
				}
				return "false"
			}),
			h.OnPointerUp(func(h.Event) {
				if activeLane.Peek() >= 0 {
					commit(li, len(lane.Items))
				}
			}),
			h.OnPointerCancel(func(h.Event) { clear(true) })}
		if len(lane.Items) == 0 {
			cards = append(cards, h.Li(empty.Node(ctx)))
		}
		for i, item := range lane.Items {
			lii, item := li, item
			itemName := ""
			if o.Key != nil {
				itemName = o.Key(item)
			}
			label := kit.Msg("wg.board.moveCard", i18n.Str("item", itemName))
			if o.HandleLabel != nil {
				label = o.HandleLabel(item)
			}
			handle := []h.Item{sortableHandleStyle.Sheet(), h.Type("button"), h.ID(id + "-" + lane.ID + "-" + strconv.Itoa(i) + "-move"), h.Ref(refs[li][i]), label.Attr(ctx, "aria-label"),
				h.OnPointerDown(func(e h.Event) {
					if e.Button() != 0 || o.IsDisabled(rx.Untracked()) {
						return
					}
					e.PreventDefault()
					activeLane.Set(lii)
					activeIndex.Set(i)
					if o.Key != nil {
						activeKey.Set(o.Key(item))
					}
					targetLane.Set(lii)
					targetIndex.Set(i)
					pointer.Set(e.PointerID())
				}), h.T("⠿"),
				h.OnPointerMove(func(e h.Event) {
					if activeLane.Peek() < 0 || pointer.Peek() != e.PointerID() {
						return
					}
					for dest, ref := range laneRefs {
						r := ref.BoundingRect()
						if e.ClientX() < r.Left || e.ClientX() > r.Right || e.ClientY() < r.Top || e.ClientY() > r.Bottom {
							continue
						}
						at := len(o.Lanes[dest].Items)
						for j, cardRef := range refs[dest] {
							cardRect := cardRef.BoundingRect()
							if e.ClientY() < cardRect.Top+cardRect.Height/2 {
								at = j
								break
							}
						}
						targetLane.Set(dest)
						targetIndex.Set(at)
						return
					}
				}),
				h.OnPointerUp(func(h.Event) {
					if activeLane.Peek() >= 0 {
						commit(targetLane.Peek(), targetIndex.Peek())
					}
				}),
				h.OnPointerCancel(func(h.Event) { clear(true) }),
				h.OnKeyDown(func(e h.Event) {
					if activeLane.Peek() < 0 && (e.Key() == " " || e.Key() == "Spacebar") {
						e.PreventDefault()
						activeLane.Set(lii)
						activeIndex.Set(i)
						if o.Key != nil {
							activeKey.Set(o.Key(item))
						}
						targetLane.Set(lii)
						targetIndex.Set(i)
						return
					}
					if activeLane.Peek() < 0 {
						return
					}
					switch e.Key() {
					case "ArrowLeft", "ArrowRight", "ArrowUp", "ArrowDown":
						e.PreventDefault()
						step := 1
						if e.Key() == "ArrowUp" {
							step = -1
						}
						if e.Key() == "ArrowLeft" || e.Key() == "ArrowRight" {
							step = boardLaneStep(e.Key(), o.RTL)
							next, at := boardMoveTarget(boardLaneLengths(o.Lanes), targetLane.Peek(), targetIndex.Peek(), step, 0)
							targetLane.Set(next)
							targetIndex.Set(at)
						} else {
							_, at := boardMoveTarget(boardLaneLengths(o.Lanes), targetLane.Peek(), targetIndex.Peek(), 0, step)
							targetIndex.Set(at)
						}
					case "Enter":
						e.PreventDefault()
						commit(targetLane.Peek(), targetIndex.Peek())
					case "Escape":
						e.PreventDefault()
						clear(true)
					}
				}),
				h.BindAttr("aria-pressed", func(t *rx.Track) string {
					return strconv.FormatBool(activeLane.Get(t) == lii && activeIndex.Get(t) == i)
				})}
			card := h.Fragment()
			if o.Card != nil {
				card = o.Card(ctx, item)
			}
			cards = append(cards, h.Li(boardCardStyle.Sheet(), h.BindAttr("data-moving", func(t *rx.Track) string {
				if targetLane.Get(t) == lii && targetIndex.Get(t) == i {
					return "true"
				}
				return "false"
			}), h.Button(handle...), h.Div(card)))
		}
		root = append(root, h.Section(boardLaneStyle.Sheet(), h.H2(boardLaneHeadStyle.Sheet(), lane.Label.Node(ctx), h.Span(h.Attr("aria-label", strconv.Itoa(len(lane.Items))), h.T(strconv.Itoa(len(lane.Items))))), h.Ul(cards...)))
	}
	root = append(root, h.Span(ds.SrOnly, h.Attr("aria-live", "polite"), h.Text(func(t *rx.Track) string { return announce.Get(t) })))
	return o.Themed(h.Div(append(box(ctx, o.Common, id, boardStyle.Sheet()), root...)...), true)
}

func boardProblems[T any](o BoardOpts[T]) []string {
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
	ids := make([]string, len(o.Lanes))
	seen := map[string]bool{}
	for i, lane := range o.Lanes {
		ids[i] = lane.ID
		if lane.Label.Zero() {
			p = append(p, "Lanes["+strconv.Itoa(i)+"] has no Label")
		}
		for _, item := range lane.Items {
			if o.Key != nil {
				key := o.Key(item)
				if key == "" || seen[key] {
					p = append(p, "every Board card needs its own ID")
				}
				seen[key] = true
			}
		}
	}
	return append(p, duplicated("Board lane", ids)...)
}

func boolInt(v bool) int {
	if v {
		return 1
	}
	return 0
}

func boardLaneLengths[T any](lanes []BoardLane[T]) []int {
	lengths := make([]int, len(lanes))
	for i, lane := range lanes {
		lengths[i] = len(lane.Items)
	}
	return lengths
}

func boardLaneStep(key string, rtl bool) int {
	if key == "ArrowRight" {
		if rtl {
			return -1
		}
		return 1
	}
	if key == "ArrowLeft" {
		if rtl {
			return 1
		}
		return -1
	}
	return 0
}

type boardLocation struct{ lane, index int }

func boardFindCard[T any](lanes []BoardLane[T], key func(T) string, id string) boardLocation {
	if id == "" || key == nil {
		return boardLocation{-1, -1}
	}
	for li, lane := range lanes {
		for i, item := range lane.Items {
			if key(item) == id {
				return boardLocation{li, i}
			}
		}
	}
	return boardLocation{-1, -1}
}

func boardMoveTarget(lanes []int, lane, index, laneStep, itemStep int) (int, int) {
	if lane < 0 || lane >= len(lanes) {
		return -1, -1
	}
	if laneStep != 0 {
		lane = max(0, min(len(lanes)-1, lane+laneStep))
		return lane, min(index, lanes[lane])
	}
	return lane, max(0, min(lanes[lane], index+itemStep))
}
