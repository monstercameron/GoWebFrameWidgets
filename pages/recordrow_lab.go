package pages

import (
	"context"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
	"github.com/monstercameron/GoWebFrameWidgets/widgets"
)

// RecordRowLab is the standalone lab entry; add it to widgetLabs.
func RecordRowLab() *lab {
	params := []*param{
		content("title", "Title", "Transfer review"),
		content("rowDescription", "Description", "Confirm the destination account before approving."),
		choose("variant", "Variant", "default", "default", "compact", "divided", "stacked"),
		toggle("edit", "Inline edit", true),
	}
	return widgetLab("data", "recordrow", "RecordRow", events(params, "OnAction", "OnToggle"),
		func(ctx context.Context, l *lab) h.Node {
			variant := map[string]widgets.RecordRowVariant{"compact": widgets.RecordRowCompact, "divided": widgets.RecordRowDivided, "stacked": widgets.RecordRowStacked}[l.s("variant")]
			o := widgets.RecordRowOpts{Common: demo(l), Title: l.text("title"), Description: l.text("rowDescription"), Metadata: kit.Lit("Updated today · 10:42"), Value: kit.Lit("$240.00"), Tone: widgets.ToneWarning, Variant: variant,
				Trailing: func(ctx context.Context) h.Node {
					return kit.Switch(ctx, kit.SwitchOpts{Label: kit.Lit("Enabled"), On: rx.New(true)})
				},
				Actions: []widgets.Action{{ID: "review", Label: kit.Lit("Review")}, {ID: "dismiss", Label: kit.Lit("Dismiss"), Variant: kit.Ghost}}}
			if l.b("edit") {
				o.EditLabel = kit.Lit("Edit transfer")
				o.Edit = func(context.Context) h.Node {
					return h.Div(kit.TextField(ctx, kit.TextFieldOpts{Label: kit.Lit("Memo"), Value: rx.New("Quarterly rent")}), h.P(h.Role("alert"), h.T("Add a short memo before saving.")))
				}
			}
			if l.b("onAction") {
				o.OnAction = func(id string) { l.logf("OnAction(" + strconv.Quote(id) + ")") }
			}
			if l.b("onToggle") {
				o.OnToggle = func(open bool) { l.logf("OnToggle(" + strconv.FormatBool(open) + ")") }
			}
			return wide(widgets.RecordRow(ctx, o))
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.str("title", "Title")
			g.str("rowDescription", "Description")
			if l.s("variant") != "default" {
				g.add("Variant", "widgets.RecordRow"+map[string]string{"compact": "Compact", "divided": "Divided", "stacked": "Stacked"}[l.s("variant")])
			}
			g.add("Metadata", `kit.Lit("Updated today · 10:42")`)
			g.add("Value", `kit.Lit("$240.00")`)
			g.add("Tone", "widgets.ToneWarning")
			g.add("Trailing", `func(ctx context.Context) h.Node { return kit.Switch(ctx, kit.SwitchOpts{Label: kit.Lit("Enabled"), On: rx.New(true)}) }`)
			g.add("Actions", `[]widgets.Action{{ID: "review", Label: kit.Lit("Review")}, {ID: "dismiss", Label: kit.Lit("Dismiss"), Variant: kit.Ghost}}`)
			if l.bT(t, "edit") {
				g.add("EditLabel", `kit.Lit("Edit transfer")`)
				g.add("Edit", `func(ctx context.Context) h.Node { return h.Div(kit.TextField(ctx, kit.TextFieldOpts{Label: kit.Lit("Memo"), Value: rx.New("Quarterly rent")}), h.P(h.Role("alert"), h.T("Add a short memo before saving."))) }`)
			}
			if l.bT(t, "onAction") {
				g.add("OnAction", `func(id string) { /* handle the selected row action */ }`)
			}
			if l.bT(t, "onToggle") {
				g.add("OnToggle", `func(open bool) { /* track the edit disclosure */ }`)
			}
			return g.call("RecordRow", "RecordRowOpts")
		})
}

// RecordRowReference documents every RecordRowOpts field; merge under recordrow.
func RecordRowReference() []refRow {
	return []refRow{
		{"Leading", "func(context.Context) h.Node", "nil", "Optional visual or status marker before the row text.", ""},
		{"Title", "kit.Text", "none", "Primary row name.", "title"},
		{"Description", "kit.Text", "none", "Wrapping supporting text.", "rowDescription"},
		{"Metadata", "kit.Text", "none", "Secondary timestamp or classification.", ""},
		{"Value", "kit.Text", "none", "Tabular value that reflows in stacked mode.", ""},
		{"Tone", "widgets.Tone", "ToneNeutral", "Semantic tone; status also carries text.", ""},
		{"Trailing", "func(context.Context) h.Node", "nil", "Independent control builder, such as a switch.", ""},
		{"ActionsLabel", "kit.Text", "localized default", "Accessible name for the separate action group.", ""},
		{"Actions", "[]widgets.Action", "none", "Independent buttons, never nested in a row activation target.", ""},
		{"Variant", "widgets.RecordRowVariant", "RecordRowDefault", "Default, compact, divided or stacked layout.", "variant"},
		{"EditLabel", "kit.Text", "localized default", "Names the optional inline editor disclosure.", "edit"},
		{"Edit", "func(context.Context) h.Node", "nil", "Optional inline form, kept mounted only while expanded.", "edit"},
		{"Open", "*rx.Signal[bool]", "nil (starts closed)", "Controlled expanded state for the inline editor.", ""},
		{"OnToggle", "func(bool)", "nil", "Inline editor opened or closed.", "onToggle"},
		{"OnAction", "func(string)", "nil", "An independent row action ran, by ID.", "onAction"},
	}
}
