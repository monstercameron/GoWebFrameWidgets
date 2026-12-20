package pages

import (
	"context"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
	"github.com/monstercameron/GoWebFrameWidgets/widgets"
)

// iconLab is the standalone lab for typed SVG symbols.
func iconLab() *lab {
	params := []*param{
		choiceParam("name", "Name", "arrow-left", true, "arrow-left", "arrow-right", "check", "close", "clock", "cloud", "cloud-off", "device", "info", "menu", "refresh", "search", "warning"),
		textParam("label", "Label", "Go back", false),
		flagParam("decorative", "Decorative", false, false),
		flagParam("mirrorRTL", "Mirror in RTL", true, false),
	}
	return widgetLab("feedback", "icon", "Icon", events(params),
		func(ctx context.Context, l *lab) h.Node {
			icon := func(label kit.Text) func(context.Context) h.Node {
				return func(ctx context.Context) h.Node {
					return widgets.Icon(ctx, widgets.IconOpts{Name: widgets.IconName(l.s("name")), Label: label, Decorative: label.Zero(), MirrorRTL: l.b("mirrorRTL")})
				}
			}
			return h.Div(
				kit.Button(ctx, kit.ButtonOpts{Common: withID(l.common(), "demo-icon-save"), Label: kit.Lit("Save changes"), Leading: icon(kit.Lit(""))}),
				kit.Button(ctx, kit.ButtonOpts{Common: withID(l.common(), "demo-icon-search"), Label: kit.Lit("Open search"), IconOnly: true, Leading: icon(kit.Lit(""))}),
				widgets.Menu(ctx, widgets.MenuOpts{Common: withID(l.common(), "demo-icon-menu"), Label: kit.Lit("Navigate"), Leading: icon(kit.Lit("")), Items: []widgets.MenuEntry{{ID: "home", Label: kit.Lit("Home")}, {ID: "settings", Label: kit.Lit("Settings")}}}),
				widgets.Icon(ctx, widgets.IconOpts{Common: demo(l), Name: widgets.IconArrowLeft, Label: l.text("label"), Decorative: l.b("decorative"), MirrorRTL: l.b("mirrorRTL")}),
			)
		},
		func(t *rx.Track, l *lab) string {
			name := "widgets." + map[string]string{"arrow-left": "ArrowLeftIcon", "arrow-right": "ArrowRightIcon", "check": "CheckIcon", "close": "CloseIcon", "clock": "ClockIcon", "cloud": "CloudIcon", "cloud-off": "CloudOffIcon", "device": "DeviceIcon", "info": "InfoIcon", "menu": "MenuIcon", "refresh": "RefreshIcon", "search": "SearchIcon", "warning": "WarningIcon"}[l.sT(t, "name")]
			mirror := strconv.FormatBool(l.bT(t, "mirrorRTL"))
			common := "Common: kit.Common{}, "
			if attrs := l.attrsCode(t); attrs != "" {
				common = "Common: kit.Common{Attrs: []h.Item{\n" + attrs + "    }}, "
			}
			label := "Label: " + quote(l.sT(t, "label")) + ", "
			if l.bT(t, "decorative") {
				label = "Decorative: true, "
			}
			return "h.Div(\n" +
				"    kit.Button(ctx, kit.ButtonOpts{" + common + "Label: kit.Lit(\"Save changes\"), Leading: func(ctx context.Context) h.Node { return " + name + "(ctx, widgets.IconOpts{Decorative: true}) }}),\n" +
				"    kit.Button(ctx, kit.ButtonOpts{Label: kit.Lit(\"Open search\"), IconOnly: true, Leading: func(ctx context.Context) h.Node { return " + name + "(ctx, widgets.IconOpts{Decorative: true}) }}),\n" +
				"    widgets.Menu(ctx, widgets.MenuOpts{Label: kit.Lit(\"Navigate\"), Leading: func(ctx context.Context) h.Node { return " + name + "(ctx, widgets.IconOpts{Decorative: true}) }, Items: []widgets.MenuEntry{{ID: \"home\", Label: kit.Lit(\"Home\")}}}),\n" +
				"    widgets.Icon(ctx, widgets.IconOpts{Name: widgets.IconArrowLeft, " + label + "MirrorRTL: " + mirror + "}),\n" +
				")"
		})
}

// iconRef documents the public options of the SVG symbol builder.
func iconRef() []refRow {
	return []refRow{
		{"Name", "widgets.IconName", "IconInfo", "Typed built-in symbol: IconArrowLeft, IconArrowRight, IconCheck, IconClose, IconClock, IconCloud, IconCloudOff, IconDevice, IconInfo, IconMenu, IconRefresh, IconSearch or IconWarning. Use ArrowLeftIcon, ArrowRightIcon, CheckIcon, CloseIcon, ClockIcon, CloudIcon, CloudOffIcon, DeviceIcon, InfoIcon, MenuIcon, RefreshIcon, SearchIcon or WarningIcon for per-symbol Wasm tree shaking.", "name"},
		{"Label", "kit.Text", "none", "Accessible name for a standalone symbol; leave unset when Decorative is true. For actions, pass a decorative Icon node through ButtonOpts.Leading or MenuOpts.Leading so the control keeps its own accessible name. A NavRail can place it in Header or Footer; NavItem.Icon and TextField Prefix/Suffix retain their existing string/text APIs.", "label"},
		{"Decorative", "bool", "false", "Hide the SVG from assistive technology when a nearby control already has a name. The lab uses this for controls and optionally for the standalone sample.", "decorative"},
		{"MirrorRTL", "bool", "false", "Mirror directional symbols when the active locale reads right to left.", "mirrorRTL"},
	}
}
