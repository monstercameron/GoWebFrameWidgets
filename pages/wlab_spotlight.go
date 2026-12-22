package pages

// The lab for the Spotlight, which points at a control that is already on the page.

import (
	"context"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
	"github.com/monstercameron/GoWebFrameWidgets/widgets"
)

func spotlightLab() *lab {
	params := []*param{
		choose("target", "Point at", "export", "export", "save", "missing"),
		content("note", "Note", "Export is here"),
	}
	return widgetLab("feedback", "spotlight", "Spotlight", params,
		func(ctx context.Context, l *lab) h.Node {
			spot := widgets.NewSpotlight(ctx, widgets.SpotlightOpts{Common: demo(l)})
			return h.Div(
				kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: "demo-spot-export", Attrs: []h.Item{spot.Target("export")}}, Label: kit.Lit("Export")}),
				kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: "demo-spot-save", Attrs: []h.Item{spot.Target("save")}}, Label: kit.Lit("Save")}),
				kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: "demo-spot-point"}, Label: kit.Lit("Point"), OnClick: func() { spot.Point(l.s("target"), l.text("note")) }}),
				kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: "demo-spot-clear"}, Variant: kit.Ghost, Label: kit.Lit("Clear"), OnClick: spot.Clear}),
				spot.Note(ctx, kit.Lit("Close")))
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			return g.render("spot := widgets.NewSpotlight(ctx, widgets.SpotlightOpts") +
				"\n\n// On the control, in its attributes:\n" +
				`kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: "export", Attrs: []h.Item{spot.Target("export")}}, Label: kit.Lit("Export")})` +
				"\n\n// Once, in the shell:\nspot.Note(ctx, kit.Lit(\"Close\"))" +
				"\n\n// When there is something to point at:\nspot.Point(" + strconv.Quote(l.s("target")) + ", kit.Lit(" + strconv.Quote(l.s("note")) + "))"
		})
}
