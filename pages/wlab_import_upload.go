package pages

import (
	"context"
	"math"
	"strconv"
	"time"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/web/device"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
	"github.com/monstercameron/GoWebFrameWidgets/widgets"
)

func uploadQueueLab() *lab {
	params := events([]*param{
		choose("parallel", "MaxConcurrent", "2", "1", "2", "3"),
		content("maxFiles", "MaxFiles", "0"),
		content("maxFileBytes", "MaxFileBytes", "0"),
		content("maxTotalBytes", "MaxTotalBytes", "0"),
		toggle("validateFile", "ValidateFile", false),
	}, "OnFiles", "OnStart", "OnCancel", "OnReject")
	return widgetLab("data", "uploadqueue", "UploadQueue", params, func(ctx context.Context, l *lab) h.Node {
		state := &widgets.UploadQueueState{}
		state.Add([]device.File{device.NewMemoryFile("statement.csv", "text/csv", []byte("date,amount\n2026-01-01,12.50"))}, 0, 0, 0, nil)
		opts := widgets.UploadQueueOpts{Common: demo(l), Label: kit.Lit("Statement uploads"), State: state, MaxConcurrent: l.num("parallel"),
			MaxFiles: l.num("maxFiles"), MaxFileBytes: int64(l.num("maxFileBytes")), MaxTotalBytes: int64(l.num("maxTotalBytes")),
			OnFiles: func(files []device.File) {
				if l.b("onFiles") {
					l.logf("OnFiles(" + itoaLab(len(files)) + ")")
				}
			},
			OnStart: func(item widgets.UploadItem) {
				state.SetProgress(item, 50)
				l.logf("OnStart(" + item.ID + ")")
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
			}}
		if !l.b("onStart") {
			opts.OnStart = nil
		}
		if l.b("validateFile") {
			opts.ValidateFile = validateCSV
		}
		return wide(widgets.UploadQueue(ctx, opts))
	}, func(t *rx.Track, l *lab) string {
		g := sourceFor(t, l)
		g.add("Label", "kit.Lit(\"Statement uploads\")")
		g.add("State", "state")
		g.number("parallel", "MaxConcurrent", "1")
		for _, field := range []struct{ key, name string }{{"maxFiles", "MaxFiles"}, {"maxFileBytes", "MaxFileBytes"}, {"maxTotalBytes", "MaxTotalBytes"}} {
			if n, err := strconv.ParseInt(g.val(field.key), 10, 64); err == nil && n > 0 {
				g.add(field.name, strconv.FormatInt(n, 10))
			}
		}
		if g.has("validateFile") {
			g.add("ValidateFile", csvValidatorCode)
		}
		g.on("OnFiles", "func(files []device.File) { showSelected(files) }")
		g.on("OnStart", "func(item widgets.UploadItem) { state.SetProgress(item, 50) /* simulated transfer */ }")
		g.on("OnCancel", "func(id string) { cancelTransfer(id) }")
		g.on("OnReject", "func(rejected []kit.FileRejection) { showRejections(rejected) }")
		return "state := &widgets.UploadQueueState{}\nstate.Add([]device.File{device.NewMemoryFile(\"statement.csv\", \"text/csv\", []byte(\"date,amount\\n2026-01-01,12.50\"))}, 0, 0, 0, nil)\n" + g.call("UploadQueue", "UploadQueueOpts")
	})
}

func validateStatementCell(_, field, value string) kit.Text {
	switch field {
	case "date":
		if _, err := time.Parse(time.DateOnly, value); err != nil {
			return kit.Msg("lab.import.invalid")
		}
	case "amount":
		if n, err := strconv.ParseFloat(value, 64); err != nil || math.IsNaN(n) || math.IsInf(n, 0) {
			return kit.Msg("kit.currency.invalid")
		}
	}
	return kit.Text{}
}

func importWizardLab() *lab {
	params := events([]*param{content("pageSize", "PageSize", "2"), toggle("large", "10,000 sample rows", false), toggle("validateCell", "ValidateCell", true)}, "OnCommit", "OnCancel", "OnMapping")
	return widgetLab("input", "importwizard", "ImportWizard", params, func(ctx context.Context, l *lab) h.Node {
		state := &widgets.ImportWizardState{Mappings: rx.NewEqual(map[string]string{"posted": "date", "value": "amount"}, nil)}
		rows := []widgets.ImportRow{
			{ID: "row-1", Values: map[string]string{"date": "2026-01-04", "amount": "18.25"}},
			{ID: "row-2", Values: map[string]string{"date": "not-a-date", "amount": "6.00"}, Errors: map[string]kit.Text{"date": kit.Msg("lab.import.invalid")}},
			{ID: "row-3", Values: map[string]string{"date": "2026-01-04", "amount": "18.25"}, Duplicate: true, Included: true},
		}
		if l.b("large") {
			for i := len(rows) + 1; i <= 10000; i++ {
				rows = append(rows, widgets.ImportRow{ID: "row-" + strconv.Itoa(i), Values: map[string]string{"date": "2026-01-05", "amount": "8.00"}})
			}
		}
		state.SetRows(rows)
		o := widgets.ImportWizardOpts{Common: demo(l), PageSize: l.num("pageSize"), Label: kit.Msg("lab.import.title"), State: state, Columns: []widgets.ImportColumn{
			{ID: "posted", Title: kit.Msg("lab.import.posted"), Destinations: []widgets.ImportDestination{{ID: "date", Label: kit.Msg("lab.import.date"), Required: true}, {ID: "amount", Label: kit.Msg("lab.bills.amount"), Required: true}}},
			{ID: "value", Title: kit.Msg("lab.import.value"), Destinations: []widgets.ImportDestination{{ID: "date", Label: kit.Msg("lab.import.date"), Required: true}, {ID: "amount", Label: kit.Msg("lab.bills.amount"), Required: true}}},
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
			}}
		if !l.b("onCommit") {
			o.OnCommit = nil
		}
		if l.b("validateCell") {
			o.ValidateCell = validateStatementCell
		}
		return wide(widgets.ImportWizard(ctx, o))
	}, func(t *rx.Track, l *lab) string {
		g := sourceFor(t, l)
		g.add("Label", "kit.Lit(\"Review statement import\")")
		g.add("State", "state")
		g.add("Columns", "columns")
		if n, err := strconv.Atoi(g.val("pageSize")); err == nil && n > 0 {
			g.add("PageSize", strconv.Itoa(n))
		}
		if g.has("validateCell") {
			g.add("ValidateCell", `func(_, field, value string) kit.Text {
		switch field {
		case "date":
			if _, err := time.Parse(time.DateOnly, value); err != nil { return kit.Lit("Enter a date in YYYY-MM-DD format.") }
		case "amount":
			if n, err := strconv.ParseFloat(value, 64); err != nil || math.IsNaN(n) || math.IsInf(n, 0) { return kit.Msg("kit.currency.invalid") }
		}
		return kit.Text{}
	}`)
		}
		g.on("OnCommit", "func(rows []widgets.ImportRow) { saveRows(rows) }")
		g.on("OnCancel", "cancelDraft")
		g.on("OnMapping", "func(sourceID, destinationID string) { trackMapping(sourceID, destinationID) }")
		setup := `state := &widgets.ImportWizardState{Mappings: rx.NewEqual(map[string]string{"posted": "date", "value": "amount"}, nil)}
rows := []widgets.ImportRow{
	{ID: "row-1", Values: map[string]string{"date": "2026-01-04", "amount": "18.25"}},
	{ID: "row-2", Values: map[string]string{"date": "not-a-date", "amount": "6.00"}, Errors: map[string]kit.Text{"date": kit.Lit("Enter a date in YYYY-MM-DD format.")}},
	{ID: "row-3", Values: map[string]string{"date": "2026-01-04", "amount": "18.25"}, Duplicate: true, Included: true},
}
`
		if g.has("large") {
			setup += `for i := len(rows)+1; i <= 10000; i++ {
	rows = append(rows, widgets.ImportRow{ID: "row-" + strconv.Itoa(i), Values: map[string]string{"date": "2026-01-05", "amount": "8.00"}})
}
`
		}
		return setup + `state.SetRows(rows)
destinations := []widgets.ImportDestination{
	{ID: "date", Label: kit.Lit("Date"), Required: true},
	{ID: "amount", Label: kit.Lit("Amount"), Required: true},
}
columns := []widgets.ImportColumn{
	{ID: "posted", Title: kit.Lit("Posted date"), Destinations: destinations},
	{ID: "value", Title: kit.Lit("Value"), Destinations: destinations},
}
` + g.call("ImportWizard", "ImportWizardOpts")
	})
}

func itoaLab(n int) string { return strconv.Itoa(n) }

func uploadQueueRef() []refRow {
	return []refRow{
		{"Label", "kit.Text", "required", "Accessible name of the queue.", ""},
		{"State", "*widgets.UploadQueueState", "created inside", "Controlled accepted files, progress, status and stable retry identity.", ""},
		{"MaxConcurrent", "int", "1", "Maximum active transfers started by each Start call.", "parallel"},
		{"MaxFiles", "int", "0", "Maximum retained files including canceled rows. Remove a row to free capacity.", "maxFiles"},
		{"MaxFileBytes", "int64", "0", "Maximum bytes per file. Zero is unlimited.", "maxFileBytes"},
		{"MaxTotalBytes", "int64", "0", "Maximum combined bytes of all retained files. Zero is unlimited.", "maxTotalBytes"},
		{"ValidateFile", "func(device.File) kit.Text", "nil", "Validates metadata once per file. The lab accepts CSV names.", "validateFile"},
		{"OnFiles", "func([]device.File)", "nil", "Accepted file handles; no contents are read by the widget.", "onFiles"},
		{"OnStart", "func(widgets.UploadItem)", "nil", "Pass this attempt to SetProgress and Finish. The lab simulates 50% progress.", "onStart"},
		{"OnCancel", "func(string)", "nil", "Stop the application's transfer context for this item ID.", "onCancel"},
		{"OnReject", "func([]kit.FileRejection)", "nil", "Reports per-file metadata rejections.", "onReject"},
	}
}

func importWizardRef() []refRow {
	return []refRow{
		{"Label", "kit.Text", "required", "Accessible name of the staged import.", ""},
		{"Columns", "[]widgets.ImportColumn", "none", "Source columns and selectable destination fields.", ""},
		{"State", "*widgets.ImportWizardState", "created inside", "Call SetRows with unique row IDs. Read one draft with Row or take a snapshot with Rows.", ""},
		{"PageSize", "int", "20", "Maximum number of staged rows shown in review.", "pageSize"},
		{"ValidateCell", "func(rowID, fieldID, value string) kit.Text", "nil", "Checks each edit. Return a translated problem to keep the row out of the commit.", "validateCell"},
		{"OnCommit", "func([]widgets.ImportRow)", "nil", "Called once with included, corrected, error-free rows.", "onCommit"},
		{"OnCancel", "func()", "nil", "Called after the draft is canceled; cancellation never commits.", "onCancel"},
		{"OnMapping", "func(sourceID, destinationID string)", "nil", "Reports an edited source-to-destination mapping.", "onMapping"},
	}
}
