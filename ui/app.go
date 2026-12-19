package ui

import (
	"context"

	"github.com/monstercameron/GoWebFrameWerks/app"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/router"

	"gowebframewidgets/ds"
	"gowebframewidgets/pages"
	"gowebframewidgets/shared"
	"gowebframewidgets/widgets"
)

var (
	rootStyle = ds.SX("min-height: 100vh; background: var(--fw-bg); color: var(--fw-fg)")
	pageStyle = ds.Page()
)

// NewApp wires the routes: design tokens first, then controls, then widgets.
func NewApp() *app.App {
	mux := router.New()
	mux.HandleIndex(tokensRoute)
	mux.Handle("/controls", controlsRoute)
	mux.Handle("/widgets", widgetsRoute)
	return app.New(mux,
		app.WithRPC(shared.Registry),
		app.WithGlobalCSS(ds.Globals()...),
		app.WithI18n(i18n.Config{DefaultLocale: "en", Supported: []string{"en", "es", "ar"}, Bundle: newBundle()}))
}

// shell puts the top bar above a page body. filter is non-nil only on the
// widgets page, where the bar shows the gallery filters.
func shell(ctx context.Context, rc *router.Context, page string, filter *widgets.Filter, body h.Node) h.Node {
	i18n.SyncDocumentLang(ctx)
	return h.Div(rootStyle,
		TopBar(ctx, rc, page, filter),
		body,
		h.Div(h.ID("modal-root")), // portal target for dialogs, drawers and toasts
	)
}

func tokensRoute(ctx context.Context, rc *router.Context) h.Node {
	return shell(ctx, rc, "tokens", nil, pages.TokensPage(ctx, rc))
}

func controlsRoute(ctx context.Context, rc *router.Context) h.Node {
	return shell(ctx, rc, "controls", nil, pages.ControlsPage(ctx, rc))
}

func widgetsRoute(ctx context.Context, rc *router.Context) h.Node {
	f := widgets.NewFilter()
	return shell(ctx, rc, "widgets", f, h.Main(pageStyle,
		h.P(ds.Muted, h.T("Headless a11y widgets from GoWebFrameWerks, animated with the native anim package and styled only from design tokens.")),
		widgets.Gallery(ctx, f)))
}
