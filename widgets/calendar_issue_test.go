//go:build !js || !wasm

package widgets

import (
	"context"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/a11y"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func TestCalendarClearAndFormattedPopupLabel(t *testing.T) {
	value := rx.New("2024-02-29")
	changes := []string{}
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Calendar(ctx, CalendarOpts{
			Label: kit.Lit("Review date"), Value: value, Popup: true, Clearable: true,
			ClearLabel: kit.Lit("Remove date"), Placement: a11y.Top,
			FormatDate: func(context.Context, a11y.CalendarDate) kit.Text { return kit.Lit("Leap day") },
			OnChange:   func(date string) { changes = append(changes, date) },
		})
	})
	if !strings.Contains(dom.Text(), "Leap day") {
		t.Fatalf("got %q, want formatted trigger label", dom.Text())
	}
	value.Set("")
	selected := dom.QueryAll(`[aria-selected="true"]`)
	if len(selected) != 0 {
		t.Fatalf("got %d selected cells after external clear, want none", len(selected))
	}
	if len(changes) != 0 {
		t.Fatalf("got changes %v after external clear, want none", changes)
	}
	value.Set("2024-02-29")
	button := dom.QueryAll(`button`)
	button[0].Click()
	button = dom.QueryAll(`button`)
	button[len(button)-1].Click()
	if value.Peek() != "" || len(changes) != 1 || changes[0] != "" {
		t.Fatalf("got value %q and changes %v after clear, want empty and one empty change", value.Peek(), changes)
	}
}

func TestDateRangeRejectsWeekendAndUsesInclusiveDays(t *testing.T) {
	for _, tc := range []struct {
		name       string
		start, end string
		minDays    int
		want       RangeError
	}{
		{name: "weekend crossing", start: "2026-12-18", end: "2026-12-21", want: RangeCrossesOffDay},
		{name: "inclusive minimum across DST boundary", start: "2026-03-06", end: "2026-03-09", minDays: 5, want: RangeTooShort},
	} {
		t.Run(tc.name, func(t *testing.T) {
			start, end := rx.New(tc.start), rx.New("")
			var rejected RangeError
			dom := testkit.Mount(t, func(ctx context.Context) h.Node {
				return DateRangePicker(ctx, DateRangePickerOpts{
					Label: kit.Lit("Period"), Start: start, End: end, MinDays: tc.minDays,
					Off:            func(d a11y.CalendarDate) bool { return d.Weekday() == 0 || d.Weekday() == 6 },
					ExcludeOffDays: true, OnInvalidRange: func(_, _ string, reason RangeError) { rejected = reason },
				})
			})
			dom.QueryAll(`[data-date="` + tc.end + `"]`)[0].Click()
			if rejected != tc.want || end.Peek() != "" {
				t.Fatalf("got reason %q and end %q, want %q and pending end", rejected, end.Peek(), tc.want)
			}
		})
	}
}

func TestCalendarControlledMonthAndAgendaKeepSelection(t *testing.T) {
	month := rx.New("2024-02-01")
	value := rx.New("2024-02-29")
	view := rx.New(CalendarAgenda)
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Calendar(ctx, CalendarOpts{
			Label: kit.Lit("Schedule"), Month: month, Value: value, View: view,
			Events: []CalendarEvent{{ID: "a", Date: "2024-02-29", Label: kit.Lit("Leap review")}, {ID: "b", Date: "2024-02-29", Label: kit.Lit("Second review")}},
			Today:  &a11y.CalendarDate{Year: 2024, Month: 2, Day: 29},
		})
	})
	if !strings.Contains(dom.Text(), "Leap review") || len(dom.QueryAll(`[data-event-id="a"]`)) != 1 || len(dom.QueryAll(`[data-event-id="b"]`)) != 1 {
		t.Fatalf("got %q, want the keyed February agenda item", dom.Text())
	}
	month.Set("2024-03-01")
	if !strings.Contains(dom.Text(), "March 2024") || value.Peek() != "2024-02-29" {
		t.Fatalf("got view %q and selected date %q, want March while preserving the leap-day selection", dom.Text(), value.Peek())
	}
	month.Set("2024-02-01")
	view.Set(CalendarGrid)
	view.Set(CalendarAgenda)
	if len(dom.QueryAll(`[data-event-id="a"]`)) != 1 || len(dom.QueryAll(`[data-event-id="b"]`)) != 1 || value.Peek() != "2024-02-29" {
		t.Fatalf("agenda switch lost event IDs or selection; visible text %q", dom.Text())
	}
}

func TestCalendarReadOnlyKeepsTheControlledDate(t *testing.T) {
	value := rx.New("2024-02-29")
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Calendar(ctx, CalendarOpts{Label: kit.Lit("Schedule"), Value: value, ReadOnly: true})
	})
	dom.QueryAll(`[data-date="2024-02-28"]`)[0].Click()
	if value.Peek() != "2024-02-29" || len(dom.QueryAll(`[data-date="2024-02-29"][aria-selected="true"]`)) != 1 {
		t.Fatalf("got value %q and selected leap-day cells %d, want the controlled selection unchanged", value.Peek(), len(dom.QueryAll(`[data-date="2024-02-29"][aria-selected="true"]`)))
	}
}

func TestPeriodPickerPresetAndLeapMonthStep(t *testing.T) {
	value := rx.New(Period{})
	changes := 0
	month := PeriodPreset{ID: "month", Label: kit.Lit("Month"), Resolve: func(reference a11y.CalendarDate) (a11y.CalendarDate, a11y.CalendarDate) {
		start := a11y.CalendarDate{Year: reference.Year, Month: reference.Month, Day: 1}
		return start, a11y.CalendarDate{Year: reference.Year, Month: reference.Month, Day: a11y.DaysInMonth(reference.Year, reference.Month)}
	}}
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return PeriodPicker(ctx, PeriodPickerOpts{Label: kit.Lit("Report period"), Value: value, Presets: []PeriodPreset{month}, ReferenceDay: a11y.CalendarDate{Year: 2024, Month: 2, Day: 29}, Granularity: PeriodMonth, OnChange: func(Period) { changes++ }})
	})
	if got := value.Peek(); got.Start != "2024-02-01" || got.End != "2024-02-29" {
		t.Fatalf("got initial period %+v, want leap February", got)
	}
	buttons := dom.QueryAll("button")
	buttons[len(buttons)-1].Click()
	if got := value.Peek(); got.Start != "2024-03-01" || got.End != "2024-03-31" || changes != 1 {
		t.Fatalf("got period %+v and %d changes, want March and one change", got, changes)
	}
}

func TestPeriodPickerCustomDraftCommitsAsOneRangeAndCanCancel(t *testing.T) {
	value := rx.New(Period{Preset: "month", Start: "2024-02-01", End: "2024-02-29"})
	changes, cancels := 0, 0
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return PeriodPicker(ctx, PeriodPickerOpts{Label: kit.Lit("Period"), Value: value, Custom: true,
			OnChange: func(Period) { changes++ }, OnCancel: func() { cancels++ }})
	})
	date := dom.QueryAll(`[data-date="2024-02-05"]`)
	if len(date) == 0 {
		t.Fatal("custom range did not render February day cells")
	}
	date[0].Click()
	if changes != 0 || value.Peek().Preset != "month" {
		t.Fatalf("got %d commits and value %+v after a partial edit, want no commit", changes, value.Peek())
	}
	buttons := dom.QueryAll("button")
	buttons[len(buttons)-1].Click()
	if cancels != 1 || changes != 0 {
		t.Fatalf("got %d cancels and %d commits, want one cancel and no commit", cancels, changes)
	}
}

func TestDateRangeMinimumOneAllowsSameDay(t *testing.T) {
	start, end := rx.New("2026-04-10"), rx.New("")
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return DateRangePicker(ctx, DateRangePickerOpts{Label: kit.Lit("Period"), Start: start, End: end, MinDays: 1})
	})
	dom.QueryAll(`[data-date="2026-04-10"]`)[0].Click()
	if end.Peek() != "2026-04-10" {
		t.Fatalf("got end %q, want a same-day inclusive range", end.Peek())
	}
}

func TestCalendarMonthTracksKeyboardAndReadOnly(t *testing.T) {
	value, month := rx.New("2024-02-29"), rx.New("2024-02-01")
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Calendar(ctx, CalendarOpts{Label: kit.Lit("Schedule"), Value: value, Month: month, ReadOnly: true, Clearable: true, ClearLabel: kit.Lit("Remove date")})
	})
	dom.ByRole("button", "Remove date").Click()
	dom.QueryAll(`[data-date="2024-02-29"]`)[0].KeyDown("PageDown")
	dom.Flush()
	if month.Peek() != "2024-03-01" || value.Peek() != "2024-02-29" {
		t.Fatalf("got month %s, selection %s, want March with leap day retained", month.Peek(), value.Peek())
	}
	month.Set("8824-02-01")
	dom.Flush()
	if len(dom.QueryAll(`[data-date="8824-02-29"]`)) != 1 {
		t.Fatal("external month did not reach February 8824")
	}
}

func TestDateRangeSelectionReflectsOnlyAcceptedDays(t *testing.T) {
	start, end := rx.New("2026-12-18"), rx.New("")
	invalid, changes := 0, 0
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return DateRangePicker(ctx, DateRangePickerOpts{Label: kit.Lit("Stay"), Start: start, End: end,
			Off: func(d a11y.CalendarDate) bool { return d.Weekday() == 0 || d.Weekday() == 6 }, ExcludeOffDays: true,
			OnInvalidRange: func(_, _ string, _ RangeError) { invalid++ }, OnChange: func(_, _ string) { changes++ }})
	})
	dom.QueryAll(`[data-date="2026-12-21"]`)[0].KeyDown("Enter")
	if invalid != 1 || changes != 0 || len(dom.QueryAll(`[data-date="2026-12-18"][aria-selected="true"]`)) != 1 || len(dom.QueryAll(`[aria-selected="true"]`)) != 1 {
		t.Fatalf("got %d rejections and %d changes, want only Friday selected", invalid, changes)
	}
	start.Set("2026-03-06")
	end.Set("2026-03-09")
	dom.Flush()
	if got := len(dom.QueryAll(`[aria-selected="true"]`)); got != 4 || changes != 0 {
		t.Fatalf("external range selected %d cells, want 4 and no change callback", got)
	}
	dom.ByRole("button", "Clear").Click()
	if got := len(dom.QueryAll(`[aria-selected="true"]`)); got != 0 || changes != 1 {
		t.Fatalf("got %d selected cells and %d changes after clearing", got, changes)
	}
}

func TestPeriodPickerRollsFromReferenceAndRestoresDraft(t *testing.T) {
	value := rx.New(Period{})
	changes := 0
	preset := PeriodPreset{ID: "trailing", Label: kit.Lit("Trailing week"), Resolve: func(d a11y.CalendarDate) (a11y.CalendarDate, a11y.CalendarDate) { return d.AddDays(-6), d }}
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return PeriodPicker(ctx, PeriodPickerOpts{Label: kit.Lit("Reports"), Value: value, ReferenceDay: a11y.CalendarDate{Year: 2024, Month: 1, Day: 31},
			Presets: []PeriodPreset{preset}, Granularity: PeriodMonth, Custom: true, OnChange: func(Period) { changes++ }})
	})
	for _, want := range []string{"2024-02-29", "2024-03-31"} {
		dom.QueryAll("button")[2].Click()
		if value.Peek().End != want || len(dom.QueryAll(`[data-date="`+want+`"][data-range="end"]`)) != 1 {
			t.Fatalf("got %+v, want preset and editor ending %s", value.Peek(), want)
		}
	}
	dom.QueryAll(`[data-date="2024-03-10"]`)[0].Click()
	buttons := dom.QueryAll("button")
	buttons[len(buttons)-1].Click()
	if changes != 2 || len(dom.QueryAll(`[data-date="2024-03-25"][data-range="start"]`)) != 1 {
		t.Fatalf("got %d changes after cancellation, want two and the original start restored", changes)
	}
}
