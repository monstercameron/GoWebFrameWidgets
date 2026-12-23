//go:build js && wasm

package main

import (
	"context"
	"maps"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/app"
	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/router"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
	"github.com/monstercameron/GoWebFrameWidgets/widgets"
)

var (
	pageStyle   = css.Style(css.Decls("display: flex; flex-direction: column; gap: var(--fw-space-md); padding: var(--fw-space-md)"))
	spacerStyle = css.Style(css.Decls("height: 100vh"))
	railBox     = css.Style(css.Decls("max-height: var(--fw-size-popup)"))
	markStyle   = css.Style(css.Decls("--w-tab-mark: var(--fw-emerald)"))
	bleedStyle  = css.Style(css.Decls("background: var(--fw-surface-alt)"))
	flexRowBox  = css.Style(css.Decls("display: flex; align-items: flex-start; gap: var(--fw-space-md)"))
	fitBox      = css.Style(css.Decls("width: fit-content"))
	blockWrap   = css.Style(css.Decls("max-width: 100%"))
)

func main() {
	mux := router.New(router.WithHashMode())
	mux.HandleIndex(toastAndControlsPage)
	mux.Handle("/tabs", tabsPage)
	mux.Handle("/rail", railPage)
	b := i18n.NewBundle("en")
	catalog := maps.Clone(kit.Catalog("en"))
	maps.Copy(catalog, widgets.Catalog("en"))
	plurals := kit.Plurals("en")
	maps.Copy(plurals, widgets.Plurals("en"))
	b.AddCatalog("en", i18n.Catalog{Messages: catalog, Plurals: plurals})
	if err := app.New(mux, app.WithGlobalCSS(ds.Globals()...), app.WithI18n(i18n.Config{DefaultLocale: "en", Supported: []string{"en"}, Bundle: b})).Mount("#app"); err != nil {
		println(err.Error())
	}
}

func toastAndControlsPage(ctx context.Context, _ *router.Context) h.Node {
	toaster := widgets.NewToaster(ctx, widgets.ToasterOpts{Common: kit.Common{ID: "toasts"}, Duration: -1})
	hasState := rx.New("false")
	drawerOpen := rx.New(false)
	bellClicks := rx.New(0)
	badgeRemoves := rx.New(0)
	plan := rx.New("rate")
	return h.Main(pageStyle, h.H1(h.T("Batch 1")), h.Div(h.ID("modal-root")), toaster.Node(ctx),
		// #297 Toaster rapid dismiss + re-show + Has
		h.Div(
			kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: "toast-show"}, Label: kit.Lit("Show outcome"), OnClick: func() {
				toaster.Show(widgets.Toast{ID: "outcome", Title: kit.Lit("To-do done"), ActionLabel: kit.Lit("Undo"), OnAction: func() {
					toaster.Show(widgets.Toast{ID: "outcome", Title: kit.Lit("Undone")})
				}})
				hasState.Set(strconv.FormatBool(toaster.Has("outcome")))
			}}),
			kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: "toast-reshow"}, Label: kit.Lit("Dismiss and re-show"), OnClick: func() {
				toaster.Dismiss("outcome")
				toaster.Show(widgets.Toast{ID: "outcome", Title: kit.Lit("Undone")})
				hasState.Set(strconv.FormatBool(toaster.Has("outcome")))
			}}),
			h.Span(h.ID("toast-has"), h.Text(hasState.Get)),
		),
		// #319 + #322 Toast narrow 200% and 2-line wrapping beside action
		h.Div(
			kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: "toast-bill"}, Label: kit.Lit("Bill"), OnClick: func() {
				toaster.Show(widgets.Toast{ID: "bill", Text: kit.Lit("Saved the electricity bill for December."), ActionLabel: kit.Lit("Undo")})
			}}),
			kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: "toast-shared"}, Label: kit.Lit("Shared"), OnClick: func() {
				toaster.Show(widgets.Toast{ID: "shared", Text: kit.Lit("Shared out $5,000."), ActionLabel: kit.Lit("Undo")})
			}}),
		),
		// #300 Panel PaddingNone
		widgets.Panel(ctx, widgets.PanelOpts{
			Common:        kit.Common{ID: "pad-panel"},
			Title:         kit.Lit("Accounts"),
			Padding:       widgets.PaddingNone,
			HeaderActions: []widgets.Action{{ID: "all", Label: kit.Lit("All"), Variant: kit.Ghost}},
			Actions:       []widgets.Action{{ID: "save", Label: kit.Lit("Save"), Variant: kit.Secondary}},
			Body:          func(context.Context) h.Node { return h.Div(bleedStyle, h.ID("pad-body-inner"), h.T("Full width rows")) },
		}),
		// #301 FileDrop inside Drawer
		kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: "open-drop"}, Label: kit.Lit("Open drop drawer"), OnClick: func() { drawerOpen.Set(true) }}),
		widgets.Drawer(ctx, widgets.DrawerOpts{SurfaceOpts: widgets.SurfaceOpts{
			Common: kit.Common{ID: "drop-drawer"}, Open: drawerOpen, Title: kit.Lit("Upload"), Dismissible: true,
			Body: func(ctx context.Context) h.Node {
				return widgets.FileDrop(ctx, widgets.FileDropOpts{Common: kit.Common{ID: "drop-one"}, Title: kit.Lit("Photo")})
			},
		}}),
		// #299 RadioGroup cards at 360px 200%
		widgets.Panel(ctx, widgets.PanelOpts{
			Common: kit.Common{ID: "radio-panel"},
			Title:  kit.Lit("Payoff order"),
			Body: func(ctx context.Context) h.Node {
				return kit.RadioGroup(ctx, kit.RadioGroupOpts{
					Common:      kit.Common{ID: "payoff"},
					Legend:      kit.Lit("Order"),
					Value:       plan,
					Layout:      kit.RadioCards,
					CardColumns: 2,
					Options: []kit.Option{
						{Value: "rate", Label: kit.Lit("Highest rate first"), Description: kit.Lit("April 2032, $26,043 interest")},
						{Value: "debt", Label: kit.Lit("Smallest debt first"), Description: kit.Lit("June 2032, $27,120 interest")},
					},
				})
			},
		}),
		// #299 Stacked RadioGroup & CheckboxGroup in flex row and fit-content parents keep natural width
		h.Div(flexRowBox, h.ID("choice-flex-row"),
			kit.RadioGroup(ctx, kit.RadioGroupOpts{
				Common: kit.Common{ID: "radio-in-flex"},
				Legend: kit.Lit("Sort order"),
				Value:  rx.New("name"),
				Options: []kit.Option{
					{Value: "name", Label: kit.Lit("Alphabetical")},
					{Value: "date", Label: kit.Lit("Most recent")},
				},
			}),
			kit.CheckboxGroup(ctx, kit.CheckboxGroupOpts{
				Common: kit.Common{ID: "check-in-flex"},
				Legend: kit.Lit("Show columns"),
				Values: kit.NewList("amount"),
				Options: []kit.Option{
					{Value: "amount", Label: kit.Lit("Transaction amount")},
					{Value: "category", Label: kit.Lit("Spending category")},
				},
			}),
		),
		h.Div(fitBox, h.ID("choice-fit"),
			kit.RadioGroup(ctx, kit.RadioGroupOpts{
				Common: kit.Common{ID: "radio-in-fit"},
				Legend: kit.Lit("Density"),
				Value:  rx.New("comfy"),
				Options: []kit.Option{
					{Value: "comfy", Label: kit.Lit("Comfortable")},
					{Value: "compact", Label: kit.Lit("Compact")},
				},
			}),
		),
		// #309 Badge pointer-events
		h.Div(
			widgets.Badge(ctx, widgets.BadgeOpts{
				Common: kit.Common{ID: "bell-badge"},
				Count:  rx.Const(12), Max: 9,
				Anchor: func(ctx context.Context) h.Node {
					return kit.Button(ctx, kit.ButtonOpts{
						Common: kit.Common{ID: "bell-btn"}, Label: kit.Lit("Notifications"), IconOnly: true, Icon: "🔔",
						OnClick: func() { bellClicks.Set(bellClicks.Peek() + 1) },
					})
				},
			}),
			h.Span(h.ID("bell-clicks"), h.Text(func(t *rx.Track) string { return strconv.Itoa(bellClicks.Get(t)) })),
			widgets.Badge(ctx, widgets.BadgeOpts{
				Common: kit.Common{ID: "rem-badge"},
				Label:  kit.Lit("New"),
				Anchor: func(ctx context.Context) h.Node {
					return kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: "rem-anchor"}, Label: kit.Lit("Item")})
				},
				OnRemove: func() { badgeRemoves.Set(badgeRemoves.Peek() + 1) },
			}),
			h.Span(h.ID("rem-count"), h.Text(func(t *rx.Track) string { return strconv.Itoa(badgeRemoves.Get(t)) })),
		),
	)
}

func tabsPage(ctx context.Context, _ *router.Context) h.Node {
	val := rx.New("history")
	renamed := rx.New(false)
	items := []widgets.Tab{
		{ID: "overview", Label: kit.Lit("Overview"), Body: func(context.Context) h.Node { return h.P(h.T("Overview body")) }},
		{ID: "accounts", Label: kit.Lit("Accounts"), Body: func(context.Context) h.Node { return h.P(h.T("Accounts body")) }},
		{ID: "budgets", Label: kit.Lit("Budgets"), Body: func(context.Context) h.Node { return h.P(h.T("Budgets body")) }},
		{ID: "history", Label: kit.Lit("Transaction history"), Body: func(context.Context) h.Node { return h.P(h.T("History body")) }},
	}
	blockItems := []widgets.Tab{
		{ID: "first", Label: kit.Fn(func(t *rx.Track) string {
			if renamed.Get(t) {
				return "A much longer first tab label"
			}
			return "First"
		}), Body: func(context.Context) h.Node { return h.P(h.T("First body")) }},
		{ID: "second", Label: kit.Lit("Second"), Body: func(context.Context) h.Node { return h.P(h.T("Second body")) }},
		{ID: "third", Label: kit.Lit("Third"), Body: func(context.Context) h.Node { return h.P(h.T("Third body")) }},
	}
	return h.Main(pageStyle, h.H1(h.T("Tabs test")),
		h.Div(spacerStyle),
		h.Div(markStyle,
			widgets.Tabs(ctx, widgets.TabsOpts{Common: kit.Common{ID: "scroll-tabs"}, Label: kit.Lit("Views"), Value: val, Slide: true, Tabs: items}),
		),
		kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: "go-first"}, Label: kit.Lit("Go overview"), OnClick: func() { val.Set("overview") }}),
		kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: "go-last"}, Label: kit.Lit("Go history"), OnClick: func() { val.Set("history") }}),
		h.Div(h.ID("block-wrap"), blockWrap,
			widgets.Tabs(ctx, widgets.TabsOpts{Common: kit.Common{ID: "block-tabs"}, Label: kit.Lit("Sections"), Block: true, Slide: true, Tabs: blockItems}),
		),
		kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: "rename-tab"}, Label: kit.Lit("Rename tab"), OnClick: func() { renamed.Set(true) }}),
		h.Div(spacerStyle),
	)
}

func railPage(ctx context.Context, _ *router.Context) h.Node {
	var items []widgets.NavItem
	for i := range 20 {
		id := "item-" + strconv.Itoa(i)
		items = append(items, widgets.NavItem{ID: id, Label: kit.Lit("Page " + strconv.Itoa(i)), Icon: "◈"})
	}
	openA := rx.New(false)
	openB := rx.New(false)
	val := rx.New("item-18")
	collapsed := rx.New(false)
	picked := rx.New("")
	return h.Main(pageStyle, h.H1(h.T("Rail test")),
		h.Div(spacerStyle),
		h.Div(
			widgets.NavRail(ctx, widgets.NavRailOpts{
				Common:      kit.Common{ID: "rail", Attrs: []h.Item{railBox}},
				Value:       val,
				Collapsible: true,
				Collapsed:   collapsed,
				OnSelect:    func(id string) { picked.Set(id) },
				Groups: []widgets.NavGroup{
					{ID: "ga", Label: kit.Lit("First group"), Collapsible: true, Open: openA, Items: items[:10]},
					{ID: "gb", Label: kit.Lit("Second group"), Collapsible: true, Open: openB, Items: items[10:]},
				},
			}),
		),
		kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: "pick-a"}, Label: kit.Lit("Pick 2"), OnClick: func() { val.Set("item-2") }}),
		kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: "collapse-rail"}, Label: kit.Lit("Collapse rail"), OnClick: func() { collapsed.Set(true) }}),
		h.Span(h.ID("rail-picked"), h.Text(picked.Get)),
		h.Div(spacerStyle),
	)
}
