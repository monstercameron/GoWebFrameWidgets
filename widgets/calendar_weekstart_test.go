//go:build !js || !wasm

package widgets

import (
	"context"
	"testing"
	"time"

	"github.com/monstercameron/GoWebFrameWerks/a11y"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func TestCalendarsStartTheWeekOnAnyDay(t *testing.T) {
	day := func(d time.Weekday) *time.Weekday { return &d }
	for _, tc := range []struct {
		name          string
		start         *time.Weekday
		monday        bool
		header, first string // of December 2026, whose first day is a Tuesday
	}{
		{"unset", nil, false, "Su", "2026-11-29"},
		{"unset follows Monday", nil, true, "Mo", "2026-11-30"},
		{"Sunday, the zero weekday", day(time.Sunday), true, "Su", "2026-11-29"},
		{"Monday", day(time.Monday), false, "Mo", "2026-11-30"},
		{"Tuesday", day(time.Tuesday), false, "Tu", "2026-12-01"},
		{"Wednesday", day(time.Wednesday), false, "We", "2026-11-25"},
		{"Thursday", day(time.Thursday), false, "Th", "2026-11-26"},
		{"Friday", day(time.Friday), false, "Fr", "2026-11-27"},
		{"Saturday", day(time.Saturday), false, "Sa", "2026-11-28"},
		{"Saturday beats Monday", day(time.Saturday), true, "Sa", "2026-11-28"},
		{"below the week wraps", day(-1), false, "Sa", "2026-11-28"},
		{"above the week wraps", day(8), false, "Mo", "2026-11-30"},
	} {
		builds := map[string]func(context.Context) h.Node{
			"Calendar": func(ctx context.Context) h.Node {
				return Calendar(ctx, CalendarOpts{Label: kit.Lit("Day"), Month: rx.New("2026-12-01"), Monday: tc.monday, WeekStart: tc.start})
			},
			"DateRangePicker": func(ctx context.Context) h.Node {
				return DateRangePicker(ctx, DateRangePickerOpts{Label: kit.Lit("Stay"), Start: rx.New("2026-12-10"), Monday: tc.monday, WeekStart: tc.start})
			},
		}
		if !tc.monday {
			builds["PeriodPicker"] = func(ctx context.Context) h.Node {
				return PeriodPicker(ctx, PeriodPickerOpts{Label: kit.Lit("Period"), Custom: true, WeekStart: tc.start, Value: rx.New(Period{Start: "2026-12-01", End: "2026-12-31"})})
			}
		}
		for name, build := range builds {
			t.Run(name+"/"+tc.name, func(t *testing.T) {
				dom := testkit.Mount(t, build)
				if got := dom.QueryAll("th")[0].Text(); got != tc.header {
					t.Errorf("first header = %q, want %q", got, tc.header)
				}
				if got, _ := dom.QueryAll("[data-date]")[0].Attr("data-date"); got != tc.first {
					t.Errorf("first day = %q, want %q", got, tc.first)
				}
			})
		}
	}
}

func TestWeekStartProblems(t *testing.T) {
	day := func(d time.Weekday) *time.Weekday { return &d }
	for _, tc := range []struct {
		name   string
		start  *time.Weekday
		monday bool
		want   int
	}{
		{"unset", nil, true, 0},
		{"Sunday", day(time.Sunday), false, 0},
		{"both Monday", day(time.Monday), true, 0},
		{"two different days", day(time.Sunday), true, 1},
		{"not a day", day(7), false, 1},
	} {
		label := kit.Lit("Day")
		if got := (CalendarOpts{Label: label, Monday: tc.monday, WeekStart: tc.start}).problems(); len(got) != tc.want {
			t.Errorf("Calendar, %s: got problems %q, want %d", tc.name, got, tc.want)
		}
		if got := (DateRangePickerOpts{Label: label, Monday: tc.monday, WeekStart: tc.start}).problems(); len(got) != tc.want {
			t.Errorf("DateRangePicker, %s: got problems %q, want %d", tc.name, got, tc.want)
		}
	}
	if got := (PeriodPickerOpts{Label: kit.Lit("Period"), WeekStart: day(7)}).problems(); len(got) != 1 {
		t.Errorf("PeriodPicker, not a day: got problems %q, want 1", got)
	}
}

func TestCalendarEventCountUsesPluralForms(t *testing.T) {
	own := i18n.NewBundle("en")
	own.AddPlurals("en", map[string]i18n.PluralForms{"wg.calendar.events": {One: "{count} to-do", Other: "{count} to-dos"}})
	messagesOnly := i18n.NewBundle("en")
	messagesOnly.AddCatalog("es", i18n.Catalog{Messages: Catalog("es")})
	for _, tc := range []struct {
		name, locale string
		bundle       *i18n.Bundle
		n            int
		want         string
	}{
		{"no bundle, one", "en", nil, 1, "1 event"},
		{"no bundle, several", "en", nil, 1200, "1200 events"},
		{"Spanish, one", "es", nil, 1, "1 evento"},
		{"Spanish without merged plurals", "es", messagesOnly, 3, "3 eventos"},
		{"Arabic, one", "ar", nil, 1, "حدث واحد"},
		{"Arabic, two", "ar", nil, 2, "حدثان"},
		{"Arabic, few", "ar", nil, 3, "3 أحداث"},
		{"Arabic, many", "ar", nil, 11, "11 حدثًا"},
		{"Arabic, other", "ar", nil, 100, "100 حدث"},
		{"another language reads English", "de", nil, 1, "1 event"},
		{"the application's own forms", "en", own, 1, "1 to-do"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := i18n.WithLocale(t.Context(), tc.locale)
			if tc.bundle != nil {
				ctx = i18n.WithBundle(ctx, tc.bundle)
			}
			if got := calendarEventCount(ctx, tc.n); got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestCalendarNamesADayWithOneEvent(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Calendar(ctx, CalendarOpts{Label: kit.Lit("Plan"), Month: rx.New("2026-12-01"),
			DayMeta: func(d a11y.CalendarDate) CalendarDayMeta { return CalendarDayMeta{Count: d.Day % 3} }})
	})
	for date, want := range map[string]string{"2026-12-01": "2026-12-01, 1 event", "2026-12-02": "2026-12-02, 2 events", "2026-12-03": "2026-12-03"} {
		if got, _ := dom.QueryAll(`[data-date="` + date + `"]`)[0].Attr("aria-label"); got != want {
			t.Errorf("name of %s = %q, want %q", date, got, want)
		}
	}
}
