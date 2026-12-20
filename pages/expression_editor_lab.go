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
		callback("onDraft", "OnDraft"), callback("onInsert", "OnInsert"), callback("onUndo", "OnUndo"),
	}, func(ctx context.Context, l *lab) h.Node {
		draft := rx.New("$revenue - $cost")
		identifiers := []widgets.ExpressionIdentifier{{ID: "revenue", Name: "Revenue", Group: "Metrics"}, {ID: "cost", Name: "Cost", Group: "Metrics"}, {ID: "tax", Name: "Tax", Group: "Adjustments"}}
		previewRevision := rx.New(uint64(0))
		o := widgets.ExpressionEditorOpts{Common: demo(l), Label: l.text("label"), Placeholder: l.text("placeholder"), CompletionLabel: kit.Msg("wg.expression.variables"), DiagnosticsLabel: kit.Msg("wg.expression.checks"), Draft: draft, Identifiers: identifiers,
			Diagnostics: func(t *rx.Track) []widgets.ExpressionDiagnostic {
				if strings.Contains(draft.Get(t), "$cost") {
					return []widgets.ExpressionDiagnostic{{Start: strings.Index(draft.Peek(), "$cost"), End: strings.Index(draft.Peek(), "$cost") + len("$cost"), Message: kit.Msg("wg.expression.cost")}}
				}
				return nil
			},
			Preview: func(t *rx.Track) widgets.ExpressionPreview {
				return widgets.ExpressionPreview{Revision: previewRevision.Get(t), Result: kit.Lit("$1,240.00"), Pending: draft.Get(t) == ""}
			}}
		if l.b("onDraft") {
			o.OnDraft = func(source string, revision uint64) {
				previewRevision.Set(revision)
				l.logf("OnDraft(" + strconv.Quote(source) + ", " + strconv.FormatUint(revision, 10) + ")")
			}
		} else {
			o.OnDraft = func(_ string, revision uint64) { previewRevision.Set(revision) }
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
		g.add("Identifiers", `[]widgets.ExpressionIdentifier{{ID: "revenue", Name: "Revenue", Group: "Metrics"}, {ID: "cost", Name: "Cost", Group: "Metrics"}}`)
		g.add("Diagnostics", "diagnostics // rx.Getter[[]widgets.ExpressionDiagnostic]")
		g.add("Preview", "preview // rx.Getter[widgets.ExpressionPreview]")
		g.on("OnDraft", "func(source string, revision uint64) { /* cancel older validation and return this revision */ }")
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
		{"Identifiers", "[]widgets.ExpressionIdentifier", "none", "Stable identifier, searchable name and group for insertion.", ""},
		{"Diagnostics", "rx.Getter[[]widgets.ExpressionDiagnostic]", "nil", "Application supplied UTF-8 byte ranges and localized messages.", ""},
		{"Preview", "rx.Getter[widgets.ExpressionPreview]", "nil", "Application result; revisions older than the draft are hidden.", ""},
		{"OnDraft", "func(string, uint64)", "nil", "Called for each edit with a revision for stale response rejection.", ""},
		{"OnInsert", "func(widgets.ExpressionIdentifier)", "nil", "A variable was inserted at the current selection.", ""},
		{"OnUndo", "func()", "nil", "Called after the editor applies a local undo; local undo and redo are built in.", ""},
	}
}
