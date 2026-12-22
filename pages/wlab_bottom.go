package pages

import (
	"context"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
	"github.com/monstercameron/GoWebFrameWidgets/widgets"
)

func bottomBarLab() *lab {
	params := []*param{
		content("label", "Label", "Main"),
		toggle("badge", "Badge", true),
		toggle("openSignal", "Open (aria-expanded)", true),
		toggle("embedded", "Embedded", true),
		toggle("long", "Long labels", false),
	}
	return widgetLab("navigation", "bottombar", "BottomBar", events(params),
		func(ctx context.Context, l *lab) h.Node {
			open := rx.New(false)
			more := "More"
			if l.b("long") {
				more = "Something much longer than a bar label"
			}
			items := []widgets.BottomBarItem{
				{ID: "home", Label: kit.Lit("Home"), Icon: "\u2302", Href: "/widgets"},
				{ID: "docs", Label: kit.Lit("Documents"), Icon: "\u25a4", Href: "/controls"},
				{ID: "more", Label: kit.Lit(more), Icon: "\u2630", OnClick: func() { open.Set(!open.Peek()) }},
			}
			if l.b("badge") {
				items[1].Badge = kit.Lit("3")
			}
			if l.b("openSignal") {
				items[2].Open = open.Get
			}
			return wide(widgets.BottomBar(ctx, widgets.BottomBarOpts{Common: demo(l), Label: l.text("label"), Items: items, Embedded: l.b("embedded")}))
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.str("label", "Label")
			g.yes("embedded", "Embedded")
			code := "open := rx.New(false)\n"
			items := "[]widgets.BottomBarItem{\n\t\t{ID: \"home\", Label: kit.Lit(\"Home\"), Icon: \"\u2302\", Href: \"/\"},\n\t\t{ID: \"docs\", Label: kit.Lit(\"Documents\"), Icon: \"\u25a4\", Href: \"/docs\"},\n\t\t{ID: \"more\", Label: kit.Lit(\"More\"), Icon: \"\u2630\", OnClick: func() { open.Set(!open.Peek()) }},\n\t}"
			g.add("Items", items)
			return code + g.call("BottomBar", "BottomBarOpts")
		})
}
