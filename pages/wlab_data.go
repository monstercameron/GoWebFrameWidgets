package pages

// Labs for the widgets that show data and the ones that lay out a page.

import (
	"context"
	"strconv"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/h"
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

func millimetres(v float64) string { return strconv.FormatFloat(v, 'f', 2, 64) }

func tableLab() *lab {
	params := []*param{
		content("caption", "Caption", "Readings"),
		content("empty", "Empty", "No readings"),
		choose("selection", "Selection", "multiple", "none", "single", "multiple"),
		choose("pageSize", "PageSize", "5", "0", "5", "10"),
		toggle("dense", "Dense", false),
		toggle("striped", "Striped", true),
		toggle("sticky", "Sticky", false),
		toggle("stack", "Stack", false),
		flagParam("searchable", "Searchable", true, true).in("behaviour"),
		flagParam("sortable", "Columns.Sortable", true, true).in("behaviour"),
		flagParam("descending", "Descending", false, true).in("behaviour"),
		flagParam("noRows", "No rows", false, true).in("states"),
		flagParam("loading", "Loading", false, false).in("states"),
	}
	return widgetLab("data", "table", "Table", events(params, "OnSort", "OnSelect", "OnRowClick", "OnPage"),
		func(ctx context.Context, l *lab) h.Node {
			rows := readings
			if l.b("noRows") {
				rows = nil
			}
			sortable := l.b("sortable")
			o := widgets.TableOpts[reading]{Common: demo(l), Caption: l.text("caption"), Empty: l.text("empty"),
				Rows: rx.NewEqual(rows, func(a, b []reading) bool { return len(a) == 0 && len(b) == 0 }), Key: func(r reading) string { return r.ID },
				PageSize: l.num("pageSize"), Dense: l.b("dense"), Striped: l.b("striped"), Sticky: l.b("sticky"), Stack: l.b("stack"), Searchable: l.b("searchable"),
				Descending: l.b("descending"), Loading: l.bFn("loading"), Columns: []widgets.Column[reading]{
					{ID: "gauge", Title: kit.Lit("Gauge"), Text: func(r reading) string { return r.Gauge }, Sortable: sortable},
					{ID: "value", Title: kit.Lit("mm"), Text: func(r reading) string { return millimetres(r.Value) }, Numeric: true, Sortable: sortable,
						Less: func(a, b reading) int {
							switch {
							case a.Value < b.Value:
								return -1
							case a.Value > b.Value:
								return 1
							}
							return 0
						}},
					{ID: "state", Title: kit.Lit("State"), Text: func(r reading) string { return r.State }, Align: widgets.AlignCenter,
						Cell: func(ctx context.Context, r reading) h.Node {
							tone := map[string]widgets.Tone{"OK": widgets.ToneSuccess, "High": widgets.ToneWarning, "Stop": widgets.ToneDanger}[r.State]
							return widgets.Badge(ctx, widgets.BadgeOpts{Common: kit.Common{Size: kit.SizeSm}, Label: kit.Lit(r.State), Tone: tone})
						}},
				}}
			if sortable {
				o.SortBy = "gauge"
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
			g.str("caption", "Caption")
			sorts := ""
			if g.has("sortable") {
				sorts = ", Sortable: true"
			}
			g.add("Columns", "[]widgets.Column[Reading]{\n\t\t{ID: \"gauge\", Title: kit.Lit(\"Gauge\"), Text: func(r Reading) string { return r.Gauge }"+sorts+
				"},\n\t\t{ID: \"value\", Title: kit.Lit(\"mm\"), Text: millimetres, Less: byValue, Numeric: true"+sorts+"},\n\t\t{ID: \"state\", Title: kit.Lit(\"State\"), Cell: stateBadge, Align: widgets.AlignCenter},\n\t}")
			g.add("Rows", "rows // *rx.Signal[[]Reading]")
			g.add("Key", "func(r Reading) string { return r.ID }")
			g.from("selection", "Selection", map[string]string{"single": "widgets.SelectSingle", "multiple": "widgets.SelectMultiple"})
			g.yes("searchable", "Searchable")
			g.number("pageSize", "PageSize", "0")
			if g.has("sortable") {
				g.add("SortBy", `"gauge"`)
			}
			g.yes("descending", "Descending")
			g.yes("dense", "Dense")
			g.yes("striped", "Striped")
			g.yes("sticky", "Sticky")
			g.yes("stack", "Stack")
			g.str("empty", "Empty")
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
		choose("delta", "Delta", "4", "none", "-4", "0", "4"),
		toneParam("info"),
		toggle("plain", "Plain", false),
		flagParam("upIsBad", "UpIsBad", false, true).in("behaviour"),
	}
	return widgetLab("data", "stat", "Stat", events(params),
		func(ctx context.Context, l *lab) h.Node {
			o := widgets.StatOpts{Common: demo(l), Label: l.text("label"), Value: l.text("value"), Unit: l.text("unit"), Note: l.text("note"), Icon: l.s("icon"),
				Tone: tones[l.s("tone")], Plain: l.b("plain"), UpIsBad: l.b("upIsBad")}
			if l.s("delta") != "none" {
				d := float64(l.num("delta"))
				o.Delta = func(*rx.Track) float64 { return d }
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
			}
			g.str("note", "Note")
			g.yes("upIsBad", "UpIsBad")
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
		toggle("inline", "Inline", false),
		toggle("bordered", "Bordered", true),
	}
	return widgetLab("data", "descriptions", "Descriptions", events(params),
		func(ctx context.Context, l *lab) h.Node {
			return wide(widgets.Descriptions(ctx, widgets.DescriptionsOpts{Common: demo(l), Columns: l.num("columns"), Inline: l.b("inline"), Bordered: l.b("bordered"),
				Items: []widgets.Description{{Term: l.text("term"), Value: l.text("value")}, {Term: kit.Lit("Range"), Value: kit.Lit("0 to 25 mm")},
					{Term: kit.Lit("Resolution"), Value: kit.Lit("0.01 mm")}, {Term: kit.Lit("Last checked"), Value: kit.Lit("18 Dec 2026")}}}))
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.add("Items", "[]widgets.Description{\n\t\t{Term: "+quote(g.val("term"))+", Value: "+quote(g.val("value"))+"},\n\t}")
			g.number("columns", "Columns", "1")
			g.yes("inline", "Inline")
			g.yes("bordered", "Bordered")
			return g.call("Descriptions", "DescriptionsOpts")
		})
}

func timelineLab() *lab {
	params := []*param{
		content("label", "Label", "Gauge history"),
		content("title", "Items[0].Title", "Zeroed"),
		toggle("compact", "Compact", false),
		toggle("newest", "Newest", false),
	}
	return widgetLab("data", "timeline", "Timeline", events(params),
		func(ctx context.Context, l *lab) h.Node {
			return wide(widgets.Timeline(ctx, widgets.TimelineOpts{Common: demo(l), Label: l.text("label"), Compact: l.b("compact"), Newest: l.b("newest"), Items: []widgets.Moment{
				{Time: kit.Lit("08:00"), Title: l.text("title"), Text: kit.Lit("Against the 10 mm block."), Tone: widgets.ToneInfo},
				{Time: kit.Lit("09:12"), Title: kit.Lit("Reading high"), Text: kit.Lit("18.91 mm on Dial B."), Tone: widgets.ToneWarning},
				{Time: kit.Lit("11:40"), Title: kit.Lit("Signed off"), Tone: widgets.ToneSuccess},
			}}))
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.str("label", "Label")
			g.add("Items", "[]widgets.Moment{\n\t\t{Time: kit.Lit(\"08:00\"), Title: "+quote(g.val("title"))+", Tone: widgets.ToneInfo},\n\t}")
			g.yes("compact", "Compact")
			g.yes("newest", "Newest")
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
		choose("headingLevel", "HeadingLevel", "3", "2", "3", "4"),
		toggle("headerActions", "HeaderActions", true),
		toggle("actions", "Actions", true),
		toggle("scroll", "Scroll", false),
		flagParam("collapsible", "Collapsible", true, true).in("behaviour"),
		flagParam("busy", "Busy", false, false).in("states"),
	}
	return widgetLab("layout", "panel", "Panel", events(params, "OnToggle", "OnAction"),
		func(ctx context.Context, l *lab) h.Node {
			o := widgets.PanelOpts{Common: demo(l), Title: l.text("title"), Subtitle: l.text("subtitle"), Icon: l.s("icon"), HeadingLevel: l.num("headingLevel"),
				Body: para(l.text("body")), Tone: tones[l.s("tone")], Collapsible: l.b("collapsible"), Scroll: l.b("scroll"), Busy: l.bFn("busy")}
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
		toggle("vertical", "Vertical", false),
	}
	return widgetLab("layout", "splitpane", "SplitPane", events(params, "OnResize"),
		func(ctx context.Context, l *lab) h.Node {
			o := widgets.SplitOpts{Common: demo(l), Label: l.text("label"), Start: para(l.text("start")), End: para(l.text("end")),
				Min: float64(l.num("min")), Max: float64(l.num("max")), Step: float64(l.num("step")), Vertical: l.b("vertical")}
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
		choose("headingLevel", "HeadingLevel", "3", "2", "3", "4"),
		toggle("flush", "Flush", false),
		toggle("open", "Open", true),
		flagParam("multiple", "Multiple", false, true).in("behaviour"),
		flagParam("keepOne", "KeepOne", false, true).in("behaviour"),
		flagParam("lastDisabled", "Sections[2].Disabled", false, true).in("states"),
	}
	return widgetLab("layout", "accordion", "Accordion", events(params, "OnChange"),
		func(ctx context.Context, l *lab) h.Node {
			o := widgets.AccordionOpts{Common: demo(l), Flush: l.b("flush"), Multiple: l.b("multiple"), KeepOne: l.b("keepOne"), HeadingLevel: l.num("headingLevel"),
				Sections: []widgets.Section{
					{Title: l.text("first"), Body: para(kit.Lit("At the start of every session, and after any knock."))},
					{Title: l.text("second"), Body: para(kit.Lit("Warn asks for a second reading. Stop takes the part out of use."))},
					{Title: kit.Lit("Where is the log kept?"), Disabled: l.b("lastDisabled"), Body: para(kit.Lit("In this browser, until you export it."))},
				}}
			if b := l.s("badge"); b != "" {
				o.Sections[1].Badge = kit.Lit(b)
			}
			if v := l.s("marker"); v != "plus" {
				o.Marker = widgets.Marker(v)
			}
			if l.b("open") {
				o.Open = []int{0}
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
			return wide(widgets.Accordion(ctx, o))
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
			g.add("Sections", "[]widgets.Section{\n\t\t{Title: "+quote(g.val("first"))+", Body: often},\n\t\t{Title: "+quote(g.val("second"))+badge+", Body: limits},\n\t\t{Title: kit.Lit(\"Where is the log kept?\"), Body: storage"+last+"},\n\t}")
			g.from("marker", "Marker", map[string]string{"chevron": "widgets.MarkerChevron", "none": "widgets.MarkerNone"})
			g.number("headingLevel", "HeadingLevel", "3")
			g.yes("flush", "Flush")
			if g.has("open") {
				g.add("Open", "[]int{0}")
			}
			g.yes("multiple", "Multiple")
			g.yes("keepOne", "KeepOne")
			g.on("OnChange", "func(open []int) { /* the open sections */ }")
			return g.call("Accordion", "AccordionOpts")
		})
}
