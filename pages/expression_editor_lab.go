package pages

import (
	"context"
	"strconv"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
	"github.com/monstercameron/GoWebFrameWidgets/widgets"
)

// expressionEditorLab builds the standalone expression editor lab; add it to widgetLabs.
func expressionEditorLab() *lab {
	return widgetLab("input", "expressioneditor", "ExpressionEditor", []*param{
		textParam("label", "Label", "Formula", false).in("content"),
		textParam("placeholder", "Placeholder", "Type a formula", false).in("content"),
		choiceParam("debounce", "Debounce", "150", true, "0", "150", "300").in("behaviour"),
		choiceParam("maxSuggestions", "MaxSuggestions", "0", true, "0", "1", "2").in("behaviour"),
		flagParam("suggestEmpty", "SuggestEmpty", true, true).in("behaviour"),
		flagParam("token", "Token", false, true).in("behaviour"),
		callback("onDraft", "OnDraft"), callback("onInsert", "OnInsert"), callback("onUndo", "OnUndo"),
	}, func(ctx context.Context, l *lab) h.Node {
		draft := rx.New("$revenue - $cost")
		identifiers := []widgets.ExpressionIdentifier{{ID: "revenue", Name: "Revenue", Group: "Metrics"}, {ID: "cost", Name: "Cost", Group: "Metrics"}, {ID: "tax", Name: "Tax", Group: "Adjustments"}}

		o := widgets.ExpressionEditorOpts{Common: demo(l), Label: l.text("label"), Placeholder: l.text("placeholder"), CompletionLabel: kit.Msg("wg.expression.variables"), DiagnosticsLabel: kit.Msg("wg.expression.checks"), Draft: draft, Identifiers: identifiers, MaxSuggestions: l.num("maxSuggestions"),
			Diagnostics: func(t *rx.Track) []widgets.ExpressionDiagnostic {
				if strings.Contains(draft.Get(t), "$cost") {
					return []widgets.ExpressionDiagnostic{{Start: strings.Index(draft.Peek(), "$cost"), End: strings.Index(draft.Peek(), "$cost") + len("$cost"), Message: kit.Msg("wg.expression.cost")}}
				}
				return nil
			},
			Debounce: ms(l.s("debounce")),
			Preview: func(_ context.Context, source string) kit.Text {
				if source == "" {
					return kit.Text{}
				}
				if strings.Contains(source, "$cost") {
					return kit.Msg("wg.expression.cost")
				}
				return kit.Lit("$1,240.00")
			}}
		if !l.b("suggestEmpty") {
			o.SuggestEmpty = new(bool)
		}
		if l.b("token") {
			o.Token = func(item widgets.ExpressionIdentifier) string { return item.ID }
		}
		if l.b("onDraft") {
			o.OnDraft = func(source string, revision uint64) {
				l.logf("OnDraft(" + strconv.Quote(source) + ", " + strconv.FormatUint(revision, 10) + ")")
			}
		}
		if l.b("onInsert") {
			o.OnInsert = func(item widgets.ExpressionIdentifier) { l.logf("OnInsert(" + strconv.Quote(item.ID) + ")") }
		}
		if l.b("onUndo") {
			o.OnUndo = func() { l.logf("OnUndo()") }
		}
		return wide(widgets.ExpressionEditor(ctx, o))
	}, func(t *rx.Track, l *lab) string {
		g := sourceFor(t, l)
		g.str("label", "Label")
		g.str("placeholder", "Placeholder")
		g.add("Draft", "draft // *rx.Signal[string]")
		g.add("Identifiers", `[]widgets.ExpressionIdentifier{{ID: "revenue", Name: "Revenue", Group: "Metrics"}, {ID: "cost", Name: "Cost", Group: "Metrics"}, {ID:"tax",Name:"Tax",Group:"Adjustments"}}`)
		g.number("maxSuggestions", "MaxSuggestions", "0")
		if !g.has("suggestEmpty") {
			g.add("SuggestEmpty", "new(bool) // only while a word is typed")
		}
		if g.has("token") {
			g.add("Token", "func(item widgets.ExpressionIdentifier) string { return item.ID }")
		}
		g.add("Diagnostics", "diagnostics // rx.Getter[[]widgets.ExpressionDiagnostic]")
		g.add("Debounce", l.sT(t, "debounce")+" * time.Millisecond")
		g.add("Preview", `func(ctx context.Context, source string) kit.Text {
   if source == "" { return kit.Text{} }
   if strings.Contains(source, "$cost") { return kit.Msg("wg.expression.cost") }
   return kit.Lit("$1,240.00")
  }`)
		g.on("OnDraft", "func(source string, revision uint64) { /* observe the new draft and revision */ }")
		g.on("OnInsert", "func(item widgets.ExpressionIdentifier) { /* track a selected variable */ }")
		g.on("OnUndo", "func() { /* restore the prior draft snapshot */ }")
		return g.call("ExpressionEditor", "ExpressionEditorOpts")
	})
}

// expressionEditorRef documents the standalone ExpressionEditor API rows.
func expressionEditorRef() []refRow {
	return []refRow{
		{"Label", "kit.Text", "none", "Visible field label and accessible name.", "label"},
		{"Placeholder", "kit.Text", "none", "Prompt shown while the draft is empty.", "placeholder"},
		{"CompletionLabel", "kit.Text", "none", "Accessible name for the identifier suggestions.", ""},
		{"DiagnosticsLabel", "kit.Text", "none", "Accessible name for the diagnostic list.", ""},
		{"Draft", "*rx.Signal[string]", "empty", "Formula source; edits and paste preserve multiline text.", ""},
		{"Identifiers", "[]widgets.ExpressionIdentifier", "none", "Variables offered in a listbox under the field, matched by name, ID or group. While a word is typed the arrow keys highlight a match and Enter inserts it in place of the word; with nothing highlighted Enter is a new line. Ctrl+Space highlights the first match.", ""},
		{"IdentifiersFn", "rx.Getter[[]widgets.ExpressionIdentifier]", "nil", "Variables that change while the editor is open; takes precedence over Identifiers.", ""},
		{"Token", "func(widgets.ExpressionIdentifier) string", "${id}", "Text that a chosen variable inserts, such as its bare ID. With Token an ID may have any form.", "token"},
		{"MaxSuggestions", "int", "0", "Most matching variables shown at once, the best matches kept. A note says how many more there are. 0 shows all.", "maxSuggestions"},
		{"SuggestEmpty", "*bool", "nil (true)", "Whether variables show before anything is typed. With false the list opens while a word is typed or with Ctrl+Space.", "suggestEmpty"},
		{"Diagnostics", "rx.Getter[[]widgets.ExpressionDiagnostic]", "nil", "Application supplied UTF-8 byte ranges and localized messages.", ""},
		{"Preview", "func(context.Context, string) kit.Text", "nil", "Application preview after mount. A new draft or disposal cancels the context and discards late results.", ""},
		{"Debounce", "time.Duration", "0", "Time to wait after each edit before requesting a preview.", "debounce"},
		{"OnDraft", "func(string, uint64)", "nil", "Called for each edit with a revision for stale response rejection.", ""},
		{"OnInsert", "func(widgets.ExpressionIdentifier)", "nil", "A variable was inserted at the current selection.", ""},
		{"OnUndo", "func()", "nil", "Called after the editor applies a local undo; local undo and redo are built in.", ""},
	}
}
