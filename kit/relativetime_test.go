//go:build !js || !wasm

package kit

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/monstercameron/GoWebFrameWerks/app"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/router"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"
	"github.com/monstercameron/GoWebFrameWerks/web/intl"
)

func TestRelativeUnitPicksTheUnit(t *testing.T) {
	for _, tc := range []struct {
		name string
		age  time.Duration
		want float64
		unit intl.RelativeTimeUnit
	}{
		{"just now", 0, 0, ""},
		{"under a minute", 59 * time.Second, 0, ""},
		{"under a minute ahead", -59 * time.Second, 0, ""},
		{"a minute", time.Minute, -1, intl.UnitMinute},
		{"four minutes", 4*time.Minute + 30*time.Second, -4, intl.UnitMinute},
		{"just under an hour", 59*time.Minute + 59*time.Second, -59, intl.UnitMinute},
		{"an hour", time.Hour, -1, intl.UnitHour},
		{"just under a day", 23*time.Hour + 59*time.Minute, -23, intl.UnitHour},
		{"a day", 24 * time.Hour, -1, intl.UnitDay},
		{"six days", 6*24*time.Hour + 23*time.Hour, -6, intl.UnitDay},
		{"a week", 7 * 24 * time.Hour, -1, intl.UnitWeek},
		{"just under a month", 29 * 24 * time.Hour, -4, intl.UnitWeek},
		{"a month", 30 * 24 * time.Hour, -1, intl.UnitMonth},
		{"just under a year", 364 * 24 * time.Hour, -12, intl.UnitMonth},
		{"a year", 365 * 24 * time.Hour, -1, intl.UnitYear},
		{"three years", 3 * 365 * 24 * time.Hour, -3, intl.UnitYear},
		{"in four minutes", -4 * time.Minute, 4, intl.UnitMinute},
		{"in two hours", -2 * time.Hour, 2, intl.UnitHour},
		{"in three weeks", -21 * 24 * time.Hour, 3, intl.UnitWeek},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, unit := relativeUnit(tc.age)
			if got != tc.want || unit != tc.unit {
				t.Errorf("relativeUnit(%v) got (%v, %q), want (%v, %q)", tc.age, got, unit, tc.want, tc.unit)
			}
		})
	}
}

// fixedClock makes a mounted RelativeTime read a known moment, and restores the
// real clock when the test ends.
func fixedClock(t *testing.T, now time.Time) {
	t.Helper()
	saved := relativeClock
	relativeClock = func() time.Time { return now }
	t.Cleanup(func() { relativeClock = saved })
}

func TestRelativeTimeRendersNothingWithoutAMoment(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return RelativeTime(ctx, RelativeTimeOpts{Common: Common{ID: "sync"}, At: rx.Const(time.Time{})})
	})
	if n := len(dom.QueryAll("time")); n != 0 {
		t.Errorf("got %d time elements for a zero moment, want none", n)
	}
}

func TestRelativeTimeServerRenderHasNoText(t *testing.T) {
	at := time.Date(2026, time.December, 21, 9, 30, 0, 0, time.UTC)
	fixedClock(t, at.Add(4*time.Minute))
	mux := router.New()
	mux.HandleIndex(func(ctx context.Context, _ *router.Context) h.Node {
		return RelativeTime(ctx, RelativeTimeOpts{Common: Common{ID: "sync"}, At: rx.Const(at)})
	})
	application := app.New(mux)
	ssr := testkit.RenderSSR(t, application, "/")
	if !strings.Contains(ssr.HTML, `datetime="2026-12-21T09:30:00Z"`) || !strings.Contains(ssr.HTML, `title="`) {
		t.Fatalf("server render lacks the exact moment: %s", ssr.HTML)
	}
	if !strings.Contains(ssr.HTML, "></time>") {
		t.Errorf("server render has text in the time element, want none before mount: %s", ssr.HTML)
	}
	dom := testkit.RoundTripHydrate(t, application, "/")
	if got := dom.QueryAll("time")[0].Text(); got != "4 minutes ago" {
		t.Errorf("got %q after hydration, want %q", got, "4 minutes ago")
	}
}

func TestRelativeTimeReadsTheClockOnMount(t *testing.T) {
	now := time.Date(2026, time.December, 21, 9, 34, 30, 0, time.UTC)
	fixedClock(t, now)
	at := now.Add(-4 * time.Minute)
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return RelativeTime(ctx, RelativeTimeOpts{Common: Common{ID: "sync"}, At: rx.Const(at),
			Wrap: func(age string) string { return "Updated " + age }})
	})
	if got := dom.QueryAll("time")[0].Text(); got != "Updated 4 minutes ago" {
		t.Errorf("got %q, want %q", got, "Updated 4 minutes ago")
	}
}

func TestRelativeTimeSaysNowUnderAMinute(t *testing.T) {
	now := time.Date(2026, time.December, 21, 9, 34, 30, 0, time.UTC)
	fixedClock(t, now)
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return RelativeTime(ctx, RelativeTimeOpts{Common: Common{ID: "sync"}, At: rx.Const(now.Add(-20 * time.Second))})
	})
	if got := dom.QueryAll("time")[0].Text(); got != "just now" {
		t.Errorf("got %q, want the default NowLabel", got)
	}
	if strings.Contains(dom.QueryAll("time")[0].Text(), "ago") {
		t.Error("an age under a minute must not read as a count")
	}
}
