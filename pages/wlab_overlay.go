package pages

// Labs for the widgets that open over the page.

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
	"github.com/monstercameron/GoWebFrameWidgets/widgets"
)

// ---- Dialog and Drawer -------------------------------------------------------

func surfaceParams(trigger, title string) []*param {
	return []*param{
		content("triggerLabel", "TriggerLabel", trigger),
		content("title", "Title", title),
		content("text", "Text", "The change applies to every reading taken from now on."),
		content("body", "Body", "Zero the dial against the reference block before you continue."),
		variantParam("primary"),
		choose("width", "Width", "md", "sm", "md", "lg", "full"),
		choose("actionLayout", "ActionLayout", "", "", "split", "stacked"),
		choose("initialFocusActionID", "InitialFocusActionID", "cancel", "", "cancel", "confirm"),
		toggle("actions", "Actions", true),
		flagParam("dismissible", "Dismissible", true, true).in("behaviour"),
		flagParam("closeOnOutside", "CloseOnOutside", false, true).in("behaviour"),
		flagParam("keepOnEscape", "KeepOnEscape", false, true).in("behaviour"),
		flagParam("initialFocus", "InitialFocus", false, true).in("behaviour"),
		flagParam("beforeClose", "BeforeClose", false, true).in("behaviour"),
	}
}

var widthCode = map[string]string{"sm": "widgets.WidthSm", "lg": "widgets.WidthLg", "full": "widgets.WidthFull"}

func surfaceOpts(l *lab) widgets.SurfaceOpts {
	o := widgets.SurfaceOpts{Common: demo(l), TriggerLabel: l.text("triggerLabel"), TriggerVariant: variants[l.s("variant")],
		Title: l.text("title"), Text: l.text("text"), Width: widgets.Width(l.s("width")),
		ActionLayout: widgets.ActionLayout(l.s("actionLayout")), InitialFocusActionID: l.s("initialFocusActionID"),
		Dismissible: l.b("dismissible"), CloseOnOutside: l.b("closeOnOutside"), KeepOnEscape: l.b("keepOnEscape")}
	if o.Width == "md" {
		o.Width = widgets.WidthMd
	}
	if body := l.text("body"); l.s("body") != "" {
		o.Body = para(body)
	}
	if l.b("initialFocus") {
		field := &h.ElRef{}
		o.InitialFocusActionID, o.InitialFocus = "", field
		o.Body = func(ctx context.Context) h.Node {
			return kit.TextField(ctx, kit.TextFieldOpts{Common: kit.Common{Attrs: []h.Item{h.Ref(field)}}, Label: kit.Lit("Note"), Value: rx.New("")})
		}
	}
	if l.b("beforeClose") {
		o.BeforeClose = func(reason widgets.CloseReason) bool {
			l.logf("BeforeClose(" + strconv.Quote(string(reason)) + ")")
			return reason == widgets.CloseByButton || reason == widgets.CloseByAction
		}
	}
	if l.b("actions") {
		o.Actions = []widgets.Action{
			{ID: "cancel", Label: kit.Lit("Cancel"), Variant: kit.Ghost},
			{ID: "confirm", Label: kit.Lit("Confirm")},
		}
	}
	if l.b("onOpenChange") {
		o.OnOpenChange = l.logBool("OnOpenChange")
	}
	if l.b("onAction") {
		o.OnAction = l.logValue("OnAction")
	}
	return o
}

func surfaceSource(t *rx.Track, l *lab, options ...bool) *source {
	blockDrawer, formAction := false, false
	if len(options) > 0 {
		blockDrawer = options[0]
	}
	if len(options) > 1 {
		formAction = options[1]
	}
	g := sourceFor(t, l)
	g.str("triggerLabel", "TriggerLabel")
	g.from("variant", "TriggerVariant", variantCode)
	g.str("title", "Title")
	g.str("text", "Text")
	if g.has("initialFocus") && !formAction {
		g.add("InitialFocus", "field")
		g.add("Body", "func(ctx context.Context) h.Node {\n\t\treturn kit.TextField(ctx, kit.TextFieldOpts{Common: kit.Common{Attrs: []h.Item{h.Ref(field)}}, Label: kit.Lit(\"Note\"), Value: rx.New(\"\")})\n\t}")
	} else if v := g.val("body"); v != "" && !formAction {
		g.add("Body", "func(ctx context.Context) h.Node { return h.P(h.T("+strconv.Quote(v)+")) }")
	}
	if g.has("actions") && !formAction {
		g.add("Actions", "[]widgets.Action{\n\t\t{ID: \"cancel\", Label: kit.Lit(\"Cancel\"), Variant: kit.Ghost},\n\t\t{ID: \"confirm\", Label: kit.Lit(\"Confirm\")},\n\t}")
	}
	if !blockDrawer {
		g.from("width", "Width", widthCode)
	}
	g.from("actionLayout", "ActionLayout", map[string]string{"split": "widgets.ActionLayoutSplit", "stacked": "widgets.ActionLayoutStacked"})
	if !g.has("initialFocus") || formAction {
		g.plain("initialFocusActionID", "InitialFocusActionID")
	}
	g.yes("dismissible", "Dismissible")
	g.yes("closeOnOutside", "CloseOnOutside")
	g.yes("keepOnEscape", "KeepOnEscape")
	if g.has("beforeClose") {
		g.add("BeforeClose", "func(reason widgets.CloseReason) bool {\n\t\t// Escape and the backdrop keep it open here; an app would ask first.\n\t\treturn reason == widgets.CloseByButton || reason == widgets.CloseByAction\n\t}")
	}
	g.on("OnOpenChange", "func(open bool) { /* shown or hidden */ }")
	g.on("OnAction", "func(id string) { /* \"cancel\" or \"confirm\" */ }")
	return g
}

func dialogLab() *lab {
	params := append(surfaceParams("Open dialog", "Recalibrate gauge"),
		toggle("top", "Top", false),
		flagParam("alert", "Alert", false, true).in("behaviour"),
		flagParam("form", "Form submit action", false, true).in("behaviour"))
	return widgetLab("overlay", "dialog", "Dialog", events(params, "OnOpenChange", "OnAction"),
		func(ctx context.Context, l *lab) h.Node {
			o := surfaceOpts(l)
			if l.b("form") {
				o.InitialFocus, o.InitialFocusActionID = nil, l.s("initialFocusActionID")
				o.Body = func(context.Context) h.Node {
					return h.Form(h.ID("demo-form"), h.OnSubmit(func(e h.Event) { e.PreventDefault() }))
				}
				for i := range o.Actions {
					if o.Actions[i].ID == "confirm" {
						o.Actions[i].Form = "demo-form"
						o.Actions[i].Label = kit.Msg("wg.submit")
					}
				}
			}
			return widgets.Dialog(ctx, widgets.DialogOpts{SurfaceOpts: o, Top: l.b("top"), Alert: l.b("alert")})
		},
		func(t *rx.Track, l *lab) string {
			var own []string
			g := surfaceSource(t, l, false, l.bT(t, "form"))
			if g.has("form") {
				g.add("Body", `func(ctx context.Context) h.Node { return h.Form(h.ID("demo-form"), h.OnSubmit(func(e h.Event) { e.PreventDefault() })) }`)
				if g.has("actions") {
					g.add("Actions", `[]widgets.Action{{ID: "cancel", Label: kit.Lit("Cancel"), Variant: kit.Ghost}, {ID: "confirm", Label: kit.Msg("wg.submit"), Form: "demo-form"}}`)
				}
			}
			if l.bT(t, "top") {
				own = append(own, "Top", "true")
			}
			if l.bT(t, "alert") {
				own = append(own, "Alert", "true")
			}
			code := g.surface("Dialog", "DialogOpts", own...)
			if g.has("initialFocus") && !g.has("form") {
				code = "field := &h.ElRef{}\n" + code
			}
			return code
		})
}

// drawerBlocks reports whether a drawer is a top or bottom sheet on a wide and on
// a narrow screen.
func drawerBlocks(edge, narrow string) (wide, small bool) {
	block := func(e string) bool { return e == "top" || e == "bottom" }
	if narrow == "" {
		narrow = edge
	}
	return block(edge), block(narrow)
}

func drawerLab() *lab {
	params := append(surfaceParams("Open drawer", "Reading details"),
		choose("edge", "Edge", "end", "end", "start", "bottom", "top"))
	params = append(params, choose("narrowEdge", "NarrowEdge", "", "", "start", "bottom", "top"), choose("height", "Height", "", "", "compact", "tall", "full"))
	return widgetLab("overlay", "drawer", "Drawer", events(params, "OnOpenChange", "OnAction"),
		func(ctx context.Context, l *lab) h.Node {
			edges := map[string]widgets.Edge{"end": widgets.EdgeEnd, "start": widgets.EdgeStart, "bottom": widgets.EdgeBottom, "top": widgets.EdgeTop}
			s := surfaceOpts(l)
			height := widgets.SheetHeightDefault
			wideBlock, narrowBlock := drawerBlocks(l.s("edge"), l.s("narrowEdge"))
			if wideBlock && narrowBlock {
				s.Width = widgets.WidthMd
			}
			if wideBlock || narrowBlock {
				height = widgets.SheetHeight(l.s("height"))
			}
			return widgets.Drawer(ctx, widgets.DrawerOpts{SurfaceOpts: s, Edge: edges[l.s("edge")], NarrowEdge: edges[l.s("narrowEdge")], Height: height})
		},
		func(t *rx.Track, l *lab) string {
			var own []string
			if code := map[string]string{"start": "widgets.EdgeStart", "bottom": "widgets.EdgeBottom", "top": "widgets.EdgeTop"}[l.sT(t, "edge")]; code != "" {
				own = append(own, "Edge", code)
			}
			if code := map[string]string{"start": "widgets.EdgeStart", "bottom": "widgets.EdgeBottom", "top": "widgets.EdgeTop"}[l.sT(t, "narrowEdge")]; code != "" {
				own = append(own, "NarrowEdge", code)
			}
			wideBlock, narrowBlock := drawerBlocks(l.sT(t, "edge"), l.sT(t, "narrowEdge"))
			g := surfaceSource(t, l, wideBlock && narrowBlock, false)
			if wideBlock || narrowBlock {
				if v := map[string]string{"compact": "widgets.SheetHeightCompact", "tall": "widgets.SheetHeightTall", "full": "widgets.SheetHeightFull"}[l.sT(t, "height")]; v != "" {
					own = append(own, "Height", v)
				}
			}
			code := g.surface("Drawer", "DrawerOpts", own...)
			if g.has("initialFocus") {
				code = "field := &h.ElRef{}\n" + code
			}
			return code
		})
}

// ---- Popover and Tooltip -----------------------------------------------------

func popoverLab() *lab {
	params := []*param{
		content("label", "Label", "Gauge details"),
		content("title", "Title", "Dial indicator"),
		content("body", "Body", "Range 0 to 25 mm, resolution 0.01 mm."),
		placementParam("bottom-start"),
		variantParam("secondary"),
		choose("icon", "Icon", "", "", "ⓘ", "⌄"),
		toggle("customTrigger", "CustomTrigger", false),
		choose("panelWidth", "PanelWidth", "default", "default", "sm", "lg", "exact"),
		toggle("matchWidth", "MatchWidth", false),
		toggle("actions", "Actions", true),
		flagParam("keepOnOutside", "KeepOnOutside", false, true).in("behaviour"),
	}
	return widgetLab("overlay", "popover", "Popover", events(params, "OnOpenChange", "OnAction"),
		func(ctx context.Context, l *lab) h.Node {
			o := widgets.PopoverOpts{Common: demo(l), Label: l.text("label"), Icon: l.s("icon"), Title: l.text("title"), Body: para(l.text("body")),
				Placement: placements[l.s("placement")], Variant: variants[l.s("variant")], MatchWidth: l.b("matchWidth"), PanelWidth: widgets.PopoverWidth(l.s("panelWidth")), KeepOnOutside: l.b("keepOnOutside")}
			if l.b("customTrigger") {
				o.Trigger = func(ctx context.Context, attrs []h.Item) h.Node {
					return kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{Attrs: attrs}, Label: o.Label, Icon: o.Icon, Variant: o.Variant})
				}
			}
			if l.b("actions") {
				o.Actions = []widgets.Action{{ID: "done", Label: kit.Lit("Done")}}
			}
			if l.b("onOpenChange") {
				o.OnOpenChange = l.logBool("OnOpenChange")
			}
			if l.b("onAction") {
				o.OnAction = l.logValue("OnAction")
			}
			return widgets.Popover(ctx, o)
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.str("label", "Label")
			g.plain("icon", "Icon")
			g.str("title", "Title")
			g.add("Body", "func(ctx context.Context) h.Node { return h.P(h.T("+strconv.Quote(g.val("body"))+")) }")
			g.from("placement", "Placement", placementCode)
			g.from("variant", "Variant", variantCode)
			g.from("panelWidth", "PanelWidth", map[string]string{"sm": "widgets.PopoverWidthSm", "lg": "widgets.PopoverWidthLg", "exact": "widgets.PopoverWidthExact"})
			if g.has("customTrigger") {
				g.add("Trigger", "func(ctx context.Context, attrs []h.Item) h.Node { return kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{Attrs: attrs}, Label: kit.Lit("+strconv.Quote(g.val("label"))+"), Icon: "+strconv.Quote(g.val("icon"))+"}) }")
			}
			g.yes("matchWidth", "MatchWidth")
			if g.has("actions") {
				g.add("Actions", "[]widgets.Action{{ID: \"done\", Label: kit.Lit(\"Done\")}}")
			}
			g.yes("keepOnOutside", "KeepOnOutside")
			g.on("OnOpenChange", "func(open bool) { /* shown or hidden */ }")
			g.on("OnAction", "func(id string) { /* \"done\" */ }")
			return g.call("Popover", "PopoverOpts")
		})
}

func tooltipLab() *lab {
	params := []*param{
		content("label", "Label", "Zero"),
		content("text", "Text", "Set the current position as zero"),
		placementParam("top"),
		variantParam("secondary"),
		choose("delay", "Delay", "0", "0", "300", "1000"),
		choose("hideDelay", "HideDelay", "0", "0", "150", "300"),
		toggle("hoverable", "Hoverable", false),
		choose("maxWidth", "MaxWidth", "hint", "hint", "help"),
	}
	return widgetLab("overlay", "tooltip", "Tooltip", events(params, "OnOpenChange"),
		func(ctx context.Context, l *lab) h.Node {
			o := widgets.TooltipOpts{Common: demo(l), Label: l.text("label"), Text: l.text("text"), Icon: "ⓘ", Variant: variants[l.s("variant")],
				Placement: placements[l.s("placement")], Below: l.s("placement") == "bottom-start", Delay: time.Duration(l.num("delay")) * time.Millisecond}
			o.HideDelay = time.Duration(l.num("hideDelay")) * time.Millisecond
			o.Hoverable, o.MaxWidth = l.b("hoverable"), widgets.TooltipWidth(l.s("maxWidth"))
			o.For = func(ctx context.Context, attrs []h.Item) h.Node {
				return kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{Attrs: attrs, AriaLabel: l.text("label")}, Icon: "ⓘ", IconOnly: true})
			}
			if l.b("onOpenChange") {
				o.OnOpenChange = l.logBool("OnOpenChange")
			}
			return widgets.Tooltip(ctx, o)
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.str("label", "Label")
			g.str("text", "Text")
			g.add("For", "func(ctx context.Context, attrs []h.Item) h.Node { return kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{Attrs: attrs, AriaLabel: kit.Lit("+strconv.Quote(g.val("label"))+")}, Icon: \"ⓘ\", IconOnly: true}) }")
			g.from("variant", "Variant", variantCode)
			if g.val("placement") == "bottom-start" {
				g.add("Below", "true")
			} else {
				g.from("placement", "Placement", placementCode)
			}
			if v := g.val("delay"); v != "0" {
				g.add("Delay", v+" * time.Millisecond")
			}
			if v := g.val("hideDelay"); v != "0" {
				g.add("HideDelay", v+" * time.Millisecond")
			}
			g.yes("hoverable", "Hoverable")
			if g.val("maxWidth") == "help" {
				g.add("MaxWidth", "widgets.TooltipWidthHelp")
			}
			g.on("OnOpenChange", "func(open bool) { /* shown or hidden */ }")
			return g.call("Tooltip", "TooltipOpts")
		})
}

// ---- Command palette ---------------------------------------------------------

func commandLab() *lab {
	params := []*param{
		content("triggerLabel", "TriggerLabel", "Commands"),
		content("placeholder", "Placeholder", "Type a command"),
		content("empty", "Empty", "No command by that name"),
		choose("hotkey", "Hotkey", "", "", "Control+k", "Control+j"),
		choose("match", "Match", "contains", "contains", "prefix"),
		choose("listHeight", "ListHeight", "default", "default", "compact", "tall"),
		flagParam("lastDisabled", "Commands[3].Disabled", false, true).in("states"),
	}
	params[3].opts[0].Label = kit.Lit("none")
	params[4].opts[0].Label = kit.Lit("contains")
	params[5].opts[0].Label = kit.Lit("default")
	return widgetLab("overlay", "command", "CommandPalette", events(params, "OnOpenChange", "OnRun"),
		func(ctx context.Context, l *lab) h.Node {
			run := func(name string) func() { return func() { l.logf("Command.OnRun " + strconv.Quote(name)) } }
			commands := commandLabFixture(l.b("lastDisabled"), run)
			o := widgets.CommandOpts{Common: demo(l), TriggerLabel: l.text("triggerLabel"), Placeholder: l.text("placeholder"), Empty: l.text("empty"),
				Hotkey: l.s("hotkey"), ListHeight: map[string]widgets.PopupHeight{"compact": widgets.PopupHeightCompact, "tall": widgets.PopupHeightTall}[l.s("listHeight")], Commands: commands}
			if l.s("match") == "prefix" {
				o.Match = commandLabPrefix
			}
			if l.b("onOpenChange") {
				o.OnOpenChange = l.logBool("OnOpenChange")
			}
			if l.b("onRun") {
				o.OnRun = l.logValue("OnRun")
			}
			return widgets.CommandPalette(ctx, o)
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.str("triggerLabel", "TriggerLabel")
			g.str("placeholder", "Placeholder")
			g.str("empty", "Empty")
			g.plain("hotkey", "Hotkey")
			rows := commandLabFixture(g.has("lastDisabled"), func(name string) func() { return func() {} })
			var commandCode strings.Builder
			commandCode.WriteString("[]widgets.Command{\n")
			for _, c := range rows {
				commandCode.WriteString("\t\t{ID: " + strconv.Quote(c.ID) + ", Label: kit.Lit(" + strconv.Quote(c.Label.Resolve(context.Background())) + ")")
				if !c.Group.Zero() {
					commandCode.WriteString(", Group: kit.Lit(" + strconv.Quote(c.Group.Resolve(context.Background())) + ")")
				}
				if c.Keywords != "" {
					commandCode.WriteString(", Keywords: " + strconv.Quote(c.Keywords))
				}
				if c.Shortcut != "" {
					commandCode.WriteString(", Shortcut: " + strconv.Quote(c.Shortcut))
				}
				if c.Disabled {
					commandCode.WriteString(", Disabled: true")
				}
				commandCode.WriteString(", OnRun: func() { /* run this command */ }},\n")
			}
			commandCode.WriteString("\t}")
			g.add("Commands", commandCode.String())
			if g.val("match") == "prefix" {
				g.add("Match", "func(_ widgets.Command, resolvedText, query string) bool { return strings.HasPrefix(strings.ToLower(strings.TrimSpace(resolvedText)), query) }")
			}
			if height := map[string]string{"compact": "PopupHeightCompact", "tall": "PopupHeightTall"}[g.val("listHeight")]; height != "" {
				g.add("ListHeight", "widgets."+height)
			}
			g.on("OnOpenChange", "func(open bool) { /* shown or hidden */ }")
			g.on("OnRun", "func(id string) { /* the command that ran */ }")
			return g.call("CommandPalette", "CommandOpts")
		})
}
