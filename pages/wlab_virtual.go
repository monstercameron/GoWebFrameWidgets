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

var virtualListRef = []refRow{
	{"Label", "kit.Text", "Select", "Accessible listbox name unless AriaLabel is set.", ""},
	{"Items", "*rx.KeyedList[string, widgets.ListItem]", "empty", "Key by unique ListItem.ID without whitespace. Label, Text and Meta share a single line.", "items"},
	{"Rows", "int", "6", "Number of visible rows. Each row is one touch target high.", ""},
	{"Overscan", "int", "3", "Extra rows mounted before and after the visible window.", ""},
	{"Selected", "*rx.Signal[string]", "nil (kept inside)", "Selected ID. Empty means no selection.", ""},
	{"Empty", "kit.Text", "Nothing to show", "Message shown when the list is empty.", ""},
	{"OnSelect", "func(string)", "nil", "Click, Space or Enter changed the selected ID.", ""},
	{"OnActivate", "func(string)", "nil", "Enter or a double click activated this ID.", ""},
}

func virtualListLab() *lab {
	params := []*param{
		textParam("label", "Label", "", false).in("content"),
		textParam("empty", "Empty", "", false).in("content"),
		choiceParam("items", "Items", "10000", true, "0", "100", "1000", "10000").in("content"),
		choose("rows", "Rows", "6", "3", "6", "9"),
		choose("overscan", "Overscan", "3", "1", "3", "6"),
		choiceParam("selected", "Selected", "1", true, "1", "3", "5").in("states"),
	}
	return widgetLab("data", "virtuallist", "VirtualList", events(params, "OnSelect", "OnActivate"),
		func(ctx context.Context, l *lab) h.Node {
			// The lab registry is built for every visitor. Only the open preview
			// needs the dataset, and only mounted rows resolve their messages.
			rows := make([]widgets.ListItem, l.num("items"))
			for i := range rows {
				id := strconv.Itoa(i + 1)
				rows[i] = widgets.ListItem{ID: id, Label: kit.Msg("wg.page", i18n.Str("n", id)), Disabled: i%10 == 1}
			}
			o := widgets.VirtualListOpts{
				Common: demo(l),
				Items:  rx.NewKeyedListEqual(rows, func(it widgets.ListItem) string { return it.ID }, nil),
				Rows:   l.num("rows"), Overscan: l.num("overscan"), Selected: rx.New(l.s("selected")),
				Label: virtualLabText(ctx, l, "label", "wg.pagination"),
				Empty: virtualLabText(ctx, l, "empty", "wg.nodata"),
			}
			if l.b("onSelect") {
				o.OnSelect = l.logValue("OnSelect")
			}
			if l.b("onActivate") {
				o.OnActivate = l.logValue("OnActivate")
			}
			return wide(widgets.VirtualList(ctx, o))
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			if g.val("label") == "" {
				g.add("Label", `kit.Msg("wg.pagination")`)
			} else {
				g.str("label", "Label")
			}
			g.add("Items", "rx.NewKeyedListEqual(rows, func(it widgets.ListItem) string { return it.ID }, nil)")
			g.number("rows", "Rows", "6")
			g.number("overscan", "Overscan", "3")
			if id := g.val("selected"); id != "" {
				g.add("Selected", "rx.New("+strconv.Quote(id)+")")
			}
			g.str("empty", "Empty")
			g.on("OnSelect", "func(id string) { /* selection changed */ }")
			g.on("OnActivate", "func(id string) { /* open the page */ }")
			return `rows := make([]widgets.ListItem, ` + g.val("items") + `)
for i := range rows {
	id := strconv.Itoa(i + 1)
	rows[i] = widgets.ListItem{
		ID: id, Label: kit.Msg("wg.page", i18n.Str("n", id)),
		Disabled: i%10 == 1,
	}
}
` + g.call("VirtualList", "VirtualListOpts")
		})
}

func virtualLabText(ctx context.Context, l *lab, key, fallback string) kit.Text {
	get := kit.Msg(fallback).Getter(ctx)
	return kit.Fn(func(t *rx.Track) string {
		if value := l.sT(t, key); value != "" {
			return value
		}
		return get(t)
	})
}
