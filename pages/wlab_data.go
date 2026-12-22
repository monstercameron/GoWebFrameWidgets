package pages

// Labs for the widgets that show data and the ones that lay out a page.

import (
	"context"
	"maps"
	"math"
	"strconv"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
	"github.com/monstercameron/GoWebFrameWidgets/widgets"
)

type reading struct {
	ID    string
	Gauge string
	Value float64
	State string
}

var readings = []reading{
	{"r01", "Dial A", 12.34, "OK"}, {"r02", "Dial B", 18.91, "High"}, {"r03", "Caliper", 7.05, "OK"}, {"r04", "Micrometer", 3.11, "OK"},
	{"r05", "Dial A", 12.36, "OK"}, {"r06", "Caliper", 22.40, "Stop"}, {"r07", "Dial B", 17.02, "OK"}, {"r08", "Height gauge", 41.75, "High"},
	{"r09", "Micrometer", 3.09, "OK"}, {"r10", "Dial A", 12.31, "OK"}, {"r11", "Caliper", 7.11, "OK"}, {"r12", "Dial B", 19.20, "High"},
}

// readingParts are the passes behind some of the readings, for rows below rows.
var readingParts = map[string][]reading{
	"r01":  {{"r01a", "First pass", 12.33, "OK"}, {"r01b", "Second pass", 12.35, "High"}},
	"r03":  {{"r03a", "Inside jaws", 7.04, "OK"}, {"r03b", "Outside jaws", 7.06, "OK"}},
	"r01b": {{"r01c", "Repeat of the second pass", 12.34, "OK"}},
}

func millimetres(v float64) string { return strconv.FormatFloat(v, 'f', 2, 64) }

func labColumnWidth(value string) widgets.ColumnWidth {
	if value == "auto" {
		return widgets.ColumnWidthAuto
	}
	return widgets.ColumnWidth(value)
}

func billHistory(ctx context.Context, columns []widgets.Column[reading], empty bool) widgets.TableRowSource[reading] {
	columns[0].Title = kit.Msg("lab.bills.id")
	columns[1].Title = kit.Msg("lab.bills.amount")
	columns[2].Title = kit.Msg("lab.bills.state")
	key := func(r reading) string { return r.ID }
	// A language switch only repaints mounted labels. The stable numeric
	// part also gives sorting the same order in every language.
	label := rx.NewMemo(ctx, columns[0].Title.Getter(ctx))
	columns[0].Value = func(r reading) string { return label.Peek() + " " + r.Gauge }
	columns[0].Less = func(a, b reading) int { return strings.Compare(a.Gauge, b.Gauge) }
	columns[0].Cell = func(ctx context.Context, r reading) h.Node {
		return h.Text(func(t *rx.Track) string { return label.Get(t) + " " + r.Gauge })
	}
	var rows []reading
	if !empty {
		rows = make([]reading, 10000)
		for i := range rows {
			n := strconv.Itoa(i + 1)
			rows[i] = reading{ID: "bill-" + n, Gauge: n, Value: float64(i) / 100, State: "OK"}
		}
	}
	list := rx.NewKeyedList(rows, key)
	return widgets.KeyedTableRows(list, key, func(id string) string { return id })
}

func billLabel(ctx context.Context, l *lab, key, initial string) kit.Text {
	translated := kit.Msg("lab.bills." + key).Getter(ctx)
	return kit.Fn(func(t *rx.Track) string {
		v := l.sT(t, key)
		if v == initial {
			return translated(t)
		}
		return v
	})
}

func tableNameValue(g *source) string {
	if g.val("source") == "keyed" {
		return `func(r Reading) string { return "Bill " + r.Gauge }`
	}
	return "func(r Reading) string { return r.Gauge }"
}

func readingTotal(ctx context.Context, footer widgets.TableFooter[reading]) h.Node {
	const centsPerUnit = 100
	total := widgets.SumColumn(ctx, footer, func(r reading) int64 { return int64(math.Round(r.Value * centsPerUnit)) })
	return h.Span(kit.Msg("lab.bills.totals").Node(ctx), h.T(" "), h.Text(func(t *rx.Track) string { return millimetres(float64(total(t)) / centsPerUnit) }))
}

const readingTotalCode = `func(ctx context.Context, footer widgets.TableFooter[Reading]) h.Node {
 const centsPerUnit = 100
 total := widgets.SumColumn(ctx, footer, func(r Reading) int64 { return int64(math.Round(r.Value * centsPerUnit)) })
 return h.Span(h.T("Total "), h.Text(func(t *rx.Track) string { return strconv.FormatFloat(float64(total(t))/centsPerUnit, 'f', 2, 64) }))
}`

func tableLabLabels(g *source) (id, amount, state, value string) {
	if g.val("source") != "keyed" {
		g.str("title", "Title")
		return quote("Gauge"), quote("mm"), quote("State"), "millimetres"
	}
	if g.val("title") == "Readings" {
		g.add("Title", quote("Bill history"))
	} else {
		g.str("title", "Title")
	}
	return quote("Bill"), quote("Amount"), quote("Status"), `func(r Reading) string { return strconv.FormatFloat(r.Value, 'f', 2, 64) }`
}

func tableLab() *lab {
	params := []*param{
		content("title", "Title", "Readings"),
		content("empty", "Empty", "No readings"),
		choose("source", "Source", "slice", "slice", "keyed"),
		choose("windowRows", "WindowRows", "12", "0", "5", "12"),
		choose("rowHeight", "RowHeight", "0", "0", "44", "56"),
		choose("overscan", "Overscan", "0", "0", "2", "4"),
		choose("columnWidth", "Column.Width", "standard", "auto", "compact", "standard", "wide"),
		choose("stickyHeight", "StickyHeight", "default", "default", "compact", "tall"),
		choose("totalsScope", "TotalsScope", "all", "all", "matched", "page"),
		choose("selection", "Selection", "multiple", "none", "single", "multiple"),
		choose("pageSize", "PageSize", "0", "0", "5", "10"),
		toggle("dense", "Dense", false),
		toggle("striped", "Striped", true),
		toggle("sticky", "Sticky", false),
		toggle("stack", "Stack", false),
		toggle("ruled", "Ruled", false),
		toggle("noHead", "NoHead", false),
		toggle("noWrap", "Columns[0].NoWrap", false),
		toggle("rowHeader", "Columns[0].RowHeader", false),
		toggle("busy", "Busy", false),
		toggle("controlledSort", "Sort", false),
		toggle("controlledWidths", "Widths", false),
		flagParam("searchable", "Searchable", true, true).in("behaviour"),
		flagParam("sortable", "Columns.Sortable", true, true).in("behaviour"),
		flagParam("descending", "Descending", false, true).in("behaviour"),
		flagParam("noRows", "No rows", false, true).in("states"),
		flagParam("loading", "Loading", false, false).in("states"),
	}
	return widgetLab("data", "table", "Table", events(params, "OnSort", "OnSelect", "OnRowClick", "OnPage", "OnWidthsChange"),
		func(ctx context.Context, l *lab) h.Node {
			rows := readings
			if l.b("noRows") {
				rows = nil
			}
			sortable := l.b("sortable")
			width := labColumnWidth(l.s("columnWidth"))
			stickyHeight := widgets.StickyHeight(l.s("stickyHeight"))
			if stickyHeight == "default" {
				stickyHeight = widgets.StickyHeightDefault
			}
			o := widgets.TableOpts[reading]{Common: demo(l), Title: l.text("title"), Empty: l.text("empty"),
				Rows: rx.NewEqual(rows, func(a, b []reading) bool { return len(a) == 0 && len(b) == 0 }), Key: func(r reading) string { return r.ID },
				WindowRows: l.num("windowRows"), RowHeight: float64(l.num("rowHeight")), Overscan: l.num("overscan"),
				PageSize: l.num("pageSize"), Dense: l.b("dense"), Striped: l.b("striped"), Sticky: l.b("sticky"), StickyHeight: stickyHeight, Stack: l.b("stack"), Searchable: l.b("searchable"),
				Descending: l.b("descending"), Loading: l.bFn("loading"), Busy: l.bFn("busy"), Ruled: l.b("ruled"), NoHead: l.b("noHead"), TotalsScope: widgets.TotalsScope(l.s("totalsScope")), Columns: []widgets.Column[reading]{
					{ID: "gauge", Title: kit.Lit("Gauge"), Value: func(r reading) string { return r.Gauge }, Sortable: sortable, Width: width, NoWrap: l.b("noWrap"), RowHeader: l.b("rowHeader")},
					{ID: "value", Title: kit.Lit("mm"), Value: func(r reading) string { return millimetres(r.Value) }, Numeric: true, Sortable: sortable, Width: widgets.ColumnWidthCompact,
						Less: func(a, b reading) int {
							switch {
							case a.Value < b.Value:
								return -1
							case a.Value > b.Value:
								return 1
							}
							return 0
						}, FooterCell: readingTotal},
					{ID: "state", Title: kit.Lit("State"), Value: func(r reading) string { return r.State }, Align: widgets.AlignCenter, Width: widgets.ColumnWidthStandard,
						Cell: func(ctx context.Context, r reading) h.Node {
							tone := map[string]widgets.Tone{"OK": widgets.ToneSuccess, "High": widgets.ToneWarning, "Stop": widgets.ToneDanger}[r.State]
							return widgets.Badge(ctx, widgets.BadgeOpts{Common: kit.Common{Size: kit.SizeSm}, Label: kit.Lit(r.State), Tone: tone})
						}},
				}}
			if l.b("controlledSort") {
				o.Sort = rx.New(widgets.TableSortState{Column: "gauge", Descending: l.b("descending")})
			}
			if l.b("controlledWidths") {
				o.Widths = rx.NewEqual(map[string]widgets.ColumnWidth{"gauge": width}, maps.Equal[map[string]widgets.ColumnWidth, map[string]widgets.ColumnWidth])
			}
			if o.Widths != nil && l.b("onWidthsChange") {
				o.OnWidthsChange = func(widths map[string]widgets.ColumnWidth) {
					l.logf("OnWidthsChange(" + strconv.Itoa(len(widths)) + " columns)")
				}
			}
			if l.s("source") == "keyed" {
				o.Rows = nil
				o.Title = billLabel(ctx, l, "title", "Readings")
				o.Empty = billLabel(ctx, l, "empty", "No readings")
				o.Source = billHistory(ctx, o.Columns, l.b("noRows"))
			}
			if v := l.s("selection"); v != "none" {
				o.Selection = widgets.SelectMode(v)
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
			return wide(widgets.Table(ctx, o))
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			idTitle, amountTitle, stateTitle, formatValue := tableLabLabels(g)
			widthCode := map[string]string{"auto": "widgets.ColumnWidthAuto", "compact": "widgets.ColumnWidthCompact", "standard": "widgets.ColumnWidthStandard", "wide": "widgets.ColumnWidthWide"}[g.val("columnWidth")]
			sorts := ""
			if g.has("sortable") {
				sorts = ", Sortable: true"
			}
			noWrap, rowHeader := "", ""
			if g.has("noWrap") {
				noWrap = ", NoWrap: true"
			}
			if g.has("rowHeader") {
				rowHeader = ", RowHeader: true"
			}
			g.add("Columns", "[]widgets.Column[Reading]{\n\t\t{ID: \"gauge\", Title: "+idTitle+", Value: "+tableNameValue(g)+", Width: "+widthCode+noWrap+rowHeader+sorts+
				"},\n\t\t{ID: \"value\", Title: "+amountTitle+", Value: "+formatValue+", Less: byValue, Numeric: true, Width: widgets.ColumnWidthCompact"+sorts+", FooterCell: "+readingTotalCode+"},\n\t\t{ID: \"state\", Title: "+stateTitle+", Value: func(r Reading) string { return r.State }, Cell: stateBadge, Align: widgets.AlignCenter, Width: widgets.ColumnWidthStandard},\n\t}")
			if g.val("source") != "keyed" {
				g.add("Rows", "rows // *rx.Signal[[]Reading]")
			}
			if g.val("source") == "keyed" {
				g.add("Source", "widgets.KeyedTableRows(bills, func(r Reading) string { return r.ID }, func(id string) string { return id })")
			}
			g.number("windowRows", "WindowRows", "0")
			g.number("rowHeight", "RowHeight", "0")
			g.number("overscan", "Overscan", "0")
			g.from("stickyHeight", "StickyHeight", map[string]string{"compact": "widgets.StickyHeightCompact", "tall": "widgets.StickyHeightTall"})
			g.from("totalsScope", "TotalsScope", map[string]string{"matched": "widgets.TotalsMatched", "page": "widgets.TotalsPage"})
			g.add("Key", "func(r Reading) string { return r.ID }")
			g.from("selection", "Selection", map[string]string{"single": "widgets.SelectSingle", "multiple": "widgets.SelectMultiple"})
			g.yes("searchable", "Searchable")
			g.number("pageSize", "PageSize", "0")
			g.yes("descending", "Descending")
			g.yes("dense", "Dense")
			g.yes("striped", "Striped")
			g.yes("sticky", "Sticky")
			g.yes("ruled", "Ruled")
			g.yes("noHead", "NoHead")
			g.yes("stack", "Stack")
			if g.has("busy") {
				g.add("Busy", "busy // rx.Getter[bool]")
			}
			if g.has("controlledSort") {
				g.add("Sort", "sort // *rx.Signal[widgets.TableSortState]")
			}
			if g.has("controlledWidths") {
				g.add("Widths", "widths // *rx.Signal[map[string]widgets.ColumnWidth]")
			}
			if g.has("controlledWidths") {
				g.on("OnWidthsChange", "func(widths map[string]widgets.ColumnWidth) { /* persist the widths */ }")
			}
			if g.val("source") == "keyed" && g.val("empty") == "No readings" {
				g.add("Empty", quote("No bills"))
			} else {
				g.str("empty", "Empty")
			}
			g.add("Loading", "loading // rx.Getter[bool]")
			g.on("OnSort", "func(column string, descending bool) { /* sorted */ }")
			g.on("OnSelect", "func(keys []string) { /* the chosen rows */ }")
			g.on("OnRowClick", "func(r Reading) { /* open it */ }")
			g.on("OnPage", "func(page int) { /* turned to a page */ }")
			return strings.Replace(g.render("widgets.Table(ctx, widgets.TableOpts[Reading]"), "]{", "]{", 1)
		})
}

func statLab() *lab {
	params := []*param{
		content("label", "Label", "Mean reading"),
		content("value", "Value", "12.34"),
		content("unit", "Unit", "mm"),
		content("note", "Note", "since yesterday"),
		content("icon", "Icon", "\u25ce"),
		choose("delta", "Delta", "0.125", "none", "-0.125", "0", "0.125"),
		choose("valueSize", "ValueSize", "display", "compact", "normal", "display").in("appearance"),
		toneParam("info"),
		toggle("plain", "Plain", false),
		flagParam("upIsBad", "UpIsBad", false, true).in("behaviour"),
	}
	return widgetLab("data", "stat", "Stat", events(params),
		func(ctx context.Context, l *lab) h.Node {
			o := widgets.StatOpts{Common: demo(l), Label: l.text("label"), Value: l.text("value"), Unit: l.text("unit"), Note: l.text("note"), Icon: l.s("icon"),
				ValueSize: map[string]widgets.StatValueSize{"compact": widgets.StatValueCompact, "normal": widgets.StatValueNormal, "display": widgets.StatValueDisplay}[l.s("valueSize")],
				Tone:      tones[l.s("tone")], Plain: l.b("plain"), UpIsBad: l.b("upIsBad")}
			if l.s("delta") != "none" {
				d, _ := strconv.ParseFloat(l.s("delta"), 64)
				o.Delta = func(*rx.Track) float64 { return d }
				o.FormatDelta = func(ctx context.Context, value float64) kit.Text {
					return kit.Fn(func(t *rx.Track) string {
						shown := strconv.FormatFloat(value*100, 'f', 1, 64)
						locale := i18n.Locale(ctx)(t)
						if locale == "es" {
							shown = strings.ReplaceAll(shown, ".", ",")
						}
						if locale == "ar" {
							shown = strings.ReplaceAll(shown, ".", "٫")
						}
						if value > 0 {
							shown = "+" + shown
						}
						return shown + "%"
					})
				}
			}
			return widgets.Stat(ctx, o)
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.str("label", "Label")
			g.str("value", "Value")
			g.str("unit", "Unit")
			if g.val("delta") != "none" {
				g.add("Delta", "delta // rx.Getter[float64], now "+g.val("delta"))
				g.add("FormatDelta", "func(ctx context.Context, value float64) kit.Text { return kit.Fn(func(t *rx.Track) string { return strconv.FormatFloat(value*100, 'f', 1, 64) + \"%\" }) }")
			}
			g.str("note", "Note")
			g.yes("upIsBad", "UpIsBad")
			g.from("valueSize", "ValueSize", map[string]string{"compact": "widgets.StatValueCompact", "normal": "widgets.StatValueNormal", "display": "widgets.StatValueDisplay"})
			g.plain("icon", "Icon")
			g.from("tone", "Tone", toneCode)
			g.yes("plain", "Plain")
			return g.call("Stat", "StatOpts")
		})
}

func descriptionsLab() *lab {
	params := []*param{
		content("term", "Items[0].Term", "Serial"),
		content("value", "Items[0].Value", "GW-2048"),
		choose("columns", "Columns", "2", "1", "2", "3"),
		choose("rowGap", "RowGap", "sm", "none", "xs", "sm", "md", "lg", "xl"),
		choose("columnGap", "ColumnGap", "lg", "none", "xs", "sm", "md", "lg", "xl"),
		toggle("inline", "Inline", false),
		toggle("bordered", "Bordered", true),
	}
	return widgetLab("data", "descriptions", "Descriptions", events(params),
		func(ctx context.Context, l *lab) h.Node {
			rowGap, columnGap := gapFromLab(l.s("rowGap")), gapFromLab(l.s("columnGap"))
			return wide(widgets.Descriptions(ctx, widgets.DescriptionsOpts{Common: demo(l), Columns: l.num("columns"), Inline: l.b("inline"), Bordered: l.b("bordered"), RowGap: &rowGap, ColumnGap: &columnGap,
				Items: []widgets.Description{{Term: l.text("term"), Value: l.text("value")}, {Term: kit.Lit("Range"), Value: kit.Lit("0 to 25 mm")},
					{Term: kit.Lit("Resolution"), Content: func(context.Context) h.Node {
						return widgets.Badge(ctx, widgets.BadgeOpts{Label: kit.Lit("Calibrated"), Tone: widgets.ToneSuccess})
					}},
					{Term: kit.Lit("Last checked"), Value: kit.Lit("18 Dec 2026"), Span: -1}}}))
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.add("Items", "[]widgets.Description{\n\t\t{Term: "+quote(g.val("term"))+", Value: "+quote(g.val("value"))+"},\n\t\t{Term: kit.Lit(\"Range\"), Value: kit.Lit(\"0 to 25 mm\")},\n\t\t{Term: kit.Lit(\"Resolution\"), Content: func(context.Context) h.Node { return widgets.Badge(ctx, widgets.BadgeOpts{Label: kit.Lit(\"Calibrated\"), Tone: widgets.ToneSuccess}) }},\n\t\t{Term: kit.Lit(\"Last checked\"), Value: kit.Lit(\"18 Dec 2026\"), Span: -1},\n\t}")
			g.number("columns", "Columns", "1")
			if g.val("rowGap") != "sm" {
				g.add("RowGap", "func() *widgets.Gap { v := widgets.Gap("+strconv.Quote(g.val("rowGap"))+"); return &v }()")
			}
			if g.val("columnGap") != "lg" {
				g.add("ColumnGap", "func() *widgets.Gap { v := widgets.Gap("+strconv.Quote(g.val("columnGap"))+"); return &v }()")
			}
			g.yes("inline", "Inline")
			g.yes("bordered", "Bordered")
			return g.call("Descriptions", "DescriptionsOpts")
		})
}

func timelineLab() *lab {
	params := []*param{
		content("label", "Label", "Gauge history"),
		content("title", "Items[0].Title", "Zeroed"),
		content("dateTime", "Items[0].DateTime", "2026-12-18T08:00:00Z"),
		choose("marker", "Items[0].Marker", "check", "dot", "check", "warning"),
		choose("markerSize", "MarkerSize", "default", "small", "default", "large"),
		toggle("compact", "Compact", false),
		toggle("newest", "Newest", false),
	}
	return widgetLab("data", "timeline", "Timeline", events(params),
		func(ctx context.Context, l *lab) h.Node {
			markers := map[string]widgets.MomentMarker{"dot": widgets.MomentMarkerDot, "check": widgets.MomentMarkerCheck, "warning": widgets.MomentMarkerWarning}
			sizes := map[string]widgets.TimelineMarkerSize{"small": widgets.TimelineMarkerSmall, "default": widgets.TimelineMarkerDefault, "large": widgets.TimelineMarkerLarge}
			return wide(widgets.Timeline(ctx, widgets.TimelineOpts{Common: demo(l), Label: l.text("label"), Compact: l.b("compact"), Newest: l.b("newest"), MarkerSize: sizes[l.s("markerSize")], Items: []widgets.Moment{
				{Time: kit.Lit("08:00"), DateTime: l.s("dateTime"), Marker: markers[l.s("marker")], Title: l.text("title"), Text: kit.Lit("Against the 10 mm block."), Tone: widgets.ToneInfo},
				{Time: kit.Lit("09:12"), DateTime: "2026-12-18T09:12:00Z", Marker: widgets.MomentMarkerWarning, Title: kit.Lit("Reading high"), Text: kit.Lit("18.91 mm on Dial B."), Tone: widgets.ToneWarning},
				{Time: kit.Lit("11:40"), DateTime: "2026-12-18T11:40:00Z", Marker: widgets.MomentMarkerCheck, Title: kit.Lit("Signed off"), Text: kit.Lit("Against the 10 mm block."), Tone: widgets.ToneSuccess},
			}}))
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.str("label", "Label")
			marker := map[string]string{"dot": "widgets.MomentMarkerDot", "check": "widgets.MomentMarkerCheck", "warning": "widgets.MomentMarkerWarning"}[g.val("marker")]
			g.add("Items", "[]widgets.Moment{\n\t\t{Time: kit.Lit(\"08:00\"), DateTime: "+strconv.Quote(g.val("dateTime"))+", Marker: "+marker+", Title: "+quote(g.val("title"))+", Text: kit.Lit(\"Against the 10 mm block.\"), Tone: widgets.ToneInfo},\n\t\t{Time: kit.Lit(\"09:12\"), DateTime: \"2026-12-18T09:12:00Z\", Marker: widgets.MomentMarkerWarning, Title: kit.Lit(\"Reading high\"), Text: kit.Lit(\"18.91 mm on Dial B.\"), Tone: widgets.ToneWarning},\n\t\t{Time: kit.Lit(\"11:40\"), DateTime: \"2026-12-18T11:40:00Z\", Marker: widgets.MomentMarkerCheck, Title: kit.Lit(\"Signed off\"), Text: kit.Lit(\"Against the 10 mm block.\"), Tone: widgets.ToneSuccess},\n\t}")
			g.yes("compact", "Compact")
			g.yes("newest", "Newest")
			g.from("markerSize", "MarkerSize", map[string]string{"small": "widgets.TimelineMarkerSmall", "default": "widgets.TimelineMarkerDefault", "large": "widgets.TimelineMarkerLarge"})
			return g.call("Timeline", "TimelineOpts")
		})
}

// ---- layout ------------------------------------------------------------------

func panelLab() *lab {
	params := []*param{
		content("title", "Title", "Dial indicator"),
		content("subtitle", "Subtitle", "Bench 1"),
		content("icon", "Icon", "\u25ce"),
		content("badge", "Badge", "Live"),
		content("body", "Body", "Range 0 to 25 mm. Zeroed this morning against the 10 mm block."),
		choose("variant", "Variant", "outlined", "outlined", "raised", "filled", "plain"),
		choose("padding", "Padding", "md", "none", "sm", "md", "lg"),
		toneParam("neutral"),
		choose("headingLevel", "HeadingLevel", "5", "2", "3", "4", "5", "6"),
		toggle("headerActions", "HeaderActions", true),
		toggle("actions", "Actions", true),
		toggle("scroll", "Scroll", false),
		choose("scrollLimit", "ScrollLimit", "table", "table", "panel", "tall"),
		choose("bodyGap", "BodyGap", "sm", "none", "xs", "sm", "md", "lg", "xl", "links"),
		toggle("open", "Open", false),
		flagParam("collapsible", "Collapsible", true, true).in("behaviour"),
		flagParam("busy", "Busy", false, false).in("states"),
	}
	return widgetLab("layout", "panel", "Panel", events(params, "OnToggle", "OnAction"),
		func(ctx context.Context, l *lab) h.Node {
			o := widgets.PanelOpts{Common: demo(l), Title: l.text("title"), Subtitle: l.text("subtitle"), Icon: l.s("icon"), HeadingLevel: l.num("headingLevel"),
				Body: para(l.text("body")), Tone: tones[l.s("tone")], Collapsible: l.b("collapsible"), Scroll: l.b("scroll"), Busy: l.bFn("busy")}
			if l.b("collapsible") {
				o.Open = rx.New(l.b("open"))
			}
			if l.s("scrollLimit") != "table" {
				o.ScrollLimit = widgets.PanelScrollLimit(l.s("scrollLimit"))
			}
			if l.s("bodyGap") != "sm" {
				gap := gapFromLab(l.s("bodyGap"))
				o.BodyGap = &gap
			}
			if b := l.s("badge"); b != "" {
				o.Badge = kit.Lit(b)
			}
			if v := l.s("variant"); v != "outlined" {
				o.Variant = widgets.PanelVariant(v)
			}
			if v := l.s("padding"); v != "md" {
				o.Padding = widgets.Padding(v)
			}
			if l.b("headerActions") {
				o.HeaderActions = []widgets.Action{{ID: "zero", Label: kit.Lit("Zero"), Variant: kit.Ghost}}
			}
			if l.b("actions") {
				o.Actions = []widgets.Action{{ID: "record", Label: kit.Lit("Record")}}
			}
			if l.b("onToggle") {
				o.OnToggle = l.logBool("OnToggle")
			}
			if l.b("onAction") {
				o.OnAction = l.logValue("OnAction")
			}
			return wide(widgets.Panel(ctx, o))
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.str("title", "Title")
			g.str("subtitle", "Subtitle")
			g.plain("icon", "Icon")
			g.str("badge", "Badge")
			g.number("headingLevel", "HeadingLevel", "3")
			if g.has("headerActions") {
				g.add("HeaderActions", `[]widgets.Action{{ID: "zero", Label: kit.Lit("Zero"), Variant: kit.Ghost}}`)
			}
			g.add("Body", "func(ctx context.Context) h.Node { return h.P(h.T("+strconv.Quote(g.val("body"))+")) }")
			if g.has("actions") {
				g.add("Actions", `[]widgets.Action{{ID: "record", Label: kit.Lit("Record")}}`)
			}
			g.from("variant", "Variant", map[string]string{"raised": "widgets.PanelRaised", "filled": "widgets.PanelFilled", "plain": "widgets.PanelPlain"})
			g.from("padding", "Padding", map[string]string{"none": "widgets.PaddingNone", "sm": "widgets.PaddingSm", "lg": "widgets.PaddingLg"})
			g.from("tone", "Tone", toneCode)
			g.yes("collapsible", "Collapsible")
			g.yes("scroll", "Scroll")
			g.from("scrollLimit", "ScrollLimit", map[string]string{"panel": "widgets.PanelScrollPanel", "tall": "widgets.PanelScrollTall"})
			if gap := map[string]string{"none": "widgets.GapNone", "xs": "widgets.GapXS", "md": "widgets.GapMD", "lg": "widgets.GapLG", "xl": "widgets.GapXL", "links": "widgets.GapLinks"}[g.val("bodyGap")]; gap != "" {
				g.add("BodyGap", "func() *widgets.Gap { v := "+gap+"; return &v }()")
			}
			if g.has("collapsible") && !g.has("open") {
				g.add("Open", "rx.New(false)")
			}
			g.add("Busy", "busy // rx.Getter[bool]")
			g.on("OnToggle", "func(open bool) { /* shown or hidden */ }")
			g.on("OnAction", "func(id string) { /* \"zero\" or \"record\" */ }")
			return g.call("Panel", "PanelOpts")
		})
}

func splitPaneLab() *lab {
	params := []*param{
		content("label", "Label", "Resize panes"),
		content("start", "Start", "Readings"),
		content("end", "End", "Notes"),
		choose("min", "Min", "10", "10", "25", "40"),
		choose("max", "Max", "90", "60", "75", "90"),
		choose("step", "Step", "5", "1", "5", "10"),
		choose("initialSize", "Size (%)", "50", "25", "40", "50", "60", "75"),
		choose("height", "Height", "split", "split", "tall", "fill"),
		choose("startPadding", "StartPadding", "md", "none", "sm", "md", "lg"),
		choose("endPadding", "EndPadding", "md", "none", "sm", "md", "lg"),
		toggle("vertical", "Vertical", false),
	}
	return widgetLab("layout", "splitpane", "SplitPane", events(params, "OnResize"),
		func(ctx context.Context, l *lab) h.Node {
			height := map[string]widgets.SplitHeight{"tall": widgets.SplitHeightTall, "fill": widgets.SplitHeightFill}[l.s("height")]
			startPad := map[string]widgets.Padding{"none": widgets.PaddingNone, "sm": widgets.PaddingSm, "lg": widgets.PaddingLg}[l.s("startPadding")]
			endPad := map[string]widgets.Padding{"none": widgets.PaddingNone, "sm": widgets.PaddingSm, "lg": widgets.PaddingLg}[l.s("endPadding")]
			o := widgets.SplitOpts{Common: demo(l), Label: l.text("label"), Start: para(l.text("start")), End: para(l.text("end")),
				Size: rx.New(float64(l.num("initialSize"))), Min: float64(l.num("min")), Max: float64(l.num("max")), Step: float64(l.num("step")), Vertical: l.b("vertical"),
				Height: height, StartPadding: startPad, EndPadding: endPad}
			if l.b("onResize") {
				o.OnResize = l.logNumber("OnResize")
			}
			return wide(widgets.SplitPane(ctx, o))
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.str("label", "Label")
			g.add("Start", "func(ctx context.Context) h.Node { return h.P(h.T("+strconv.Quote(g.val("start"))+")) }")
			g.add("End", "func(ctx context.Context) h.Node { return h.P(h.T("+strconv.Quote(g.val("end"))+")) }")
			g.number("min", "Min", "10")
			g.number("max", "Max", "90")
			g.number("step", "Step", "5")
			if g.val("initialSize") != "50" {
				g.add("Size", "rx.New(float64("+g.val("initialSize")+"))")
			}
			g.from("height", "Height", map[string]string{"tall": "widgets.SplitHeightTall", "fill": "widgets.SplitHeightFill"})
			g.from("startPadding", "StartPadding", map[string]string{"none": "widgets.PaddingNone", "sm": "widgets.PaddingSm", "lg": "widgets.PaddingLg"})
			g.from("endPadding", "EndPadding", map[string]string{"none": "widgets.PaddingNone", "sm": "widgets.PaddingSm", "lg": "widgets.PaddingLg"})
			g.yes("vertical", "Vertical")
			g.on("OnResize", "func(percent float64) { /* save the layout */ }")
			return g.call("SplitPane", "SplitOpts")
		})
}

func accordionLab() *lab {
	params := []*param{
		content("first", "Sections[0].Title", "How often should I zero it?"),
		content("second", "Sections[1].Title", "What do the limits mean?"),
		content("badge", "Sections[1].Badge", "New"),
		choose("marker", "Marker", "plus", "plus", "chevron", "none"),
		choose("markerSide", "MarkerSide", "end", "end", "start"),
		choose("contentPadding", "ContentPadding", "md", "none", "sm", "md", "lg"),
		choose("headingLevel", "HeadingLevel", "3", "2", "3", "4"),
		toggle("flush", "Flush", false),
		toggle("open", "Open", true),
		toggle("secondOpen", "Second section open", false),
		flagParam("multiple", "Multiple", false, true).in("behaviour"),
		flagParam("keepOne", "KeepOne", false, true).in("behaviour"),
		flagParam("expandedIDs", "ExpandedIDs", false, true).in("behaviour"),
		choiceParam("reveal", "Ref.Reveal(id)", "none", true, "none", "zeroing", "limits", "log").in("behaviour"),
		flagParam("lastDisabled", "Sections[2].Disabled", false, true).in("states"),
	}
	return widgetLab("layout", "accordion", "Accordion", events(params, "OnChange", "OnChangeIDs"),
		func(ctx context.Context, l *lab) h.Node {
			o := widgets.AccordionOpts{Common: demo(l), Flush: l.b("flush"), Multiple: l.b("multiple"), KeepOne: l.b("keepOne"), HeadingLevel: l.num("headingLevel"),
				Sections: []widgets.Section{
					{ID: "zeroing", Title: l.text("first"), Body: para(kit.Lit("At the start of every session, and after any knock."))},
					{ID: "limits", Title: l.text("second"), Body: para(kit.Lit("Warn asks for a second reading. Stop takes the part out of use."))},
					{ID: "log", Title: kit.Lit("Where is the log kept?"), Disabled: l.b("lastDisabled"), Body: para(kit.Lit("In this browser, until you export it."))},
				}}
			if b := l.s("badge"); b != "" {
				o.Sections[1].Badge = kit.Lit(b)
			}
			if v := l.s("marker"); v != "plus" {
				o.Marker = widgets.Marker(v)
			}
			opened := []int{}
			if l.b("open") {
				opened = append(opened, 0)
			}
			if l.b("secondOpen") {
				opened = append(opened, 1)
			}
			if l.b("expandedIDs") {
				ids := make([]string, len(opened))
				for i, at := range opened {
					ids[i] = o.Sections[at].ID
				}
				o.ExpandedIDs = kit.NewList(ids...)
			} else if l.b("multiple") {
				o.Expanded = rx.NewEqual(opened, func(a, b []int) bool {
					if len(a) != len(b) {
						return false
					}
					for i := range a {
						if a[i] != b[i] {
							return false
						}
					}
					return true
				})
			} else {
				o.Open = opened
			}
			if l.s("markerSide") == "start" {
				o.MarkerSide = widgets.MarkerSideStart
			}
			if l.s("contentPadding") != "md" {
				padding := widgets.Padding(l.s("contentPadding"))
				o.ContentPadding = &padding
			}
			if l.b("onChange") {
				o.OnChange = func(open []int) {
					s := make([]string, len(open))
					for i, n := range open {
						s[i] = strconv.Itoa(n)
					}
					l.logf("OnChange([" + strings.Join(s, " ") + "])")
				}
			}
			if l.b("onChangeIDs") {
				o.OnChangeIDs = func(open []string) { l.logf("OnChangeIDs([" + strings.Join(open, " ") + "])") }
			}
			id := l.s("reveal")
			if id == "none" {
				return wide(widgets.Accordion(ctx, o))
			}
			ref := &widgets.AccordionRef{}
			o.Ref = ref
			return wide(widgets.Stack(ctx, widgets.StackOpts{Items: []func(context.Context) h.Node{
				func(ctx context.Context) h.Node {
					return kit.Button(ctx, kit.ButtonOpts{Label: kit.Lit("Reveal " + id), OnClick: func() {
						ref.Reveal(id)
						l.logf("Reveal(" + id + ")")
					}})
				},
				func(ctx context.Context) h.Node { return widgets.Accordion(ctx, o) },
			}}))
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			badge, last := "", ""
			if b := g.val("badge"); b != "" {
				badge = ", Badge: " + quote(b)
			}
			if g.has("lastDisabled") {
				last = ", Disabled: true"
			}
			g.add("Sections", "[]widgets.Section{\n\t\t{ID: \"zeroing\", Title: "+quote(g.val("first"))+", Body: often},\n\t\t{ID: \"limits\", Title: "+quote(g.val("second"))+badge+", Body: limits},\n\t\t{ID: \"log\", Title: kit.Lit(\"Where is the log kept?\"), Body: storage"+last+"},\n\t}")
			g.from("marker", "Marker", map[string]string{"chevron": "widgets.MarkerChevron", "none": "widgets.MarkerNone"})
			g.number("headingLevel", "HeadingLevel", "3")
			g.yes("flush", "Flush")
			if g.has("expandedIDs") {
				var initial []string
				if g.has("open") {
					initial = append(initial, `"zeroing"`)
				}
				if g.has("secondOpen") {
					initial = append(initial, `"limits"`)
				}
				g.add("ExpandedIDs", "kit.NewList("+strings.Join(initial, ", ")+")")
			} else if g.has("multiple") {
				var initial []string
				if g.has("open") {
					initial = append(initial, "0")
				}
				if g.has("secondOpen") {
					initial = append(initial, "1")
				}
				g.add("Expanded", "rx.NewEqual([]int{"+strings.Join(initial, ", ")+"}, func(a, b []int) bool { if len(a) != len(b) { return false }; for i := range a { if a[i] != b[i] { return false } }; return true })")
			} else if g.has("open") {
				g.add("Open", "[]int{0}")
			} else if g.has("secondOpen") {
				g.add("Open", "[]int{1}")
			}
			g.from("markerSide", "MarkerSide", map[string]string{"start": "widgets.MarkerSideStart"})
			if padding := map[string]string{"none": "widgets.PaddingNone", "sm": "widgets.PaddingSm", "lg": "widgets.PaddingLg"}[g.val("contentPadding")]; padding != "" {
				g.add("ContentPadding", "func() *widgets.Padding { v := "+padding+"; return &v }()")
			}
			g.yes("multiple", "Multiple")
			g.yes("keepOne", "KeepOne")
			g.on("OnChange", "func(open []int) { /* the open sections */ }")
			g.on("OnChangeIDs", "func(open []string) { /* the open sections, by ID */ }")
			id := g.val("reveal")
			if id == "none" {
				return g.call("Accordion", "AccordionOpts")
			}
			g.add("Ref", "ref")
			return "ref := &widgets.AccordionRef{}\n\nhelp := " + g.call("Accordion", "AccordionOpts") +
				"\nh.Div(kit.Button(ctx, kit.ButtonOpts{Label: kit.Lit(\"Reveal " + id + "\"), OnClick: func() { ref.Reveal(" + strconv.Quote(id) + ") }}), help)"
		})
}
