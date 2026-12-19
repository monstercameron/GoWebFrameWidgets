package pages

import (
	"context"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/router"

	"gowebframewidgets/ds"
	"gowebframewidgets/kit"
)

var ctlPage = ds.Page()

// ControlsPage is the control lab: every control, every parameter adjustable at
// runtime, and the Go code that builds it ready to copy.
func ControlsPage(ctx context.Context, rc *router.Context) h.Node {
	return h.Main(ctlPage,
		h.Div(h.H1(tokTitle, kit.Msg("ctl.title").Node(ctx)), h.P(tokLead, kit.Msg("ctl.lead").Node(ctx))),
		ControlLab(ctx),
	)
}
