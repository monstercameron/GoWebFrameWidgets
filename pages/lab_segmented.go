package pages

import (
	"context"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// ---- Segmented ---------------------------------------------------------------

func segmentedLab() *lab {
	return newLab("segmented", "Segmented", []*param{
		textParam("label", "Label", "Range", false),
		textParam("optionDescription", "Options[0].Description", "Choose a reporting interval.", false),
		textParam("starting", "Value", "b", true),
		textParam("first", "Options[0]", "Day", true),
		textParam("second", "Options[1]", "Week", true),
		textParam("third", "Options[2]", "Month", true),
		flagParam("lastDisabled", "Options[2].Disabled", false, true),
		flagParam("wrap", "Wrap", false, true),
		flagParam("joined", "Joined", false, true),
		choiceParam("orientation", "Orientation", "horizontal", true, "horizontal", "vertical"),
		flagParam("equalWidth", "EqualWidth", false, true),
		flagParam("dynamic", "OptionsFn", false, true),
		flagParam("rtl", "RightToLeft", false, true),
		callback("onChange", "OnChange"),
		browser(onFocus, true), browser(onKey, false), browser(onClick, false), browser(onPointer, false),
	}, func(ctx context.Context, l *lab) h.Node {
		opts := []kit.Option{
			{Value: "a", Label: kit.Lit(l.s("first")), Description: kit.Lit(l.s("optionDescription"))},
			{Value: "b", Label: kit.Lit(l.s("second"))},
			{Value: "c", Label: kit.Lit(l.s("third")), Disabled: l.b("lastDisabled")},
		}
		orientation := kit.Horizontal
		if l.s("orientation") == "vertical" {
			orientation = kit.Vertical
		}
		o := kit.SegmentedOpts{Common: l.common(), Label: l.text("label"), Value: rx.New(l.s("starting")), Options: opts, Wrap: l.b("wrap"), Joined: l.b("joined"), Orientation: orientation, EqualWidth: l.b("equalWidth"), RightToLeft: l.b("rtl")}
		if l.b("dynamic") {
			dynamic := rx.NewMemoEqual(ctx, nil, func(*rx.Track) []kit.Option { return opts })
			o.Options = nil
			o.OptionsFn = dynamic.Get
		}
		if l.b("onChange") {
			o.OnChange = l.logValue("OnChange")
		}
		return kit.Segmented(ctx, o)
	}, func(t *rx.Track, l *lab) string {
		g := &literal{}
		g.add("Common", l.commonCode(t))
		g.add("Label", quote(l.sT(t, "label")))
		g.add("Value", "rx.New("+strconv.Quote(l.sT(t, "starting"))+")")
		third := `{Value: "c", Label: kit.Lit(` + strconv.Quote(l.sT(t, "third")) + `)`
		if l.bT(t, "lastDisabled") {
			third += ", Disabled: true"
		}
		if !l.bT(t, "dynamic") {
			g.add("Options", "[]kit.Option{\n\t\t{Value: \"a\", Label: kit.Lit("+strconv.Quote(l.sT(t, "first"))+"), Description: kit.Lit("+strconv.Quote(l.sT(t, "optionDescription"))+")},\n\t\t{Value: \"b\", Label: kit.Lit("+strconv.Quote(l.sT(t, "second"))+")},\n\t\t"+third+"},\n\t}")
		} else {
			g.add("OptionsFn", "func(*rx.Track) []kit.Option { return []kit.Option{{Value: \"a\", Label: kit.Lit("+strconv.Quote(l.sT(t, "first"))+"), Description: kit.Lit("+strconv.Quote(l.sT(t, "optionDescription"))+")}, {Value: \"b\", Label: kit.Lit("+strconv.Quote(l.sT(t, "second"))+")}, "+third+"}} }")
		}
		if l.bT(t, "wrap") {
			g.add("Wrap", "true")
		}
		if l.bT(t, "joined") {
			g.add("Joined", "true")
		}
		if l.sT(t, "orientation") == "vertical" {
			g.add("Orientation", "kit.Vertical")
		}
		if l.bT(t, "equalWidth") {
			g.add("EqualWidth", "true")
		}
		if l.bT(t, "rtl") {
			g.add("RightToLeft", "true")
		}
		l.addCallback(t, g, "onChange", "OnChange", "func(value string) { /* the chosen option */ }")
		return g.render("kit.Segmented(ctx, kit.SegmentedOpts")
	})
}
