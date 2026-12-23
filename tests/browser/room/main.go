//go:build js && wasm

// Command room renders the widgets that have to make room: for letters of twice the
// size on a phone, for a finger, for a focus ring, for a sticky bar and on paper.
package main

import (
	"context"
	"maps"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/a11y"
	"github.com/monstercameron/GoWebFrameWerks/app"
	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/router"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/charts"
	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
	"github.com/monstercameron/GoWebFrameWidgets/widgets"
)

var (
	page  = css.Style(css.Decls("display: flex; flex-direction: column; gap: var(--fw-space-md); padding: var(--fw-space-md)"))
	small = css.Style(css.Decls("width: 200px"))
	query = css.Style(css.Decls("container-type: inline-size"))
	fill  = css.Style(css.Decls("min-height: 100vh"))
	split = css.Style(css.Decls("display: flex; justify-content: space-between"))
)

func id(s string) kit.Common { return kit.Common{ID: s} }

func text(s string) func(context.Context) h.Node {
	return func(context.Context) h.Node { return h.P(h.T(s)) }
}

func main() {
	mux := router.New(router.WithHashMode())
	mux.HandleIndex(widgetsPage)
	mux.Handle("/dates", datesPage)
	mux.Handle("/kit", kitPage)
	mux.Handle("/bar", barPage)
	mux.Handle("/paper", paperPage)
	mux.Handle("/charts", chartsPage)
	b := i18n.NewBundle("en")
	catalog := maps.Clone(kit.Catalog("en"))
	maps.Copy(catalog, widgets.Catalog("en"))
	maps.Copy(catalog, charts.Catalog("en"))
	plurals := kit.Plurals("en")
	maps.Copy(plurals, widgets.Plurals("en"))
	b.AddCatalog("en", i18n.Catalog{Messages: catalog, Plurals: plurals})
	if err := app.New(mux, app.WithGlobalCSS(ds.Globals()...), app.WithI18n(i18n.Config{DefaultLocale: "en", Supported: []string{"en"}, Bundle: b})).Mount("#app"); err != nil {
		println(err.Error())
	}
}

func widgetsPage(ctx context.Context, _ *router.Context) h.Node {
	update := []widgets.Action{{ID: "update", Label: kit.Lit("Update balance"), Variant: kit.Secondary}}
	ten := kit.Lit("The balance of this account differs from the bank statement today.")
	toaster := widgets.NewToaster(ctx, widgets.ToasterOpts{Common: id("toasts"), Duration: 1500 * 1000 * 1000})
	tall, form := rx.New(false), rx.New(false)
	type card struct{ id, title, amount string }
	lanes := []widgets.BoardLane[card]{{ID: "high", Label: kit.Lit("High")}, {ID: "low", Label: kit.Lit("Low")}}
	for i := range 7 {
		n := strconv.Itoa(i)
		title := "Pay"
		if i == 1 {
			title = "Compare the offers for the electricity contract of next year"
		}
		lanes[0].Items = append(lanes[0].Items, card{"c" + n, title, "$" + n + "0"})
	}
	chosen := rx.New("")
	menu := []widgets.MenuEntry{{ID: "rename", Label: kit.Lit("Rename")}, {ID: "download", Label: kit.Lit("Download"), Children: []widgets.MenuEntry{
		{ID: "pdf", Label: kit.Lit("PDF")},
		{ID: "table", Label: kit.Lit("Table"), Children: []widgets.MenuEntry{{ID: "csv", Label: kit.Lit("CSV")}}},
	}}}
	pick := func(s string) { chosen.Set(s) }
	rules := []string{"coffee|Goes to Dining", "groceries|Goes to Shopping and to the household budget"}
	return h.Main(page, h.H1(h.T("Room")), h.Div(h.ID("modal-root")), toaster.Node(ctx),
		h.P(h.ID("chosen"), h.Text(chosen.Get)),
		widgets.Menu(ctx, widgets.MenuOpts{Common: id("menu"), Label: kit.Lit("More"), Items: menu, OnSelect: pick}),
		widgets.ContextMenu(ctx, widgets.ContextMenuOpts{Common: id("context"), TriggerID: "area", Label: kit.Lit("Area"), Target: text("Right click here"), Items: menu, OnSelect: pick}),
		widgets.Menubar(ctx, widgets.MenubarOpts{Common: id("menubar"), Label: kit.Lit("Bar"), Menus: []widgets.BarMenu{{ID: "file", Label: kit.Lit("File"), Items: menu}}, OnSelect: func(_, item string) { chosen.Set(item) }}),
		widgets.Panel(ctx, widgets.PanelOpts{Common: id("panel"), Title: kit.Lit("You own"), HeaderActions: []widgets.Action{{ID: "all", Label: kit.Lit("All accounts"), Variant: kit.Ghost}}, Body: text("Body")}),
		widgets.Panel(ctx, widgets.PanelOpts{Common: id("folding"), Title: kit.Lit("You own"), Collapsible: true, HeaderActions: []widgets.Action{{ID: "all", Label: kit.Lit("All accounts"), Variant: kit.Ghost}}, Body: text("Body")}),
		widgets.Accordion(ctx, widgets.AccordionOpts{Common: id("accordion"), Marker: widgets.MarkerChevron, Sections: []widgets.Section{
			{ID: "wrong", Title: kit.Lit("An account shows the wrong balance. What now?"), Badge: kit.Lit("Accounts and transactions"), Body: text("Body")},
			{ID: "short", Title: kit.Lit("Short"), Badge: kit.Lit("2"), Body: text("Body")},
		}}),
		h.Div(small,
			widgets.Alert(ctx, widgets.AlertOpts{Common: id("alert"), Tone: widgets.ToneWarning, Text: ten, Actions: update, Dismissible: true}),
			widgets.Alert(ctx, widgets.AlertOpts{Common: id("alert-end"), Tone: widgets.ToneWarning, Text: ten, Actions: update, ActionPlacement: widgets.AlertActionsTrailing, Dismissible: true})),
		widgets.Alert(ctx, widgets.AlertOpts{Common: id("alert-wide"), Tone: widgets.ToneWarning, Title: kit.Lit("Balance"), Text: ten, Actions: update, Dismissible: true}),
		widgets.Descriptions(ctx, widgets.DescriptionsOpts{Common: id("facts"), Inline: true, Items: []widgets.Description{{Term: kit.Lit("Money that comes in"), Value: kit.Lit("$2,105.05")}, {Term: kit.Lit("Out"), Value: kit.Lit("$1")}}}),
		widgets.EmptyState(ctx, widgets.EmptyOpts{Common: id("empty"), Title: kit.Lit("Nothing yet"), Text: kit.Lit("Add the first one."), Actions: []widgets.Action{{ID: "add", Label: kit.Lit("Add transaction")}, {ID: "import", Label: kit.Lit("Import from your bank"), Variant: kit.Secondary}, {ID: "later", Label: kit.Lit("Later"), Variant: kit.Ghost}}}),
		widgets.EmptyState(ctx, widgets.EmptyOpts{Common: id("empty-start"), Alignment: widgets.EmptyStart, Title: kit.Lit("Nothing yet"), Actions: []widgets.Action{{ID: "add", Label: kit.Lit("Add transaction")}, {ID: "import", Label: kit.Lit("Import from your bank"), Variant: kit.Secondary}, {ID: "later", Label: kit.Lit("Later"), Variant: kit.Ghost}}}),
		widgets.SortableList(ctx, widgets.SortableListOpts[string]{Common: id("rules"), Label: kit.Lit("Rules"), Items: rules, MoveButtons: true, Key: func(s string) string { return s[:4] }, HandleLabel: func(s string) kit.Text { return kit.Lit("Move " + s[:4]) }, OnMove: func(int, int) {},
			Card: func(_ context.Context, s string) h.Node { return h.Span(h.T(s)) }}),
		widgets.Board(ctx, widgets.BoardOpts[card]{Common: id("board"), Label: kit.Lit("Tasks"), Lanes: lanes, Limit: 3, HideMenu: true, Key: func(c card) string { return c.id }, HandleLabel: func(c card) kit.Text { return kit.Lit("Move " + c.id) }, OnMove: func(widgets.BoardMove) {},
			Card: func(_ context.Context, c card) h.Node {
				return h.Div(query, h.Data("card", c.id), h.Div(split, h.Span(h.T(c.title)), h.Span(h.T(c.amount))))
			}}),
		kit.Button(ctx, kit.ButtonOpts{Common: id("say"), Label: kit.Lit("Save"), OnClick: func() {
			toaster.Show(widgets.Toast{ID: "saved", Title: kit.Lit("Answer saved"), ActionLabel: kit.Lit("Undo"), KeepOnAction: true})
		}}),
		kit.Button(ctx, kit.ButtonOpts{Common: id("say-long"), Label: kit.Lit("Save all"), OnClick: func() {
			toaster.Show(widgets.Toast{ID: "long", Duration: -1, Text: kit.Lit("All of the answers on this page were saved and sent to the others."), ActionLabel: kit.Lit("Undo")})
		}}),
		kit.Button(ctx, kit.ButtonOpts{Common: id("open-tall"), Label: kit.Lit("Terms"), OnClick: func() { tall.Set(true) }}),
		kit.Button(ctx, kit.ButtonOpts{Common: id("open-form"), Label: kit.Lit("Form"), OnClick: func() { form.Set(true) }}),
		widgets.Dialog(ctx, widgets.DialogOpts{SurfaceOpts: widgets.SurfaceOpts{Common: id("tall"), Open: tall, Title: kit.Lit("Terms"), Body: func(context.Context) h.Node { return h.Div(h.Div(fill, h.T("Long")), h.Div(fill), h.Div(fill)) }, Actions: []widgets.Action{{ID: "ok", Label: kit.Lit("Agree")}}}}),
		widgets.Drawer(ctx, widgets.DrawerOpts{SurfaceOpts: widgets.SurfaceOpts{Common: id("drawer"), Open: form, Title: kit.Lit("Form"), Dismissible: true, Body: func(ctx context.Context) h.Node {
			return kit.RadioGroup(ctx, kit.RadioGroupOpts{Common: id("kind"), Legend: kit.Lit("Kind"), Value: rx.New("a"), Options: []kit.Option{{Value: "a", Label: kit.Lit("One")}, {Value: "b", Label: kit.Lit("Two")}}})
		}}}),
	)
}

func datesPage(ctx context.Context, _ *router.Context) h.Node {
	today := a11y.CalendarDate{Year: 2026, Month: 12, Day: 19}
	money := func(_ context.Context, d a11y.CalendarDate) h.Node {
		if d.Day%3 != 0 {
			return h.Fragment()
		}
		return h.Span(h.T("$1,234"))
	}
	week := func(context.Context, a11y.CalendarDate) h.Node { return h.Span(h.T("$5,120")) }
	return h.Main(page, h.H1(h.T("Dates")),
		widgets.Calendar(ctx, widgets.CalendarOpts{Common: id("plain"), Label: kit.Lit("Plain"), Value: rx.New("2026-12-22"), Today: &today}),
		widgets.DateRangePicker(ctx, widgets.DateRangePickerOpts{Common: id("range"), Label: kit.Lit("Range"), Start: rx.New("2026-12-10"), End: rx.New("2026-12-14")}),
		widgets.Calendar(ctx, widgets.CalendarOpts{Common: id("fluid"), Label: kit.Lit("Money by day"), Fluid: true, Value: rx.New("2026-12-22"), Today: &today, DayContent: money, WeekContent: week,
			DayMeta: func(d a11y.CalendarDate) widgets.CalendarDayMeta {
				if d.Day%3 != 0 {
					return widgets.CalendarDayMeta{}
				}
				return widgets.CalendarDayMeta{Count: 2}
			}}),
	)
}

func kitPage(ctx context.Context, _ *router.Context) h.Node {
	options := []kit.Option{{Value: "day", Label: kit.Lit("Day")}, {Value: "week", Label: kit.Lit("Week")}, {Value: "month", Label: kit.Lit("Month")}, {Value: "quarter", Label: kit.Lit("Quarter")}, {Value: "year", Label: kit.Lit("Year")}, {Value: "always", Label: kit.Lit("All of the time")}}
	colour := rx.New("#1f4fbf")
	return h.Main(page, h.H1(h.T("Kit")),
		kit.ColorField(ctx, kit.ColorFieldOpts{Common: id("colour"), Label: kit.Lit("Accent"), Value: colour, Editable: true}),
		kit.Button(ctx, kit.ButtonOpts{Common: id("green"), Label: kit.Lit("Green"), OnClick: func() { colour.Set("#00aa00") }}),
		kit.Segmented(ctx, kit.SegmentedOpts{Common: id("joined"), Label: kit.Lit("Span"), Value: rx.New("week"), Options: options, Wrap: true, Joined: true}),
		kit.ToggleGroup(ctx, kit.ToggleGroupOpts{Common: id("toggles"), Label: kit.Lit("Days"), Values: kit.NewList("week"), Options: options, Multiple: true, Wrap: true, Joined: true}),
		h.Div(kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: "icon", Size: kit.SizeSm}, Label: kit.Lit("Close"), Icon: "×", IconOnly: true})),
		h.Div(h.ID("chips"), kit.Chip(ctx, kit.ChipOpts{Common: id("chip"), Label: kit.Lit("Food"), Removable: true, OnRemove: func() {}})),
		kit.Combobox(ctx, kit.ComboboxOpts{Common: id("combo"), Label: kit.Lit("Fruit"), Value: rx.New(""), Options: options}),
		kit.SearchField(ctx, kit.SearchFieldOpts{Common: id("search"), Label: kit.Lit("Search"), Value: rx.New("some text"), Clearable: true}),
		kit.Disclosure(ctx, kit.DisclosureOpts{Common: kit.Common{ID: "quiet", Size: kit.SizeSm}, Summary: kit.Lit("Details"), Quiet: true, Body: text("Body")}),
		h.Div(h.ID("side"), split, kit.TextField(ctx, kit.TextFieldOpts{Common: kit.Common{ID: "bare", AriaLabel: kit.Lit("Item")}, Value: rx.New("")}), kit.Button(ctx, kit.ButtonOpts{Common: id("add"), Label: kit.Lit("Add")})),
	)
}

func barPage(ctx context.Context, _ *router.Context) h.Node {
	field := func(ctx context.Context) h.Node {
		return h.Div(kit.TextField(ctx, kit.TextFieldOpts{Common: id("find"), Label: kit.Lit("Find"), Value: rx.New("")}), h.Div(fill, h.T("Rows")), h.Div(fill), h.Div(fill))
	}
	return h.Div(
		widgets.NavBar(ctx, widgets.NavBarOpts{Common: id("nav"), Brand: kit.Lit("Budget"), Sticky: true, Links: []widgets.NavLink{{Label: kit.Lit("Home"), Href: "/"}, {Label: kit.Lit("Bar"), Href: "/bar"}}}),
		h.Main(page, h.H1(h.T("Bar")), widgets.Tabs(ctx, widgets.TabsOpts{Common: id("tabs"), Label: kit.Lit("Lists"), Tabs: []widgets.Tab{{ID: "a", Label: kit.Lit("First"), Body: field}, {ID: "b", Label: kit.Lit("Second"), Body: text("Second")}}})),
	)
}

func paperPage(ctx context.Context, _ *router.Context) h.Node {
	months := make([]widgets.MatrixPeriod, 12)
	for i, m := range []string{"Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"} {
		months[i] = widgets.MatrixPeriod{ID: m, Label: kit.Lit(m)}
	}
	rows := make([]widgets.MatrixRow, 30)
	for i := range rows {
		n := strconv.Itoa(i)
		rows[i] = widgets.MatrixRow{ID: "r" + n, Label: kit.Lit("Category " + n)}
		for range 13 {
			rows[i].Cells = append(rows[i].Cells, widgets.MatrixCell{Text: "$1,2" + n})
		}
	}
	sum := widgets.MatrixPeriod{ID: "sum", Label: kit.Lit("Year")}
	matrix := func(name string, pieces int) h.Node {
		return widgets.MatrixTable(ctx, widgets.MatrixTableOpts{Common: id(name), Label: kit.Lit("Spending"), Periods: months, Summary: &sum, Numeric: true, PrintPeriods: pieces, Rows: rx.NewEqual(rows, nil)})
	}
	return h.Main(page, h.H1(h.T("Paper")), matrix("whole", 0), matrix("pieces", 6))
}

func chartsPage(ctx context.Context, _ *router.Context) h.Node {
	labels := func(names ...string) rx.Getter[[]kit.Text] {
		out := make([]kit.Text, len(names))
		for i, n := range names {
			out[i] = kit.Lit(n)
		}
		return func(*rx.Track) []kit.Text { return out }
	}
	values := func(scale float64, n int) rx.Getter[[]charts.Values] {
		out := []charts.Values{{Name: kit.Lit("Income")}, {Name: kit.Lit("Spending")}}
		for s := range out {
			for i := range n {
				out[s].Values = append(out[s].Values, scale*float64(3+(i*7+s*5)%9)/11)
			}
		}
		return func(*rx.Track) []charts.Values { return out }
	}
	months := labels("Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec")
	return h.Main(page, h.H1(h.T("Charts")),
		charts.Bar(ctx, charts.BarOpts{Common: id("money"), Title: kit.Lit("Money"), Labels: months, Series: values(10000, 12), Legend: charts.LegendTop, FormatValue: func(v float64) string { return "$" + strconv.FormatFloat(v, 'f', 0, 64) }}),
		charts.Bar(ctx, charts.BarOpts{Common: id("share"), Title: kit.Lit("Share"), Labels: months, Series: values(88, 12), FormatValue: func(v float64) string { return strconv.FormatFloat(v, 'f', 0, 64) + "%" }}),
	)
}
