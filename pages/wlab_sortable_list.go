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

func sortableListLab() *lab {
	return widgetLab("layout", "sortablelist", "SortableList", events(nil, "OnMove"),
		func(ctx context.Context, l *lab) h.Node {
			return wide(widgets.SortableList(ctx, widgets.SortableListOpts[string]{
				Common: demo(l), Label: kit.Msg("wg.board.listLabel"),
				Items:       []string{kit.Msg("wg.board.task1").Resolve(ctx), kit.Msg("wg.board.task2").Resolve(ctx), kit.Msg("wg.board.task3").Resolve(ctx)},
				Key:         func(s string) string { return s },
				Card:        func(_ context.Context, s string) h.Node { return h.Span(h.T(s)) },
				HandleLabel: func(s string) kit.Text { return kit.Msg("wg.board.moveItem", i18n.Str("item", s)) },
				OnMove:      func(from, to int) { l.logf("OnMove(" + strconv.Itoa(from) + ", " + strconv.Itoa(to) + ")") },
				Announce: func(s string, pos, total int) kit.Text {
					return kit.Msg("wg.board.announceList", i18n.Str("item", s), i18n.Int("position", pos), i18n.Int("total", total))
				},
			}))
		}, func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.add("Label", `kit.Msg("wg.board.listLabel")`)
			g.add("Items", `[]string{kit.Msg("wg.board.task1").Resolve(ctx), kit.Msg("wg.board.task2").Resolve(ctx), kit.Msg("wg.board.task3").Resolve(ctx)}`)
			g.add("Key", `func(s string) string { return s }`)
			g.add("Card", `func(_ context.Context, s string) h.Node { return h.Span(h.T(s)) }`)
			g.add("HandleLabel", `func(s string) kit.Text { return kit.Lit("Move " + s) }`)
			g.add("OnMove", `func(from, to int) { saveOrder(from, to) }`)
			return g.call("SortableList", "SortableListOpts[string]")
		})
}

func sortableListRef() []refRow {
	return []refRow{
		{"Label", "kit.Text", "required", "Accessible name of the ordered list.", ""},
		{"Items", "[]T", "none", "The caller-owned item order.", ""},
		{"Empty", "kit.Text", "No data", "Content shown when there are no items.", ""},
		{"Key", "func(T) string", "required", "Stable, unique key for each item.", ""},
		{"Card", "func(context.Context, T) h.Node", "required", "Builds the visible card content.", ""},
		{"HandleLabel", "func(T) kit.Text", "required", "Accessible name of each move handle.", ""},
		{"OnMove", "func(from, to int)", "nil", "Proposes a zero-based move; update Items in the owner to commit it.", "onMove"},
		{"Announce", "func(T, position, total) kit.Text", "nil", "Localized live announcement after a committed move.", ""},
	}
}
