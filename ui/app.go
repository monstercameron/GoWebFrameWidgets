package ui

import (
	"context"

	"github.com/monstercameron/GoWebFrameWerks/app"
	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/head"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/router"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
	"github.com/monstercameron/GoWebFrameWidgets/pages"
	"github.com/monstercameron/GoWebFrameWidgets/widgets"
)

// rootStyle paints the whole page. The shell carries the colour mode, so it
// also sets the colour scheme of native parts such as scrollbars and pickers.
var rootStyle = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("min-height: 100vh; background: var(--fw-bg); color: var(--fw-fg); color-scheme: var(--fw-color-scheme); font-family: var(--fw-font-body); line-height: var(--fw-leading-normal); transition: var(--fw-transition-fill)"))
}}

// theme is the design the site runs on: the stock one. An application tunes
// its own here; the Controls page tunes a copy live.
var theme = ds.Config{}

// NewApp wires the routes: design tokens first, then controls, widgets, charts and layouts.
// The options configure the router.
func NewApp(opts ...router.MuxOption) *app.App {
	mux := router.New(opts...)
	mux.HandleIndex(tokensRoute)
	mux.Handle("/controls", controlsRoute)
	mux.Handle("/widgets", widgetsRoute)
	mux.Handle("/charts", chartsRoute)
	mux.Handle("/layouts", func(ctx context.Context, rc *router.Context) h.Node {
		return shell(ctx, rc, "layouts", newMode(ctx), pages.LayoutsPage(ctx))
	})
	// base.css comes first: an @import is ignored after any other rule. It
	// holds the fonts and the document rules typed CSS cannot write
	// (FRAMEWORK_ERRORS.md, FW-012 and FW-015).
	global := append([]css.GlobalRule{css.ImportLayered("./base.css", css.LayerReset)}, theme.Globals()...)
	return app.New(mux,
		app.WithGlobalCSS(global...),
		app.WithI18n(i18n.Config{DefaultLocale: "en", Supported: []string{"en", "es", "ar"}, Bundle: newBundle()}))
}

// newMode is the page's colour mode switch. It follows the system until the
// visitor chooses, and keeps the choice under widgets.DefaultModeKey.
func newMode(ctx context.Context) *widgets.ModeToggle {
	return widgets.NewModeToggle(ctx, widgets.ModeToggleOpts{Common: kit.Common{ID: "mode-toggle", Size: kit.SizeSm}})
}

// shell puts the top bar above a page body. The colour mode is set here, on
// the shell, because the framework cannot set attributes on <html>
// (FRAMEWORK_ERRORS.md, FW-015).
func shell(ctx context.Context, rc *router.Context, page string, mode *widgets.ModeToggle, body h.Node) h.Node {
	i18n.SyncDocumentLang(ctx)
	return h.Div(rootStyle.Sheet(), h.Attr("data-shell", ""), h.BindAttr("data-theme", mode.Mode()),
		head.BindTitle(kit.Msg("bar.title."+page).Getter(ctx)),
		TopBar(ctx, rc, page, mode),
		body,
		h.Div(h.ID("modal-root")), // portal target for dialogs, drawers and toasts
	)
}

func tokensRoute(ctx context.Context, rc *router.Context) h.Node {
	return shell(ctx, rc, "tokens", newMode(ctx), pages.TokensPage(ctx, rc))
}

func controlsRoute(ctx context.Context, rc *router.Context) h.Node {
	mode := newMode(ctx)
	return shell(ctx, rc, "controls", mode, pages.ControlsPage(ctx, mode.Mode()))
}

func chartsRoute(ctx context.Context, rc *router.Context) h.Node {
	mode := newMode(ctx)
	return shell(ctx, rc, "charts", mode, pages.ChartsPage(ctx, mode.Mode()))
}

func widgetsRoute(ctx context.Context, rc *router.Context) h.Node {
	return shell(ctx, rc, "widgets", newMode(ctx), pages.WidgetsPage(ctx, rc))
}
