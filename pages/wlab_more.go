package pages

// Labs for the lists, pickers and tables that work with a set of items.

import (
	"context"
	"maps"
	"slices"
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
		choose("itemGap", "ItemGap", "default", "default", "none", "xs", "sm", "md", "lg", "xl"),
		toggle("rich", "Rich row content", true),
		toggle("dense", "Dense", false),
		toggle("divided", "Divided", true),
		toggle("bordered", "Bordered", true),
		toggle("noLoop", "NoLoop", false),
		choose("limit", "Limit", "0", "0", "2", "3"),
		flagParam("noItems", "No items", false, true).in("states"),
	}
	return widgetLab("data", "list", "List", events(params, "OnSelect", "OnActivate", "OnToggle"),
		func(ctx context.Context, l *lab) h.Node {
			items := []widgets.ListItem{
				{ID: "a", Label: kit.Lit("Dial A — primary reference gauge"), Text: kit.Lit("Bench 1"), Meta: kit.Lit("12.34"), Icon: "\u25ce", Leading: func(ctx context.Context) h.Node {
					return widgets.Avatar(ctx, widgets.AvatarOpts{Name: "Dial A", Fallback: kit.Lit("DA")})
				}, Trailing: func(ctx context.Context) h.Node {
					return widgets.Badge(ctx, widgets.BadgeOpts{Label: kit.Lit("Ready")})
				}},
				{ID: "b", Label: kit.Lit("Dial B"), Text: kit.Lit("Bench 2"), Meta: kit.Lit("18.91"), Icon: "\u25ce"},
				{ID: "c", Label: kit.Lit("Caliper"), Text: kit.Lit("Drawer 3"), Meta: kit.Lit("7.05"), Icon: "\u25ce"},
				{ID: "d", Label: kit.Lit("Micrometer"), Text: kit.Lit("Out for repair"), Disabled: true, Icon: "\u25ce"},
			}
			if l.b("noItems") {
				items = nil
			}
			o := widgets.ListOpts{Common: demo(l), Label: l.text("label"), Empty: l.text("empty"), Items: items, Dense: l.b("dense"), Divided: l.b("divided"), Bordered: l.b("bordered"), NoLoop: l.b("noLoop"), Limit: l.num("limit")}
			if l.s("itemGap") != "default" {
				gap := gapFromLab(l.s("itemGap"))
				o.ItemGap = &gap
			}
			if !l.b("rich") && len(items) > 0 {
				items[0].Leading = nil
				items[0].Trailing = nil
				o.Items = items
			}
			if v := l.s("selection"); v != "none" {
				o.Selection = widgets.SelectMode(v)
			}
			if l.b("onSelect") {
				o.OnSelect = func(ids []string) { l.logf("OnSelect([" + strings.Join(ids, " ") + "])") }
			}
			if l.b("onActivate") {
				o.OnActivate = l.logValue("OnActivate")
			}
			if l.b("onToggle") {
				o.OnToggle = func(open bool) { l.logf("OnToggle(" + strconv.FormatBool(open) + ")") }
			}
			return wide(widgets.List(ctx, o))
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.str("label", "Label")
			if l.b("noItems") {
				g.add("Items", "[]widgets.ListItem{}")
			} else {
				first := `{ID: "a", Label: kit.Lit("Dial A — primary reference gauge"), Text: kit.Lit("Bench 1")}`
				if l.b("rich") {
					first = `{ID: "a", Label: kit.Lit("Dial A — primary reference gauge"), Text: kit.Lit("Bench 1"), Leading: func(ctx context.Context) h.Node { return widgets.Avatar(ctx, widgets.AvatarOpts{Name: "Dial A", Fallback: kit.Lit("DA")}) }, Trailing: func(ctx context.Context) h.Node { return widgets.Badge(ctx, widgets.BadgeOpts{Label: kit.Lit("Ready")}) }}`
				}
				g.add("Items", "[]widgets.ListItem{\n\t\t"+first+",\n\t\t{ID: \"b\", Label: kit.Lit(\"Dial B\"), Disabled: true},\n\t}")
			}
			if g.val("itemGap") != "default" {
				gap := map[string]string{"none": "widgets.GapNone", "xs": "widgets.GapXS", "sm": "widgets.GapSM", "md": "widgets.GapMD", "lg": "widgets.GapLG", "xl": "widgets.GapXL"}[g.val("itemGap")]
				g.add("ItemGap", "&[]widgets.Gap{"+gap+"}[0]")
			}
			g.from("selection", "Selection", map[string]string{"single": "widgets.SelectSingle", "multiple": "widgets.SelectMultiple"})
			g.add("Selected", "chosen // *rx.Signal[[]string]")
			g.yes("dense", "Dense")
			g.yes("divided", "Divided")
			g.yes("bordered", "Bordered")
			g.yes("noLoop", "NoLoop")
			g.str("empty", "Empty")
			if n := l.num("limit"); n > 0 {
				g.add("Limit", strconv.Itoa(n))
			}
			g.on("OnSelect", "func(ids []string) { /* the chosen items */ }")
			g.on("OnActivate", "func(id string) { /* Enter or a double click */ }")
			g.on("OnToggle", "func(open bool) { /* the rows past Limit opened or closed */ }")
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
		toggle("compact", "Compact", false),
		content("maxFiles", "MaxFiles", "0"),
		content("maxFileBytes", "MaxFileBytes", "0"),
		content("maxTotalBytes", "MaxTotalBytes", "0"),
		toggle("validateFile", "ValidateFile", false),
	}
	return widgetLab("input", "filedrop", "FileDrop", events(params, "OnChange", "OnFiles", "OnReject"),
		func(ctx context.Context, l *lab) h.Node {
			o := widgets.FileDropOpts{Common: demo(l), Name: l.s("name"), Title: l.text("title"), Accept: l.s("accept"), Icon: l.s("icon"), Multiple: l.b("multiple"), Required: l.b("required"), Compact: l.b("compact"), MaxFiles: l.num("maxFiles"), MaxFileBytes: int64(l.num("maxFileBytes")), MaxTotalBytes: int64(l.num("maxTotalBytes"))}
			if l.b("validateFile") {
				o.ValidateFile = validateCSV
			}
			if l.b("onFiles") {
				o.OnFiles = l.logFiles
			}
			if l.b("onReject") {
				o.OnReject = func(rejected []kit.FileRejection) {
					for _, item := range rejected {
						l.logf("OnReject: file " + strconv.Itoa(item.Position+1) + " (" + item.File.Name + "): " + item.Reason.Resolve(ctx))
					}
				}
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
			g.yes("compact", "Compact")
			for _, field := range []struct{ key, name string }{{"maxFiles", "MaxFiles"}, {"maxFileBytes", "MaxFileBytes"}, {"maxTotalBytes", "MaxTotalBytes"}} {
				if n, err := strconv.ParseInt(g.val(field.key), 10, 64); err == nil && n > 0 {
					g.add(field.name, strconv.FormatInt(n, 10))
				}
			}
			if g.has("validateFile") {
				g.add("ValidateFile", csvValidatorCode)
			}
			g.on("OnChange", "func(count int) { /* files were dropped or chosen */ }")
			g.on("OnFiles", "func(files []device.File) { /* inspect metadata here, read bytes outside the handler */ }")
			g.on("OnReject", "func(rejected []kit.FileRejection) { /* inspect position and reason */ }")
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
		choose("minDays", "MinDays", "0", "0", "1", "3", "7"),
		choose("maxDays", "MaxDays", "0", "0", "7", "14", "31"),
		toggle("monday", "Monday", false),
		weekStartParam(),
		toggle("noClear", "NoClear", false),
		toggle("off", "Off (weekends)", false),
		toggle("excludeOffDays", "ExcludeOffDays", false),
		choose("rangeStyle", "RangeStyle", "continuous", "continuous", "outlined"),
	}
	return widgetLab("input", "daterange", "DateRangePicker", events(params, "OnChange", "OnInvalidRange"),
		func(ctx context.Context, l *lab) h.Node {
			start, end := rx.New(l.s("start")), rx.New(l.s("end"))
			o := widgets.DateRangePickerOpts{Common: demo(l), Label: l.text("label"), Start: start, End: end, Min: l.s("min"), Max: l.s("max"), MinDays: l.num("minDays"), MaxDays: l.num("maxDays"), Monday: l.b("monday"), WeekStart: l.weekStart(), NoClear: l.b("noClear"), ExcludeOffDays: l.b("excludeOffDays")}
			if l.s("rangeStyle") == "outlined" {
				o.RangeStyle = widgets.RangeOutlined
			}
			if l.b("off") {
				o.Off = func(d a11y.CalendarDate) bool { return d.Weekday() == time.Saturday || d.Weekday() == time.Sunday }
			}
			if l.b("onChange") {
				o.OnChange = func(s, e string) { l.logf("OnChange(" + strconv.Quote(s) + ", " + strconv.Quote(e) + ")") }
			}
			if l.b("onInvalidRange") {
				o.OnInvalidRange = func(s, e string, reason widgets.RangeError) {
					l.logf("OnInvalidRange(" + strconv.Quote(s) + ", " + strconv.Quote(e) + ", " + strconv.Quote(string(reason)) + ")")
				}
			}
			return widgets.DateRangePicker(ctx, o)
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.str("label", "Label")
			g.add("Start", "rx.New("+strconv.Quote(g.val("start"))+")")
			g.add("End", "rx.New("+strconv.Quote(g.val("end"))+")")
			g.plain("min", "Min")
			g.plain("max", "Max")
			g.yes("monday", "Monday")
			g.weekStart()
			g.yes("noClear", "NoClear")
			if g.has("off") {
				g.add("Off", "func(d a11y.CalendarDate) bool { return d.Weekday() == time.Saturday || d.Weekday() == time.Sunday }")
			}
			if g.val("minDays") != "0" {
				g.add("MinDays", g.val("minDays"))
			}
			if g.val("maxDays") != "0" {
				g.add("MaxDays", g.val("maxDays"))
			}
			g.yes("excludeOffDays", "ExcludeOffDays")
			if g.val("rangeStyle") == "outlined" {
				g.add("RangeStyle", "widgets.RangeOutlined")
			}
			g.on("OnChange", "func(start, end string) { /* end is empty until the second pick */ }")
			g.on("OnInvalidRange", "func(start, end string, reason widgets.RangeError) { /* rejected; first day stays pending */ }")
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
		choose("closeDelay", "CloseDelay", "default", "default", "150", "300"),
		choose("triggerMode", "TriggerMode", "both", "both", "press", "hover-focus"),
		choose("width", "Width", "default", "default", "sm", "lg"),
		choose("padding", "Padding", "md", "md", "none", "sm", "lg"),
		toggle("controlledOpen", "Controlled Open", false),
		toggle("body", "Body", false),
	}
	return widgetLab("overlay", "hovercard", "HoverCard", events(params, "OnOpenChange"),
		func(ctx context.Context, l *lab) h.Node {
			o := widgets.HoverCardOpts{Common: demo(l), Label: l.text("label"), Href: l.s("href"), Title: l.text("title"), Text: l.text("text"), Placement: placements[l.s("placement")], TriggerMode: map[string]widgets.HoverCardTriggerMode{"press": widgets.HoverCardTriggerPress, "hover-focus": widgets.HoverCardTriggerHoverFocus}[l.s("triggerMode")], Width: widgets.HoverCardWidth(l.s("width")), Padding: widgets.Padding(l.s("padding"))}
			if l.b("controlledOpen") {
				o.Open = rx.New(true)
			}
			if l.s("openDelay") == "none" {
				o.Immediate = true
			}
			if l.s("closeDelay") != "default" {
				o.CloseDelay = time.Duration(l.num("closeDelay")) * time.Millisecond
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
			if g.val("openDelay") == "none" {
				g.add("Immediate", "true")
			}
			if g.val("triggerMode") == "press" {
				g.add("TriggerMode", "widgets.HoverCardTriggerPress")
			}
			g.from("width", "Width", map[string]string{"sm": "widgets.HoverCardWidthSm", "lg": "widgets.HoverCardWidthLg"})
			g.from("padding", "Padding", map[string]string{"none": "widgets.PaddingNone", "sm": "widgets.PaddingSm", "lg": "widgets.PaddingLg"})
			if g.has("controlledOpen") {
				g.add("Open", "rx.New(true)")
			}
			if g.val("closeDelay") != "default" {
				g.add("CloseDelay", g.val("closeDelay")+" * time.Millisecond")
			}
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
	items[2].Icon = ""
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
		choose("groupsFn", "GroupsFn", "unset", "unset", "set"),
		toggle("leading", "Items.Leading", false),
		toggle("itemCommand", "Items.Command", false),
		toggle("itemWithin", "Items.Within", false),
		toggle("itemDisabled", "Items.Disabled", false),
		choose("position", "Position", "sticky", "sticky", "static"),
		choose("stickyOffset", "StickyOffset", "bar", "bar", "zero", "wrapped"),
		choose("labelMode", "CollapsedLabelMode", "fallback", "fallback", "compact"),
	}
	return widgetLab("navigation", "navrail", "NavRail", events(params, "OnSelect", "OnCollapseChange"),
		func(ctx context.Context, l *lab) h.Node {
			collapsed := rx.New(l.b("collapsed"))
			own := newRailPages()
			rail := railDemo(ctx, "demo-navrail", nil, func(o *widgets.NavRailOpts) {
				o.Common = demo(l)
				o.Label = l.text("label")
				o.Collapsible = l.b("collapsible")
				if o.Collapsible {
					o.Collapsed = collapsed
					if l.b("onCollapseChange") {
						o.OnCollapseChange = l.logBool("OnCollapseChange")
					}
				}
				o.Position = widgets.RailSticky
				if l.s("position") == "static" {
					o.Position = widgets.RailStatic
				}
				o.StickyOffset = map[string]widgets.RailOffset{"bar": widgets.StickyOffsetBar, "zero": widgets.StickyOffsetZero, "wrapped": widgets.StickyOffsetWrapped}[l.s("stickyOffset")]
				o.CollapsedLabelMode = widgets.CollapsedLabelFallback
				if l.s("labelMode") == "compact" {
					o.CollapsedLabelMode = widgets.CollapsedLabelCompact
				}
				if l.b("itemWithin") {
					o.Value = rx.New("")
				}
				for gi := range o.Groups {
					items := append([]widgets.NavItem(nil), o.Groups[gi].Items...)
					for i := range items {
						if l.b("badge") && gi == 0 && i == 1 {
							items[i].Badge = kit.Lit("3")
						}
						if l.b("leading") {
							name := []widgets.IconName{widgets.IconInfo, widgets.IconCheck, widgets.IconClock, widgets.IconArrowRight}[i%4]
							items[i].Leading = func(ctx context.Context) h.Node {
								return widgets.Icon(ctx, widgets.IconOpts{Common: kit.Common{Size: kit.SizeSm}, Name: name, Decorative: true})
							}
						}
						if l.b("itemCommand") && gi == 0 && i == 1 {
							items[i].Command = true
						}
						if l.b("itemWithin") && gi == 0 && i == 2 {
							items[i].Within = func(path string) bool { return path == "/widgets" }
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
						return kit.Link(ctx, kit.LinkOpts{Common: kit.Common{ID: "demo-rail-help"}, Label: kit.Lit("Help"), Href: "#lab-navrail", Quiet: true, Standalone: true})
					}
				}
				if l.b("onSelect") {
					o.OnSelect = l.logValue("OnSelect")
				}
				if l.s("groupsFn") == "set" {
					fixed := o.Groups
					o.Groups = nil
					o.GroupsFn = func(t *rx.Track) []widgets.NavGroup { return own.groups(t, fixed) }
				}
			})
			if l.s("groupsFn") != "set" {
				return rail
			}
			return h.Fragment(own.buttons(ctx), rail)
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.str("label", "Label")
			icon := `Icon: "▣"`
			if g.has("leading") {
				icon = "Leading: func(ctx context.Context) h.Node { return widgets.Icon(ctx, widgets.IconOpts{Common: kit.Common{Size: kit.SizeSm}, Name: widgets.IconCheck, Decorative: true}) }"
			}
			if g.val("groupsFn") == "set" {
				g.add("GroupsFn", "groups // rx.Getter[[]widgets.NavGroup]; give every group and item an ID")
			} else {
				command := ""
				if g.has("itemCommand") {
					command = `{ID: "new", Label: kit.Lit("New page"), Icon: "+", Href: "/docs?open=new", Command: true}, `
				}
				within := ""
				if g.has("itemWithin") {
					within = `, Within: func(path string) bool { return path == "/widgets" }`
				}
				g.add("Groups", strings.Replace("[]widgets.NavGroup{{\n\t\tLabel: kit.Lit(\"Library\"),\n\t\tItems: []widgets.NavItem{{ID: \"controls\", Label: kit.Lit(\"Controls\"), Icon: \"\u25a3\", Href: \"/controls\"}, "+command+"{ID: \"docs\", Label: kit.Lit(\"Documentation\"), Badge: kit.Lit(\"12 pending\"), Href: \"/docs\""+within+"}, {ID: \"settings\", Label: kit.Lit(\"Settings\"), Disabled: true}},\n\t}}", `Icon: "▣"`, icon, 1))
			}
			g.add("Value", "current // *rx.Signal[string], the item's ID")
			g.yes("collapsible", "Collapsible")
			if g.has("collapsible") {
				g.add("Collapsed", "narrow // *rx.Signal[bool]")
				g.on("OnCollapseChange", "func(collapsed bool) { /* user toggled the rail */ }")
			}
			g.from("position", "Position", map[string]string{"static": "widgets.RailStatic"})
			g.from("stickyOffset", "StickyOffset", map[string]string{"zero": "widgets.StickyOffsetZero", "wrapped": "widgets.StickyOffsetWrapped"})
			g.from("labelMode", "CollapsedLabelMode", map[string]string{"compact": "widgets.CollapsedLabelCompact"})
			if g.has("header") {
				g.add("Header", "func(ctx context.Context) h.Node { return title(ctx) }")
			}
			if g.has("footer") {
				g.add("Footer", "func(ctx context.Context) h.Node { return help(ctx) }")
			}
			g.on("OnSelect", "func(id string) { /* an item was chosen */ }")
			code := g.call("NavRail", "NavRailOpts")
			if g.has("collapsible") {
				code = "narrow := rx.New(false)\n" + code
			}
			return code
		})
}

func dataTableLab() *lab {
	params := []*param{
		content("title", "Title", "Readings"),
		content("empty", "Empty", "No readings"),
		content("query", "Query", ""),
		choose("source", "Source", "slice", "slice", "keyed"),
		choose("windowRows", "WindowRows", "12", "0", "5", "12"),
		choose("rowHeight", "RowHeight", "0", "0", "44", "56"),
		choose("overscan", "Overscan", "0", "0", "2", "4"),
		choose("columnWidth", "Column.Width", "standard", "auto", "compact", "standard", "wide"),
		choose("toolbarGap", "ToolbarGap", "sm", "none", "xs", "sm", "lg", "xl"),
		choose("stickyHeight", "StickyHeight", "default", "default", "compact", "tall"),
		choose("totalsScope", "TotalsScope", "all", "all", "matched", "page"),
		choose("facetGauge", "FacetValues[gauge]", "all", "all", "Dial A", "Caliper", "Dial B"),
		choose("facetState", "FacetValues[state]", "all", "all", "OK", "High", "Stop"),
		choose("selection", "Selection", "multiple", "none", "single", "multiple"),
		choose("pageSize", "PageSize", "0", "0", "5", "10"),
		toggle("pageSizes", "PageSizes", true),
		toggle("dense", "Dense", false),
		toggle("striped", "Striped", true),
		toggle("sticky", "Sticky", false),
		toggle("busy", "Busy", false),
		toggle("facetValues", "FacetValues", false),
		toggle("controlledSort", "Sort", false),
		toggle("controlledWidths", "Widths", false),
		toggle("noStack", "NoStack", false),
		toggle("subRows", "SubRows", false),
		toggle("facet", "Columns.Facet", true),
		toggle("actions", "Actions", true),
		flagParam("searchable", "Searchable", true, true).in("behaviour"),
		flagParam("descending", "Descending", false, true).in("behaviour"),
		flagParam("noRows", "No rows", false, true).in("states"),
		flagParam("loading", "Loading", false, false).in("states"),
	}
	return widgetLab("data", "datatable", "DataTable", events(params, "OnSort", "OnSelect", "OnRowClick", "OnPage", "OnFilter", "OnSearch", "OnWidthsChange", "OnAction", "OnToggle"),
		func(ctx context.Context, l *lab) h.Node {
			rows := readings
			if l.b("noRows") {
				rows = nil
			}
			gap := gapFromLab(l.s("toolbarGap"))
			stickyHeight := widgets.StickyHeight(l.s("stickyHeight"))
			if stickyHeight == "default" {
				stickyHeight = widgets.StickyHeightDefault
			}
			columnWidth := labColumnWidth(l.s("columnWidth"))
			query := rx.New(l.s("query"))
			o := widgets.DataTableOpts[reading]{Common: demo(l), Title: l.text("title"), Empty: l.text("empty"),
				Rows: rx.NewEqual(rows, func(a, b []reading) bool { return len(a) == 0 && len(b) == 0 }), Key: func(r reading) string { return r.ID },
				WindowRows: l.num("windowRows"), RowHeight: float64(l.num("rowHeight")), Overscan: l.num("overscan"),
				Query: query, PageSize: l.num("pageSize"), Dense: l.b("dense"), Striped: l.b("striped"), Sticky: l.b("sticky"), StickyHeight: stickyHeight, NoStack: l.b("noStack"), Searchable: l.b("searchable"), ToolbarGap: &gap,
				Descending: l.b("descending"), Loading: l.bFn("loading"), Busy: l.bFn("busy"), TotalsScope: widgets.TotalsScope(l.s("totalsScope")), Columns: []widgets.Column[reading]{
					{ID: "gauge", Title: kit.Lit("Gauge"), Value: func(r reading) string { return r.Gauge }, Sortable: true, Facet: l.b("facet") && l.s("source") != "keyed", Width: columnWidth},
					{ID: "value", Title: kit.Lit("mm"), Value: func(r reading) string { return millimetres(r.Value) }, Numeric: true, Sortable: true, Width: widgets.ColumnWidthCompact, FooterCell: readingTotal},
					{ID: "state", Title: kit.Lit("State"), Value: func(r reading) string { return r.State }, Align: widgets.AlignCenter, Facet: l.b("facet"), Width: widgets.ColumnWidthStandard},
				}}
			if l.s("source") == "keyed" {
				o.Rows = nil
				o.Title = billLabel(ctx, l, "title", "Readings")
				o.Empty = billLabel(ctx, l, "empty", "No readings")
				o.Source = billHistory(ctx, o.Columns, l.b("noRows"))
			}
			if l.b("subRows") && l.s("source") != "keyed" {
				o.SubRows = func(r reading) []reading { return readingParts[r.ID] }
				o.ExpandedIDs = rx.NewEqual([]string{"r01"}, slices.Equal[[]string])
				if l.b("onToggle") {
					o.OnToggle = func(key string, expanded bool) {
						l.logf("OnToggle(" + strconv.Quote(key) + ", " + strconv.FormatBool(expanded) + ")")
					}
				}
			}
			if l.b("facetValues") {
				facets := map[string]*rx.Signal[string]{"gauge": rx.New(facetValue(l.s("facetGauge"))), "state": rx.New(facetValue(l.s("facetState")))}
				o.FacetValues = facets
			}
			if l.b("controlledSort") {
				o.Sort = rx.New(widgets.TableSortState{Column: "gauge", Descending: l.b("descending")})
			}
			if l.b("controlledWidths") {
				o.Widths = rx.NewEqual(map[string]widgets.ColumnWidth{"gauge": columnWidth}, maps.Equal[map[string]widgets.ColumnWidth, map[string]widgets.ColumnWidth])
			}
			if o.Widths != nil && l.b("onWidthsChange") {
				o.OnWidthsChange = func(widths map[string]widgets.ColumnWidth) {
					l.logf("OnWidthsChange(" + strconv.Itoa(len(widths)) + " columns)")
				}
			}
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
			if l.b("onSearch") {
				o.OnSearch = func(value string) { l.logf("OnSearch(" + strconv.Quote(value) + ")") }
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
			idTitle, amountTitle, stateTitle, formatValue := tableLabLabels(g)
			widthCode := map[string]string{"auto": "widgets.ColumnWidthAuto", "compact": "widgets.ColumnWidthCompact", "standard": "widgets.ColumnWidthStandard", "wide": "widgets.ColumnWidthWide"}[g.val("columnWidth")]
			facet := ""
			if g.has("facet") {
				facet = ", Facet: true"
			}
			gaugeFacet := facet
			if g.val("source") == "keyed" {
				// Bill IDs are unique. Avoid creating 10,000 filter options.
				gaugeFacet = ""
			}
			g.add("Columns", "[]widgets.Column[Reading]{\n\t\t{ID: \"gauge\", Title: "+idTitle+", Value: "+tableNameValue(g)+", Sortable: true, Width: "+widthCode+gaugeFacet+
				"},\n\t\t{ID: \"value\", Title: "+amountTitle+", Value: "+formatValue+", Less: byValue, Numeric: true, Sortable: true, Width: widgets.ColumnWidthCompact, FooterCell: "+readingTotalCode+"},\n\t\t{ID: \"state\", Title: "+stateTitle+", Value: func(r Reading) string { return r.State }"+facet+", Width: widgets.ColumnWidthStandard},\n\t}")
			if g.val("source") != "keyed" {
				g.add("Rows", "rows // *rx.Signal[[]Reading]")
			}
			g.add("Query", "query // *rx.Signal[string]")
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
			if g.has("pageSizes") && g.val("pageSize") != "0" {
				g.add("PageSizes", "[]int{5, 10, 25}")
			}
			g.from("toolbarGap", "ToolbarGap", map[string]string{"none": "func() *widgets.Gap { v := widgets.GapNone; return &v }()", "xs": "func() *widgets.Gap { v := widgets.GapXS; return &v }()", "lg": "func() *widgets.Gap { v := widgets.GapLG; return &v }()", "xl": "func() *widgets.Gap { v := widgets.GapXL; return &v }()"})
			g.yes("descending", "Descending")
			g.yes("dense", "Dense")
			g.yes("striped", "Striped")
			g.yes("sticky", "Sticky")
			if g.has("busy") {
				g.add("Busy", "rx.New(true).Get")
			}
			g.yes("noStack", "NoStack")
			if g.has("subRows") && g.val("source") != "keyed" {
				g.add("SubRows", "func(r Reading) []Reading { return parts[r.ID] } // the rows below r, nil for none")
				g.add("ExpandedIDs", "expanded // *rx.Signal[[]string]")
				g.on("OnToggle", "func(key string, expanded bool) { /* a row opened or closed */ }")
			}
			if g.has("facetValues") {
				g.add("FacetValues", `map[string]*rx.Signal[string]{"gauge": gaugeFilter, "state": stateFilter}`)
			}
			if g.has("controlledSort") {
				g.add("Sort", "sort // *rx.Signal[widgets.TableSortState]")
			}
			if g.has("controlledWidths") {
				g.add("Widths", "widths // *rx.Signal[map[string]widgets.ColumnWidth]")
			}
			if g.has("actions") && g.val("selection") != "none" {
				g.add("Actions", "[]widgets.Action{{ID: \"export\", Label: kit.Lit(\"Export\")}, {ID: \"delete\", Label: kit.Lit(\"Delete\"), Variant: kit.Danger}}")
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
			g.on("OnFilter", "func(column, value string) { /* a facet changed */ }")
			g.on("OnSearch", "func(value string) { /* the query changed */ }")
			if g.has("controlledWidths") {
				g.on("OnWidthsChange", "func(widths map[string]widgets.ColumnWidth) { /* persist widths */ }")
			}
			g.on("OnAction", "func(id string, keys []string) { /* a bulk button ran */ }")
			return g.render("widgets.DataTable(ctx, widgets.DataTableOpts[Reading]")
		})
}

func facetValue(value string) string {
	if value == "all" {
		return ""
	}
	return value
}

// showMoreRows are the sample rows of the ShowMore lab.
var showMoreRows = []string{"Gauge A, calibrated", "Gauge B, due next week", "Caliper, in use", "Micrometer, out for repair", "Dial indicator, ready", "Height gauge, ready", "Bore gauge, due", "Surface plate, ready"}

func showMoreLab() *lab {
	params := []*param{
		choose("count", "Items", "5", "3", "5", "8"),
		choose("limit", "Limit", "2", "0", "2", "3"),
	}
	return widgetLab("data", "showmore", "ShowMore", events(params, "OnToggle"),
		func(ctx context.Context, l *lab) h.Node {
			o := widgets.ShowMoreOpts[string]{Common: demo(l), Items: rx.Const(showMoreRows[:l.num("count")]), Key: func(s string) string { return s },
				Render: func(ctx context.Context, s string) h.Node { return h.P(kit.Lit(s).Node(ctx)) }, Limit: l.num("limit")}
			if l.b("onToggle") {
				o.OnToggle = func(open bool) { l.logf("OnToggle(" + strconv.FormatBool(open) + ")") }
			}
			return wide(widgets.ShowMore(ctx, o))
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			rows := make([]string, 0, l.num("count"))
			for _, r := range showMoreRows[:l.num("count")] {
				rows = append(rows, strconv.Quote(r))
			}
			g.add("Items", "rx.Const([]string{"+strings.Join(rows, ", ")+"})")
			g.add("Key", "func(s string) string { return s }")
			g.add("Render", "func(ctx context.Context, s string) h.Node { return h.P(kit.Lit(s).Node(ctx)) }")
			if n := l.num("limit"); n > 0 {
				g.add("Limit", strconv.Itoa(n))
			}
			g.on("OnToggle", "func(open bool) { /* the items past Limit opened or closed */ }")
			return g.call("ShowMore", "ShowMoreOpts[string]")
		})
}
