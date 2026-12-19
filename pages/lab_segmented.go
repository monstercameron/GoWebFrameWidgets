package pages

import (
	"context"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// ---- Segmented ---------------------------------------------------------------

func segmentedLab() *lab {
	return newLab("segmented", "Segmented", []*param{
		textParam("label", "Label", "Range", false),
		textParam("first", "Options[0]", "Day", true),
		textParam("second", "Options[1]", "Week", true),
		textParam("third", "Options[2]", "Month", true),
		flagParam("lastDisabled", "Options[2].Disabled", false, true),
		flagParam("wrap", "Wrap", false, true),
		callback("onChange", "OnChange"),
		browser(onFocus, true), browser(onKey, false), browser(onClick, false), browser(onPointer, false),
	}, func(ctx context.Context, l *lab) h.Node {
		opts := []kit.Option{
			{Value: "a", Label: kit.Lit(l.s("first"))},
			{Value: "b", Label: kit.Lit(l.s("second"))},
			{Value: "c", Label: kit.Lit(l.s("third")), Disabled: l.b("lastDisabled")},
		}
		o := kit.SegmentedOpts{Common: l.common(), Label: l.text("label"), Value: rx.New("b"), Options: opts, Wrap: l.b("wrap")}
		if l.b("onChange") {
			o.OnChange = l.logValue("OnChange")
		}
		return kit.Segmented(ctx, o)
	}, func(t *rx.Track, l *lab) string {
		g := &literal{}
		g.add("Common", l.commonCode(t))
		g.add("Label", quote(l.sT(t, "label")))
		g.add("Value", "span // *rx.Signal[string]")
		third := `{Value: "c", Label: ` + quote(l.sT(t, "third"))
		if l.bT(t, "lastDisabled") {
			third += ", Disabled: true"
		}
		g.add("Options", "[]kit.Option{\n\t\t{Value: \"a\", Label: "+quote(l.sT(t, "first"))+"},\n\t\t{Value: \"b\", Label: "+quote(l.sT(t, "second"))+"},\n\t\t"+third+"},\n\t}")
		if l.bT(t, "wrap") {
			g.add("Wrap", "true")
		}
		l.addCallback(t, g, "onChange", "OnChange", "func(value string) { /* the chosen option */ }")
		return g.render("kit.Segmented(ctx, kit.SegmentedOpts")
	})
}
