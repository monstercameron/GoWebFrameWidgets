package pages

import (
	"context"
	"slices"
	"strconv"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
	"github.com/monstercameron/GoWebFrameWidgets/widgets"
)

func selectionBarLab() *lab {
	params := []*param{
		content("label", "Label", "Bill actions"),
		toggle("all", "All (Select all)", true),
		toggle("menu", "Menu action", true),
		toggle("fixed", "Fixed", false),
		toggle("open", "Open", true),
	}
	return widgetLab("data", "selectionbar", "SelectionBar", events(params, "OnAction"),
		func(ctx context.Context, l *lab) h.Node {
			keys := []string{"rent", "power", "phone", "water"}
			selected, open := rx.NewEqual([]string{"power"}, slices.Equal[[]string]), rx.New(l.b("open"))
			o := widgets.SelectionBarOpts{Common: demo(l), Label: l.text("label"), Selected: selected, Open: open, Fixed: l.b("fixed"),
				Commands: []widgets.SelectionAction{{Action: widgets.Action{ID: "done", Label: kit.Lit("Mark done"), Variant: kit.Secondary}}}}
			if l.b("all") {
				o.All = rx.Const(keys)
			}
			if l.b("menu") {
				o.Commands = append(o.Commands, widgets.SelectionAction{Action: widgets.Action{Label: kit.Lit("Move"), Variant: kit.Secondary},
					Children: []widgets.MenuEntry{{ID: "move-a", Label: kit.Lit("To savings")}, {ID: "move-b", Label: kit.Lit("To checking")}}})
			}
			if l.b("onAction") {
				o.OnAction = func(id string, keys []string) {
					l.logf("OnAction(" + strconv.Quote(id) + ", " + strconv.Quote(strings.Join(keys, ",")) + ")")
				}
			}
			rows := make([]h.Item, 0, len(keys)+2)
			rows = append(rows, kit.Button(ctx, kit.ButtonOpts{Label: kit.Lit("Select"), Variant: kit.Secondary, OnClick: func() { open.Set(true) }}))
			for _, key := range keys {
				rows = append(rows, widgets.RecordRow(ctx, widgets.RecordRowOpts{Title: kit.Lit(strings.ToUpper(key[:1]) + key[1:]), Variant: widgets.RecordRowDivided,
					SelectKey: key, Selected: selected, Selecting: open}))
			}
			rows = append(rows, widgets.SelectionBar(ctx, o))
			return wide(rows...)
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.str("label", "Label")
			g.add("Selected", "selected // the same signal a DataTable or RecordRow takes")
			g.add("Open", "selecting // also true with nothing selected yet")
			if g.has("all") {
				g.add("All", "keys // an rx.Getter[[]string] of every key that can be chosen")
			}
			g.yes("fixed", "Fixed")
			actions := `[]widgets.SelectionAction{{Action: widgets.Action{ID: "done", Label: kit.Lit("Mark done"), Variant: kit.Secondary}}`
			if g.has("menu") {
				actions += `,
		{Action: widgets.Action{Label: kit.Lit("Move"), Variant: kit.Secondary}, Children: []widgets.MenuEntry{{ID: "move-a", Label: kit.Lit("To savings")}, {ID: "move-b", Label: kit.Lit("To checking")}}}`
			}
			g.add("Commands", actions+"}")
			if l.bT(t, "onAction") {
				g.add("OnAction", `func(id string, keys []string) { /* act on the chosen rows */ }`)
			}
			return g.call("SelectionBar", "SelectionBarOpts")
		})
}

// selectionBarRef documents every SelectionBarOpts field.
func selectionBarRef() []refRow {
	return []refRow{
		{"Label", "kit.Text", "Selection actions", "Names the group.", "label"},
		{"Selected", "*rx.Signal[[]string]", "none (the bar renders nothing)", "The keys chosen; the signal a DataTable or a RecordRow takes.", ""},
		{"Open", "*rx.Signal[bool]", "none (the bar renders nothing)", "Selecting is on, also with nothing selected yet. Escape and the close button set it false.", "open"},
		{"All", "rx.Getter[[]string]", "nil (no Select all)", "Every key that can be chosen. Selected keys that leave it leave the selection.", "all"},
		{"Count", "func(n int) kit.Text", "\"3 selected\"", "The words of the count, a polite live region.", ""},
		{"Commands", "[]widgets.SelectionAction", "none", "Buttons, or menus when Children is set; disabled while nothing is chosen.", "menu"},
		{"Fixed", "bool", "false", "Below the medium breakpoint the bar sits at the bottom edge, above the safe area and any BottomBar, and the page ends above it.", "fixed"},
		{"OnAction", "func(id string, keys []string)", "nil", "An action or a menu entry ran, with its ID and the keys chosen.", "onAction"},
	}
}
