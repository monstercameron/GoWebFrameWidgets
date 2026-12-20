package pages

import (
	"context"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/web/device"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
	"github.com/monstercameron/GoWebFrameWidgets/widgets"
)

func uploadQueueLab() *lab {
	params := events([]*param{choose("parallel", "MaxConcurrent", "2", "1", "2", "3")}, "OnFiles", "OnStart", "OnCancel", "OnReject")
	return widgetLab("data", "uploadqueue", "UploadQueue", params, func(ctx context.Context, l *lab) h.Node {
		state := &widgets.UploadQueueState{}
		state.Add([]device.File{device.NewMemoryFile("statement.csv", "text/csv", []byte("date,amount\n2026-01-01,12.50"))}, 0, 0, 0, nil)
		return wide(widgets.UploadQueue(ctx, widgets.UploadQueueOpts{Common: demo(l), Label: kit.Lit("Statement uploads"), State: state, MaxConcurrent: l.num("parallel"),
			OnFiles: func(files []device.File) {
				if l.b("onFiles") {
					l.logf("OnFiles(" + itoaLab(len(files)) + ")")
				}
			},
			OnStart: func(item widgets.UploadItem) {
				if l.b("onStart") {
					l.logf("OnStart(" + item.ID + ")")
				}
			},
			OnCancel: func(id string) {
				if l.b("onCancel") {
					l.logf("OnCancel(" + id + ")")
				}
			},
			OnReject: func(items []kit.FileRejection) {
				if l.b("onReject") {
					l.logf("OnReject(" + itoaLab(len(items)) + ")")
				}
			}}))
	}, func(t *rx.Track, l *lab) string {
		g := sourceFor(t, l)
		g.add("Label", "kit.Lit(\"Statement uploads\")")
		g.add("State", "state")
		g.number("parallel", "MaxConcurrent", "1")
		g.on("OnFiles", "func(files []device.File) { showSelected(files) }")
		g.on("OnStart", "func(item widgets.UploadItem) { startTransfer(item) }")
		g.on("OnCancel", "func(id string) { cancelTransfer(id) }")
		g.on("OnReject", "func(rejected []kit.FileRejection) { showRejections(rejected) }")
		return "state := &widgets.UploadQueueState{}\nstate.Add([]device.File{device.NewMemoryFile(\"statement.csv\", \"text/csv\", []byte(\"date,amount\\n2026-01-01,12.50\"))}, 0, 0, 0, nil)\n" + g.call("UploadQueue", "UploadQueueOpts")
	})
}

func importWizardLab() *lab {
	params := events(nil, "OnCommit", "OnCancel", "OnMapping")
	return widgetLab("input", "importwizard", "ImportWizard", params, func(ctx context.Context, l *lab) h.Node {
		state := &widgets.ImportWizardState{Mappings: rx.NewEqual(map[string]string{"posted": "date", "value": "amount"}, nil), Rows: rx.NewEqual([]widgets.ImportRow{
			{ID: "row-1", Values: map[string]string{"date": "2026-01-04", "amount": "18.25"}},
			{ID: "row-2", Values: map[string]string{"date": "not-a-date", "amount": "6.00"}, Errors: map[string]kit.Text{"date": kit.Lit("Enter a date in YYYY-MM-DD format.")}},
			{ID: "row-3", Values: map[string]string{"date": "2026-01-04", "amount": "18.25"}, Duplicate: true, Included: true},
		}, nil)}
		return wide(widgets.ImportWizard(ctx, widgets.ImportWizardOpts{Common: demo(l), Label: kit.Lit("Review statement import"), State: state, Columns: []widgets.ImportColumn{
			{ID: "posted", Title: kit.Lit("Posted date"), Destinations: []widgets.ImportDestination{{ID: "date", Label: kit.Lit("Date"), Required: true}, {ID: "amount", Label: kit.Lit("Amount"), Required: true}}},
			{ID: "value", Title: kit.Lit("Value"), Destinations: []widgets.ImportDestination{{ID: "date", Label: kit.Lit("Date"), Required: true}, {ID: "amount", Label: kit.Lit("Amount"), Required: true}}},
		}, OnCommit: func(rows []widgets.ImportRow) {
			if l.b("onCommit") {
				l.logf("OnCommit(" + itoaLab(len(rows)) + " rows)")
			}
		},
			OnCancel: func() {
				if l.b("onCancel") {
					l.logf("OnCancel()")
				}
			},
			OnMapping: func(source, dest string) {
				if l.b("onMapping") {
					l.logf("OnMapping(" + source + " → " + dest + ")")
				}
			}}))
	}, func(t *rx.Track, l *lab) string {
		g := sourceFor(t, l)
		g.add("Label", "kit.Lit(\"Review statement import\")")
		g.add("State", "state")
		g.add("Columns", "columns")
		g.on("OnCommit", "func(rows []widgets.ImportRow) { saveRows(rows) }")
		g.on("OnCancel", "cancelDraft")
		g.on("OnMapping", "func(sourceID, destinationID string) { trackMapping(sourceID, destinationID) }")
		return "state := &widgets.ImportWizardState{Mappings: rx.NewEqual(map[string]string{\"posted\": \"date\", \"value\": \"amount\"}, nil), Rows: rx.NewEqual([]widgets.ImportRow{{ID: \"row-1\", Values: map[string]string{\"date\": \"2026-01-04\", \"amount\": \"18.25\"}}, {ID: \"row-2\", Values: map[string]string{\"date\": \"not-a-date\", \"amount\": \"6.00\"}, Errors: map[string]kit.Text{\"date\": kit.Lit(\"Enter a date in YYYY-MM-DD format.\")}}, {ID: \"row-3\", Values: map[string]string{\"date\": \"2026-01-04\", \"amount\": \"18.25\"}, Duplicate: true, Included: true}}, nil)}\ncolumns := []widgets.ImportColumn{{ID: \"posted\", Title: kit.Lit(\"Posted date\"), Destinations: []widgets.ImportDestination{{ID: \"date\", Label: kit.Lit(\"Date\"), Required: true}, {ID: \"amount\", Label: kit.Lit(\"Amount\"), Required: true}}}, {ID: \"value\", Title: kit.Lit(\"Value\"), Destinations: []widgets.ImportDestination{{ID: \"date\", Label: kit.Lit(\"Date\"), Required: true}, {ID: \"amount\", Label: kit.Lit(\"Amount\"), Required: true}}}}\n" + g.call("ImportWizard", "ImportWizardOpts")
	})
}

func itoaLab(n int) string { return strconv.Itoa(n) }

func uploadQueueRef() []refRow {
	return []refRow{
		{"Label", "kit.Text", "required", "Accessible name of the queue.", ""},
		{"State", "*widgets.UploadQueueState", "created inside", "Controlled accepted files, progress, status and stable retry identity.", ""},
		{"MaxConcurrent", "int", "1", "Maximum active transfers started by each Start call.", "parallel"},
		{"MaxFiles", "int", "0", "Maximum accepted files; zero is unlimited.", ""},
		{"MaxFileBytes", "int64", "0", "Maximum bytes per file; zero is unlimited.", ""},
		{"MaxTotalBytes", "int64", "0", "Maximum bytes per selection; zero is unlimited.", ""},
		{"ValidateFile", "func(device.File) kit.Text", "nil", "Rejects a file from metadata before it enters the queue.", ""},
		{"OnFiles", "func([]device.File)", "nil", "Accepted file handles; no contents are read by the widget.", "onFiles"},
		{"OnStart", "func(widgets.UploadItem)", "nil", "Application starts transfer work; no network runs in the widget.", "onStart"},
		{"OnCancel", "func(string)", "nil", "Stop the application's transfer context for this item ID.", "onCancel"},
		{"OnReject", "func([]kit.FileRejection)", "nil", "Reports per-file metadata rejections.", "onReject"},
	}
}

func importWizardRef() []refRow {
	return []refRow{
		{"Label", "kit.Text", "required", "Accessible name of the staged import.", ""},
		{"Columns", "[]widgets.ImportColumn", "none", "Source columns and selectable destination fields.", ""},
		{"State", "*widgets.ImportWizardState", "created inside", "Mappings, staged edits, navigation and one-shot commit state.", ""},
		{"PageSize", "int", "20", "Maximum number of staged rows shown in review.", ""},
		{"OnCommit", "func([]widgets.ImportRow)", "nil", "Called once with included, corrected, error-free rows.", "onCommit"},
		{"OnCancel", "func()", "nil", "Called after the draft is canceled; cancellation never commits.", "onCancel"},
		{"OnMapping", "func(sourceID, destinationID string)", "nil", "Reports an edited source-to-destination mapping.", "onMapping"},
	}
}
