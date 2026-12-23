package pages

// Labs for menus and the other ways of getting around.

import (
	"context"
	"strconv"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
	"github.com/monstercameron/GoWebFrameWidgets/widgets"
)

// ---- menus -------------------------------------------------------------------

func menuEntries(l *lab, extras bool) []widgets.MenuEntry {
	log := func(name string) func() { return func() { l.logf("Items.OnSelect " + strconv.Quote(name)) } }
	var out []widgets.MenuEntry
	if extras {
		out = append(out, widgets.MenuEntry{Heading: true, Label: kit.Lit("Reading")})
	}
	out = append(out,
		widgets.MenuEntry{ID: "zero", Label: kit.Lit("Zero the dial"), Icon: "\u25ce", Shortcut: "Z", OnSelect: log("zero")},
		widgets.MenuEntry{ID: "record", Label: kit.Lit("Record"), Icon: "\u25cf", Shortcut: "R", OnSelect: log("record")})
	if l.has("checkable") && l.b("checkable") {
		on := rx.New(true)
		out = append(out, widgets.MenuEntry{ID: "hold", Label: kit.Lit("Hold peak"), Checked: on.Get, OnSelect: func() { on.Set(!on.Peek()) }})
	}
	if l.has("radio") && l.b("radio") {
		unit := rx.New("metric")
		for _, u := range []string{"metric", "imperial"} {
			out = append(out, widgets.MenuEntry{ID: u, Label: kit.Lit(strings.ToUpper(u[:1]) + u[1:]), Radio: true,
				Checked: func(t *rx.Track) bool { return unit.Get(t) == u }, OnSelect: func() { unit.Set(u) }})
		}
	}
	if extras {
		unit := rx.New("metric")
		out = append(out, widgets.MenuEntry{ID: "units", Label: kit.Lit("Units"), Icon: "↔", Children: []widgets.MenuEntry{
			{ID: "metric", Label: kit.Lit("Metric"), Radio: true, Checked: func(t *rx.Track) bool { return unit.Get(t) == "metric" }, OnSelect: func() { unit.Set("metric") }},
			{ID: "imperial", Label: kit.Lit("Imperial"), Radio: true, Checked: func(t *rx.Track) bool { return unit.Get(t) == "imperial" }, OnSelect: func() { unit.Set("imperial") }},
		}})
		out = append(out, widgets.MenuEntry{Separator: true})
	}
	out = append(out, widgets.MenuEntry{ID: "delete", Label: kit.Lit("Delete log"), Icon: "\u00d7", Tone: widgets.ToneDanger, OnSelect: log("delete")})
	return out
}

func menuEntriesCode(g *source, extras, checkable, radio bool) string {
	var rows []string
	if extras {
		rows = append(rows, `{Heading: true, Label: kit.Lit("Reading")}`)
	}
	rows = append(rows, `{ID: "zero", Label: kit.Lit("Zero the dial"), Icon: "◎", Shortcut: "Z", OnSelect: zero}`, `{ID: "record", Label: kit.Lit("Record"), Icon: "●", Shortcut: "R", OnSelect: record}`)
	if checkable {
		rows = append(rows, `{ID: "hold", Label: kit.Lit("Hold peak"), Checked: hold.Get, OnSelect: toggleHold}`)
	}
	if radio {
		rows = append(rows, `{ID: "metric", Label: kit.Lit("Metric"), Radio: true, Checked: func(t *rx.Track) bool { return unit.Get(t) == "metric" }, OnSelect: setMetric}`,
			`{ID: "imperial", Label: kit.Lit("Imperial"), Radio: true, Checked: func(t *rx.Track) bool { return unit.Get(t) == "imperial" }, OnSelect: setImperial}`)
	}
	if extras {
		rows = append(rows, `{ID: "units", Label: kit.Lit("Units"), Children: []widgets.MenuEntry{
			{ID: "metric", Label: kit.Lit("Metric"), Radio: true, Checked: func(t *rx.Track) bool { return unit.Get(t) == "metric" }, OnSelect: setMetric},
			{ID: "imperial", Label: kit.Lit("Imperial"), Radio: true, Checked: func(t *rx.Track) bool { return unit.Get(t) == "imperial" }, OnSelect: setImperial},
		}}`, `{Separator: true}`)
	}
	rows = append(rows, `{ID: "delete", Label: kit.Lit("Delete log"), Tone: widgets.ToneDanger, OnSelect: remove}`)
	return "[]widgets.MenuEntry{\n\t\t" + strings.Join(rows, ",\n\t\t") + ",\n\t}"
}

func menuPlacementCode(value string) string {
	if code := placementCode[value]; code != "" {
		return code
	}
	return "a11y.BottomStart"
}

func menuLab() *lab {
	params := []*param{
		content("label", "Label", "Actions"),
		content("triggerID", "TriggerID", "sample-actions"),
		variantParam("secondary"),
		placementParam("bottom-start"),
		toggle("iconOnly", "IconOnly", false),
		toggle("noCaret", "NoCaret", false),
		toggle("matchWidth", "MatchWidth", false),
		choose("submenuGap", "SubmenuGap", "md", "sm", "md", "lg"),
		toggle("extras", "Headings and separators", true),
		toggle("checkable", "Checkable item", true),
		toggle("radio", "Exclusive choice", false),
		flagParam("noLoop", "NoLoop", false, true).in("behaviour"),
	}
	return widgetLab("navigation", "menu", "Menu", events(params, "OnSelect", "OnOpenChange"),
		func(ctx context.Context, l *lab) h.Node {
			o := widgets.MenuOpts{Common: demo(l), Label: l.text("label"), Icon: "\u2261", IconOnly: l.b("iconOnly"), Variant: variants[l.s("variant")],
				NoCaret: l.b("noCaret"), TriggerID: l.s("triggerID"), Items: menuEntries(l, l.b("extras")), Placement: placements[l.s("placement")], MatchWidth: l.b("matchWidth"), NoLoop: l.b("noLoop"), SubmenuGap: widgets.MenuSubmenuGap(l.s("submenuGap"))}
			if l.b("onSelect") {
				o.OnSelect = l.logValue("OnSelect")
			}
			if l.b("onOpenChange") {
				o.OnOpenChange = l.logBool("OnOpenChange")
			}
			return widgets.Menu(ctx, o)
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.str("label", "Label")
			g.plain("triggerID", "TriggerID")
			g.add("Icon", `"≡"`)
			g.from("variant", "Variant", variantCode)
			g.from("placement", "Placement", placementCode)
			g.yes("iconOnly", "IconOnly")
			g.yes("noCaret", "NoCaret")
			g.yes("matchWidth", "MatchWidth")
			gap := g.val("submenuGap")
			if gap == "" {
				gap = "md"
			}
			g.add("SubmenuGap", "widgets.MenuSubmenuGap"+strings.ToUpper(gap[:1])+gap[1:])
			g.yes("noLoop", "NoLoop")
			g.add("Items", menuEntriesCode(g, g.has("extras"), g.has("checkable"), g.has("radio")))
			g.on("OnSelect", "func(id string) { /* the chosen command */ }")
			g.on("OnOpenChange", "func(open bool) { /* shown or hidden */ }")
			return g.call("Menu", "MenuOpts")
		})
}

func contextMenuLab() *lab {
	params := []*param{
		content("label", "Label", "Gauge actions"),
		content("triggerID", "TriggerID", ""),
		content("target", "Target", "Right click here, or focus and press Shift+F10"),
		choose("targetStyle", "TargetStyle", "outlined", "plain", "outlined", "inset"),
		placementParam("bottom-start"),
		choose("offset", "Offset", "2xs", "2xs", "xs", "sm"),
		toggle("extras", "Headings and separators", true),
		toggle("checkable", "Checkable item", false),
		toggle("radio", "Exclusive choice", false),
	}
	return widgetLab("navigation", "contextmenu", "ContextMenu", events(params, "OnSelect", "OnOpenChange"),
		func(ctx context.Context, l *lab) h.Node {
			style := map[string]widgets.ContextTargetStyle{"outlined": widgets.ContextTargetOutlined, "inset": widgets.ContextTargetInset}[l.s("targetStyle")]
			o := widgets.ContextMenuOpts{Common: demo(l), Label: l.text("label"), TriggerID: l.s("triggerID"), Items: menuEntries(l, l.b("extras")), TargetStyle: style,
				Placement: placements[l.s("placement")], Offset: "--fw-space-" + l.s("offset"), Target: func(ctx context.Context) h.Node { return h.Div(l.text("target").Node(ctx)) }}
			if l.b("onSelect") {
				o.OnSelect = l.logValue("OnSelect")
			}
			if l.b("onOpenChange") {
				o.OnOpenChange = l.logBool("OnOpenChange")
			}
			return wide(widgets.ContextMenu(ctx, o))
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.str("label", "Label")
			g.add("Target", "func(ctx context.Context) h.Node { return h.Div(h.T("+strconv.Quote(g.val("target"))+")) }")
			g.plain("triggerID", "TriggerID")
			if style := g.val("targetStyle"); style != "plain" {
				g.add("TargetStyle", "widgets.ContextTarget"+strings.ToUpper(style[:1])+style[1:])
			}
			g.add("Placement", menuPlacementCode(g.val("placement")))
			offset := g.val("offset")
			if offset == "" {
				offset = "2xs"
			}
			g.add("Offset", strconv.Quote("--fw-space-"+offset))
			g.add("Items", menuEntriesCode(g, g.has("extras"), g.has("checkable"), g.has("radio")))
			g.on("OnSelect", "func(id string) { /* the chosen command */ }")
			g.on("OnOpenChange", "func(open bool) { /* shown or hidden */ }")
			return g.call("ContextMenu", "ContextMenuOpts")
		})
}

func menubarLab() *lab {
	params := []*param{
		content("label", "Label", "Gauge menu"),
		content("first", "Menus[0].Label", "File"),
		content("second", "Menus[1].Label", "Reading"),
		content("third", "Menus[2].Label", "View"),
		flagParam("lockMiddle", "Disable middle menu", false, false).in("behaviour"),
		placementParam("bottom-start"),
		toggle("matchWidth", "MatchWidth", false),
		toggle("checkable", "Checkable item", true),
	}
	return widgetLab("navigation", "menubar", "Menubar", events(params, "OnSelect", "OnOpenChange"),
		func(ctx context.Context, l *lab) h.Node {
			full := rx.New(false)
			o := widgets.MenubarOpts{Common: demo(l), Label: l.text("label"), Menus: []widgets.BarMenu{
				{ID: "file", TriggerID: "file-trigger", Label: l.text("first"), Items: []widgets.MenuEntry{{ID: "new", Label: kit.Lit("New log"), Icon: "+", Shortcut: "Ctrl+N"}, {ID: "export", Label: kit.Lit("Export"), Icon: "⇧", Shortcut: "Ctrl+E"}}},
				{ID: "reading", TriggerID: "reading-trigger", Label: l.text("second"), Disabled: l.bFn("lockMiddle"), Items: menuEntries(l, true)},
				{ID: "view", TriggerID: "view-trigger", Label: l.text("third"), Placement: placements[l.s("placement")], MatchWidth: l.b("matchWidth"), Items: []widgets.MenuEntry{{ID: "full", Label: kit.Lit("Full scale"), Checked: full.Get, OnSelect: func() { full.Set(!full.Peek()) }}}},
			}}
			if l.b("onSelect") {
				o.OnSelect = func(menu, item string) { l.logf("OnSelect(" + strconv.Quote(menu) + ", " + strconv.Quote(item) + ")") }
			}
			if l.b("onOpenChange") {
				o.OnOpenChange = func(menu string, open bool) {
					l.logf("OnOpenChange(" + strconv.Quote(menu) + ", " + strconv.FormatBool(open) + ")")
				}
			}
			return wide(widgets.Menubar(ctx, o))
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.str("label", "Label")
			g.add("Menus", "[]widgets.BarMenu{\n\t\t{ID: \"file\", TriggerID: \"file-trigger\", Label: "+quote(g.val("first"))+", Items: []widgets.MenuEntry{{ID: \"new\", Label: kit.Lit(\"New log\"), Icon: \"+\", Shortcut: \"Ctrl+N\", OnSelect: create}, {ID: \"export\", Label: kit.Lit(\"Export\"), Icon: \"⇧\", Shortcut: \"Ctrl+E\", OnSelect: export}}},\n\t\t{ID: \"reading\", TriggerID: \"reading-trigger\", Label: "+quote(g.val("second"))+", Disabled: middleLocked.Get, Items: "+
				strings.ReplaceAll(menuEntriesCode(g, true, g.has("checkable"), false), "\n", "\n\t")+"},\n\t\t{ID: \"view\", TriggerID: \"view-trigger\", Label: "+quote(g.val("third"))+", Placement: "+menuPlacementCode(g.val("placement"))+", MatchWidth: "+strconv.FormatBool(g.has("matchWidth"))+", Items: []widgets.MenuEntry{{ID: \"full\", Label: kit.Lit(\"Full scale\"), Checked: full.Get, OnSelect: toggleFull}}},\n\t}")
			g.on("OnSelect", "func(menu, item string) { /* what was chosen */ }")
			g.on("OnOpenChange", "func(menu string, open bool) { /* a menu opened or closed */ }")
			return "middleLocked := rx.New(" + strconv.FormatBool(g.has("lockMiddle")) + ")\n" + g.call("Menubar", "MenubarOpts")
		})
}

func toolbarLab() *lab {
	params := []*param{
		content("label", "Label", "Gauge tools"),
		variantParam("ghost"),
		toggle("vertical", "Vertical", false),
		toggle("iconOnly", "IconOnly", false),
		toggle("toggles", "Toggle buttons", true),
		choose("groupGap", "GroupGap", "default", "default", "none", "xs", "sm", "lg", "xl"),
		flagParam("noLoop", "NoLoop", false, true).in("behaviour"),
	}
	params[1].opts = params[1].opts[1:]
	params[5].opts[0].Label = kit.Lit("default")
	return widgetLab("navigation", "toolbar", "Toolbar", events(params, "OnAction"),
		func(ctx context.Context, l *lab) h.Node {
			items := []widgets.ToolItem{{ID: "zero", Label: kit.Lit("Zero"), Icon: "\u25ce"}, {ID: "record", Label: kit.Lit("Record"), Icon: "\u25cf"}}
			if l.b("toggles") {
				items = append(items, widgets.ToolItem{Separator: true},
					widgets.ToolItem{ID: "hold", Label: kit.Lit("Hold"), Icon: "\u25ae", Pressed: rx.New(false)},
					widgets.ToolItem{ID: "peak", Label: kit.Lit("Peak"), Icon: "\u25b2", Pressed: rx.New(true)})
			}
			groupGap := map[string]widgets.Gap{"none": widgets.GapNone, "xs": widgets.GapXS, "sm": widgets.GapSM, "lg": widgets.GapLG, "xl": widgets.GapXL}[l.s("groupGap")]
			o := widgets.ToolbarOpts{Common: demo(l), Label: l.text("label"), Items: items, Variant: variants[l.s("variant")],
				Vertical: l.b("vertical"), IconOnly: l.b("iconOnly"), NoLoop: l.b("noLoop"), GroupGap: groupGap}
			if l.b("onAction") {
				o.OnAction = l.logValue("OnAction")
			}
			alignment := rx.New("center")
			alignItems := []widgets.ToolItem{
				{ID: "left", Label: kit.Lit("Align left"), Icon: "≡", Choice: alignment},
				{ID: "center", Label: kit.Lit("Align center"), Icon: "☰", Choice: alignment},
				{ID: "right", Label: kit.Lit("Align right"), Icon: "≡", Choice: alignment},
			}
			align := widgets.Toolbar(ctx, widgets.ToolbarOpts{Common: kit.Common{ID: "toolbar-alignment"}, Label: kit.Lit("Alignment"), Items: alignItems,
				Vertical: l.b("vertical"), IconOnly: l.b("iconOnly"), NoLoop: l.b("noLoop"), GroupGap: groupGap})
			return h.Div(ds.ColTight, widgets.Toolbar(ctx, o), align)
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.str("label", "Label")
			rows := []string{`{ID: "zero", Label: kit.Lit("Zero"), Icon: "◎", OnClick: zero}`, `{ID: "record", Label: kit.Lit("Record"), Icon: "●"}`}
			if g.has("toggles") {
				rows = append(rows, `{Separator: true}`, `{ID: "hold", Label: kit.Lit("Hold"), Icon: "▮", Pressed: hold /* *rx.Signal[bool] */}`, `{ID: "peak", Label: kit.Lit("Peak"), Icon: "▲", Pressed: rx.New(true)}`)
			}
			g.add("Items", "[]widgets.ToolItem{\n\t\t"+strings.Join(rows, ",\n\t\t")+",\n\t}")
			if gap := map[string]string{"none": "GapNone", "xs": "GapXS", "sm": "GapSM", "lg": "GapLG", "xl": "GapXL"}[g.val("groupGap")]; gap != "" {
				g.add("GroupGap", "widgets."+gap)
			}
			g.from("variant", "Variant", map[string]string{"secondary": "kit.Secondary", "danger": "kit.Danger"})
			g.yes("vertical", "Vertical")
			g.yes("iconOnly", "IconOnly")
			g.yes("noLoop", "NoLoop")
			g.on("OnAction", "func(id string) { /* the button pressed */ }")
			first := g.call("Toolbar", "ToolbarOpts")
			alignItems := `[]widgets.ToolItem{{ID: "left", Label: kit.Lit("Align left"), Choice: alignment}, {ID: "center", Label: kit.Lit("Align center"), Choice: alignment}, {ID: "right", Label: kit.Lit("Align right"), Choice: alignment}}`
			return first + "\n\n// A separate exclusive group shares one selected ID.\nalignment := rx.New(\"center\")\nwidgets.Toolbar(ctx, widgets.ToolbarOpts{Label: kit.Lit(\"Alignment\"), Items: " + alignItems + "})"
		})
}

// ---- tabs, breadcrumbs, pagination, stepper, tree ----------------------------

func tabsLab() *lab {
	params := []*param{
		content("label", "Label", "Gauge views"),
		content("first", "Tabs[0].Label", "Readings"),
		content("second", "Tabs[1].Label", "Limits"),
		content("third", "Tabs[2].Label", "Notes"),
		content("badge", "Tabs[0].Badge", "12"),
		choose("variant", "Variant", "line", "line", "pill", "boxed"),
		choose("overflow", "Overflow", "scroll", "scroll", "wrap"),
		choose("panelInset", "PanelInset", "none", "none", "sm", "md", "lg"),
		toggle("vertical", "Vertical", false),
		toggle("block", "Block", false),
		flagParam("lastDisabled", "Tabs[2].Disabled", false, true).in("states"),
		flagParam("manual", "Manual", false, true).in("behaviour"),
		flagParam("noLoop", "NoLoop", false, true).in("behaviour"),
		flagParam("keepMounted", "KeepMounted", false, true).in("behaviour"),
		flagParam("slide", "Slide", false, true).in("behaviour"),
	}
	return widgetLab("navigation", "tabs", "Tabs", events(params, "OnChange"),
		func(ctx context.Context, l *lab) h.Node {
			note := rx.New("")
			inset := map[string]widgets.TabPanelInset{"none": widgets.TabPanelInsetNone, "sm": widgets.TabPanelInsetSm, "md": widgets.TabPanelInsetMd, "lg": widgets.TabPanelInsetLg}[l.s("panelInset")]
			overflow := map[string]widgets.TabOverflow{"scroll": widgets.TabOverflowScroll, "wrap": widgets.TabOverflowWrap}[l.s("overflow")]
			o := widgets.TabsOpts{Common: demo(l), Label: l.text("label"), Vertical: l.b("vertical"), Block: l.b("block"), Manual: l.b("manual"),
				NoLoop: l.b("noLoop"), KeepMounted: l.b("keepMounted"), Slide: l.b("slide"), Overflow: overflow, PanelInset: inset, Tabs: []widgets.Tab{
					{ID: "readings", Label: l.text("first"), Icon: "◉", Body: para(kit.Lit("Twelve readings since the last zero."))},
					{ID: "limits", Label: l.text("second"), Icon: "⌁", Body: para(kit.Lit("Warn above 18 mm, stop above 22 mm."))},
					{ID: "calibration", Label: kit.Lit("Calibration and verification"), Icon: "⊙", Body: para(kit.Lit("Calibration remains traceable to the master gauge."))},
					{ID: "history", Label: kit.Lit("Recent measurement history"), Icon: "◷", Body: para(kit.Lit("The most recent measurements are retained here."))},
					{ID: "notes", Label: l.text("third"), Disabled: l.b("lastDisabled"), Body: func(ctx context.Context) h.Node {
						return kit.TextField(ctx, kit.TextFieldOpts{Common: kit.Common{ID: "demo-tabs-note"}, Label: kit.Lit("Note"), Value: note})
					}},
				}}
			if b := l.s("badge"); b != "" {
				o.Tabs[0].Badge = kit.Lit(b)
			}
			if v := l.s("variant"); v != "line" {
				o.Variant = widgets.TabVariant(v)
			}
			if l.b("onChange") {
				o.OnChange = l.logValue("OnChange")
			}
			return wide(widgets.Tabs(ctx, o))
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.str("label", "Label")
			badge := ""
			if b := g.val("badge"); b != "" {
				badge = ", Badge: " + quote(b)
			}
			last := ""
			if g.has("lastDisabled") {
				last = ", Disabled: true"
			}
			g.add("Tabs", "[]widgets.Tab{\n\t\t{ID: \"readings\", Label: "+quote(g.val("first"))+badge+", Icon: \"◉\", Body: readings},\n\t\t{ID: \"limits\", Label: "+quote(g.val("second"))+", Icon: \"⌁\", Body: limits},\n\t\t{ID: \"calibration\", Label: kit.Lit(\"Calibration and verification\"), Icon: \"⊙\", Body: calibration},\n\t\t{ID: \"history\", Label: kit.Lit(\"Recent measurement history\"), Icon: \"◷\", Body: history},\n\t\t{ID: \"notes\", Label: "+quote(g.val("third"))+last+", Body: notes},\n\t}")
			g.from("variant", "Variant", map[string]string{"pill": "widgets.TabPill", "boxed": "widgets.TabBoxed"})
			g.from("overflow", "Overflow", map[string]string{"wrap": "widgets.TabOverflowWrap"})
			g.from("panelInset", "PanelInset", map[string]string{"sm": "widgets.TabPanelInsetSm", "md": "widgets.TabPanelInsetMd", "lg": "widgets.TabPanelInsetLg"})
			g.yes("vertical", "Vertical")
			g.yes("block", "Block")
			g.yes("manual", "Manual")
			g.yes("noLoop", "NoLoop")
			g.yes("keepMounted", "KeepMounted")
			g.yes("slide", "Slide")
			g.on("OnChange", "func(id string) { /* the tab now open */ }")
			return g.call("Tabs", "TabsOpts")
		})
}

func breadcrumbsLab() *lab {
	params := []*param{
		content("label", "Label", "Breadcrumb"),
		content("last", "Items[3].Label", "Reading 12"),
		choose("separator", "Separator", "/", "/", "›", "·"),
		choose("maxItems", "MaxItems", "0", "0", "2", "3"),
		choose("collapse", "Collapse", "inline", "inline", "menu"),
		choose("gap", "Gap", "default", "default", "sm", "md", "lg"),
	}
	return widgetLab("navigation", "breadcrumbs", "Breadcrumbs", events(params, "OnNavigate"),
		func(ctx context.Context, l *lab) h.Node {
			stay := func() {}
			collapse := map[string]widgets.CrumbCollapse{"inline": widgets.CrumbCollapseInline, "menu": widgets.CrumbCollapseMenu}[l.s("collapse")]
			gap := map[string]widgets.CrumbGap{"default": widgets.CrumbGapDefault, "sm": widgets.CrumbGapSm, "md": widgets.CrumbGapMd, "lg": widgets.CrumbGapLg}[l.s("gap")]
			o := widgets.BreadcrumbsOpts{Common: demo(l), Label: l.text("label"), MaxItems: l.num("maxItems"), Collapse: collapse, Gap: gap, Items: []widgets.Crumb{
				{Label: kit.Lit("Gauges"), OnClick: stay}, {Label: kit.Lit("Bench 2"), OnClick: stay}, {Label: kit.Lit("Dial 0.01"), OnClick: stay}, {Label: l.text("last")},
			}}
			if s := l.s("separator"); s != "/" {
				o.Separator = s
			}
			if l.b("onNavigate") {
				o.OnNavigate = func(i int) { l.logf("OnNavigate(" + strconv.Itoa(i) + ")") }
			}
			return wide(widgets.Breadcrumbs(ctx, o))
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.str("label", "Label")
			g.add("Items", "[]widgets.Crumb{\n\t\t{Label: kit.Lit(\"Gauges\"), Href: \"/gauges\"},\n\t\t{Label: kit.Lit(\"Bench 2\"), Href: \"/gauges/2\"},\n\t\t{Label: kit.Lit(\"Dial 0.01\"), Href: \"/gauges/2/dial-001\"},\n\t\t{Label: "+quote(g.val("last"))+"},\n\t}")
			if s := g.val("separator"); s != "/" {
				g.add("Separator", strconv.Quote(s))
			}
			g.number("maxItems", "MaxItems", "0")
			g.from("collapse", "Collapse", map[string]string{"menu": "widgets.CrumbCollapseMenu"})
			g.from("gap", "Gap", map[string]string{"sm": "widgets.CrumbGapSm", "md": "widgets.CrumbGapMd", "lg": "widgets.CrumbGapLg"})
			g.on("OnNavigate", "func(index int) { /* the crumb followed */ }")
			return g.call("Breadcrumbs", "BreadcrumbsOpts")
		})
}

func paginationLab() *lab {
	params := []*param{
		content("label", "Label", "Pagination"),
		choose("pages", "Pages", "9", "1", "5", "9", "50"),
		choose("siblings", "Siblings", "1", "1", "2", "3"),
		choose("boundaries", "Boundaries", "1", "1", "2"),
		toggle("firstLast", "FirstLast", false),
		toggle("noPrevNext", "NoPrevNext", false),
		toggle("compact", "Compact", false),
		toggle("syncBounds", "SyncBounds", false),
		toggle("jump", "Jump", false),
	}
	return widgetLab("navigation", "pagination", "Pagination", events(params, "OnChange"),
		func(ctx context.Context, l *lab) h.Node {
			o := widgets.PaginationOpts{Common: demo(l), Label: l.text("label"), Page: rx.New(1), Pages: l.num("pages"), PagesFn: func(*rx.Track) int { return l.num("pages") }, Siblings: l.num("siblings"),
				Boundaries: l.num("boundaries"), FirstLast: l.b("firstLast"), NoPrevNext: l.b("noPrevNext"), Compact: l.b("compact"), SyncBounds: l.b("syncBounds"), Jump: l.b("jump"), JumpLabel: kit.Lit("Go to page")}
			if l.b("onChange") {
				o.OnChange = func(p int) { l.logf("OnChange(" + strconv.Itoa(p) + ")") }
			}
			return wide(widgets.Pagination(ctx, o))
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.str("label", "Label")
			g.add("Page", "page // *rx.Signal[int], starting at 1")
			g.add("PagesFn", "pagesTotal // rx.Getter[int], changes with the result count")
			g.number("siblings", "Siblings", "1")
			g.number("boundaries", "Boundaries", "1")
			g.yes("firstLast", "FirstLast")
			g.yes("noPrevNext", "NoPrevNext")
			g.yes("compact", "Compact")
			g.yes("syncBounds", "SyncBounds")
			g.yes("jump", "Jump")
			if g.has("jump") {
				g.add("JumpLabel", "kit.Lit(\"Go to page\")")
			}
			g.on("OnChange", "func(page int) { /* load that page */ }")
			return g.call("Pagination", "PaginationOpts")
		})
}

func stepperLab() *lab {
	params := []*param{
		content("label", "Label", "Calibration steps"),
		content("first", "Steps[0].Title", "Zero"),
		content("second", "Steps[1].Title", "Measure"),
		content("third", "Steps[2].Title", "Sign off"),
		content("finishLabel", "FinishLabel", ""),
		content("backLabel", "BackLabel", ""),
		content("nextLabel", "NextLabel", ""),
		content("skipLabel", "SkipLabel", ""),
		toggle("allowSkip", "AllowSkip", true),
		toggle("advanceDisabled", "AdvanceDisabled", false),
		choose("actionLayout", "Action layout", "grouped", "grouped", "split"),
		toggle("vertical", "Vertical", false),
		choiceParam("compact", "Compact", "never", true, "never", "narrow", "always").in("appearance"),
		flagParam("nonLinear", "NonLinear", false, true).in("behaviour"),
		flagParam("noActions", "NoActions", false, true).in("behaviour"),
		flagParam("require", "Steps[1].Valid", true, true).in("behaviour"),
		flagParam("done", "Steps[0].Done", false, true).in("behaviour"),
		flagParam("firstDone", "Steps[0].Done reports", true, false).in("behaviour"),
	}
	return widgetLab("navigation", "stepper", "Stepper", events(params, "OnChange", "OnInvalid", "OnSkip", "OnFinish"),
		func(ctx context.Context, l *lab) h.Node {
			done := rx.New(false)
			o := widgets.StepperOpts{Common: demo(l), Label: l.text("label"), Value: rx.New(0), Vertical: l.b("vertical"), NonLinear: l.b("nonLinear"),
				NoActions: l.b("noActions"), AllowSkip: l.b("allowSkip"), Steps: []widgets.Step{
					{Title: l.text("first"), Body: para(kit.Lit("Seat the plunger on the reference block and zero the dial."))},
					{Title: l.text("second"), Text: kit.Lit("Three readings"), Optional: true, Body: func(ctx context.Context) h.Node {
						return kit.Checkbox(ctx, kit.CheckboxOpts{Common: kit.Common{ID: "demo-stepper-done"}, Label: kit.Lit("The readings are taken"), Checked: done})
					}},
					{Title: l.text("third"), Optional: true, Body: para(kit.Lit("Sign the log to close the calibration."))},
				}}
			if l.s("actionLayout") == "split" {
				o.ActionLayout = widgets.StepActionsSplit
			}
			for key, target := range map[string]*kit.Text{"backLabel": &o.BackLabel, "nextLabel": &o.NextLabel, "finishLabel": &o.FinishLabel, "skipLabel": &o.SkipLabel} {
				if value := l.s(key); value != "" {
					*target = kit.Lit(value)
				}
			}
			switch l.s("compact") {
			case "narrow":
				o.Compact = widgets.StepperCompactNarrow
			case "always":
				o.Compact = widgets.StepperCompactAlways
			}
			if l.b("done") {
				o.Steps[0].Done = l.bFn("firstDone")
			}
			if l.b("advanceDisabled") {
				o.AdvanceDisabled = rx.Const(true)
			}
			if l.b("require") {
				o.Steps[1].Valid = done.Peek
			}
			if l.b("onChange") {
				o.OnChange = func(i int) { l.logf("OnChange(" + strconv.Itoa(i) + ")") }
			}
			if l.b("onInvalid") {
				o.OnInvalid = func(i int) { l.logf("OnInvalid(" + strconv.Itoa(i) + ")") }
			}
			if l.b("onSkip") {
				o.OnSkip = func(i int) { l.logf("OnSkip(" + strconv.Itoa(i) + ")") }
			}
			if l.b("onFinish") {
				o.OnFinish = func() { l.logf("OnFinish()") }
			}
			return wide(widgets.Stepper(ctx, o))
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.str("label", "Label")
			valid, done := "", ""
			if g.has("done") {
				done = ", Done: zeroSaved"
			}
			if g.has("require") {
				valid = ", Valid: taken"
			}
			g.add("Steps", "[]widgets.Step{\n\t\t{Title: "+quote(g.val("first"))+", Body: zero"+done+"},\n\t\t{Title: "+quote(g.val("second"))+", Optional: true, Body: measure"+valid+
				"},\n\t\t{Title: "+quote(g.val("third"))+", Body: sign, Optional: true},\n\t}")
			g.str("finishLabel", "FinishLabel")
			g.str("backLabel", "BackLabel")
			g.str("nextLabel", "NextLabel")
			g.yes("allowSkip", "AllowSkip")
			if g.has("advanceDisabled") {
				g.add("AdvanceDisabled", "rx.Const(true)")
			}
			g.str("skipLabel", "SkipLabel")
			if g.val("actionLayout") == "split" {
				g.add("ActionLayout", "widgets.StepActionsSplit")
			}
			g.yes("vertical", "Vertical")
			g.from("compact", "Compact", map[string]string{"narrow": "widgets.StepperCompactNarrow", "always": "widgets.StepperCompactAlways"})
			g.yes("nonLinear", "NonLinear")
			g.yes("noActions", "NoActions")
			g.on("OnChange", "func(step int) { /* the step now open */ }")
			g.on("OnInvalid", "func(step int) { /* say what is missing */ }")
			g.on("OnSkip", "func(step int) { /* record this optional step as skipped */ }")
			g.on("OnFinish", "func() { /* all done */ }")
			return g.call("Stepper", "StepperOpts")
		})
}

func treeLab() *lab {
	params := []*param{
		content("label", "Label", "Instruments"),
		content("root", "Nodes[0].Label", "Bench 1"),
		toggle("guides", "Guides", true),
		toggle("expanded", "Expanded", true),
		choose("indent", "Indent", "default", "default", "small", "medium", "large", "xl"),
		flagParam("multi", "Multi", false, true).in("behaviour"),
		toggle("href", "Nodes.Href", false),
		toggle("detail", "Nodes.Detail", false),
		toggle("trailing", "Nodes.Trailing", false),
		flagParam("lastDisabled", "Nodes[1].Disabled", false, true).in("states"),
	}
	return widgetLab("navigation", "tree", "Tree", events(params, "OnSelect", "OnToggle"),
		func(ctx context.Context, l *lab) h.Node {
			o := widgets.TreeOpts{Common: demo(l), Label: l.text("label"), Guides: l.b("guides"), Multi: l.b("multi"), Nodes: []widgets.TreeItem{
				{ID: "bench1", Label: l.text("root"), Children: []widgets.TreeItem{
					{ID: "dial", Label: kit.Lit("Dial indicator")},
					{ID: "gauges", Label: kit.Lit("Gauge blocks"), Children: []widgets.TreeItem{{ID: "g10", Label: kit.Lit("10 mm")}, {ID: "g25", Label: kit.Lit("25 mm")}}},
				}},
				{ID: "bench2", Label: kit.Lit("Bench 2"), Disabled: l.b("lastDisabled")},
			}}
			if l.b("href") {
				o.Nodes[0].Children[0].Href = "/controls"
			}
			if l.b("detail") {
				o.Nodes[0].Detail = kit.Lit("Checked in March")
				o.Nodes[0].Children[0].Detail = kit.Lit("0.01 mm")
			}
			if l.b("trailing") {
				o.Nodes[0].Trailing = func(context.Context) h.Node { return h.T("4 items") }
			}
			if l.b("expanded") {
				o.Expanded = []string{"bench1"}
			}
			o.ExpandedIDs = rx.NewEqual([]string{"bench1"}, func(a, b []string) bool { return strings.Join(a, "\x00") == strings.Join(b, "\x00") })
			if !l.b("expanded") {
				o.ExpandedIDs.Set([]string{})
			}
			o.SelectedIDs = rx.NewEqual([]string{}, func(a, b []string) bool { return strings.Join(a, "\x00") == strings.Join(b, "\x00") })
			switch l.s("indent") {
			case "small":
				o.Indent = widgets.TreeIndentSmall
			case "medium":
				o.Indent = widgets.TreeIndentMedium
			case "large":
				o.Indent = widgets.TreeIndentLarge
			case "xl":
				o.Indent = widgets.TreeIndentXL
			}
			flag := func(name string) func(string, bool) {
				return func(id string, on bool) { l.logf(name + "(" + strconv.Quote(id) + ", " + strconv.FormatBool(on) + ")") }
			}
			if l.b("onSelect") {
				o.OnSelect = func(ids []string) { l.logf("OnSelect(" + strconv.Quote(strings.Join(ids, ",")) + ")") }
			}
			if l.b("onToggle") {
				o.OnToggle = flag("OnToggle")
			}
			restore := kit.Button(ctx, kit.ButtonOpts{Label: kit.Lit("Restore gauge path and selection"), Variant: kit.Secondary, OnClick: func() {
				o.ExpandedIDs.Set([]string{"bench1", "gauges"})
				o.SelectedIDs.Set([]string{"g10", "g25"})
			}})
			return h.Div(restore, widgets.Tree(ctx, o))
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.str("label", "Label")
			last := ""
			if g.has("lastDisabled") {
				last = ", Disabled: true"
			}
			first, dial := "", ""
			if g.has("href") {
				dial += ", Href: \"/controls\""
			}
			if g.has("detail") {
				first += ", Detail: kit.Lit(\"Checked in March\")"
				dial += ", Detail: kit.Lit(\"0.01 mm\")"
			}
			if g.has("trailing") {
				first += ", Trailing: func(context.Context) h.Node { return h.T(\"4 items\") }"
			}
			g.add("Nodes", "[]widgets.TreeItem{\n\t\t{ID: \"bench1\", Label: "+quote(g.val("root"))+first+", Children: []widgets.TreeItem{\n\t\t\t{ID: \"dial\", Label: kit.Lit(\"Dial indicator\")"+dial+"},\n\t\t\t{ID: \"gauges\", Label: kit.Lit(\"Gauge blocks\"), Children: []widgets.TreeItem{{ID: \"g10\", Label: kit.Lit(\"10 mm\")}, {ID: \"g25\", Label: kit.Lit(\"25 mm\")}}},\n\t\t}},\n\t\t{ID: \"bench2\", Label: kit.Lit(\"Bench 2\")"+last+"},\n\t}")
			if g.has("expanded") {
				g.add("Expanded", `[]string{"bench1"}`)
			}
			g.yes("guides", "Guides")
			if g.val("indent") != "" {
				indents := map[string]string{"small": "widgets.TreeIndentSmall", "medium": "widgets.TreeIndentMedium", "large": "widgets.TreeIndentLarge", "xl": "widgets.TreeIndentXL"}
				if value := indents[g.val("indent")]; value != "" {
					g.add("Indent", value)
				}
			}
			g.add("ExpandedIDs", "expandedIDs // *rx.Signal[[]string]")
			g.add("SelectedIDs", "selectedIDs // *rx.Signal[[]string]")
			g.lines = append(g.lines, "// Restore a saved path and selection with expandedIDs.Set and selectedIDs.Set.")
			g.yes("multi", "Multi")
			g.on("OnSelect", "func(ids []string) { /* the selected nodes */ }")
			g.on("OnToggle", "func(id string, expanded bool) { /* a branch opened or closed */ }")
			return g.call("Tree", "TreeOpts")
		})
}

func skipLinkLab() *lab {
	params := []*param{
		content("target", "Target", "main"),
		content("label", "Label", "Skip to content"),
	}
	return widgetLab("navigation", "skiplink", "SkipLink", events(params),
		func(ctx context.Context, l *lab) h.Node {
			return widgets.SkipLink(ctx, widgets.SkipLinkOpts{Common: demo(l), Target: l.s("target"), Label: l.text("label")})
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			if target := l.s("target"); target != "main" {
				g.add("Target", strconv.Quote(target))
			}
			if label := l.s("label"); label != "Skip to content" {
				g.add("Label", "kit.Lit("+strconv.Quote(label)+")")
			}
			return g.call("SkipLink", "SkipLinkOpts")
		})
}
