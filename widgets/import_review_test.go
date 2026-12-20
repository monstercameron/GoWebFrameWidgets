//go:build !js || !wasm

package widgets

import (
	"context"
	"strconv"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/app"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/router"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func widgetTestApp(mux *router.Mux) *app.App {
	bundle := i18n.NewBundle("en")
	bundle.AddMessages("en", kit.CatalogEN())
	bundle.AddMessages("en", CatalogEN())
	return app.New(mux, app.WithI18n(i18n.Config{DefaultLocale: "en", Supported: []string{"en"}, Bundle: bundle}))
}

func TestImportMappingRequiredDestination(t *testing.T) {
	var state ImportWizardState
	state.SetMapping("posted", "date")
	errors := state.MappingErrors([]ImportColumn{
		{ID: "posted", Destinations: []ImportDestination{{ID: "date", Required: true}}},
		{ID: "value", Destinations: []ImportDestination{{ID: "amount", Required: true}}},
	})
	if len(errors) != 1 || errors["value"].Zero() {
		t.Fatalf("got errors %#v, want error on the unassigned amount column", errors)
	}
}

func TestImportReviewControlledRows(t *testing.T) {
	row := func(id, value string) ImportRow { return ImportRow{ID: id, Values: map[string]string{"date": value}} }
	state := &ImportWizardState{Step: rx.New(1), Page: rx.New(1),
		Mappings: rx.NewEqual(map[string]string{"posted": "date"}, nil)}
	state.SetRows([]ImportRow{row("one", "A"), row("two", "B"), row("three", "C")})
	mux := router.New()
	mux.Handle("/", func(ctx context.Context, _ *router.Context) h.Node {
		return ImportWizard(ctx, ImportWizardOpts{
			Label: kit.Lit("Import"), State: state, PageSize: 2,
			Columns: []ImportColumn{{ID: "posted", Title: kit.Lit("Posted"), Destinations: []ImportDestination{{ID: "date", Label: kit.Lit("Date"), Required: true}}}},
			ValidateCell: func(id, field, value string) kit.Text {
				if id != "three" || field != "date" {
					t.Fatalf("edited %s/%s, want three/date", id, field)
				}
				if value == "invalid" {
					return kit.Lit("Try again")
				}
				return kit.Text{}
			},
			OnCommit: func([]ImportRow) { t.Fatal("committed ineligible rows") },
		})
	})
	dom := testkit.RoundTripHydrate(t, widgetTestApp(mux), "/")
	check := func(values ...string) {
		t.Helper()
		fields := dom.QueryAll("tbody input")
		if len(fields) != len(values) {
			t.Fatalf("got %d cells, want %d", len(fields), len(values))
		}
		for i, v := range values {
			if got := fields[i].Value(); got != v {
				t.Errorf("cell %d got %q, want %q", i, got, v)
			}
		}
	}
	check("C")
	dom.QueryAll("tbody input")[0].Input("invalid")
	if got := len(state.Accepted()); got != 2 {
		t.Fatalf("got %d eligible rows, want 2", got)
	}
	state.SetRows([]ImportRow{state.Rows(rx.Untracked())[2], row("one", "D")})
	check("invalid", "D")
	if state.Page.Peek() != 0 {
		t.Fatal("page did not clamp after shrinking rows")
	}
	state.SetRows([]ImportRow{row("one", "E"), row("three", "F")})
	check("E", "F")
	dom.QueryAll("tbody input")[1].Input("valid")
	check("E", "valid")
	for _, message := range []string{"First failure", "Replacement failure"} {
		r := row("three", "valid")
		r.Errors = map[string]kit.Text{"date": kit.Lit(message)}
		state.SetRows([]ImportRow{r})
		if got := dom.QueryAll("tbody")[0].Text(); !strings.Contains(got, message) {
			t.Errorf("got %q, want message %q", got, message)
		}
		clickIssueButton(t, dom, "Finish")
	}
	for _, rows := range [][]ImportRow{nil, {row("", "A")}, {row("same", "A"), row("same", "B")}} {
		state.SetRows(rows)
		check()
		if len(state.Accepted()) != 0 {
			t.Fatal("ambiguous or empty batch accepted")
		}
		clickIssueButton(t, dom, "Finish")
	}
	state.SetRows([]ImportRow{row("three", "updated")})
	check("updated")
	state.SetMapping("posted", "")
	check()
	clickIssueButton(t, dom, "Finish")
}

func TestStepperAdvanceDisabled(t *testing.T) {
	index, blocked := rx.New(0), rx.New(true)
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Stepper(withWidgetMessages(ctx), StepperOpts{Label: kit.Lit("Steps"), Value: index, AdvanceDisabled: blocked.Get,
			Steps: []Step{{Title: kit.Lit("Start")}, {Title: kit.Lit("Review")}}, OnFinish: func() { t.Fatal("finished while blocked") }})
	})
	clickIssueButton(t, dom, "Continue")
	if index.Peek() != 0 {
		t.Fatal("advanced while blocked")
	}
	blocked.Set(false)
	clickIssueButton(t, dom, "Continue")
	if index.Peek() != 1 {
		t.Fatal("did not advance after unblocking")
	}
	blocked.Set(true)
	clickIssueButton(t, dom, "Finish")
	clickIssueButton(t, dom, "Back")
	if index.Peek() != 0 {
		t.Fatal("Back disabled while advance blocked")
	}
}

func BenchmarkImportEdit(b *testing.B) {
	for _, size := range []int{100, 10000} {
		b.Run(strconv.Itoa(size), func(b *testing.B) {
			rows := make([]ImportRow, size)
			for i := range rows {
				rows[i].ID = strconv.Itoa(i)
			}
			state := &ImportWizardState{Step: rx.New(1), Mappings: rx.NewEqual(map[string]string{"source": "value"}, nil)}
			state.SetRows(rows)
			mux := router.New()
			mux.Handle("/", func(ctx context.Context, _ *router.Context) h.Node {
				return ImportWizard(ctx, ImportWizardOpts{State: state, Label: kit.Lit("Import"), Columns: []ImportColumn{{ID: "source", Title: kit.Lit("Value"), Destinations: []ImportDestination{{ID: "value", Label: kit.Lit("Value")}}}}})
			})
			dom := testkit.RoundTripHydrate(b, widgetTestApp(mux), "/")
			if got := len(dom.QueryAll("tbody input")); got != 20 {
				b.Fatalf("got %d mounted cells, want 20", got)
			}
			b.ReportAllocs()
			i := 0
			for b.Loop() {
				i++
				state.Correct("0", "value", strconv.Itoa(i))
			}
		})
	}
}

func TestImportRowsIsolatedAndLocked(t *testing.T) {
	var state ImportWizardState
	input := []ImportRow{{ID: "one", Values: map[string]string{"date": "initial"}, Errors: map[string]kit.Text{"date": kit.Lit("bad date")}}}
	if !state.SetRows(input) {
		t.Fatal("valid draft refused")
	}
	input[0].Values["date"] = "mutated"
	delete(input[0].Errors, "date")
	row, ok := state.Row(rx.Untracked(), "one")
	if !ok || row.Values["date"] != "initial" || len(row.Errors) != 1 {
		t.Fatalf("load retained external maps: %#v", row)
	}
	row.Values["date"] = "changed by reader"
	delete(row.Errors, "date")
	rows := state.Rows(rx.Untracked())
	if rows[0].Values["date"] != "initial" || len(rows[0].Errors) != 1 {
		t.Fatalf("Row exposed internal data: %#v", rows)
	}
	rows[0].Values["date"] = "another change"
	delete(rows[0].Errors, "date")
	if len(state.Accepted()) != 0 {
		t.Fatal("snapshot mutation cleared the error")
	}
	if !state.Correct("one", "date", "valid") {
		t.Fatal("correction rejected")
	}
	if got := state.Accepted(); len(got) != 1 || got[0].Values["date"] != "valid" {
		t.Fatalf("got accepted %#v", got)
	}
	state.Cancel()
	if state.SetRows(nil) || len(state.Accepted()) != 1 {
		t.Fatal("canceled draft was replaced")
	}
	state.Retry()
	if state.SetRows([]ImportRow{{ID: "a"}, {ID: "a"}}) || len(state.Rows(rx.Untracked())) != 0 {
		t.Fatal("accepted duplicate keys or retained stale data")
	}
	if state.SetRows([]ImportRow{{ID: ""}}) || !state.badIDs.Peek() {
		t.Fatal("accepted blank key")
	}
	if !state.SetRows(nil) || state.badIDs.Peek() {
		t.Fatal("empty replacement left invalid ID state")
	}
}

func TestImportRowsTrackOnlyTheEditedKey(t *testing.T) {
	state := &ImportWizardState{Step: rx.New(1), Mappings: rx.NewEqual(map[string]string{"posted": "date"}, nil)}
	rows := make([]ImportRow, 10000)
	for i := range rows {
		rows[i].ID = strconv.Itoa(i)
	}
	rows[9999].Errors = map[string]kit.Text{"date": kit.Lit("invalid")}
	rows[9998].Duplicate = true
	rows[9998].Included = true
	state.SetRows(rows)
	reads := 0
	mux := router.New()
	mux.Handle("/", func(ctx context.Context, _ *router.Context) h.Node {
		return h.Div(h.Span(h.ID("observed"), h.Text(func(t *rx.Track) string {
			reads++
			r, ok := state.Row(t, "0")
			if !ok {
				return "missing"
			}
			return r.Values["date"]
		})), ImportWizard(ctx, ImportWizardOpts{State: state, Label: kit.Lit("Import"), PageSize: 2,
			Columns: []ImportColumn{{ID: "posted", Title: kit.Lit("Posted"), Destinations: []ImportDestination{{ID: "date", Label: kit.Lit("Date")}}}},
		}))
	})
	dom := testkit.RoundTripHydrate(t, widgetTestApp(mux), "/")
	check := func(text string) {
		t.Helper()
		if got := dom.QueryAll("[role=status]")[0].Text(); !strings.Contains(got, text) {
			t.Fatalf("got summary %q, want %q", got, text)
		}
		if n := len(dom.QueryAll("tbody input")); n != 2 {
			t.Fatalf("got %d cells, want 2", n)
		}
	}
	check("Accepted rows: 9999")
	initial := reads
	if !state.Correct("9999", "date", "corrected") {
		t.Fatal("off-page correction rejected")
	}
	check("Accepted rows: 10000")
	state.ExcludeDuplicate("9998")
	check("Excluded rows: 1")
	if reads != initial {
		t.Fatalf("read unrelated row %d times", reads-initial)
	}
	state.Page.Set(4999)
	if got := dom.QueryAll("tbody input")[1].Value(); got != "corrected" {
		t.Fatalf("got last value %q, want corrected", got)
	}
	state.Correct("0", "date", "first")
	if got := dom.QueryAll("#observed")[0].Text(); got != "first" {
		t.Fatalf("got observed %q, want first", got)
	}
	state.SetRows([]ImportRow{{ID: "new"}})
	if got := dom.QueryAll("#observed")[0].Text(); got != "missing" {
		t.Fatalf("removed row still visible: %q", got)
	}
	state.SetRows([]ImportRow{{ID: "0", Values: map[string]string{"date": "restored"}}, {ID: "new"}})
	if got := dom.QueryAll("#observed")[0].Text(); got != "restored" {
		t.Fatalf("reinserted row missing: %q", got)
	}
	check("Accepted rows: 2")
}
