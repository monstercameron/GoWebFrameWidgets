//go:build !js || !wasm

package widgets

import (
	"context"
	"maps"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/a11y"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func TestCalendarDayMetaFnFollowsItsData(t *testing.T) {
	counts := rx.NewEqual(map[string]int{}, maps.Equal[map[string]int])
	note := rx.New("due")
	month := rx.New("2026-12-01")
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Calendar(ctx, CalendarOpts{Label: kit.Lit("To-dos"), Month: month,
			DayMetaFn: func(t *rx.Track, d a11y.CalendarDate) CalendarDayMeta {
				n := counts.Get(t)[d.ISO()]
				if n == 0 {
					return CalendarDayMeta{}
				}
				return CalendarDayMeta{Label: kit.Fn(note.Get), Count: n}
			},
		})
	})
	check := func(step, date, name, text string) {
		t.Helper()
		cell := dom.QueryAll(`[data-date="` + date + `"]`)[0]
		if got, _ := cell.Attr("aria-label"); got != name {
			t.Errorf("%s: name of %s = %q, want %q", step, date, got, name)
		}
		if got := cell.Text(); got != text {
			t.Errorf("%s: text of %s = %q, want %q", step, date, got, text)
		}
	}
	check("before the data", "2026-12-09", "2026-12-09", "9")
	counts.Set(map[string]int{"2026-12-09": 3})
	check("data arrived", "2026-12-09", "2026-12-09, due, 3 events", "93")
	counts.Set(map[string]int{"2026-12-09": 2})
	check("one ticked off", "2026-12-09", "2026-12-09, due, 2 events", "92")
	note.Set("overdue")
	check("label changed", "2026-12-09", "2026-12-09, overdue, 2 events", "92")
	counts.Set(map[string]int{})
	check("all done", "2026-12-09", "2026-12-09", "9")

	month.Set("2027-01-01")
	check("new month before its data", "2027-01-20", "2027-01-20", "20")
	counts.Set(map[string]int{"2027-01-20": 4})
	check("new month's data", "2027-01-20", "2027-01-20, overdue, 4 events", "204")
}

func TestCalendarDayMetaFnCountsEventsWhenItHasNoCount(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Calendar(ctx, CalendarOpts{Label: kit.Lit("Plan"), Month: rx.New("2026-12-01"),
			Events:    []CalendarEvent{{ID: "a", Date: "2026-12-09", Label: kit.Lit("A")}, {ID: "b", Date: "2026-12-09", Label: kit.Lit("B")}},
			DayMeta:   func(a11y.CalendarDate) CalendarDayMeta { return CalendarDayMeta{Count: 9} },
			DayMetaFn: func(*rx.Track, a11y.CalendarDate) CalendarDayMeta { return CalendarDayMeta{} },
		})
	})
	if got, want := dom.QueryAll(`[data-date="2026-12-09"]`)[0].Text(), "92"; got != want {
		t.Errorf("day with two events = %q, want %q: DayMetaFn replaces DayMeta and Events still count", got, want)
	}
}

func TestCalendarWarnsAboutTwoDayMetas(t *testing.T) {
	o := CalendarOpts{Label: kit.Lit("Plan"), DayMetaFn: func(*rx.Track, a11y.CalendarDate) CalendarDayMeta { return CalendarDayMeta{} }}
	if got := o.problems(); len(got) != 0 {
		t.Errorf("DayMetaFn alone: got problems %q, want none", got)
	}
	o.DayMeta = func(a11y.CalendarDate) CalendarDayMeta { return CalendarDayMeta{} }
	if got := o.problems(); len(got) != 1 {
		t.Errorf("DayMeta and DayMetaFn: got problems %q, want one", got)
	}
}
