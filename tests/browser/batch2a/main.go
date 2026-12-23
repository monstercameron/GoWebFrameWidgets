//go:build js && wasm

package main

import (
	"context"
	"maps"
	"strconv"
	"strings"
	"time"

	"github.com/monstercameron/GoWebFrameWerks/a11y"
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
	pageStyle    = css.Style(css.Decls("display: flex; flex-direction: column; gap: var(--fw-space-md); padding: var(--fw-space-md); max-width: 100%; box-sizing: border-box"))
	rightEdgeRow = css.Style(css.Decls("display: flex; justify-content: flex-end; width: 100%"))
	midPageRow   = css.Style(css.Decls("display: flex; justify-content: flex-end; width: 100%; margin-top: calc(100vh / 2)"))
)

func main() {
	mux := router.New(router.WithHashMode())
	mux.HandleIndex(homePage)
	mux.Handle("/menu", menuPage)
	mux.Handle("/menu-bar", menuBarPage)
	mux.Handle("/contrast", contrastPage)
	mux.Handle("/period", periodPage)
	mux.Handle("/filter", filterPage)
	mux.Handle("/expr", exprPage)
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

func homePage(ctx context.Context, _ *router.Context) h.Node {
	longOpen := rx.New(false)
	shortOpen := rx.New(false)
	lastCmd := rx.New("")
	dynCmds := rx.NewEqual([]widgets.Command{
		{ID: "settings", Label: kit.Lit("Settings"), Group: kit.Lit("App"), Keywords: "open preferences"},
		{ID: "open-doc", Label: kit.Lit("Open document"), Group: kit.Lit("Files"), Shortcut: "Ctrl+O", Leading: func(context.Context) h.Node { return h.Span(h.Data("lead", "v1"), h.T("1")) }, OnRun: func() { lastCmd.Set("open-doc-v1") }},
		{ID: "open-tab", Label: kit.Lit("Open tab"), Group: kit.Lit("Files")},
	}, nil)
	manyCmds := make([]widgets.Command, 80)
	for i := range manyCmds {
		group := "Match "
		if i%2 == 0 {
			group = "Noise "
		}
		manyCmds[i] = widgets.Command{
			ID:    "cmd-" + strconv.Itoa(i),
			Label: kit.Lit(group + "Entry " + strconv.Itoa(i)),
		}
	}
	longText := strings.Repeat("Review the monthly ledger entries carefully before confirming the transfer across all linked accounts. ", 8)
	return h.Main(pageStyle, h.H1(h.T("Batch 2A")), h.Div(h.ID("modal-root")),
		// #320 Dialog with long text only vs short text only
		h.Div(
			kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: "open-long"}, Label: kit.Lit("Open long dialog"), OnClick: func() { longOpen.Set(true) }}),
			kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: "open-short"}, Label: kit.Lit("Open short dialog"), OnClick: func() { shortOpen.Set(true) }}),
		),
		widgets.Dialog(ctx, widgets.DialogOpts{SurfaceOpts: widgets.SurfaceOpts{
			Common: kit.Common{ID: "dlg-long"}, Open: longOpen, Title: kit.Lit("Confirm transfer"),
			Text:    kit.Lit(longText),
			Actions: []widgets.Action{{ID: "cancel", Label: kit.Lit("Cancel"), Variant: kit.Ghost}, {ID: "ok", Label: kit.Lit("Confirm")}},
		}}),
		widgets.Dialog(ctx, widgets.DialogOpts{SurfaceOpts: widgets.SurfaceOpts{
			Common: kit.Common{ID: "dlg-short"}, Open: shortOpen, Title: kit.Lit("Short confirm"),
			Text:    kit.Lit("Are you sure?"),
			Actions: []widgets.Action{{ID: "ok", Label: kit.Lit("Confirm")}},
		}}),
		// #314 CommandPalette with Rank, GroupHeadings, CommandsFn
		h.Div(
			kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: "add-cmd"}, Label: kit.Lit("Add command"), OnClick: func() {
				dynCmds.Set(append(dynCmds.Peek(), widgets.Command{ID: "open-new", Label: kit.Lit("Open new ledger"), Group: kit.Lit("Files")}))
			}}),
			kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: "update-cmd"}, Label: kit.Lit("Update command"), OnClick: func() {
				next := make([]widgets.Command, len(dynCmds.Peek()))
				copy(next, dynCmds.Peek())
				for i := range next {
					if next[i].ID == "open-doc" {
						next[i].Shortcut = "Ctrl+Shift+O"
						next[i].Leading = func(context.Context) h.Node { return h.Span(h.Data("lead", "v2"), h.T("2")) }
						next[i].OnRun = func() { lastCmd.Set("open-doc-v2") }
					}
				}
				dynCmds.Set(next)
			}}),
			widgets.CommandPalette(ctx, widgets.CommandOpts{
				Common:        kit.Common{ID: "cmd-pal"},
				TriggerLabel:  kit.Lit("Commands"),
				GroupHeadings: true,
				CommandsFn:    dynCmds.Get,
				Rank: func(c widgets.Command, _, q string) int {
					if q == "" {
						return 0
					}
					if strings.HasPrefix(strings.ToLower(c.Label.Resolve(ctx)), q) {
						return 100
					}
					return 10
				},
			}),
			widgets.CommandPalette(ctx, widgets.CommandOpts{
				Common:       kit.Common{ID: "cmd-many"},
				TriggerLabel: kit.Lit("Many commands"),
				Commands:     manyCmds,
			}),
			h.Span(h.ID("cmd-result"), h.Text(lastCmd.Get)),
		),
	)
}

func menuPage(ctx context.Context, _ *router.Context) h.Node {
	picked := rx.New("")
	return h.Main(pageStyle, h.H1(h.T("Menu")), h.Div(h.ID("modal-root")),
		h.Div(rightEdgeRow, widgets.Menu(ctx, widgets.MenuOpts{
			Common: kit.Common{ID: "more-menu"},
			Label:  kit.Lit("More"),
			Items: []widgets.MenuEntry{
				{ID: "account", Label: kit.Lit("Filter account"), Attrs: []h.Item{h.Data("menu-parent", "account")}, Children: []widgets.MenuEntry{
					{ID: "all", Label: kit.Lit("Everything")},
					{ID: "checking", Label: kit.Lit("Primary Checking")},
					{ID: "savings", Label: kit.Lit("Reserve Savings")},
					{ID: "brokerage", Label: kit.Lit("Investment Brokerage")},
				}},
				{ID: "export", Label: kit.Lit("Export CSV")},
			},
			OnSelect: func(id string) { picked.Set(id) },
		})),
		h.Span(h.ID("menu-picked"), h.Text(picked.Get)),
	)
}

func menuBarPage(ctx context.Context, _ *router.Context) h.Node {
	picked := rx.New("")
	return h.Main(pageStyle, h.H1(h.T("Menu with bar")), h.Div(h.ID("modal-root")),
		h.Div(midPageRow, widgets.Menu(ctx, widgets.MenuOpts{
			Common: kit.Common{ID: "bar-menu"},
			Label:  kit.Lit("Row actions"),
			Items: []widgets.MenuEntry{
				{ID: "open", Label: kit.Lit("Open")},
				{ID: "edit", Label: kit.Lit("Edit")},
				{ID: "duplicate", Label: kit.Lit("Duplicate")},
				{ID: "move", Label: kit.Lit("Move to"), Attrs: []h.Item{h.Data("menu-parent", "move")}, Children: []widgets.MenuEntry{
					{ID: "inbox", Label: kit.Lit("Inbox")},
					{ID: "archive", Label: kit.Lit("Archive")},
					{ID: "review", Label: kit.Lit("Review")},
					{ID: "flag", Label: kit.Lit("Flagged")},
				}},
				{ID: "pin", Label: kit.Lit("Pin")},
				{ID: "share", Label: kit.Lit("Share")},
				{ID: "export", Label: kit.Lit("Export")},
				{ID: "delete", Label: kit.Lit("Delete")},
			},
			OnSelect: func(id string) { picked.Set(id) },
		})),
		h.Span(h.ID("menu-bar-picked"), h.Text(picked.Get)),
		widgets.BottomBar(ctx, widgets.BottomBarOpts{
			Common: kit.Common{ID: "bottom"},
			Label:  kit.Lit("Main"),
			Items: []widgets.BottomBarItem{
				{ID: "home", Label: kit.Lit("Home"), Icon: "H", Href: "/"},
				{ID: "list", Label: kit.Lit("Menu"), Icon: "M", Href: "/menu-bar"},
			},
		}),
	)
}

func contrastPage(ctx context.Context, _ *router.Context) h.Node {
	seg := rx.New("month")
	rail := rx.New("overview")
	tab := rx.New("one")
	slideTab := rx.New("one")
	return h.Main(pageStyle, h.H1(h.T("Contrast")),
		kit.Segmented(ctx, kit.SegmentedOpts{
			Common: kit.Common{ID: "seg"},
			Label:  kit.Lit("Period"),
			Value:  seg,
			Options: []kit.Option{
				{Value: "month", Label: kit.Lit("Month")},
				{Value: "year", Label: kit.Lit("Year")},
			},
		}),
		widgets.NavRail(ctx, widgets.NavRailOpts{
			Common: kit.Common{ID: "rail"},
			Value:  rail,
			Groups: []widgets.NavGroup{{
				Items: []widgets.NavItem{
					{ID: "overview", Label: kit.Lit("Overview")},
					{ID: "accounts", Label: kit.Lit("Accounts")},
				},
			}},
		}),
		widgets.Tabs(ctx, TabsOptsOr("tabs-line", tab, false)),
		widgets.Tabs(ctx, TabsOptsOr("tabs-slide", slideTab, true)),
	)
}

func TabsOptsOr(id string, v *rx.Signal[string], slide bool) widgets.TabsOpts {
	return widgets.TabsOpts{
		Common: kit.Common{ID: id},
		Value:  v,
		Slide:  slide,
		Tabs: []widgets.Tab{
			{ID: "one", Label: kit.Lit("One"), Body: func(context.Context) h.Node { return h.T("First") }},
			{ID: "two", Label: kit.Lit("Two"), Body: func(context.Context) h.Node { return h.T("Second") }},
		},
	}
}

func periodPage(ctx context.Context, _ *router.Context) h.Node {
	monthPreset := widgets.PeriodPreset{
		ID: "month", Label: kit.Lit("Month"),
		Resolve: func(d a11y.CalendarDate) (a11y.CalendarDate, a11y.CalendarDate) {
			return a11y.CalendarDate{Year: d.Year, Month: d.Month, Day: 1},
				a11y.CalendarDate{Year: d.Year, Month: d.Month, Day: a11y.DaysInMonth(d.Year, d.Month)}
		},
	}
	return h.Main(pageStyle, h.H1(h.T("Period")), h.Div(h.ID("modal-root")),
		widgets.PeriodPicker(ctx, widgets.PeriodPickerOpts{
			Common:       kit.Common{ID: "picker"},
			Label:        kit.Lit("Statement month"),
			Layout:       widgets.PeriodInline,
			Granularity:  widgets.PeriodMonth,
			ReferenceDay: a11y.CalendarDate{Year: 2026, Month: time.May, Day: 1},
			Presets:      []widgets.PeriodPreset{monthPreset},
			FormatPeriod: func(_ context.Context, p widgets.Period) kit.Text {
				d, ok := a11y.ParseISO(p.Start)
				if !ok {
					return kit.Lit(p.Start)
				}
				return kit.Lit(d.Month.String() + " " + "2026")
			},
		}),
	)
}

func filterPage(ctx context.Context, _ *router.Context) h.Node {
	opts := rx.NewEqual([]widgets.FilterOption(nil), nil)
	state := widgets.NewFilterBarState(widgets.FilterBarState{
		Choices: []widgets.FilterChoice{{Facet: "account", Value: "acc-1"}},
	})
	return h.Main(pageStyle, h.H1(h.T("Filters")), h.Div(h.ID("modal-root")),
		kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: "load-opts"}, Label: kit.Lit("Load options"), OnClick: func() {
			opts.Set([]widgets.FilterOption{{ID: "acc-1", Label: kit.Lit("Checking")}, {ID: "acc-2", Label: kit.Lit("Savings")}})
		}}),
		widgets.FilterBar(ctx, widgets.FilterBarOpts{
			Common: kit.Common{ID: "fbar"},
			State:  state,
			Preset: widgets.FilterBarFolded,
			Facets: []widgets.FilterFacet{
				{ID: "account", Label: kit.Lit("Account"), OptionsFn: opts.Get},
				{ID: "amount", Label: kit.Lit("Amount"),
					ChipLabel: func(_ context.Context, v string) kit.Text { return kit.Lit("Between " + v) },
					Render: func(ctx context.Context, fc widgets.FilterFacetControl) h.Node {
						return kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: "set-range"}, Label: kit.Lit("20 to 100"), OnClick: func() {
							fc.Set([]string{"20 to 100"})
						}})
					}},
			},
		}),
	)
}

func exprPage(ctx context.Context, _ *router.Context) h.Node {
	draft := rx.New("rent + food * ")
	diags := rx.NewEqual([]widgets.ExpressionDiagnostic{
		{Start: 12, End: 14, Message: kit.Lit("Unexpected operator at end")},
	}, nil)
	return h.Main(pageStyle, h.H1(h.T("Expression")),
		widgets.ExpressionEditor(ctx, widgets.ExpressionEditorOpts{
			Common:      kit.Common{ID: "expr"},
			Label:       kit.Lit("Formula"),
			Draft:       draft,
			Diagnostics: diags.Get,
		}),
	)
}
