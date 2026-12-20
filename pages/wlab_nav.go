package pages

// Labs for menus and the other ways of getting around.

import (
	"context"
	"github.com/monstercameron/GoWebFrameWerks/css"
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
	rows = append(rows, `{ID: "zero", Label: kit.Lit("Zero the dial"), Shortcut: "Z", OnSelect: zero}`, `{ID: "record", Label: kit.Lit("Record"), OnSelect: record}`)
	if checkable {
		rows = append(rows, `{ID: "hold", Label: kit.Lit("Hold peak"), Checked: hold.Get, OnSelect: toggleHold}`)
	}
	if radio {
		rows = append(rows, `{ID: "metric", Label: kit.Lit("Metric"), Radio: true, Checked: unit.Is("metric"), OnSelect: setUnit}`,
			`{ID: "imperial", Label: kit.Lit("Imperial"), Radio: true, Checked: unit.Is("imperial"), OnSelect: setUnit}`)
	}
	if extras {
		rows = append(rows, `{Separator: true}`)
	}
	rows = append(rows, `{ID: "delete", Label: kit.Lit("Delete log"), Tone: widgets.ToneDanger, OnSelect: remove}`)
	return "[]widgets.MenuEntry{\n\t\t" + strings.Join(rows, ",\n\t\t") + ",\n\t}"
}

func menuLab() *lab {
	params := []*param{
		content("label", "Label", "Actions"),
		variantParam("secondary"),
		placementParam("bottom-start"),
		toggle("iconOnly", "IconOnly", false),
		toggle("noCaret", "NoCaret", false),
		toggle("matchWidth", "MatchWidth", false),
		toggle("extras", "Headings and separators", true),
		toggle("checkable", "Checkable item", true),
		toggle("radio", "Exclusive choice", false),
		flagParam("noLoop", "NoLoop", false, true).in("behaviour"),
	}
	return widgetLab("navigation", "menu", "Menu", events(params, "OnSelect", "OnOpenChange"),
		func(ctx context.Context, l *lab) h.Node {
			o := widgets.MenuOpts{Common: demo(l), Label: l.text("label"), Icon: "\u2261", IconOnly: l.b("iconOnly"), Variant: variants[l.s("variant")],
				NoCaret: l.b("noCaret"), Items: menuEntries(l, l.b("extras")), Placement: placements[l.s("placement")], MatchWidth: l.b("matchWidth"), NoLoop: l.b("noLoop")}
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
			g.add("Icon", `"≡"`)
			g.from("variant", "Variant", variantCode)
			g.from("placement", "Placement", placementCode)
			g.yes("iconOnly", "IconOnly")
			g.yes("noCaret", "NoCaret")
			g.yes("matchWidth", "MatchWidth")
			g.yes("noLoop", "NoLoop")
			g.add("Items", menuEntriesCode(g, g.has("extras"), g.has("checkable"), g.has("radio")))
			g.on("OnSelect", "func(id string) { /* the chosen command */ }")
			g.on("OnOpenChange", "func(open bool) { /* shown or hidden */ }")
			return g.call("Menu", "MenuOpts")
		})
}

var targetStyle = ds.Lazy{Build: func() css.Sheet {
	return ds.SX("padding: var(--fw-space-lg); text-align: center; color: var(--fw-muted); border: var(--fw-border-width-strong) dashed var(--fw-border-strong); border-radius: var(--fw-radius-md)")
}}

func contextMenuLab() *lab {
	params := []*param{
		content("label", "Label", "Gauge actions"),
		content("target", "Target", "Right click here, or focus and press Shift+F10"),
		toggle("extras", "Headings and separators", true),
		toggle("checkable", "Checkable item", false),
		toggle("radio", "Exclusive choice", false),
	}
	return widgetLab("navigation", "contextmenu", "ContextMenu", events(params, "OnSelect", "OnOpenChange"),
		func(ctx context.Context, l *lab) h.Node {
			o := widgets.ContextMenuOpts{Common: demo(l), Label: l.text("label"), Items: menuEntries(l, l.b("extras")),
				Target: func(ctx context.Context) h.Node { return h.Div(targetStyle.Sheet(), l.text("target").Node(ctx)) }}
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
		toggle("checkable", "Checkable item", true),
	}
	return widgetLab("navigation", "menubar", "Menubar", events(params, "OnSelect", "OnOpenChange"),
		func(ctx context.Context, l *lab) h.Node {
			full := rx.New(false)
			o := widgets.MenubarOpts{Common: demo(l), Label: l.text("label"), Menus: []widgets.BarMenu{
				{ID: "file", Label: l.text("first"), Items: []widgets.MenuEntry{{ID: "new", Label: kit.Lit("New log")}, {ID: "export", Label: kit.Lit("Export")}}},
				{ID: "reading", Label: l.text("second"), Items: menuEntries(l, true)},
				{ID: "view", Label: l.text("third"), Items: []widgets.MenuEntry{{ID: "full", Label: kit.Lit("Full scale"), Checked: full.Get, OnSelect: func() { full.Set(!full.Peek()) }}}},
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
			g.add("Menus", "[]widgets.BarMenu{\n\t\t{ID: \"file\", Label: "+quote(g.val("first"))+", Items: fileItems},\n\t\t{ID: \"reading\", Label: "+quote(g.val("second"))+", Items: "+
				strings.ReplaceAll(menuEntriesCode(g, true, g.has("checkable"), false), "\n", "\n\t")+"},\n\t\t{ID: \"view\", Label: "+quote(g.val("third"))+", Items: viewItems},\n\t}")
			g.on("OnSelect", "func(menu, item string) { /* what was chosen */ }")
			g.on("OnOpenChange", "func(menu string, open bool) { /* a menu opened or closed */ }")
			return g.call("Menubar", "MenubarOpts")
		})
}

func toolbarLab() *lab {
	params := []*param{
		content("label", "Label", "Gauge tools"),
		variantParam("ghost"),
		toggle("vertical", "Vertical", false),
		toggle("iconOnly", "IconOnly", false),
		toggle("toggles", "Toggle buttons", true),
		flagParam("noLoop", "NoLoop", false, true).in("behaviour"),
	}
	params[1].opts = params[1].opts[1:]
	return widgetLab("navigation", "toolbar", "Toolbar", events(params, "OnAction"),
		func(ctx context.Context, l *lab) h.Node {
			items := []widgets.ToolItem{{ID: "zero", Label: kit.Lit("Zero"), Icon: "\u25ce"}, {ID: "record", Label: kit.Lit("Record"), Icon: "\u25cf"}}
			if l.b("toggles") {
				items = append(items, widgets.ToolItem{Separator: true},
					widgets.ToolItem{ID: "hold", Label: kit.Lit("Hold"), Icon: "\u25ae", Pressed: rx.New(false)},
					widgets.ToolItem{ID: "peak", Label: kit.Lit("Peak"), Icon: "\u25b2", Pressed: rx.New(true)})
			}
			o := widgets.ToolbarOpts{Common: demo(l), Label: l.text("label"), Items: items, Variant: variants[l.s("variant")],
				Vertical: l.b("vertical"), IconOnly: l.b("iconOnly"), NoLoop: l.b("noLoop")}
			if l.b("onAction") {
				o.OnAction = l.logValue("OnAction")
			}
			return widgets.Toolbar(ctx, o)
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.str("label", "Label")
			rows := []string{`{ID: "zero", Label: kit.Lit("Zero"), Icon: "◎", OnClick: zero}`, `{ID: "record", Label: kit.Lit("Record"), Icon: "●"}`}
			if g.has("toggles") {
				rows = append(rows, `{Separator: true}`, `{ID: "hold", Label: kit.Lit("Hold"), Icon: "▮", Pressed: hold /* *rx.Signal[bool] */}`)
			}
			g.add("Items", "[]widgets.ToolItem{\n\t\t"+strings.Join(rows, ",\n\t\t")+",\n\t}")
			g.from("variant", "Variant", map[string]string{"secondary": "kit.Secondary", "danger": "kit.Danger"})
			g.yes("vertical", "Vertical")
			g.yes("iconOnly", "IconOnly")
			g.yes("noLoop", "NoLoop")
			g.on("OnAction", "func(id string) { /* the button pressed */ }")
			return g.call("Toolbar", "ToolbarOpts")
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
		toggle("vertical", "Vertical", false),
		toggle("block", "Block", false),
		flagParam("lastDisabled", "Tabs[2].Disabled", false, true).in("states"),
		flagParam("manual", "Manual", false, true).in("behaviour"),
		flagParam("noLoop", "NoLoop", false, true).in("behaviour"),
		flagParam("keepMounted", "KeepMounted", false, true).in("behaviour"),
	}
	return widgetLab("navigation", "tabs", "Tabs", events(params, "OnChange"),
		func(ctx context.Context, l *lab) h.Node {
			note := rx.New("")
			o := widgets.TabsOpts{Common: demo(l), Label: l.text("label"), Vertical: l.b("vertical"), Block: l.b("block"), Manual: l.b("manual"),
				NoLoop: l.b("noLoop"), KeepMounted: l.b("keepMounted"), Tabs: []widgets.Tab{
					{ID: "readings", Label: l.text("first"), Body: para(kit.Lit("Twelve readings since the last zero."))},
					{ID: "limits", Label: l.text("second"), Body: para(kit.Lit("Warn above 18 mm, stop above 22 mm."))},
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
			g.add("Tabs", "[]widgets.Tab{\n\t\t{ID: \"readings\", Label: "+quote(g.val("first"))+badge+", Body: readings},\n\t\t{ID: \"limits\", Label: "+quote(g.val("second"))+
				", Body: limits},\n\t\t{ID: \"notes\", Label: "+quote(g.val("third"))+last+", Body: notes},\n\t}")
			g.from("variant", "Variant", map[string]string{"pill": "widgets.TabPill", "boxed": "widgets.TabBoxed"})
			g.yes("vertical", "Vertical")
			g.yes("block", "Block")
			g.yes("manual", "Manual")
			g.yes("noLoop", "NoLoop")
			g.yes("keepMounted", "KeepMounted")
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
	}
	return widgetLab("navigation", "breadcrumbs", "Breadcrumbs", events(params, "OnNavigate"),
		func(ctx context.Context, l *lab) h.Node {
			stay := func() {}
			o := widgets.BreadcrumbsOpts{Common: demo(l), Label: l.text("label"), MaxItems: l.num("maxItems"), Items: []widgets.Crumb{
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
			g.add("Items", "[]widgets.Crumb{\n\t\t{Label: kit.Lit(\"Gauges\"), Href: \"/gauges\"},\n\t\t{Label: kit.Lit(\"Bench 2\"), Href: \"/gauges/2\"},\n\t\t{Label: "+quote(g.val("last"))+"},\n\t}")
			if s := g.val("separator"); s != "/" {
				g.add("Separator", strconv.Quote(s))
			}
			g.number("maxItems", "MaxItems", "0")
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
	}
	return widgetLab("navigation", "pagination", "Pagination", events(params, "OnChange"),
		func(ctx context.Context, l *lab) h.Node {
			o := widgets.PaginationOpts{Common: demo(l), Label: l.text("label"), Page: rx.New(1), Pages: l.num("pages"), Siblings: l.num("siblings"),
				Boundaries: l.num("boundaries"), FirstLast: l.b("firstLast"), NoPrevNext: l.b("noPrevNext"), Compact: l.b("compact")}
			if l.b("onChange") {
				o.OnChange = func(p int) { l.logf("OnChange(" + strconv.Itoa(p) + ")") }
			}
			return wide(widgets.Pagination(ctx, o))
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.str("label", "Label")
			g.add("Page", "page // *rx.Signal[int], starting at 1")
			g.number("pages", "Pages", "0")
			g.number("siblings", "Siblings", "1")
			g.number("boundaries", "Boundaries", "1")
			g.yes("firstLast", "FirstLast")
			g.yes("noPrevNext", "NoPrevNext")
			g.yes("compact", "Compact")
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
		toggle("vertical", "Vertical", false),
		flagParam("nonLinear", "NonLinear", false, true).in("behaviour"),
		flagParam("noActions", "NoActions", false, true).in("behaviour"),
		flagParam("require", "Steps[1].Valid", true, true).in("behaviour"),
	}
	return widgetLab("navigation", "stepper", "Stepper", events(params, "OnChange", "OnInvalid", "OnFinish"),
		func(ctx context.Context, l *lab) h.Node {
			done := rx.New(false)
			o := widgets.StepperOpts{Common: demo(l), Label: l.text("label"), Value: rx.New(0), Vertical: l.b("vertical"), NonLinear: l.b("nonLinear"),
				NoActions: l.b("noActions"), Steps: []widgets.Step{
					{Title: l.text("first"), Body: para(kit.Lit("Seat the plunger on the reference block and zero the dial."))},
					{Title: l.text("second"), Text: kit.Lit("Three readings"), Body: func(ctx context.Context) h.Node {
						return kit.Checkbox(ctx, kit.CheckboxOpts{Common: kit.Common{ID: "demo-stepper-done"}, Label: kit.Lit("The readings are taken"), Checked: done})
					}},
					{Title: l.text("third"), Optional: true, Body: para(kit.Lit("Sign the log to close the calibration."))},
				}}
			if l.b("require") {
				o.Steps[1].Valid = done.Peek
			}
			if f := l.s("finishLabel"); f != "" {
				o.FinishLabel = kit.Lit(f)
			}
			if l.b("onChange") {
				o.OnChange = func(i int) { l.logf("OnChange(" + strconv.Itoa(i) + ")") }
			}
			if l.b("onInvalid") {
				o.OnInvalid = func(i int) { l.logf("OnInvalid(" + strconv.Itoa(i) + ")") }
			}
			if l.b("onFinish") {
				o.OnFinish = func() { l.logf("OnFinish()") }
			}
			return wide(widgets.Stepper(ctx, o))
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.str("label", "Label")
			valid := ""
			if g.has("require") {
				valid = ", Valid: taken"
			}
			g.add("Steps", "[]widgets.Step{\n\t\t{Title: "+quote(g.val("first"))+", Body: zero},\n\t\t{Title: "+quote(g.val("second"))+", Body: measure"+valid+
				"},\n\t\t{Title: "+quote(g.val("third"))+", Body: sign, Optional: true},\n\t}")
			g.str("finishLabel", "FinishLabel")
			g.yes("vertical", "Vertical")
			g.yes("nonLinear", "NonLinear")
			g.yes("noActions", "NoActions")
			g.on("OnChange", "func(step int) { /* the step now open */ }")
			g.on("OnInvalid", "func(step int) { /* say what is missing */ }")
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
		flagParam("multi", "Multi", false, true).in("behaviour"),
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
			if l.b("expanded") {
				o.Expanded = []string{"bench1"}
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
			return widgets.Tree(ctx, o)
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.str("label", "Label")
			last := ""
			if g.has("lastDisabled") {
				last = ", Disabled: true"
			}
			g.add("Nodes", "[]widgets.TreeItem{\n\t\t{ID: \"bench1\", Label: "+quote(g.val("root"))+", Children: []widgets.TreeItem{\n\t\t\t{ID: \"dial\", Label: kit.Lit(\"Dial indicator\")},\n\t\t}},\n\t\t{ID: \"bench2\", Label: kit.Lit(\"Bench 2\")"+last+"},\n\t}")
			if g.has("expanded") {
				g.add("Expanded", `[]string{"bench1"}`)
			}
			g.yes("guides", "Guides")
			g.yes("multi", "Multi")
			g.on("OnSelect", "func(ids []string) { /* the selected nodes */ }")
			g.on("OnToggle", "func(id string, expanded bool) { /* a branch opened or closed */ }")
			return g.call("Tree", "TreeOpts")
		})
}
