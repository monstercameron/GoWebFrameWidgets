//go:build !js || !wasm

package widgets

import (
	"context"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/app"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/router"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func TestReviewQueueStagesFieldDecisionRejectsAndRetriesSave(t *testing.T) {
	items := []ReviewCandidate{
		{ID: "a", Label: kit.Lit("Candidate A"), Versions: []ReviewVersion{
			{ID: "local", Label: kit.Lit("Local"), Fields: map[string]string{"Name": "Sensitive local name"}},
			{ID: "remote", Label: kit.Lit("Remote"), Fields: map[string]string{"Name": "Sensitive remote name"}},
			{ID: "audited", Label: kit.Lit("Audited"), Fields: map[string]string{"Name": "Sensitive audited name"}},
		}},
		{ID: "b", Label: kit.Lit("Candidate B"), Versions: []ReviewVersion{{ID: "only", Fields: map[string]string{"Name": "Second"}}}},
		{ID: "c", Label: kit.Lit("Candidate C"), Versions: []ReviewVersion{{ID: "only", Fields: map[string]string{"Name": "Third"}}}},
	}
	decisions := rx.NewEqual(map[string]ReviewDecision{}, reviewDecisionsEqual)
	selected := rx.NewEqual([]string{}, slices.Equal[[]string])
	active := rx.New("a")
	saves, rejected := 0, ""
	var saved []ReviewRecord
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return ReviewQueue(ctx, ReviewQueueOpts{Common: kit.Common{ID: "review"}, Label: kit.Lit("Review queue"), Items: items,
			ActiveID: active, Decisions: decisions, Selected: selected, RequireConfirm: true, SaveError: kit.Lit("Save did not complete; retry."),
			OnReject: func(record ReviewRecord) { rejected = record.Candidate.ID },
			OnSave: func(records []ReviewRecord) bool {
				saves++
				saved = records
				return saves > 1
			}})
	})
	if html := dom.HTML(); !strings.Contains(html, "Sensitive local name") || !strings.Contains(html, `role="listbox"`) {
		t.Fatalf("got comparison markup %q, want the field comparison and named review list", html)
	}

	// Choose the third source, reject the current candidate, and verify roving
	// focus lands on the next candidate while the per-field choice is retained.
	dom.QueryAll("#review [aria-pressed]")[2].Click()
	dom.QueryAll("#review-skip")[0].Click() // Skip forward from the first candidate.
	if got := dom.FocusedID(); got != "review-row-1" || active.Peek() != "b" {
		t.Fatalf("focus after skip %q and active ID %q, want review-row-1 and b", got, active.Peek())
	}
	if html := dom.HTML(); !strings.Contains(html, "Second") || strings.Contains(html, "Sensitive local name") {
		t.Fatal("comparison did not follow the active ID")
	}
	dom.QueryAll("#review-previous")[0].Click() // Return to the candidate and keep its uncommitted choice.
	if got := dom.FocusedID(); got != "review-row-0" || active.Peek() != "a" {
		t.Fatalf("focus after previous %q and active ID %q, want review-row-0 and a; DOM %q", got, active.Peek(), dom.HTML())
	}
	if pressed, _ := dom.QueryAll("#review [aria-pressed]")[2].Attr("aria-pressed"); pressed != "true" {
		t.Fatal("previous lost staged choice")
	}
	dom.QueryAll("#review-reject")[0].Click()
	if got := rejected; got != "a" {
		t.Fatalf("rejected %q, want candidate a", got)
	}
	if got := decisions.Peek()["a"].Fields["Name"]; got != "audited" {
		t.Fatalf("staged field source %q, want audited", got)
	}
	if got := dom.FocusedID(); got != "review-row-1" {
		t.Fatalf("focus %q, want the remaining candidate row review-row-1", got)
	}

	// Confirmation gates the host call. A failed attempt preserves all choices
	// so a subsequent save submits the identical decision snapshot.
	dom.QueryAll("#review-save")[0].Click()
	if saves != 0 {
		t.Fatalf("save calls before confirmation %d, want 0", saves)
	}
	dom.QueryAll("#review-save")[0].Click()
	if saves != 1 || decisions.Peek()["a"].Action != ReviewReject || !strings.Contains(dom.HTML(), "Save did not complete") {
		t.Fatalf("after failed save: calls %d, decisions %#v, html %q", saves, decisions.Peek(), dom.HTML())
	}
	dom.QueryAll("#review-save")[0].Click()
	dom.QueryAll("#review-save")[0].Click()
	if saves != 2 || len(saved) != 1 || saved[0].Decision.Fields["Name"] != "audited" {
		t.Fatalf("retry calls %d and records %#v, want same staged rejection and field source", saves, saved)
	}
}

func TestReviewQueueZeroValuesAndMultiSelection(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node { return ReviewQueue(ctx, ReviewQueueOpts{}) })
	if html := dom.HTML(); !strings.Contains(html, "No data") && !strings.Contains(html, "Nothing to show") {
		t.Fatalf("got empty queue %q, want an empty state", html)
	}
	selected := rx.NewEqual([]string{}, slices.Equal[[]string])
	var rejected []string
	dom = testkit.Mount(t, func(ctx context.Context) h.Node {
		return ReviewQueue(ctx, ReviewQueueOpts{Common: kit.Common{ID: "multi"}, Selected: selected, OnReject: func(record ReviewRecord) {
			rejected = append(rejected, record.Candidate.ID)
		}, Items: []ReviewCandidate{
			{ID: "one", Label: kit.Lit("One")}, {ID: "two", Label: kit.Lit("Two")},
		}})
	})
	rows := dom.QueryAll(`#multi [role="option"]`)
	rows[1].Click()
	rows[0].Click()
	if got := len(selected.Peek()); got != 2 {
		t.Fatalf("selected %d candidates, want 2", got)
	}
	dom.QueryAll("#multi-reject")[0].Click()
	if got := strings.Join(rejected, ","); got != "one,two" {
		t.Fatalf("multi-selection rejected %q, want both selected candidates in queue order", got)
	}
	rows = dom.QueryAll(`#multi [role="option"]`)
	rows[0].KeyDown("End")
	if got := dom.FocusedID(); got != "multi-row-1" {
		t.Fatalf("keyboard focus %q, want multi-row-1", got)
	}
}

func TestReviewQueueSSRHydrationAndContrast(t *testing.T) {
	mux := router.New()
	mux.Handle("/", func(ctx context.Context, _ *router.Context) h.Node {
		return ReviewQueue(ctx, ReviewQueueOpts{Common: kit.Common{ID: "review-ssr", Mode: rx.Const("contrast")},
			Label: kit.Lit("Synthetic reviews"), Items: []ReviewCandidate{{ID: "record", Label: kit.Lit("Synthetic record"), Versions: []ReviewVersion{
				{ID: "one", Label: kit.Lit("First source"), Fields: map[string]string{"Name": "Example A"}},
				{ID: "two", Label: kit.Lit("Second source"), Fields: map[string]string{"Name": "Example B"}},
			}}}})
	})
	a := app.New(mux)
	ssr := testkit.RenderSSR(t, a, "/")
	if !strings.Contains(ssr.HTML, "Example A") || !strings.Contains(ssr.HTML, "Example B") || !strings.Contains(ssr.HTML, `aria-label="Synthetic reviews"`) {
		t.Fatalf("SSR markup %q does not contain the comparison and accessible name", ssr.HTML)
	}
	dom := testkit.RoundTripHydrate(t, a, "/")
	if got := len(dom.QueryAll(`#review-ssr [role="option"]`)); got != 1 {
		t.Fatalf("hydrated candidate rows %d, want 1", got)
	}
	if got := len(dom.QueryAll(`[data-theme="contrast"]`)); got != 1 {
		t.Fatalf("contrast wrappers %d, want 1", got)
	}
}

func TestReviewQueueCatalogAndSensitiveAnnouncement(t *testing.T) {
	english, spanish, arabic := ReviewQueueCatalog("en"), ReviewQueueCatalog("es"), ReviewQueueCatalog("ar")
	if len(english) == 0 || len(english) != len(spanish) || len(english) != len(arabic) {
		t.Fatalf("catalogue sizes en/es/ar = %d/%d/%d, want equal non-empty catalogues", len(english), len(spanish), len(arabic))
	}
	for key := range english {
		if spanish[key] == "" || arabic[key] == "" {
			t.Errorf("catalogue key %q is missing a Spanish or Arabic value", key)
		}
	}
	item := []ReviewCandidate{{ID: "private", Label: kit.Lit("Private record"), Versions: []ReviewVersion{
		{ID: "one", Label: kit.Lit("First source"), Fields: map[string]string{"Name": "Secret alpha"}},
		{ID: "two", Label: kit.Lit("Second source"), Fields: map[string]string{"Name": "Secret beta"}},
	}}}
	quiet := testkit.Mount(t, func(ctx context.Context) h.Node {
		return ReviewQueue(ctx, ReviewQueueOpts{Common: kit.Common{ID: "quiet"}, Label: kit.Lit("Private review"), Items: item})
	})
	if strings.Contains(quiet.HTML(), `aria-label="First source for Name: Secret alpha"`) || strings.Contains(quiet.HTML(), `aria-live="polite"`) {
		t.Fatalf("sensitive detail was announced by default: %q", quiet.HTML())
	}
	announced := testkit.Mount(t, func(ctx context.Context) h.Node {
		return ReviewQueue(ctx, ReviewQueueOpts{Common: kit.Common{ID: "announced"}, Label: kit.Lit("Private review"), Items: item, AnnounceChanges: true})
	})
	if !strings.Contains(announced.HTML(), `aria-label="First source for Name: Secret alpha"`) {
		t.Fatalf("explicit detail announcement is missing: %q", announced.HTML())
	}
}

func BenchmarkReviewChoice(b *testing.B) {
	for _, n := range []int{10, 500} {
		b.Run(strconv.Itoa(n), func(b *testing.B) {
			items := make([]ReviewCandidate, n)
			staged := make(map[string]ReviewDecision, n)
			for i := range items {
				id := strconv.Itoa(i)
				items[i] = ReviewCandidate{ID: id, Label: kit.Lit(id), Versions: []ReviewVersion{
					{ID: "a", Fields: map[string]string{"field": "first"}},
					{ID: "b", Fields: map[string]string{"field": "second"}},
				}}
				if i > 0 {
					staged[id] = ReviewDecision{Action: ReviewMerge, Fields: map[string]string{"field": "a"}}
				}
			}
			mux := router.New()
			mux.Handle("/", func(ctx context.Context, _ *router.Context) h.Node {
				return ReviewQueue(ctx, ReviewQueueOpts{Items: items, Label: kit.Lit("Review"), Decisions: rx.NewEqual(staged, nil), AnnounceChanges: true, OnSave: func([]ReviewRecord) bool { return true }})
			})
			dom := testkit.RoundTripHydrate(b, widgetTestApp(mux), "/")
			choices := dom.QueryAll("[aria-pressed]")
			if len(choices) != 2 {
				b.Fatalf("got %d choices, want 2", len(choices))
			}
			b.ReportAllocs()
			i := 0
			for b.Loop() {
				choices[i%2].Click()
				i++
			}
		})
	}
}

func TestReviewQueuePreservesDraftAndRechecksConfirmation(t *testing.T) {
	active := rx.New("gone")
	disabled := rx.New(false)
	decisions := rx.NewEqual(map[string]ReviewDecision{"other": {Action: ReviewReject}}, nil)
	items := []ReviewCandidate{
		{ID: "a", Versions: []ReviewVersion{{ID: "one", Fields: map[string]string{"Code": "private"}}}},
		{ID: "b", Versions: []ReviewVersion{{ID: "one", Fields: map[string]string{"Name": "B"}}, {ID: "two", Fields: map[string]string{"Extra": "Added"}}}},
	}
	saves := 0
	mux := router.New()
	mux.Handle("/", func(ctx context.Context, _ *router.Context) h.Node {
		return ReviewQueue(ctx, ReviewQueueOpts{Common: kit.Common{ID: "inbox", Disabled: disabled.Get}, Label: kit.Lit("Inbox"), Items: items, ActiveID: active, Decisions: decisions, RequireConfirm: true, AnnounceChanges: true,
			FormatValue: func(field, value string) kit.Text {
				if field == "Code" {
					return kit.Lit("***")
				}
				return kit.Lit(value)
			},
			OnSave: func(records []ReviewRecord) bool {
				saves++
				if len(records) != 1 || records[0].Candidate.ID != "b" || records[0].Decision.Fields["Extra"] != "two" {
					t.Fatalf("got %#v, want only b with extra field from two", records)
				}
				records[0].Candidate.ID = "a"
				records[0].Candidate.Versions[0].Fields["Name"] = "mutated"
				return true
			}})
	})
	dom := testkit.RoundTripHydrate(t, widgetTestApp(mux), "/")
	if active.Peek() != "a" || strings.Contains(dom.HTML(), "private") || !strings.Contains(dom.HTML(), "***") {
		t.Fatal("invalid active ID or formatter did not mask raw content")
	}
	field := dom.QueryAll("[aria-pressed]")[0]
	disabled.Set(true)
	field.Click()
	dom.QueryAll("#inbox-row-1")[0].Click()
	if active.Peek() != "a" || len(decisions.Peek()) != 1 {
		t.Fatal("disabled queue changed draft")
	}
	disabled.Set(false)
	field.Click()
	active.Set("b")
	if got := len(dom.QueryAll("[aria-pressed]")); got != 2 {
		t.Fatalf("got %d choices, want only two present values", got)
	}
	dom.QueryAll("#inbox-merge")[0].Click()
	save := dom.QueryAll("#inbox-save")[0]
	save.Click()
	next := copyReviewDecisions(decisions.Peek())
	next["b"] = ReviewDecision{Action: ReviewMerge, Fields: map[string]string{"Extra": "two"}}
	decisions.Set(next)
	save.Click()
	if saves != 0 {
		t.Fatal("external changes bypassed confirmation")
	}
	save.Click()
	left := decisions.Peek()
	if saves != 1 || len(left) != 2 || left["other"].Action != ReviewReject || left["a"].Fields["Code"] != "one" || items[1].Versions[0].Fields["Name"] != "B" {
		t.Fatalf("got saves %d remaining %#v", saves, left)
	}
	if got := dom.FocusedID(); got != "inbox-row-0" {
		t.Fatalf("focus %q, want first unfinished row", got)
	}
	active.Set("missing")
	if active.Peek() != "a" {
		t.Fatal("stale selection left no tab stop")
	}
}
