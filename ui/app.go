package ui

import (
	"context"

	"github.com/monstercameron/GoWebFrameWerks/app"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/head"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/router"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
	"github.com/monstercameron/GoWebFrameWidgets/pages"
)

var rootStyle = ds.SX("min-height: 100vh; background: var(--fw-bg); color: var(--fw-fg)")

// linkPrefix is "#" when routes live in the URL fragment, as on static hosting.
var linkPrefix string

// NewApp wires the routes: design tokens first, then controls, then widgets.
// The options configure the router.
func NewApp(opts ...router.MuxOption) *app.App {
	mux := router.New(opts...)
	linkPrefix = ""
	if mux.HashMode() {
		linkPrefix = "#"
	}
	mux.HandleIndex(tokensRoute)
	mux.Handle("/controls", controlsRoute)
	mux.Handle("/widgets", widgetsRoute)
	return app.New(mux,
		app.WithGlobalCSS(ds.Globals()...),
		app.WithI18n(i18n.Config{DefaultLocale: "en", Supported: []string{"en", "es", "ar"}, Bundle: newBundle()}))
}

// shell puts the top bar above a page body. filter is non-nil only on the
// widgets page, where the bar shows the gallery filters.
func shell(ctx context.Context, rc *router.Context, page string, filter *pages.Filter, body h.Node) h.Node {
	i18n.SyncDocumentLang(ctx)
	return h.Div(rootStyle,
		head.BindTitle(kit.Msg("bar.title."+page).Getter(ctx)),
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
	f := pages.NewFilter()
	return shell(ctx, rc, "widgets", f, pages.WidgetsPage(ctx, rc, f))
}
