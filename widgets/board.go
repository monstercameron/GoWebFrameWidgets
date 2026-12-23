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
	LanesFn     rx.Getter[[]BoardLane[T]] // overrides Lanes and remounts cards on each published snapshot
	Active      *rx.Signal[string]        // active card key; retain this signal to keep focus identity across regrouping
	Key         func(T) string
	Card        func(context.Context, T) h.Node
	HandleLabel func(T) kit.Text
	MoveLabel   kit.Text // accessible label for the per-card destination menu
	// HideMenu leaves that menu out, for a card with a menu of its own. The handle
	// still moves the card, by pointer and by keyboard.
	HideMenu bool
	// Limit is how many cards of a lane show at first; a button under them shows the
	// others, which are not built before. A card that was just moved past the limit
	// shows as well. 0 shows them all.
	Limit     int
	Empty     kit.Text
	Stacked   bool // use one column at every width
	RTL       bool // reverse horizontal arrow movement for right-to-left lane order
	AllowMove func(BoardMove) bool
	OnMove    func(BoardMove)
	Announce  func(item T, lane kit.Text, position, total int) kit.Text
	// Lane is the lane shown below the medium breakpoint, where a switch above the
	// board names each lane and its card count. The other lanes are hidden there,
	// but stay in every card's move menu. A value that names no lane shows the
	// first lane. Nil keeps the lanes stacked. Above the breakpoint every lane shows.
	Lane *rx.Signal[string]
}

var boardStyle = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("display: grid; grid-template-columns: repeat(auto-fit, minmax(min(100%, var(--fw-size-panel)), 1fr)); gap: var(--fw-space-md); min-width: 0"), css.AttrSel(`[data-stacked="true"]`, css.Decls("grid-template-columns: 1fr")))
}}

var boardLaneStyle = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("display: flex; flex-direction: column; gap: var(--fw-space-sm); min-width: 0; padding: var(--fw-space-sm); border: var(--fw-line-default); border-radius: var(--fw-radius-md); background: var(--fw-surface-alt)"),
		css.Media(ds.BelowMD, css.AttrSel(`[data-shown="false"]`, css.Decls("display: none"))))
}}

// boardLanesStyle wraps the lane switch and the board when Lane is set. The
// switch is only for phones.
var boardLanesStyle = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("display: flex; flex-direction: column; gap: var(--fw-space-md); min-width: 0"))
}}

var boardSwitchStyle = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("min-width: 0"), css.Media(ds.AtMD, css.Decls("display: none")))
}}

var boardLaneHeadStyle = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("display: flex; align-items: baseline; justify-content: space-between; gap: var(--fw-space-sm); min-width: 0; font-family: var(--fw-font-display); font-size: var(--fw-text-lg); font-weight: var(--fw-weight-bold); overflow-wrap: break-word"))
}}

var boardCardsStyle = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("display: flex; flex-direction: column; gap: var(--fw-space-xs); min-height: var(--fw-touch-target); min-width: 0; margin: 0; padding: 0; list-style: none"), css.AttrSel(`[data-drop="true"]`, css.Decls("background: var(--fw-accent-tint); outline: var(--fw-focus-width) solid var(--fw-focus)")))
}}

var boardCardStyle = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("display: flex; flex-wrap: wrap; align-items: center; gap: var(--fw-space-sm); min-width: 0; padding: var(--fw-space-xs) var(--fw-space-sm); border: var(--fw-line-subtle); border-radius: var(--fw-radius-md); background: var(--fw-surface); color: var(--fw-fg); overflow-wrap: break-word"), ds.FocusRing, ds.Touch(), motion(css.Transition("var(--fw-transition-fill)")), css.AttrSel(`[data-moving="true"]`, css.Decls("border-color: var(--fw-focus); background: var(--fw-accent-tint)")))
}}

// boardContentStyle fills the space between the handle and the menu. Its basis
// does not follow the text, so all cards of a lane have the same shape.
var boardContentStyle = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("flex: 1 1 var(--fw-size-words); min-width: 0"))
}}

// Board renders grouped cards with pointer and keyboard move handles. Space
// starts a move; arrows select a lane and position; Enter commits; Escape and
// pointer cancellation discard it. Empty lanes remain drop targets.
func Board[T any](ctx context.Context, o BoardOpts[T]) h.Node {
	id := o.ElementID(ctx, "board")
	announce := rx.New("")
	kept := &boardMemory{open: map[string]*rx.Signal[bool]{}}
	root := box(ctx, o.Common, id, boardStyle.Sheet())
	root = append(root, h.Attr("data-stacked", strconv.FormatBool(o.Stacked)), h.Role("region"), o.Label.Attr(ctx, "aria-label"))
	var lanes rx.Getter[[]BoardLane[T]] = func(*rx.Track) []BoardLane[T] { return o.Lanes }
	if o.LanesFn == nil {
		root = append(root, boardRender(ctx, o, id, announce, kept))
	} else {
		if o.Active == nil {
			o.Active = rx.New("")
		}
		// Changes to an item's content can retain all lane and card keys. Rebuild
		// from each published snapshot while keeping the live region mounted.
		snapshots := rx.NewMemoEqual(ctx, nil, o.LanesFn)
		lanes = snapshots.Get
		version := rx.New(uint64(0))
		rx.WatchSync(ctx, func(t *rx.Track) {
			snapshots.Get(t)
			version.Update(func(v uint64) uint64 { return v + 1 })
		})
		root = append(root, h.Key(version.Get, func(ctx context.Context, _ uint64) h.Node {
			current := o
			current.Lanes = snapshots.Peek()
			return boardRender(ctx, current, id, announce, kept)
		}))
	}
	root = append(root, h.Span(ds.SrOnly, h.Role("status"), h.Aria("atomic", "true"), h.Text(announce.Get)))
	board := o.Themed(h.Div(root...), true)
	if o.Lane == nil {
		return board
	}
	return h.Div(boardLanesStyle.Sheet(), h.Div(boardSwitchStyle.Sheet(), boardSwitch(ctx, o, id, lanes, &kept.switchFocus)), board)
}

// boardMemory is what a board keeps when a new snapshot of the lanes draws its
// cards again.
type boardMemory struct {
	switchFocus bool                        // the lane switch takes the focus next
	open        map[string]*rx.Signal[bool] // the lanes that show the cards past Limit, by ID
}

// boardSwitch is the control that picks the lane shown below the medium
// breakpoint. It reads the lane through boardLaneID, so a value that names no
// lane shows (and presses) the first one.
func boardSwitch[T any](ctx context.Context, o BoardOpts[T], id string, lanes rx.Getter[[]BoardLane[T]], focus *bool) h.Node {
	shown := rx.New(boardLaneID(o.Lane.Peek(), lanes(rx.Untracked())))
	rx.WatchSync(ctx, func(t *rx.Track) { shown.Set(boardLaneID(o.Lane.Get(t), lanes(t))) })
	return kit.Segmented(ctx, kit.SegmentedOpts{
		Common: kit.Common{ID: id + "-lanes"}, Label: kit.Msg("wg.board.laneSwitch"), Value: shown, Wrap: true,
		OnChange: func(v string) { o.Lane.Set(v) },
		OptionsFn: func(t *rx.Track) []kit.Option {
			current := boardLaneID(o.Lane.Peek(), lanes(rx.Untracked()))
			var options []kit.Option
			for _, lane := range lanes(t) {
				name := boardLaneCount(ctx, lane.Label.Resolve(ctx), len(lane.Items))
				option := kit.Option{Value: lane.ID, Label: kit.Lit(name)}
				if *focus && lane.ID == current {
					// An emptied lane has no card to take the focus.
					option.Attrs = []h.Item{h.OnMount(func(_ context.Context, ref *h.ElRef) {
						*focus = false
						ref.Focus()
					})}
				}
				options = append(options, option)
			}
			return options
		},
	})
}

// boardLaneID is the lane a Lane value shows: the lane with that ID, else the first.
func boardLaneID[T any](want string, lanes []BoardLane[T]) string {
	for _, lane := range lanes {
		if lane.ID == want {
			return want
		}
	}
	if len(lanes) > 0 {
		return lanes[0].ID
	}
	return ""
}

// boardLaneCount is a lane's name and card count, such as "High, 3 cards".
func boardLaneCount(ctx context.Context, lane string, n int) string {
	if s := i18n.Plural(ctx, "wg.board.cards", float64(n), i18n.Str("lane", lane)); s != "wg.board.cards" {
		return s
	}
	forms := Plurals("en")["wg.board.cards"]
	form := forms.Other
	if n == 1 {
		form = forms.One
	}
	return strings.NewReplacer("{lane}", lane, "{count}", strconv.Itoa(n)).Replace(form)
}

// boardLaneDisplayed reports whether a lane takes room on the page, which a
// lane hidden below the breakpoint does not.
func boardLaneDisplayed(ref *h.ElRef) bool {
	r := ref.BoundingRect()
	return r.Width > 0 || r.Height > 0
}

// boardNeighbour is the card that takes the focus when the card at index leaves
// a lane of n cards: the next one, the previous one when it was last, or -1.
func boardNeighbour(index, n int) int {
	if index+1 < n {
		return index + 1
	}
	return index - 1
}

// boardVisibleLane steps from lane in a direction to the nearest lane for which
// visible is true. It stays on lane when there is none.
func boardVisibleLane(lane, step, count int, visible func(int) bool) int {
	for next := lane + step; step != 0 && next >= 0 && next < count; next += step {
		if visible(next) {
			return next
		}
	}
	return lane
}

func boardRender[T any](ctx context.Context, o BoardOpts[T], id string, announce *rx.Signal[string], kept *boardMemory) h.Node {
	if ds.Dev {
		warn("Board", o.Common, boardProblems(o))
	}
	activeLane, activeIndex := rx.New(-1), rx.New(-1)
	targetLane, targetIndex := rx.New(-1), rx.New(-1)
	activeKey := o.Active
	if activeKey == nil {
		activeKey = rx.New("")
	}
	pointer := rx.New(-1)
	laneRefs := make([]*h.ElRef, len(o.Lanes))
	refs := make([][]*h.ElRef, len(o.Lanes))
	mores := make([]*showMore, len(o.Lanes))
	cardRefs := make([][]*h.ElRef, len(o.Lanes))
	for li, lane := range o.Lanes {
		laneRefs[li] = &h.ElRef{}
		if kept.open[lane.ID] == nil {
			kept.open[lane.ID] = rx.New(false)
		}
		mores[li] = newShowMore(kept.open[lane.ID], o.Limit, nil)
		refs[li] = make([]*h.ElRef, len(lane.Items))
		cardRefs[li] = make([]*h.ElRef, len(lane.Items))
		for i := range refs[li] {
			cardRefs[li][i] = &h.ElRef{}
			refs[li][i] = &h.ElRef{}
		}
	}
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
	if o.Disabled != nil {
		rx.WatchSync(ctx, func(t *rx.Track) {
			if o.IsDisabled(t) && activeLane.Peek() >= 0 {
				clear(false)
			}
		})
	}
	commit := func(toLane, toIndex int) {
		fromLane, fromIndex := activeLane.Peek(), activeIndex.Peek()
		if o.IsDisabled(rx.Untracked()) || fromLane < 0 || fromLane >= len(o.Lanes) || fromIndex < 0 || fromIndex >= len(o.Lanes[fromLane].Items) || toLane < 0 || toLane >= len(o.Lanes) {
			clear(true)
			return
		}
		total := len(o.Lanes[toLane].Items) + boolInt(fromLane != toLane)
		toIndex = max(0, min(total-1, toIndex))
		cardID := ""
		item := o.Lanes[fromLane].Items[fromIndex]
		if o.Key != nil {
			cardID = o.Key(item)
		}
		move := BoardMove{CardID: cardID, FromLane: o.Lanes[fromLane].ID, FromIndex: fromIndex, ToLane: o.Lanes[toLane].ID, ToIndex: toIndex}
		if fromLane == toLane && fromIndex == toIndex {
			clear(true)
			return
		}
		if o.AllowMove != nil && !o.AllowMove(move) {
			clear(true)
			return
		}
		message := kit.Msg("wg.board.announceCard", i18n.Str("item", cardID), i18n.Str("lane", o.Lanes[toLane].Label.Resolve(ctx)), i18n.Int("position", toIndex+1), i18n.Int("total", total))
		if o.Announce != nil {
			message = o.Announce(item, o.Lanes[toLane].Label, toIndex+1, total)
		}
		clear(false)
		kept.switchFocus = false
		if o.LanesFn != nil {
			focusKey := cardID
			if o.Lane != nil && fromLane != toLane && !boardLaneDisplayed(laneRefs[toLane]) {
				// The card went to a lane that is hidden: the focus stays in this one.
				focusKey = ""
				if next := boardNeighbour(fromIndex, len(o.Lanes[fromLane].Items)); next >= 0 && o.Key != nil {
					focusKey = o.Key(o.Lanes[fromLane].Items[next])
				} else {
					kept.switchFocus = true
				}
			}
			activeKey.Set(focusKey)
		}
		announce.Set(message.Resolve(ctx))
		if o.OnMove != nil {
			o.OnMove(move)
		}
	}
	cancelPointer := func(e h.Event) {
		if pointer.Peek() == e.PointerID() {
			clear(true)
		}
	}
	root := make([]h.Item, 0, len(o.Lanes))
	for li, lane := range o.Lanes {
		li, lane := li, lane
		empty := o.Empty
		if empty.Zero() {
			empty = kit.Msg("wg.board.empty")
		}
		listID := id + "-" + lane.ID + "-cards"
		more := mores[li]
		cards := []h.Item{boardCardsStyle.Sheet(), h.ID(listID), h.Ref(laneRefs[li]), h.Role("list"), lane.Label.Attr(ctx, "aria-label"),
			h.BindAttr("data-drop", func(t *rx.Track) string {
				if activeLane.Get(t) >= 0 && targetLane.Get(t) == li {
					return "true"
				}
				return "false"
			}),
			h.OnPointerUp(func(e h.Event) {
				if activeLane.Peek() >= 0 && pointer.Peek() == e.PointerID() {
					commit(li, len(lane.Items))
				}
			}),
			h.OnPointerCancel(cancelPointer)}
		cards = append(cards, more.rowsFocus()...)
		more.watch(ctx, nil)
		if len(lane.Items) == 0 {
			cards = append(cards, h.Li(empty.Node(ctx)))
		}
		card := func(ctx context.Context, i int) h.Node {
			lii, item := li, lane.Items[i]
			itemName := ""
			if o.Key != nil {
				itemName = o.Key(item)
			}
			label := kit.Msg("wg.board.moveCard", i18n.Str("item", itemName))
			if o.HandleLabel != nil {
				label = o.HandleLabel(item)
			}
			handle := []h.Item{sortableHandleStyle.Sheet(), h.Type("button"), h.DisabledIf(o.IsDisabled), h.ID(id + "-" + lane.ID + "-" + strconv.Itoa(i) + "-move"), h.Ref(refs[li][i]), label.Attr(ctx, "aria-label"),
				h.OnPointerDown(func(e h.Event) {
					if e.Button() != 0 || pointer.Peek() >= 0 || o.IsDisabled(rx.Untracked()) {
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
					refs[lii][i].SetPointerCapture(e.PointerID())
				}), h.T("⠿"),
				h.OnPointerMove(func(e h.Event) {
					if activeLane.Peek() < 0 || pointer.Peek() != e.PointerID() {
						return
					}
					for dest, ref := range laneRefs {
						r := ref.BoundingRect()
						if r.Width == 0 || e.ClientX() < r.Left || e.ClientX() > r.Right || e.ClientY() < r.Top || e.ClientY() > r.Bottom {
							continue
						}
						// Below the last card means after it, and not after those past Limit.
						at := len(o.Lanes[dest].Items)
						if !mores[dest].open.Peek() {
							at -= mores[dest].hiddenOf(at)
						}
						for j, cardRef := range cardRefs[dest] {
							cardRect := cardRef.BoundingRect()
							if e.ClientY() < cardRect.Top+cardRect.Height/2 {
								at = j
								break
							}
						}
						// Convert the gap in the original lane to a final index.
						if dest == lii && at > i {
							at--
						}
						targetLane.Set(dest)
						targetIndex.Set(at)
						return
					}
					targetLane.Set(-1)
					targetIndex.Set(-1)
				}),
				h.OnLostPointerCapture(cancelPointer),
				h.OnPointerUp(func(e h.Event) {
					if activeLane.Peek() >= 0 && pointer.Peek() == e.PointerID() {
						commit(targetLane.Peek(), targetIndex.Peek())
					}
				}),
				h.OnPointerCancel(cancelPointer),
				h.OnKeyDown(func(e h.Event) {
					if o.IsDisabled(rx.Untracked()) {
						return
					}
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
							from := targetLane.Peek()
							step = boardVisibleLane(from, boardLaneStep(e.Key(), o.RTL), len(o.Lanes), func(li int) bool { return o.Lane == nil || boardLaneDisplayed(laneRefs[li]) }) - from
							next, at := boardMoveTarget(boardLaneLengths(o.Lanes), from, targetIndex.Peek(), step, 0)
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
			if itemName != "" && itemName == activeKey.Peek() {
				handle = append(handle, h.OnMount(func(_ context.Context, ref *h.ElRef) {
					if !o.IsDisabled(rx.Untracked()) {
						ref.Focus()
					}
				}))
			}
			content := h.Fragment()
			if o.Card != nil {
				content = o.Card(ctx, item)
			}
			entries := make([]MenuEntry, 0, len(o.Lanes))
			for dest, target := range o.Lanes {
				if dest == lii {
					continue
				}
				entries = append(entries, MenuEntry{ID: target.ID, Label: target.Label, Disabled: func(*rx.Track) bool {
					return o.AllowMove != nil && !o.AllowMove(BoardMove{CardID: itemName, FromLane: lane.ID, FromIndex: i, ToLane: target.ID, ToIndex: len(target.Items)})
				}, OnSelect: func() {
					activeLane.Set(lii)
					activeIndex.Set(i)
					if o.Key != nil {
						activeKey.Set(o.Key(item))
					}
					commit(dest, len(target.Items))
				}})
			}
			moveLabel := o.MoveLabel
			if moveLabel.Zero() {
				moveLabel = kit.Msg("wg.board.moveTo")
			}
			var menu h.Node = h.Fragment()
			if len(entries) > 0 && !o.HideMenu {
				menu = Menu(ctx, MenuOpts{Common: kit.Common{ID: id + "-" + lane.ID + "-" + strconv.Itoa(i) + "-menu", Disabled: o.Disabled}, Label: moveLabel, Items: entries, Variant: kit.Ghost})
			}
			return h.Li(boardCardStyle.Sheet(), h.Ref(cardRefs[lii][i]), h.BindAttr("data-moving", func(t *rx.Track) string {
				if targetLane.Get(t) == lii && targetIndex.Get(t) == i {
					return "true"
				}
				return "false"
			}), h.Button(handle...), h.Div(boardContentStyle.Sheet(), content), menu)
		}
		// The card that was just moved has the focus, so it shows past the limit too.
		moved := -1
		if o.Key != nil && activeKey.Peek() != "" {
			moved = slices.IndexFunc(lane.Items, func(item T) bool { return o.Key(item) == activeKey.Peek() })
		}
		cards = append(cards, h.ForSlice(func(t *rx.Track) []int {
			shown := make([]int, 0, len(lane.Items))
			for i := range lane.Items {
				if i == moved || more.shown(i, t) {
					shown = append(shown, i)
				}
			}
			return shown
		}, func(i int) int { return i }, func(a, b int) bool { return a == b }, func(ctx context.Context, at rx.Read[int], _ rx.Read[int]) h.Node {
			return card(ctx, at.Peek())
		}))
		section := []h.Item{boardLaneStyle.Sheet()}
		if o.Lane != nil {
			section = append(section, h.BindAttr("data-shown", func(t *rx.Track) string {
				return strconv.FormatBool(boardLaneID(o.Lane.Get(t), o.Lanes) == lane.ID)
			}))
		}
		rest := h.Fragment()
		if hidden := more.hiddenOf(len(lane.Items)); hidden > 0 {
			if moved >= more.limit {
				hidden--
			}
			if hidden > 0 {
				rest = more.control(ctx, o.Common, id+"-"+lane.ID, listID, func(*rx.Track) int { return hidden }, nil, kit.Text{})
			}
		}
		root = append(root, h.Section(append(section, h.H2(boardLaneHeadStyle.Sheet(), lane.Label.Node(ctx), h.Span(h.Attr("aria-label", strconv.Itoa(len(lane.Items))), h.T(strconv.Itoa(len(lane.Items))))), h.Ul(cards...), rest)...))
	}
	return h.Fragment(root...)
}

// ApplyBoardMove returns the proposed lane order without mutating the input.
// A stale card key, invalid index or missing lane leaves the snapshot unchanged.
// Save the original slice to implement undo. Only affected item slices are copied.
func ApplyBoardMove[T any](lanes []BoardLane[T], key func(T) string, move BoardMove) ([]BoardLane[T], bool) {
	from, to := -1, -1
	for i, lane := range lanes {
		if lane.ID == move.FromLane {
			from = i
		}
		if lane.ID == move.ToLane {
			to = i
		}
	}
	if key == nil || from < 0 || to < 0 || move.FromIndex < 0 || move.FromIndex >= len(lanes[from].Items) || move.ToIndex < 0 || move.ToIndex >= len(lanes[to].Items)+boolInt(from != to) {
		return lanes, false
	}
	item := lanes[from].Items[move.FromIndex]
	if key(item) != move.CardID || from == to && move.FromIndex == move.ToIndex {
		return lanes, false
	}
	next := slices.Clone(lanes)
	next[from].Items = slices.Delete(slices.Clone(lanes[from].Items), move.FromIndex, move.FromIndex+1)
	if from != to {
		next[to].Items = slices.Clone(lanes[to].Items)
	}
	next[to].Items = slices.Insert(next[to].Items, move.ToIndex, item)
	return next, true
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
	if o.HideMenu && !o.MoveLabel.Zero() {
		p = append(p, "MoveLabel names the move menu, which HideMenu leaves out; leave one of them out")
	}
	p = append(p, capProblems(o.Limit, false)...)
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
