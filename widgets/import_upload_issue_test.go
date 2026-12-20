//go:build !js || !wasm

package widgets

import (
	"context"
	"strconv"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/router"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"
	"github.com/monstercameron/GoWebFrameWerks/web/device"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func clickIssueButton(t *testing.T, dom *testkit.TestDOM, label string) {
	t.Helper()
	for _, button := range dom.QueryAll("button") {
		if button.Text() == label {
			button.Click()
			return
		}
	}
	t.Fatalf("button %q not found", label)
}

func TestUploadQueueValidationBoundedStartCancelAndRetry(t *testing.T) {
	state := &UploadQueueState{}
	bad := device.NewMemoryFile("large.csv", "text/csv", []byte("12345"))
	if rejected := state.Add([]device.File{bad}, 0, 4, 0, nil); len(rejected) != 1 || rejected[0].Code != kit.FileTooLarge {
		t.Fatalf("rejections %#v, want one oversized file", rejected)
	}
	files := []device.File{device.NewMemoryFile("a.csv", "text/csv", []byte("a")), device.NewMemoryFile("b.csv", "text/csv", []byte("b")), device.NewMemoryFile("c.csv", "text/csv", []byte("c"))}
	if rejected := state.Add(files, 0, 0, 0, nil); len(rejected) != 0 {
		t.Fatalf("rejections %#v, want none", rejected)
	}
	started := make([]UploadItem, 0, 3)
	state.Start(2, func(item UploadItem) { started = append(started, item) })
	if len(started) != 2 {
		t.Fatalf("started %d tasks, want bounded start of 2", len(started))
	}
	first := started[0]
	if !state.Cancel(first.ID, nil) || state.Finish(first, kit.Text{}) {
		t.Fatal("canceled task remained finishable")
	}
	if !state.Retry(first.ID) {
		t.Fatal("retry rejected a canceled task")
	}
	state.Finish(started[1], kit.Text{})
	state.Start(2, func(item UploadItem) { started = append(started, item) })
	if len(started) != 4 || started[2].ID != first.ID {
		t.Fatalf("started IDs after retry %#v, want retried ID %q in the first new slot", started[2:], first.ID)
	}
}

func TestUploadQueueSSRMarkup(t *testing.T) {
	state := &UploadQueueState{}
	state.Add([]device.File{device.NewMemoryFile("sample.csv", "text/csv", []byte("x"))}, 0, 0, 0, nil)
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return UploadQueue(withWidgetMessages(ctx), UploadQueueOpts{Common: kit.Common{Attrs: []h.Item{h.Attr("data-owner", "queue-test")}}, Label: kit.Lit("Uploads"), State: state})
	})
	if got := dom.QueryAll("[role='listitem']"); len(got) != 1 {
		t.Fatalf("rendered items %d, want 1", len(got))
	}
	if dom.ByLabel("Choose files") == nil {
		t.Fatal("file picker label missing")
	}
	if got := len(dom.QueryAll(`[data-owner="queue-test"]`)); got != 1 {
		t.Fatalf("queue custom attribute count %d, want 1", got)
	}
}

func TestImportWizardDraftControlsAndOneShotCommit(t *testing.T) {
	state := &ImportWizardState{Mappings: rx.NewEqual(map[string]string{"source": "date"}, nil), Rows: rx.NewEqual([]ImportRow{
		{ID: "one", Values: map[string]string{"date": "bad"}, Errors: map[string]kit.Text{"date": kit.Lit("Fix the date")}},
		{ID: "duplicate", Values: map[string]string{"date": "2026-01-04"}, Duplicate: true, Included: true},
	}, nil)}
	commits, cancels := 0, 0
	mux := router.New()
	mux.Handle("/", func(ctx context.Context, _ *router.Context) h.Node {
		return ImportWizard(ctx, ImportWizardOpts{Label: kit.Lit("Import"), State: state, Columns: []ImportColumn{{ID: "source", Title: kit.Lit("Date"), Destinations: []ImportDestination{{ID: "date", Label: kit.Lit("Date"), Required: true}}}},
			OnCommit: func(rows []ImportRow) {
				commits++
				if len(rows) != 1 || rows[0].Values["date"] != "2026-01-04" {
					t.Fatalf("committed rows %#v", rows)
				}
				rows[0].Values["date"] = "modified outside"
				rows[0].Errors["date"] = kit.Lit("external error")
			}, OnCancel: func() { cancels++ }})
	})
	dom := testkit.RoundTripHydrate(t, widgetTestApp(mux), "/")
	if got := state.MappingErrors([]ImportColumn{{ID: "source", Destinations: []ImportDestination{{ID: "date", Required: true}}}}); len(got) != 0 {
		t.Fatal("valid required mapping reported an error")
	}
	state.SetMapping("other", "date")
	if len(state.MappingErrors([]ImportColumn{{ID: "source"}, {ID: "other"}})) != 2 {
		t.Fatal("duplicate destination mapping was not reported for both columns")
	}
	state.SetMapping("other", "")
	state.Correct("one", "date", "2026-01-04")
	if !state.ExcludeDuplicate("duplicate") {
		t.Fatal("duplicate row was not excluded")
	}
	if got := len(state.Accepted()); got != 1 {
		t.Fatalf("accepted rows %d, want 1", got)
	}
	clickIssueButton(t, dom, "Continue")
	if state.Step.Peek() != 1 {
		t.Fatalf("step %d, want review step 1", state.Step.Peek())
	}
	clickIssueButton(t, dom, "Back")
	if state.Step.Peek() != 0 || state.Rows.Peek()[0].Values["date"] != "2026-01-04" || state.Mappings.Peek()["source"] != "date" {
		t.Fatal("back navigation lost mapping or corrected row")
	}
	clickIssueButton(t, dom, "Continue")
	clickIssueButton(t, dom, "Cancel import")
	if commits != 0 || cancels != 1 {
		t.Fatalf("commits %d, cancels %d, canceled %v after cancel; want 0, 1, true", commits, cancels, state.Canceled.Peek())
	}
	state.SetMapping("source", "")
	state.Back()
	if state.Correct("one", "date", "ignored") || state.ExcludeDuplicate("duplicate") || state.Mappings.Peek()["source"] != "date" || state.Step.Peek() != 1 {
		t.Fatal("canceled draft allowed a change")
	}
	clickIssueButton(t, dom, "Resume review")
	clickIssueButton(t, dom, "Finish")
	clickIssueButton(t, dom, "Finish")
	if got := state.Rows.Peek()[0]; got.Values["date"] != "2026-01-04" || len(got.Errors) != 0 {
		t.Fatalf("commit handler mutated draft %#v", got)
	}
	if state.Retry() || state.Correct("one", "date", "ignored") {
		t.Fatal("committed draft accepted a retry or correction")
	}
	if commits != 1 {
		t.Fatalf("commit calls %d, want exactly 1", commits)
	}
}

func TestImportWizardMappingErrorsIgnoreInvalidAndUnknownMappings(t *testing.T) {
	state := &ImportWizardState{Mappings: rx.NewEqual(map[string]string{
		"source":       "unknown-destination",
		"stale-source": "date",
	}, nil)}
	columns := []ImportColumn{{ID: "source", Destinations: []ImportDestination{{ID: "date", Required: true}}}}
	if got := state.MappingErrors(columns); len(got) != 1 || got["source"].Zero() {
		t.Fatalf("errors for invalid mapping and missing required destination = %#v, want a source error", got)
	}

	state.SetMapping("source", "date")
	if got := state.MappingErrors(columns); len(got) != 0 {
		t.Fatalf("errors with a valid mapping and stale extra mapping = %#v, want none", got)
	}
}

func TestImportWizardRequiredDestinationCannotBeSatisfiedByInvalidMapping(t *testing.T) {
	state := &ImportWizardState{Mappings: rx.NewEqual(map[string]string{"source": "not-date"}, nil)}
	columns := []ImportColumn{{ID: "source", Destinations: []ImportDestination{{ID: "date", Required: true}}}}
	if got := state.MappingErrors(columns); got["source"].Zero() {
		t.Fatalf("errors = %#v, want invalid mapping error while required date is unmapped", got)
	}
}

func TestImportWizardAndUploadQueueHydration(t *testing.T) {
	queue := &UploadQueueState{}
	queue.Add([]device.File{device.NewMemoryFile("sample.csv", "text/csv", []byte("date,amount"))}, 0, 0, 0, nil)
	mux := router.New()
	mux.Handle("/", func(ctx context.Context, _ *router.Context) h.Node {
		return UploadQueue(ctx, UploadQueueOpts{Label: kit.Lit("Uploads"), State: queue, OnStart: func(UploadItem) {}})
	})
	dom := testkit.RoundTripHydrate(t, widgetTestApp(mux), "/")
	if got := len(dom.QueryAll("[role='listitem']")); got != 1 {
		t.Fatalf("hydrated upload rows %d, want 1", got)
	}

	state := &ImportWizardState{Mappings: rx.NewEqual(map[string]string{"source": "date"}, nil), Rows: rx.NewEqual([]ImportRow{{ID: "row-1", Values: map[string]string{"date": "2026-01-04"}}}, nil)}
	mux = router.New()
	mux.Handle("/", func(ctx context.Context, _ *router.Context) h.Node {
		return ImportWizard(ctx, ImportWizardOpts{Common: kit.Common{Attrs: []h.Item{h.Attr("data-owner", "wizard-test")}}, Label: kit.Lit("Import"), State: state, Columns: []ImportColumn{{ID: "source", Title: kit.Lit("Date"), Destinations: []ImportDestination{{ID: "date", Label: kit.Lit("Date"), Required: true}}}}})
	})
	dom = testkit.RoundTripHydrate(t, widgetTestApp(mux), "/")
	if got := len(dom.QueryAll(`[data-owner="wizard-test"]`)); got != 1 {
		t.Fatalf("wizard custom attribute count %d, want 1", got)
	}
	clickIssueButton(t, dom, "Continue")
	if state.Step.Peek() != 1 {
		t.Fatalf("hydrated wizard step %d, want 1", state.Step.Peek())
	}
}

func BenchmarkMountedUploadProgress(b *testing.B) {
	for _, n := range []int{10, 500} {
		b.Run(strconv.Itoa(n), func(b *testing.B) {
			var state UploadQueueState
			files := make([]device.File, n)
			for i := range files {
				files[i].Name = "item.csv"
			}
			state.Add(files, 0, 0, 0, nil)
			var attempt UploadItem
			state.Start(1, func(item UploadItem) { attempt = item })
			dom := testkit.Mount(b, func(ctx context.Context) h.Node {
				return UploadQueue(ctx, UploadQueueOpts{State: &state, Label: kit.Lit("Uploads")})
			})
			if got := len(dom.QueryAll("progress")); got != n {
				b.Fatalf("got %d bars, want %d", got, n)
			}
			progress := 0
			b.ReportAllocs()
			for b.Loop() {
				progress = (progress + 1) % 101
				state.SetProgress(attempt, progress)
			}
		})
	}
}

func TestUploadPickerValidatesOnce(t *testing.T) {
	var state UploadQueueState
	var attempt UploadItem
	validated, accepted, rejected := 0, 0, 0
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return UploadQueue(ctx, UploadQueueOpts{
			Label: kit.Lit("Uploads"), State: &state, MaxFiles: 1,
			ValidateFile: func(device.File) kit.Text { validated++; return kit.Text{} },
			OnFiles:      func(files []device.File) { accepted += len(files) },
			OnReject:     func(items []kit.FileRejection) { rejected += len(items) },
			OnStart:      func(item UploadItem) { attempt = item },
		})
	})
	file := device.NewMemoryFile("a.csv", "text/csv", []byte("1"))
	input := func() *testkit.TestEl { return dom.QueryAll("input")[0] }
	input().SelectFiles(file)
	if validated != 1 || accepted != 1 {
		t.Fatalf("got %d validations and %d acceptances, want one each", validated, accepted)
	}
	input().SelectFiles(file)
	if rejected != 1 || accepted != 1 || !strings.Contains(dom.Text(), "Choose fewer files") {
		t.Fatalf("got %d rejections, %d accepted and %q, want one of each and count error", rejected, accepted, dom.Text())
	}
	clickIssueButton(t, dom, "Start queued files")
	state.SetProgress(attempt, 65)
	if got, _ := dom.QueryAll("progress")[0].Attr("value"); got != "65" {
		t.Fatalf("got progress %q, want 65", got)
	}
	state.Finish(attempt, kit.Lit("Offline"))
	if got, _ := dom.QueryAll("progress")[0].Attr("value"); got != "65" {
		t.Fatalf("got failed progress %q, want 65", got)
	}
	if !strings.Contains(dom.Text(), "Offline") {
		t.Fatalf("got %q, want failure detail", dom.Text())
	}
}

func TestFileDropReplacementAndSharedReset(t *testing.T) {
	reset := rx.New(uint64(0))
	var files []device.File
	var events []string
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return FileDrop(ctx, FileDropOpts{
			Common: kit.Common{ID: "reports", Description: kit.Lit("Reports only")}, Title: kit.Lit("Reports"), Multiple: true,
			Reset: reset, MaxFileBytes: 1,
			OnChange: func(n int) { events = append(events, strconv.Itoa(n)) },
			OnFiles:  func(items []device.File) { files = items; events = append(events, "files") },
			OnReject: func(items []kit.FileRejection) { events = append(events, "reject") },
		})
	})
	input := func() *testkit.TestEl { return dom.QueryAll("#reports-input")[0] }
	valid := device.NewMemoryFile("same.csv", "text/csv", nil)
	input().SelectFiles(valid, device.NewMemoryFile("same.csv", "text/csv", []byte("1")))
	if len(files) != 2 || files[0].Size != 0 || files[1].Size != 1 {
		t.Fatalf("got %v, want ordered, same-named files", files)
	}
	input().SelectFiles(valid, device.NewMemoryFile("bad.csv", "text/csv", []byte("12")))
	if len(files) != 0 || strings.Join(events, ",") != "2,files,0,files,reject" {
		t.Fatalf("got files %v events %v, want empty selection before rejection", files, events)
	}
	if got, _ := input().Attr("aria-describedby"); got != "reports-prompt reports-sum reports-desc reports-errors" {
		t.Fatalf("got %q, want prompt, summary, hint and error", got)
	}
	input().SelectFiles(valid)
	clickIssueButton(t, dom, "Clear")
	if len(files) != 0 || reset.Peek() != 0 {
		t.Fatalf("got %d files and reset %d, want only the local selection cleared", len(files), reset.Peek())
	}
	input().SelectFiles(valid)
	reset.Set(1)
	if len(files) != 0 || strings.Contains(dom.Text(), "bad.csv") {
		t.Errorf("got %v and %q after external reset, want an empty field", files, dom.Text())
	}
}
