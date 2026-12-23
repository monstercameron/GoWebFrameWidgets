package pages

import (
	"context"
	"strconv"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
	"github.com/monstercameron/GoWebFrameWidgets/widgets"
)

func boardLab() *lab {
	active, lane := rx.New(""), rx.New("")
	return widgetLab("layout", "board", "Board", events([]*param{toggle("rtl", "RTL", false), toggle("lane", "Lane switch (narrow)", false), toggle("hideMenu", "HideMenu", false), choose("limit", "Limit", "0", "0", "1"), choiceParam("grouping", "Group by", "status", true, "status", "priority")}, "OnMove"),
		func(ctx context.Context, l *lab) h.Node {
			lanes := rx.NewEqual(boardDemoLanes(l.s("grouping")), nil)
			previous := rx.NewEqual([]widgets.BoardLane[string](nil), nil)
			key := func(s string) string { return s }
			common := demo(l)
			var shown *rx.Signal[string]
			if l.b("lane") {
				shown = lane
			}
			board := widgets.Board(ctx, widgets.BoardOpts[string]{
				Common: common, Label: kit.Msg("wg.board.label"), LanesFn: lanes.Get, Active: active, Lane: shown, RTL: l.b("rtl"), HideMenu: l.b("hideMenu"), Limit: l.num("limit"),
				Key: key, Card: func(ctx context.Context, s string) h.Node { return h.Span(kit.Msg("wg.board." + s).Node(ctx)) },
				HandleLabel: func(s string) kit.Text {
					return kit.Fn(func(t *rx.Track) string {
						name := kit.Msg("wg.board." + s).Getter(ctx)(t)
						return kit.Msg("wg.board.moveCard", i18n.Str("item", name)).Getter(ctx)(t)
					})
				},
				Empty:     kit.Msg("wg.board.empty"),
				AllowMove: func(m widgets.BoardMove) bool { return m.FromLane != "done" || m.ToLane != "todo" },
				OnMove: func(m widgets.BoardMove) {
					before := lanes.Peek()
					if next, ok := widgets.ApplyBoardMove(before, key, m); ok {
						previous.Set(before)
						lanes.Set(next)
					}
					if l.b("onMove") {
						l.logf("OnMove(" + m.CardID + ", " + m.ToLane + ", " + strconv.Itoa(m.ToIndex) + ")")
					}
				},
				Announce: func(s string, lane kit.Text, pos, total int) kit.Text {
					return kit.Msg("wg.board.announceCard", i18n.Str("item", kit.Msg("wg.board."+s).Resolve(ctx)), i18n.Str("lane", lane.Resolve(ctx)), i18n.Int("position", pos), i18n.Int("total", total))
				},
			})
			undo := kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: "demo-board-undo", Disabled: func(t *rx.Track) bool { return previous.Get(t) == nil || common.IsDisabled(t) }}, Label: kit.Msg("wg.board.undo"), Variant: kit.Secondary, OnClick: func() {
				if old := previous.Peek(); old != nil {
					previous.Set(nil)
					lanes.Set(old)
				}
			}})
			return wide(h.Div(board, undo))
		}, func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			var rows []string
			for _, lane := range boardDemoLanes(g.val("grouping")) {
				var items []string
				for _, item := range lane.Items {
					items = append(items, strconv.Quote(item))
				}
				rows = append(rows, "{ID: "+strconv.Quote(lane.ID)+", Label: kit.Msg("+strconv.Quote("wg.board."+lane.ID)+"), Items: []string{"+strings.Join(items, ", ")+"}},")
			}
			prefix := `lanes := rx.NewEqual([]widgets.BoardLane[string]{
 ` + strings.Join(rows, "\n ") + `
}, nil)
previous := rx.NewEqual([]widgets.BoardLane[string](nil), nil)
key := func(id string) string { return id }
active := rx.New("")
`
			if g.has("lane") {
				prefix += "lane := rx.New(\"\") // below the medium breakpoint, the lane shown\n"
				g.add("Lane", "lane")
			}
			g.add("Label", `kit.Msg("wg.board.label")`)
			g.add("LanesFn", "lanes.Get")
			g.add("Active", "active")
			g.add("Key", "key")
			g.add("Card", `func(ctx context.Context, id string) h.Node { return h.Span(kit.Msg("wg.board."+id).Node(ctx)) }`)
			g.add("HandleLabel", `func(id string) kit.Text { return kit.Msg("wg.board.moveCard", i18n.Str("item", kit.Msg("wg.board."+id).Resolve(ctx))) }`)
			g.yes("rtl", "RTL")
			g.yes("hideMenu", "HideMenu")
			g.number("limit", "Limit", "0")
			g.add("AllowMove", `func(m widgets.BoardMove) bool { return m.FromLane != "done" || m.ToLane != "todo" }`)
			g.add("OnMove", `func(m widgets.BoardMove) {
   before := lanes.Peek()
   if next, ok := widgets.ApplyBoardMove(before, key, m); ok {
    previous.Set(before)
    lanes.Set(next)
   }
  }`)
			return prefix + "h.Div(" + g.call("Board", "BoardOpts[string]") + `, kit.Button(ctx, kit.ButtonOpts{
 Label: kit.Msg("wg.board.undo"),
 Common: kit.Common{Disabled: func(t *rx.Track) bool {return previous.Get(t)==nil}},
 OnClick: func() {
  if old:=previous.Peek(); old!=nil { previous.Set(nil); lanes.Set(old) }
 },
}))`
		})
}

func boardDemoLanes(grouping string) []widgets.BoardLane[string] {
	lane := func(id string, items ...string) widgets.BoardLane[string] {
		return widgets.BoardLane[string]{ID: id, Label: kit.Msg("wg.board." + id), Items: items}
	}
	if grouping == "priority" {
		return []widgets.BoardLane[string]{lane("high", "task1"), lane("normal", "task4"), lane("low", "task5")}
	}
	return []widgets.BoardLane[string]{lane("todo", "task4", "task5"), lane("doing", "task1"), lane("done")}
}

func boardRef() []refRow {
	return []refRow{
		{"Label", "kit.Text", "required", "Accessible name of the board region.", ""},
		{"Lanes", "[]widgets.BoardLane[T]", "none", "Caller-owned lane IDs, labels and ordered items.", ""},
		{"LanesFn", "rx.Getter[[]widgets.BoardLane[T]]", "nil", "Reactive controlled lane snapshot; Board rebuilds keyed cards when the grouping or order changes.", ""},
		{"Active", "*rx.Signal[string]", "nil (kept inside)", "Stable active card key retained across controlled regrouping.", ""},
		{"Key", "func(T) string", "required", "Stable, unique key across every lane.", ""},
		{"Card", "func(context.Context, T) h.Node", "required", "Builds visible card content.", ""},
		{"HandleLabel", "func(T) kit.Text", "required", "Accessible name of each move handle.", ""},
		{"MoveLabel", "kit.Text", "Move to", "Accessible name of the per-card menu for moving directly to a lane.", ""},
		{"HideMenu", "bool", "false", "Leaves out the menu that moves a card to a lane, so a card is only its handle and its content. The handle still moves cards with the pointer, a finger and the keyboard.", "hideMenu"},
		{"Limit", "int", "0 (all)", "Draws the first cards of a lane, with a button that shows the rest. The number in the heading counts them all, and the card moved last is always shown.", "limit"},
		{"Empty", "kit.Text", "empty", "Content shown inside an empty lane and drop target.", ""},
		{"Stacked", "bool", "false", "Use one lane column at every width.", ""},
		{"Lane", "*rx.Signal[string]", "nil (stacked)", "Lane ID shown below the medium breakpoint, chosen by a switch that names each lane and its card count. Other lanes stay in the move menu; an unknown ID shows the first lane.", "lane"},
		{"RTL", "bool", "false", "Reverse horizontal arrow movement when lanes follow right-to-left order.", "rtl"},
		{"AllowMove", "func(widgets.BoardMove) bool", "nil", "Rejects a proposed move when it returns false.", ""},
		{"OnMove", "func(widgets.BoardMove)", "nil", "Proposed controlled move, including source and destination lane and index.", "onMove"},
		{"Announce", "func(T, kit.Text, position, total) kit.Text", "nil", "Localized live announcement after a committed move.", ""},
	}
}
