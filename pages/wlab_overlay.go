package pages

// Labs for the widgets that open over the page.

import (
	"context"
	"strconv"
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
		toggle("footer", "Footer actions", true),
		flagParam("dismissible", "Dismissible", true, true).in("behaviour"),
		flagParam("closeOnOutside", "CloseOnOutside", false, true).in("behaviour"),
		flagParam("keepOnEscape", "KeepOnEscape", false, true).in("behaviour"),
	}
}

var widthCode = map[string]string{"sm": "widgets.WidthSm", "lg": "widgets.WidthLg", "full": "widgets.WidthFull"}

func surfaceOpts(l *lab) widgets.SurfaceOpts {
	o := widgets.SurfaceOpts{Common: demo(l), TriggerLabel: l.text("triggerLabel"), TriggerVariant: variants[l.s("variant")],
		Title: l.text("title"), Text: l.text("text"), Width: widgets.Width(l.s("width")),
		Dismissible: l.b("dismissible"), CloseOnOutside: l.b("closeOnOutside"), KeepOnEscape: l.b("keepOnEscape")}
	if o.Width == "md" {
		o.Width = widgets.WidthMd
	}
	if body := l.text("body"); l.s("body") != "" {
		o.Body = para(body)
	}
	if l.b("footer") {
		o.Footer = []widgets.Action{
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

func surfaceSource(t *rx.Track, l *lab) *source {
	g := sourceFor(t, l)
	g.str("triggerLabel", "TriggerLabel")
	g.from("variant", "TriggerVariant", variantCode)
	g.str("title", "Title")
	g.str("text", "Text")
	if v := g.val("body"); v != "" {
		g.add("Body", "func(ctx context.Context) h.Node { return h.P(h.T("+strconv.Quote(v)+")) }")
	}
	if g.has("footer") {
		g.add("Footer", "[]widgets.Action{\n\t\t{ID: \"cancel\", Label: kit.Lit(\"Cancel\"), Variant: kit.Ghost},\n\t\t{ID: \"confirm\", Label: kit.Lit(\"Confirm\")},\n\t}")
	}
	g.from("width", "Width", widthCode)
	g.yes("dismissible", "Dismissible")
	g.yes("closeOnOutside", "CloseOnOutside")
	g.yes("keepOnEscape", "KeepOnEscape")
	g.on("OnOpenChange", "func(open bool) { /* shown or hidden */ }")
	g.on("OnAction", "func(id string) { /* \"cancel\" or \"confirm\" */ }")
	return g
}

func dialogLab() *lab {
	params := append(surfaceParams("Open dialog", "Recalibrate gauge"),
		toggle("top", "Top", false),
		flagParam("alert", "Alert", false, true).in("behaviour"))
	return widgetLab("overlay", "dialog", "Dialog", events(params, "OnOpenChange", "OnAction"),
		func(ctx context.Context, l *lab) h.Node {
			return widgets.Dialog(ctx, widgets.DialogOpts{SurfaceOpts: surfaceOpts(l), Top: l.b("top"), Alert: l.b("alert")})
		},
		func(t *rx.Track, l *lab) string {
			var own []string
			if l.bT(t, "top") {
				own = append(own, "Top", "true")
			}
			if l.bT(t, "alert") {
				own = append(own, "Alert", "true")
			}
			return surfaceSource(t, l).surface("Dialog", "DialogOpts", own...)
		})
}

func drawerLab() *lab {
	params := append(surfaceParams("Open drawer", "Reading details"),
		choose("side", "Side", "end", "end", "start", "bottom", "top"))
	return widgetLab("overlay", "drawer", "Drawer", events(params, "OnOpenChange", "OnAction"),
		func(ctx context.Context, l *lab) h.Node {
			sides := map[string]widgets.Side{"end": widgets.SideEnd, "start": widgets.SideStart, "bottom": widgets.SideBottom, "top": widgets.SideTop}
			return widgets.Drawer(ctx, widgets.DrawerOpts{SurfaceOpts: surfaceOpts(l), Side: sides[l.s("side")]})
		},
		func(t *rx.Track, l *lab) string {
			var own []string
			if code := map[string]string{"start": "widgets.SideStart", "bottom": "widgets.SideBottom", "top": "widgets.SideTop"}[l.sT(t, "side")]; code != "" {
				own = append(own, "Side", code)
			}
			return surfaceSource(t, l).surface("Drawer", "DrawerOpts", own...)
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
		toggle("matchWidth", "MatchWidth", false),
		toggle("footer", "Footer actions", true),
		flagParam("keepOnOutside", "KeepOnOutside", false, true).in("behaviour"),
	}
	return widgetLab("overlay", "popover", "Popover", events(params, "OnOpenChange", "OnAction"),
		func(ctx context.Context, l *lab) h.Node {
			o := widgets.PopoverOpts{Common: demo(l), Label: l.text("label"), Title: l.text("title"), Body: para(l.text("body")),
				Placement: placements[l.s("placement")], Variant: variants[l.s("variant")], MatchWidth: l.b("matchWidth"), KeepOnOutside: l.b("keepOnOutside")}
			if l.b("footer") {
				o.Footer = []widgets.Action{{ID: "done", Label: kit.Lit("Done")}}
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
			g.str("title", "Title")
			g.add("Body", "func(ctx context.Context) h.Node { return h.P(h.T("+strconv.Quote(g.val("body"))+")) }")
			g.from("placement", "Placement", placementCode)
			g.from("variant", "Variant", variantCode)
			g.yes("matchWidth", "MatchWidth")
			if g.has("footer") {
				g.add("Footer", "[]widgets.Action{{ID: \"done\", Label: kit.Lit(\"Done\")}}")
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
	}
	return widgetLab("overlay", "tooltip", "Tooltip", events(params, "OnOpenChange"),
		func(ctx context.Context, l *lab) h.Node {
			o := widgets.TooltipOpts{Common: demo(l), Label: l.text("label"), Text: l.text("text"), Variant: variants[l.s("variant")],
				Placement: placements[l.s("placement")], Below: l.s("placement") == "bottom-start", Delay: time.Duration(l.num("delay")) * time.Millisecond}
			if l.b("onOpenChange") {
				o.OnOpenChange = l.logBool("OnOpenChange")
			}
			return widgets.Tooltip(ctx, o)
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.str("label", "Label")
			g.str("text", "Text")
			g.from("variant", "Variant", variantCode)
			if g.val("placement") == "bottom-start" {
				g.add("Below", "true")
			} else {
				g.from("placement", "Placement", placementCode)
			}
			if v := g.val("delay"); v != "0" {
				g.add("Delay", v+" * time.Millisecond")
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
		flagParam("lastDisabled", "Commands[3].Disabled", false, true).in("states"),
	}
	params[3].opts[0].Label = kit.Lit("none")
	return widgetLab("overlay", "command", "CommandPalette", events(params, "OnOpenChange", "OnRun"),
		func(ctx context.Context, l *lab) h.Node {
			run := func(name string) func() { return func() { l.logf("Command.OnRun " + strconv.Quote(name)) } }
			o := widgets.CommandOpts{Common: demo(l), TriggerLabel: l.text("triggerLabel"), Placeholder: l.text("placeholder"), Empty: l.text("empty"),
				Hotkey: l.s("hotkey"), Commands: []widgets.Command{
					{ID: "zero", Label: kit.Lit("Zero the dial"), Group: kit.Lit("Gauge"), Keywords: "reset tare", Shortcut: "Z", OnRun: run("zero")},
					{ID: "record", Label: kit.Lit("Record reading"), Group: kit.Lit("Gauge"), Shortcut: "R", OnRun: run("record")},
					{ID: "export", Label: kit.Lit("Export log"), Group: kit.Lit("File"), Keywords: "csv download", OnRun: run("export")},
					{ID: "purge", Label: kit.Lit("Delete log"), Group: kit.Lit("File"), Disabled: l.b("lastDisabled"), OnRun: run("purge")},
				}}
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
			purge := `{ID: "purge", Label: kit.Lit("Delete log")`
			if g.has("lastDisabled") {
				purge += ", Disabled: true"
			}
			g.add("Commands", "[]widgets.Command{\n\t\t{ID: \"zero\", Label: kit.Lit(\"Zero the dial\"), Group: kit.Lit(\"Gauge\"), Keywords: \"reset tare\", OnRun: zero},\n\t\t{ID: \"export\", Label: kit.Lit(\"Export log\"), OnRun: export},\n\t\t"+purge+"},\n\t}")
			g.on("OnOpenChange", "func(open bool) { /* shown or hidden */ }")
			g.on("OnRun", "func(id string) { /* the command that ran */ }")
			return g.call("CommandPalette", "CommandOpts")
		})
}
