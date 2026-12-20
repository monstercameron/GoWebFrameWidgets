package pages

import (
	"context"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
	"github.com/monstercameron/GoWebFrameWidgets/widgets"
)

// reviewQueueLab builds the standalone ReviewQueue lab; add it to widgetLabs.
func reviewQueueLab() *lab {
	params := []*param{
		content("label", "Label", "Review inbox"),
		toggle("confirm", "Require save confirmation", true).in("behaviour"),
		toggle("announce", "Announce staged count", false).in("behaviour"),
	}
	return widgetLab("data", "reviewqueue", "ReviewQueue", events(params, "OnKeep", "OnMerge", "OnReject", "OnSave", "OnUndo"),
		func(ctx context.Context, l *lab) h.Node {
			items := []widgets.ReviewCandidate{
				{ID: "vendor-a", Label: kit.Lit("Vendor record A"), Summary: kit.Lit("Synthetic duplicate candidate"), Versions: []widgets.ReviewVersion{
					{ID: "local", Label: kit.Lit("Local"), Fields: map[string]string{"Name": "Northwind Workshop", "City": "Riverton", "Code": "NW-204"}},
					{ID: "import", Label: kit.Lit("Imported"), Fields: map[string]string{"Name": "Northwind Works", "City": "Riverton", "Code": "NW-204"}},
					{ID: "verified", Label: kit.Lit("Verified"), Fields: map[string]string{"Name": "Northwind Workshop", "City": "River Town", "Code": "NW-204"}},
				}},
				{ID: "vendor-b", Label: kit.Lit("Vendor record B"), Summary: kit.Lit("Synthetic sync review"), Versions: []widgets.ReviewVersion{
					{ID: "device", Label: kit.Lit("This device"), Fields: map[string]string{"Name": "Harbor Supply", "City": "Lakeside", "Code": "HS-318"}},
					{ID: "server", Label: kit.Lit("Other device"), Fields: map[string]string{"Name": "Harbor Supply", "City": "Lake Side", "Code": "HS-318"}},
				}},
			}
			o := widgets.ReviewQueueOpts{Common: demo(l), Label: l.text("label"), Items: items, RequireConfirm: l.b("confirm"), AnnounceChanges: l.b("announce"), SaveError: kit.Lit("The sample save did not complete. Your staged decisions are still available.")}
			if l.b("onKeep") {
				o.OnKeep = func(r widgets.ReviewRecord) { l.logf("OnKeep(" + r.Candidate.ID + ")") }
			}
			if l.b("onMerge") {
				o.OnMerge = func(r widgets.ReviewRecord) { l.logf("OnMerge(" + r.Candidate.ID + ")") }
			}
			if l.b("onReject") {
				o.OnReject = func(r widgets.ReviewRecord) { l.logf("OnReject(" + r.Candidate.ID + ")") }
			}
			if l.b("onSave") {
				o.OnSave = func(records []widgets.ReviewRecord) bool {
					l.logf("OnSave(" + strconv.Itoa(len(records)) + " staged)")
					return false
				}
			}
			if l.b("onUndo") {
				o.OnUndo = func() { l.logf("OnUndo()") }
			}
			return wide(widgets.ReviewQueue(ctx, o))
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.str("label", "Label")
			g.add("Items", "[]widgets.ReviewCandidate{\n\t{ID: \"vendor-a\", Label: kit.Lit(\"Vendor record A\"), Versions: []widgets.ReviewVersion{\n\t\t{ID: \"local\", Label: kit.Lit(\"Local\"), Fields: map[string]string{\"Name\": \"Northwind Workshop\", \"City\": \"Riverton\"}},\n\t\t{ID: \"import\", Label: kit.Lit(\"Imported\"), Fields: map[string]string{\"Name\": \"Northwind Works\", \"City\": \"Riverton\"}},\n\t\t{ID: \"verified\", Label: kit.Lit(\"Verified\"), Fields: map[string]string{\"Name\": \"Northwind Workshop\", \"City\": \"River Town\"}},\n\t}},\n}")
			g.yes("confirm", "RequireConfirm")
			g.yes("announce", "AnnounceChanges")
			g.on("OnKeep", "func(record widgets.ReviewRecord) { /* apply the kept version */ }")
			g.on("OnMerge", "func(record widgets.ReviewRecord) { /* resolve the selected fields */ }")
			g.on("OnReject", "func(record widgets.ReviewRecord) { /* record the rejection */ }")
			g.on("OnSave", "func([]widgets.ReviewRecord) bool { return true }")
			g.on("OnUndo", "func() {}")
			return g.call("ReviewQueue", "ReviewQueueOpts")
		})
}

// reviewQueueRef documents every ReviewQueue option; merge it under
// "reviewqueue" in the widget reference map when integrating the lab.
func reviewQueueRef() []refRow {
	return []refRow{
		{"Label", "kit.Text", "none", "Names the review region.", "label"},
		{"Items", "[]widgets.ReviewCandidate", "empty", "Keyed candidates with a label, optional summary and versions. Each version has a stable ID and field map.", ""},
		{"ActiveID", "*rx.Signal[string]", "first candidate", "Current candidate ID; external changes move review focus state without losing staged decisions.", ""},
		{"Decisions", "*rx.Signal[map[string]widgets.ReviewDecision]", "empty map", "Caller-owned staged action and per-field version choices; retained when save fails.", ""},
		{"Selected", "*rx.Signal[[]string]", "empty", "Multi-selection. Actions apply to all selected candidates when the active candidate is selected.", ""},
		{"KeepLabel", "kit.Text", "Keep this version", "Names the explicit keep action.", ""},
		{"MergeLabel", "kit.Text", "Stage merge", "Names the merge decision action.", ""},
		{"RejectLabel", "kit.Text", "Reject item", "Names the explicit rejection action.", ""},
		{"SaveLabel", "kit.Text", "Save staged decisions", "Names the save action.", ""},
		{"ConfirmLabel", "kit.Text", "none", "Replacement label for the second save press when RequireConfirm is true.", ""},
		{"UndoLabel", "kit.Text", "Undo last save", "Names the host-provided undo action.", ""},
		{"SaveError", "kit.Text", "none", "Generic retry message shown after OnSave returns false. Keep sensitive details out of this text.", ""},
		{"RequireConfirm", "bool", "false", "Require a second save press before calling OnSave.", "confirm"},
		{"AnnounceChanges", "bool", "false", "Adds a polite staged-count announcement and includes values in source-button accessible names; leave off for sensitive fields.", "announce"},
		{"OnKeep", "func(widgets.ReviewRecord)", "nil", "A keep action was staged.", "onKeep"},
		{"OnMerge", "func(widgets.ReviewRecord)", "nil", "A merge action was staged.", "onMerge"},
		{"OnReject", "func(widgets.ReviewRecord)", "nil", "A rejection was staged.", "onReject"},
		{"OnSave", "func([]widgets.ReviewRecord) bool", "nil", "Receives a stable-order snapshot; return false to retain choices for retry or true to accept and clear them.", "onSave"},
		{"OnUndo", "func()", "nil", "Runs the host-provided undo operation.", "onUndo"},
	}
}
