package pages

import (
	"context"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
	"github.com/monstercameron/GoWebFrameWidgets/widgets"
)

func boardLab() *lab {
	return widgetLab("layout", "board", "Board", events([]*param{toggle("rtl", "RTL", false)}, "OnMove"),
		func(ctx context.Context, l *lab) h.Node {
			lanes := []widgets.BoardLane[string]{
				{ID: "todo", Label: kit.Msg("wg.board.todo"), Items: []string{kit.Msg("wg.board.task4").Resolve(ctx), kit.Msg("wg.board.task5").Resolve(ctx)}},
				{ID: "doing", Label: kit.Msg("wg.board.doing"), Items: []string{kit.Msg("wg.board.task1").Resolve(ctx)}},
				{ID: "done", Label: kit.Msg("wg.board.done")},
			}
			return wide(widgets.Board(ctx, widgets.BoardOpts[string]{
				Common: demo(l), Label: kit.Msg("wg.board.label"), Lanes: lanes, RTL: l.b("rtl"),
				Key:         func(s string) string { return s },
				Card:        func(_ context.Context, s string) h.Node { return h.Span(h.T(s)) },
				HandleLabel: func(s string) kit.Text { return kit.Msg("wg.board.moveCard", i18n.Str("item", s)) },
				Empty:       kit.Msg("wg.board.empty"),
				AllowMove:   func(m widgets.BoardMove) bool { return m.FromLane != "done" || m.ToLane != "todo" },
				OnMove: func(m widgets.BoardMove) {
					l.logf("OnMove(" + m.CardID + ", " + m.ToLane + ", " + strconv.Itoa(m.ToIndex) + ")")
				},
				Announce: func(s string, lane kit.Text, pos, total int) kit.Text {
					return kit.Msg("wg.board.announceCard", i18n.Str("item", s), i18n.Str("lane", lane.Resolve(ctx)), i18n.Int("position", pos), i18n.Int("total", total))
				},
			}))
		}, func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.add("Label", `kit.Msg("wg.board.label")`)
			g.add("Lanes", `[]widgets.BoardLane[string]{
				{ID: "todo", Label: kit.Msg("wg.board.todo"), Items: []string{kit.Msg("wg.board.task4").Resolve(ctx), kit.Msg("wg.board.task5").Resolve(ctx)}},
				{ID: "doing", Label: kit.Msg("wg.board.doing"), Items: []string{kit.Msg("wg.board.task1").Resolve(ctx)}},
				{ID: "done", Label: kit.Msg("wg.board.done")},
			}`)
			g.add("Key", `func(s string) string { return s }`)
			g.add("Card", `func(_ context.Context, s string) h.Node { return h.Span(h.T(s)) }`)
			g.add("HandleLabel", `func(s string) kit.Text { return kit.Lit("Move " + s) }`)
			g.yes("rtl", "RTL")
			g.add("OnMove", `func(m widgets.BoardMove) { updateLaneOrder(m) }`)
			return g.call("Board", "BoardOpts[string]")
		})
}

func boardRef() []refRow {
	return []refRow{
		{"Label", "kit.Text", "required", "Accessible name of the board region.", ""},
		{"Lanes", "[]widgets.BoardLane[T]", "none", "Caller-owned lane IDs, labels and ordered items.", ""},
		{"Active", "*rx.Signal[string]", "nil (kept inside)", "Stable active card key; supply a shared signal to preserve an in-progress move when lane grouping changes.", ""},
		{"Key", "func(T) string", "required", "Stable, unique key across every lane.", ""},
		{"Card", "func(context.Context, T) h.Node", "required", "Builds visible card content.", ""},
		{"HandleLabel", "func(T) kit.Text", "required", "Accessible name of each move handle.", ""},
		{"Empty", "kit.Text", "empty", "Content shown inside an empty lane and drop target.", ""},
		{"Stacked", "bool", "false", "Use one lane column at every width.", ""},
		{"RTL", "bool", "false", "Reverse horizontal arrow movement when lanes follow right-to-left order.", "rtl"},
		{"AllowMove", "func(widgets.BoardMove) bool", "nil", "Rejects a proposed move when it returns false.", ""},
		{"OnMove", "func(widgets.BoardMove)", "nil", "Proposed controlled move, including source and destination lane and index.", "onMove"},
		{"Announce", "func(T, kit.Text, position, total) kit.Text", "nil", "Localized live announcement after a committed move.", ""},
	}
}
