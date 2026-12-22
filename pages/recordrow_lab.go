package pages

import (
	"context"
	"slices"
	"strconv"
	"strings"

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
		choose("opens", "Title opens", "none", "none", "link", "button").in("content"),
		choose("metaTone", "MetadataTone", "neutral", "neutral", "info", "success", "warning", "danger"),
		toggle("selecting", "Selecting (checkbox)", false),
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
			o.MetadataTone = tones[l.s("metaTone")]
			switch l.s("opens") {
			case "link":
				o.Href = "/widgets"
			case "button":
				o.OnOpen = func() { l.logf("OnOpen()") }
			}
			if l.b("selecting") {
				o.SelectKey, o.Selected, o.Selecting = "transfer", rx.NewEqual([]string{}, slices.Equal[[]string]), rx.New(true)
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
			g.from("metaTone", "MetadataTone", toneCode)
			if l.sT(t, "opens") == "link" {
				g.add("Href", `"/widgets"`)
			}
			if l.sT(t, "opens") == "button" {
				g.add("OnOpen", `func() { /* open the record in place */ }`)
			}
			if g.has("selecting") {
				g.add("SelectKey", `"transfer"`)
				g.add("Selected", `selected // the *rx.Signal[[]string] a SelectionBar takes`)
				g.add("Selecting", `selecting // the SelectionBar's Open`)
			}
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
		{"MetadataTone", "widgets.Tone", "ToneNeutral", "Colours the metadata and puts the tone's icon before it; muted while unset. The icon is drawn only, so the text must say what needs a look.", "metaTone"},
		{"MetadataToneFn", "rx.Getter[widgets.Tone]", "nil", "MetadataTone that follows state, for a keyed list where the tone changes while the row stays.", ""},
		{"Href", "string", "none", "Makes the title a link to the record; a path in the app goes through the router. The row stays inert, and the target covers the height of the row's text (at least the touch target on a coarse pointer).", "opens"},
		{"OnOpen", "func()", "nil", "Makes the title a button that looks like the link, for a record that opens in place; with Href it runs before the link is followed.", "opens"},
		{"SelectKey", "string", "none", "The record's key in Selected. With Selecting and Selected, a checkbox named by the title leads the row while Selecting is true.", "selecting"},
		{"Selected", "*rx.Signal[[]string]", "nil", "The keys chosen; the signal a SelectionBar takes.", "selecting"},
		{"Selecting", "*rx.Signal[bool]", "nil", "Shows the checkbox while true; the SelectionBar's Open.", "selecting"},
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

type recordDemo struct{ id, title, text, value string }

var recordDemos = []recordDemo{
	{"rent", "Rent", "Monthly, on the first", "$1,850.00"},
	{"power", "Electricity", "Estimated from last month", "$96.40"},
	{"phone", "Phone", "Two lines", "$58.00"},
	{"water", "Water", "Every three months", "$41.25"},
}

func recordListLab() *lab {
	params := []*param{
		content("label", "Label", "Bills"),
		choose("count", "Items", "3", "1", "3", "4"),
		choose("variant", "RecordRowOpts.Variant", "default", "default", "compact", "stacked"),
	}
	variantCode := map[string]string{"compact": "widgets.RecordRowCompact", "stacked": "widgets.RecordRowStacked"}
	return widgetLab("data", "recordlist", "RecordList", events(params),
		func(ctx context.Context, l *lab) h.Node {
			variant := map[string]widgets.RecordRowVariant{"compact": widgets.RecordRowCompact, "stacked": widgets.RecordRowStacked}[l.s("variant")]
			none := widgets.PaddingNone
			return wide(widgets.Panel(ctx, widgets.PanelOpts{Padding: none, Body: func(ctx context.Context) h.Node {
				return widgets.RecordList(ctx, widgets.RecordListOpts[recordDemo]{Common: demo(l), Label: l.text("label"),
					Items: rx.Const(recordDemos[:l.num("count")]), Key: func(r recordDemo) string { return r.id },
					Row: func(_ context.Context, r recordDemo) widgets.RecordRowOpts {
						return widgets.RecordRowOpts{Title: kit.Lit(r.title), Description: kit.Lit(r.text), Value: kit.Lit(r.value), Variant: variant}
					}})
			}}))
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.str("label", "Label")
			names := make([]string, 0, len(recordDemos))
			for _, r := range recordDemos[:l.num("count")] {
				names = append(names, strconv.Quote(r.title))
			}
			row := "Title: kit.Lit(name)"
			if v := variantCode[l.s("variant")]; v != "" {
				row += ", Variant: " + v
			}
			g.add("Items", "rx.Const([]string{"+strings.Join(names, ", ")+"})")
			g.add("Key", "func(name string) string { return name }")
			g.add("Row", "func(ctx context.Context, name string) widgets.RecordRowOpts { return widgets.RecordRowOpts{"+row+"} }")
			return g.call("RecordList", "RecordListOpts[string]")
		})
}

func recordListRef() []refRow {
	return []refRow{
		{"Label", "kit.Text", "none", "Accessible list name; AriaLabel takes precedence.", "label"},
		{"Items", "rx.Getter[[]T]", "required", "The records, in order.", "count"},
		{"Key", "func(T) string", "required", "Identifies a record. Its row is drawn again only when the record changes.", ""},
		{"Row", "func(context.Context, T) widgets.RecordRowOpts", "required", "Describes the row of one record. The list draws the rules between rows, none after the last.", "variant"},
	}
}
