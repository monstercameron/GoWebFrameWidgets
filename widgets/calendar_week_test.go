//go:build !js || !wasm

package widgets

import (
	"context"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/a11y"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// weekCalendar shows December 2026 with a summary that names the first date of each week.
func weekCalendar(monday bool, summary bool) func(context.Context) h.Node {
	return func(ctx context.Context) h.Node {
		o := CalendarOpts{Label: kit.Lit("Money"), Month: rx.New("2026-12-01"), Monday: monday}
		if summary {
			o.WeekContent = func(_ context.Context, first a11y.CalendarDate) h.Node { return h.T(first.ISO()) }
		}
		return Calendar(ctx, o)
	}
}

func TestCalendarWeekColumnAddsASummaryPerWeek(t *testing.T) {
	dom := testkit.Mount(t, weekCalendar(false, true))
	if got := len(dom.QueryAll("th")); got != 8 {
		t.Fatalf("got %d header cells, want 7 days and the week header", got)
	}
	if got := len(dom.QueryAll("[data-week-part=cell]")); got != 6 {
		t.Fatalf("got %d week summaries, want one per week of the month grid (6)", got)
	}
	if got := len(dom.QueryAll("[data-week-part=line]")); got != 6 {
		t.Fatalf("got %d phone lines, want one per week (6)", got)
	}
	if got := dom.QueryAll("[data-week-part=cell]")[0].Text(); got != "2026-11-29" {
		t.Errorf("first week summary = %q, want the first date of its row, 2026-11-29 (Sunday first)", got)
	}
	if got := dom.QueryAll("[data-week-part=line-cell]")[0].Text(); got != "2026-11-29" {
		t.Errorf("first phone line = %q, want the same summary", got)
	}
	if got := dom.QueryAll("[data-week-part=head]")[0].Text(); got != "Week" {
		t.Errorf("week header = %q, want the default %q", got, "Week")
	}
}

func TestCalendarWeekSummaryIsNotADay(t *testing.T) {
	dom := testkit.Mount(t, weekCalendar(false, true))
	if got := len(dom.QueryAll("[role=gridcell]")); got != 42 {
		t.Errorf("got %d gridcells, want 42 days: the summary is not a day", got)
	}
	if got := len(dom.QueryAll("[role=rowheader]")); got != 12 {
		t.Errorf("got %d row headers, want the summary of each week on desktop and on phones", got)
	}
	for _, cell := range dom.QueryAll("[data-week-part=cell]") {
		if _, ok := cell.Attr("data-date"); ok {
			t.Errorf("summary %q carries a date, want none", cell.Text())
		}
		if _, ok := cell.Attr("tabindex"); ok {
			t.Errorf("summary %q takes a tab stop, want none", cell.Text())
		}
	}
}

func TestCalendarWeekStartsOnTheFirstDayOfTheRow(t *testing.T) {
	dom := testkit.Mount(t, weekCalendar(true, true))
	if got := dom.QueryAll("[data-week-part=cell]")[0].Text(); got != "2026-11-30" {
		t.Errorf("with Monday first, first summary = %q, want 2026-11-30", got)
	}
}

func TestCalendarWithoutWeekContentIsUnchanged(t *testing.T) {
	dom := testkit.Mount(t, weekCalendar(false, false))
	if got := len(dom.QueryAll("th")); got != 7 {
		t.Errorf("got %d header cells, want the 7 days alone", got)
	}
	if got := len(dom.QueryAll("[data-week-part]")); got != 0 {
		t.Errorf("got %d week parts, want none", got)
	}
	if got := len(dom.QueryAll("[data-week-summary]")); got != 0 {
		t.Errorf("got %d week-summary markers, want none", got)
	}
}

func TestCalendarWeekLabelNeedsWeekContent(t *testing.T) {
	label := CalendarOpts{Label: kit.Lit("Money"), WeekLabel: kit.Lit("Total")}
	if got := label.problems(); len(got) == 0 {
		t.Error("WeekLabel without WeekContent: got no problem, want one")
	}
}
