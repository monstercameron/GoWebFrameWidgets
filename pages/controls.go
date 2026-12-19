package pages

import (
	"context"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/router"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

var ctlPage = ds.Page()

// ControlsPage is the control lab: every control, every parameter adjustable at
// runtime, and the Go code that builds it ready to copy.
func ControlsPage(ctx context.Context, rc *router.Context) h.Node {
	return h.Main(ctlPage,
		Header(ctx, kit.Msg("ctl.title"), kit.Msg("ctl.lead")),
		ControlLab(ctx),
	)
}

// Header is the title block at the top of a page.
func Header(ctx context.Context, title, lead kit.Text) h.Node {
	return h.Div(h.H1(tokTitle, title.Node(ctx)), h.P(tokLead, lead.Node(ctx)))
}
