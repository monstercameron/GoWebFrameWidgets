package pages

import (
	"context"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
	"github.com/monstercameron/GoWebFrameWidgets/widgets"
)

// splitButtonLab builds the standalone SplitButton lab; add it to widgetLabs.
func splitButtonLab() *lab {
	params := []*param{
		content("label", "Label", "Save report"),
		content("menuLabel", "MenuLabel", "More save options"),
		variantParam("primary"),
		flagParam("busy", "Busy", false, true).in("states"),
	}
	return widgetLab("input", "splitbutton", "SplitButton", events(params, "OnClick", "OnSelect", "OnOpenChange"),
		func(ctx context.Context, l *lab) h.Node {
			o := widgets.SplitButtonOpts{
				Common: demo(l), Label: l.text("label"), MenuLabel: l.text("menuLabel"),
				Variant: variants[l.s("variant")], Busy: l.bFn("busy"),
				Items: []widgets.MenuEntry{
					{ID: "copy-link", Label: kit.Lit("Save and copy link")},
					{ID: "save-template", Label: kit.Lit("Save as template")},
				},
			}
			if l.b("onClick") {
				o.OnClick = l.logNone("OnClick")
			}
			if l.b("onSelect") {
				o.OnSelect = l.logValue("OnSelect")
			}
			if l.b("onOpenChange") {
				o.OnOpenChange = l.logBool("OnOpenChange")
			}
			return widgets.SplitButton(ctx, o)
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.str("label", "Label")
			g.str("menuLabel", "MenuLabel")
			g.from("variant", "Variant", variantCode)
			if g.has("busy") {
				g.add("Busy", "rx.New(true).Get")
			}
			g.add("Items", `[]widgets.MenuEntry{
				{ID: "copy-link", Label: kit.Lit("Save and copy link"), OnSelect: copyLink},
				{ID: "save-template", Label: kit.Lit("Save as template"), OnSelect: saveTemplate},
			}`)
			g.on("OnClick", "func() { /* save the report */ }")
			g.on("OnSelect", "func(id string) { /* run the selected save option */ }")
			g.on("OnOpenChange", "func(open bool) { /* update surrounding UI */ }")
			return g.call("SplitButton", "SplitButtonOpts")
		})
}

// splitButtonRef is the standalone API reference catalogue; merge its rows
// into the widget reference map under "splitbutton".
func splitButtonRef() []refRow {
	return []refRow{
		{"Label", "kit.Text", "required", "Accessible name and visible text of the primary action.", ""},
		{"MenuLabel", "kit.Text", "required", "Separate accessible name and visible text of the menu trigger.", ""},
		{"Items", "[]widgets.MenuEntry", "none", "Alternative actions; each entry supports the same labels, disabled state, submenu and selection handler as Menu.", ""},
		{"Variant", "kit.Variant", "Primary", "Appearance of the primary action.", "variant"},
		{"Busy", "rx.Getter[bool]", "nil", "Disables both controls and exposes aria-busy on the primary action while true.", "busy"},
		{"BusyLabel", "kit.Text", "none", "Optional primary action label while Busy.", ""},
		{"OnClick", "func()", "nil", "Runs once for a primary action activation.", "onClick"},
		{"OnSelect", "func(string)", "nil", "Runs once with the selected alternative ID.", "onSelect"},
		{"OnOpenChange", "func(bool)", "nil", "Reports menu open and close state changes.", "onOpenChange"},
	}
}
