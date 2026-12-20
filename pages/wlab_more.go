package pages

// Labs for the lists, pickers and tables that work with a set of items.

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/monstercameron/GoWebFrameWerks/a11y"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
	"github.com/monstercameron/GoWebFrameWidgets/widgets"
)

func listLab() *lab {
	params := []*param{
		content("label", "Label", "Gauges"),
		content("empty", "Empty", "No gauges"),
		choose("selection", "Selection", "single", "none", "single", "multiple"),
		toggle("dense", "Dense", false),
		toggle("divided", "Divided", true),
		toggle("bordered", "Bordered", true),
		toggle("noLoop", "NoLoop", false),
		flagParam("noItems", "No items", false, true).in("states"),
	}
	return widgetLab("data", "list", "List", events(params, "OnSelect", "OnActivate"),
		func(ctx context.Context, l *lab) h.Node {
			items := []widgets.ListItem{
				{ID: "a", Label: kit.Lit("Dial A"), Text: kit.Lit("Bench 1"), Meta: kit.Lit("12.34"), Icon: "\u25ce"},
				{ID: "b", Label: kit.Lit("Dial B"), Text: kit.Lit("Bench 2"), Meta: kit.Lit("18.91"), Icon: "\u25ce"},
				{ID: "c", Label: kit.Lit("Caliper"), Text: kit.Lit("Drawer 3"), Meta: kit.Lit("7.05"), Icon: "\u25ce"},
				{ID: "d", Label: kit.Lit("Micrometer"), Text: kit.Lit("Out for repair"), Disabled: true, Icon: "\u25ce"},
			}
			if l.b("noItems") {
				items = nil
			}
			o := widgets.ListOpts{Common: demo(l), Label: l.text("label"), Empty: l.text("empty"), Items: items, Dense: l.b("dense"), Divided: l.b("divided"), Bordered: l.b("bordered"), NoLoop: l.b("noLoop")}
			if v := l.s("selection"); v != "none" {
				o.Selection = widgets.SelectMode(v)
			}
			if l.b("onSelect") {
				o.OnSelect = func(ids []string) { l.logf("OnSelect([" + strings.Join(ids, " ") + "])") }
			}
			if l.b("onActivate") {
				o.OnActivate = l.logValue("OnActivate")
			}
			return wide(widgets.List(ctx, o))
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.str("label", "Label")
			g.add("Items", "[]widgets.ListItem{\n\t\t{ID: \"a\", Label: kit.Lit(\"Dial A\"), Text: kit.Lit(\"Bench 1\"), Meta: kit.Lit(\"12.34\")},\n\t\t{ID: \"b\", Label: kit.Lit(\"Dial B\"), Disabled: true},\n\t}")
			g.from("selection", "Selection", map[string]string{"single": "widgets.SelectSingle", "multiple": "widgets.SelectMultiple"})
			g.add("Selected", "chosen // *rx.Signal[[]string]")
			g.yes("dense", "Dense")
			g.yes("divided", "Divided")
			g.yes("bordered", "Bordered")
			g.yes("noLoop", "NoLoop")
			g.str("empty", "Empty")
			g.on("OnSelect", "func(ids []string) { /* the chosen items */ }")
			g.on("OnActivate", "func(id string) { /* Enter or a double click */ }")
			return g.call("List", "ListOpts")
		})
}

func fileDropLab() *lab {
	params := []*param{
		content("name", "Name", "readings"),
		content("title", "Title", "Attach readings"),
		content("prompt", "Prompt", ""),
		content("accept", "Accept", ".csv,text/csv"),
		content("icon", "Icon", "\u2191"),
		toggle("multiple", "Multiple", true),
		toggle("required", "Required", false),
	}
	return widgetLab("input", "filedrop", "FileDrop", events(params, "OnChange", "OnFiles"),
		func(ctx context.Context, l *lab) h.Node {
			o := widgets.FileDropOpts{Common: demo(l), Name: l.s("name"), Title: l.text("title"), Accept: l.s("accept"), Icon: l.s("icon"), Multiple: l.b("multiple"), Required: l.b("required")}
			if l.b("onFiles") {
				o.OnFiles = l.logFiles
			}
			if l.s("prompt") != "" {
				o.Prompt = l.text("prompt")
			}
			if l.b("onChange") {
				o.OnChange = func(n int) { l.logf("OnChange(" + strconv.Itoa(n) + ")") }
			}
			return wide(widgets.FileDrop(ctx, o))
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.plain("name", "Name")
			g.str("title", "Title")
			g.str("prompt", "Prompt")
			g.plain("accept", "Accept")
			g.plain("icon", "Icon")
			g.yes("multiple", "Multiple")
			g.yes("required", "Required")
			g.on("OnChange", "func(count int) { /* files were dropped or chosen */ }")
			g.on("OnFiles", "func(files []device.File) { /* inspect metadata here, read bytes outside the handler */ }")
			return g.call("FileDrop", "FileDropOpts")
		})
}

func dateRangeLab() *lab {
	params := []*param{
		content("label", "Label", "Stay"),
		content("start", "Start", "2026-12-10"),
		content("end", "End", "2026-12-16"),
		content("min", "Min", "2026-12-01"),
		content("max", "Max", "2027-01-31"),
		toggle("monday", "Monday", false),
		toggle("noClear", "NoClear", false),
		toggle("off", "Off (weekends)", false),
	}
	return widgetLab("input", "daterange", "DateRangePicker", events(params, "OnChange"),
		func(ctx context.Context, l *lab) h.Node {
			start, end := rx.New(l.s("start")), rx.New(l.s("end"))
			o := widgets.DateRangePickerOpts{Common: demo(l), Label: l.text("label"), Start: start, End: end, Min: l.s("min"), Max: l.s("max"), Monday: l.b("monday"), NoClear: l.b("noClear")}
			if l.b("off") {
				o.Off = func(d a11y.CalendarDate) bool { return d.Weekday() == time.Saturday || d.Weekday() == time.Sunday }
			}
			if l.b("onChange") {
				o.OnChange = func(s, e string) { l.logf("OnChange(" + strconv.Quote(s) + ", " + strconv.Quote(e) + ")") }
			}
			return widgets.DateRangePicker(ctx, o)
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.str("label", "Label")
			g.add("Start", "start // *rx.Signal[string], 2006-01-02")
			g.add("End", "end // *rx.Signal[string]")
			g.plain("min", "Min")
			g.plain("max", "Max")
			g.yes("monday", "Monday")
			g.yes("noClear", "NoClear")
			if g.has("off") {
				g.add("Off", "func(d a11y.CalendarDate) bool { return d.Weekday() == time.Saturday }")
			}
			g.on("OnChange", "func(start, end string) { /* end is empty until the second pick */ }")
			return g.call("DateRangePicker", "DateRangePickerOpts")
		})
}

func hoverCardLab() *lab {
	params := []*param{
		content("label", "Label", "@ada"),
		content("title", "Title", "Ada Lovelace"),
		content("text", "Text", "Wrote the first program. Keeps the gauge log."),
		content("href", "Href", ""),
		placementParam("bottom-start"),
		choose("openDelay", "OpenDelay", "default", "default", "none"),
		toggle("body", "Body", false),
	}
	return widgetLab("overlay", "hovercard", "HoverCard", events(params, "OnOpenChange"),
		func(ctx context.Context, l *lab) h.Node {
			o := widgets.HoverCardOpts{Common: demo(l), Label: l.text("label"), Href: l.s("href"), Title: l.text("title"), Text: l.text("text"), Placement: placements[l.s("placement")]}
			if l.s("openDelay") == "none" {
				o.OpenDelay = time.Nanosecond
			}
			if l.b("body") {
				o.Body = func(ctx context.Context) h.Node {
					return widgets.Badge(ctx, widgets.BadgeOpts{Common: kit.Common{ID: "demo-hover-badge", Size: kit.SizeSm}, Label: kit.Lit("Calibrator"), Tone: widgets.ToneInfo})
				}
			}
			if l.b("onOpenChange") {
				o.OnOpenChange = l.logBool("OnOpenChange")
			}
			return widgets.HoverCard(ctx, o)
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.str("label", "Label")
			g.plain("href", "Href")
			g.str("title", "Title")
			g.str("text", "Text")
			g.from("placement", "Placement", placementCode)
			g.from("openDelay", "OpenDelay", map[string]string{"none": "time.Nanosecond"})
			if g.has("body") {
				g.add("Body", "func(ctx context.Context) h.Node { return details(ctx) }")
			}
			g.on("OnOpenChange", "func(open bool) { /* shown or hidden */ }")
			return g.call("HoverCard", "HoverCardOpts")
		})
}

// railDemo is a navigation rail of the site's pages. A nil value keeps the
// current page inside the rail.
func railDemo(ctx context.Context, id string, value *rx.Signal[string], mutate func(*widgets.NavRailOpts)) h.Node {
	icons := []string{"\u2302", "\u25a3", "\u25a4", "\u25d4", "\u25a6"}
	items := make([]widgets.NavItem, len(siteLinks))
	for i, name := range siteLinks {
		items[i] = widgets.NavItem{ID: lowerFirst(name), Label: kit.Lit(name), Icon: icons[i]}
	}
	if value == nil {
		value = rx.New("overview")
	}
	o := widgets.NavRailOpts{Common: kit.Common{ID: id}, Value: value, Groups: []widgets.NavGroup{{Label: kit.Lit("Library"), Items: items[:4]}, {Label: kit.Lit("Reference"), Items: items[4:]}}}
	if mutate != nil {
		mutate(&o)
	}
	return widgets.NavRail(ctx, o)
}

func navRailLab() *lab {
	params := []*param{
		content("label", "Label", "Side navigation"),
		toggle("collapsible", "Collapsible", true),
		toggle("collapsed", "Collapsed", false),
		toggle("header", "Header", true),
		toggle("footer", "Footer", false),
		toggle("badge", "Badge", true),
		toggle("itemDisabled", "Items.Disabled", false),
	}
	return widgetLab("navigation", "navrail", "NavRail", events(params, "OnSelect"),
		func(ctx context.Context, l *lab) h.Node {
			collapsed := rx.New(l.b("collapsed"))
			return railDemo(ctx, "demo-navrail", nil, func(o *widgets.NavRailOpts) {
				o.Common = demo(l)
				o.Label = l.text("label")
				o.Collapsible = l.b("collapsible")
				if o.Collapsible {
					o.Collapsed = collapsed
				}
				for gi := range o.Groups {
					items := append([]widgets.NavItem(nil), o.Groups[gi].Items...)
					for i := range items {
						if l.b("badge") && gi == 0 && i == 1 {
							items[i].Badge = kit.Lit("3")
						}
						if l.b("itemDisabled") && gi == 0 && i == 3 {
							items[i].Disabled = true
						}
					}
					o.Groups[gi].Items = items
				}
				if l.b("header") {
					o.Header = func(context.Context) h.Node { return h.Strong(h.T("Widgets")) }
				}
				if l.b("footer") {
					o.Footer = func(ctx context.Context) h.Node {
						return kit.Link(ctx, kit.LinkOpts{Common: kit.Common{ID: "demo-rail-help"}, Label: kit.Lit("Help"), Href: "#lab-navrail", Quiet: true})
					}
				}
				if l.b("onSelect") {
					o.OnSelect = l.logValue("OnSelect")
				}
			})
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.str("label", "Label")
			g.add("Groups", "[]widgets.NavGroup{{\n\t\tLabel: kit.Lit(\"Library\"),\n\t\tItems: []widgets.NavItem{{ID: \"controls\", Label: kit.Lit(\"Controls\"), Icon: \"\u25a3\", Href: \"/controls\"}},\n\t}}")
			g.add("Value", "current // *rx.Signal[string], the item's ID")
			g.yes("collapsible", "Collapsible")
			g.add("Collapsed", "narrow // *rx.Signal[bool]")
			if g.has("header") {
				g.add("Header", "func(ctx context.Context) h.Node { return title(ctx) }")
			}
			if g.has("footer") {
				g.add("Footer", "func(ctx context.Context) h.Node { return help(ctx) }")
			}
			g.on("OnSelect", "func(id string) { /* an item was chosen */ }")
			return g.call("NavRail", "NavRailOpts")
		})
}

func dataTableLab() *lab {
	params := []*param{
		content("title", "Title", "Readings"),
		content("empty", "Empty", "No readings"),
		choose("selection", "Selection", "multiple", "none", "single", "multiple"),
		choose("pageSize", "PageSize", "5", "0", "5", "10"),
		toggle("pageSizes", "PageSizes", true),
		toggle("dense", "Dense", false),
		toggle("striped", "Striped", true),
		toggle("sticky", "Sticky", false),
		toggle("noStack", "NoStack", false),
		toggle("facet", "Columns.Facet", true),
		toggle("actions", "Actions", true),
		flagParam("searchable", "Searchable", true, true).in("behaviour"),
		flagParam("descending", "Descending", false, true).in("behaviour"),
		flagParam("noRows", "No rows", false, true).in("states"),
		flagParam("loading", "Loading", false, false).in("states"),
	}
	return widgetLab("data", "datatable", "DataTable", events(params, "OnSort", "OnSelect", "OnRowClick", "OnPage", "OnFilter", "OnAction"),
		func(ctx context.Context, l *lab) h.Node {
			rows := readings
			if l.b("noRows") {
				rows = nil
			}
			o := widgets.DataTableOpts[reading]{Common: demo(l), Title: l.text("title"), Empty: l.text("empty"),
				Rows: rx.NewEqual(rows, func(a, b []reading) bool { return len(a) == 0 && len(b) == 0 }), Key: func(r reading) string { return r.ID },
				PageSize: l.num("pageSize"), Dense: l.b("dense"), Striped: l.b("striped"), Sticky: l.b("sticky"), NoStack: l.b("noStack"), Searchable: l.b("searchable"),
				Descending: l.b("descending"), Loading: l.bFn("loading"), SortBy: "gauge", Columns: []widgets.Column[reading]{
					{ID: "gauge", Title: kit.Lit("Gauge"), Value: func(r reading) string { return r.Gauge }, Sortable: true, Facet: l.b("facet")},
					{ID: "value", Title: kit.Lit("mm"), Value: func(r reading) string { return millimetres(r.Value) }, Numeric: true, Sortable: true},
					{ID: "state", Title: kit.Lit("State"), Value: func(r reading) string { return r.State }, Align: widgets.AlignCenter, Facet: l.b("facet")},
				}}
			if l.b("pageSizes") && o.PageSize > 0 {
				o.PageSizes = []int{5, 10, 25}
			}
			if v := l.s("selection"); v != "none" {
				o.Selection = widgets.SelectMode(v)
				if l.b("actions") {
					o.Actions = []widgets.Action{{ID: "export", Label: kit.Lit("Export"), Variant: kit.Secondary}, {ID: "delete", Label: kit.Lit("Delete"), Variant: kit.Danger}}
				}
			}
			if l.b("onSort") {
				o.OnSort = func(column string, descending bool) {
					l.logf("OnSort(" + strconv.Quote(column) + ", " + strconv.FormatBool(descending) + ")")
				}
			}
			if l.b("onSelect") {
				o.OnSelect = func(keys []string) { l.logf("OnSelect([" + strings.Join(keys, " ") + "])") }
			}
			if l.b("onRowClick") {
				o.OnRowClick = func(r reading) { l.logf("OnRowClick(" + r.ID + ")") }
			}
			if l.b("onPage") {
				o.OnPage = func(p int) { l.logf("OnPage(" + strconv.Itoa(p) + ")") }
			}
			if l.b("onFilter") {
				o.OnFilter = func(column, value string) {
					l.logf("OnFilter(" + strconv.Quote(column) + ", " + strconv.Quote(value) + ")")
				}
			}
			if l.b("onAction") {
				o.OnAction = func(id string, keys []string) {
					l.logf("OnAction(" + strconv.Quote(id) + ", [" + strings.Join(keys, " ") + "])")
				}
			}
			return wide(widgets.DataTable(ctx, o))
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.str("title", "Title")
			facet := ""
			if g.has("facet") {
				facet = ", Facet: true"
			}
			g.add("Columns", "[]widgets.Column[Reading]{\n\t\t{ID: \"gauge\", Title: kit.Lit(\"Gauge\"), Value: func(r Reading) string { return r.Gauge }, Sortable: true"+facet+
				"},\n\t\t{ID: \"value\", Title: kit.Lit(\"mm\"), Value: millimetres, Less: byValue, Numeric: true, Sortable: true},\n\t\t{ID: \"state\", Title: kit.Lit(\"State\"), Value: func(r Reading) string { return r.State }"+facet+"},\n\t}")
			g.add("Rows", "rows // *rx.Signal[[]Reading]")
			g.add("Key", "func(r Reading) string { return r.ID }")
			g.from("selection", "Selection", map[string]string{"single": "widgets.SelectSingle", "multiple": "widgets.SelectMultiple"})
			g.yes("searchable", "Searchable")
			g.number("pageSize", "PageSize", "0")
			if g.has("pageSizes") {
				g.add("PageSizes", "[]int{5, 10, 25}")
			}
			g.add("SortBy", `"gauge"`)
			g.yes("descending", "Descending")
			g.yes("dense", "Dense")
			g.yes("striped", "Striped")
			g.yes("sticky", "Sticky")
			g.yes("noStack", "NoStack")
			if g.has("actions") {
				g.add("Actions", "[]widgets.Action{{ID: \"export\", Label: kit.Lit(\"Export\")}, {ID: \"delete\", Label: kit.Lit(\"Delete\"), Variant: kit.Danger}}")
			}
			g.str("empty", "Empty")
			g.add("Loading", "loading // rx.Getter[bool]")
			g.on("OnSort", "func(column string, descending bool) { /* sorted */ }")
			g.on("OnSelect", "func(keys []string) { /* the chosen rows */ }")
			g.on("OnRowClick", "func(r Reading) { /* open it */ }")
			g.on("OnPage", "func(page int) { /* turned to a page */ }")
			g.on("OnFilter", "func(column, value string) { /* a facet changed */ }")
			g.on("OnAction", "func(id string, keys []string) { /* a bulk button ran */ }")
			return g.render("widgets.DataTable(ctx, widgets.DataTableOpts[Reading]")
		})
}
