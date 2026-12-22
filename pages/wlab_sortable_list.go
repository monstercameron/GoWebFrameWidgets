package pages

import (
	"context"
	"slices"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
	"github.com/monstercameron/GoWebFrameWidgets/widgets"
)

func sortableListLab() *lab {
	params := []*param{
		flagParam("moveButtons", "MoveButtons", false, true).in("behaviour"),
		flagParam("itemsFn", "ItemsFn", false, true).in("behaviour"),
	}
	return widgetLab("layout", "sortablelist", "SortableList", events(params, "OnMove"),
		func(ctx context.Context, l *lab) h.Node {
			tasks := []string{kit.Msg("wg.board.task1").Resolve(ctx), kit.Msg("wg.board.task2").Resolve(ctx), kit.Msg("wg.board.task3").Resolve(ctx)}
			order := rx.NewEqual(tasks, slices.Equal)
			opts := widgets.SortableListOpts[string]{
				Common: demo(l), Label: kit.Msg("wg.board.listLabel"), MoveButtons: l.b("moveButtons"),
				Key:         func(s string) string { return s },
				Card:        func(_ context.Context, s string) h.Node { return h.Span(h.T(s)) },
				HandleLabel: func(s string) kit.Text { return kit.Msg("wg.board.moveItem", i18n.Str("item", s)) },
				OnMove: func(from, to int) {
					l.logf("OnMove(" + strconv.Itoa(from) + ", " + strconv.Itoa(to) + ")")
					order.Update(func(items []string) []string {
						next := slices.Clone(items)
						item := next[from]
						return slices.Insert(slices.Delete(next, from, from+1), to, item)
					})
				},
				Announce: func(s string, pos, total int) kit.Text {
					return kit.Msg("wg.board.announceList", i18n.Str("item", s), i18n.Int("position", pos), i18n.Int("total", total))
				},
			}
			if l.b("itemsFn") {
				opts.ItemsFn = order.Get
			} else {
				opts.Items = tasks
			}
			return wide(widgets.SortableList(ctx, opts))
		}, func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.add("Label", `kit.Msg("wg.board.listLabel")`)
			if g.has("itemsFn") {
				g.add("ItemsFn", `order`)
			} else {
				g.add("Items", `[]string{kit.Msg("wg.board.task1").Resolve(ctx), kit.Msg("wg.board.task2").Resolve(ctx), kit.Msg("wg.board.task3").Resolve(ctx)}`)
			}
			g.yes("moveButtons", "MoveButtons")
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
		{"Items", "[]T", "none", "The caller-owned item order. The list is drawn again with each new order, and the focus and live region do not survive that; use ItemsFn for it.", ""},
		{"ItemsFn", "rx.Getter[[]T]", "nil", "The order as a getter, instead of Items. Rows are keyed by Key and move with a new order, so the focused handle or button and the live region stay, also when the order arrives after OnMove. A grab follows its item. Key is required.", ""},
		{"MoveButtons", "bool", "false", "Adds a Move up and a Move down button beside each handle, for people who cannot drag. A button at an end is aria-disabled, and the focus moves to the other button when a move reaches it.", ""},
		{"UpLabel", "func(T) kit.Text", "Move up: item", "Accessible name of each Move up button.", ""},
		{"DownLabel", "func(T) kit.Text", "Move down: item", "Accessible name of each Move down button.", ""},
		{"Empty", "kit.Text", "No data", "Content shown when there are no items.", ""},
		{"Key", "func(T) string", "required", "Stable, unique key for each item.", ""},
		{"Card", "func(context.Context, T) h.Node", "required", "Builds the visible card content.", ""},
		{"HandleLabel", "func(T) kit.Text", "required", "Accessible name of each move handle.", ""},
		{"OnMove", "func(from, to int)", "nil", "Proposes a zero-based move; update Items in the owner to commit it.", "onMove"},
		{"Announce", "func(T, position, total) kit.Text", "nil", "Localized live announcement after a committed move.", ""},
	}
}
