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

// monthPreset resolves the calendar month of the reference day.
var monthPreset = PeriodPreset{ID: "month", Label: kit.Lit("Month"), Resolve: func(d a11y.CalendarDate) (a11y.CalendarDate, a11y.CalendarDate) {
	return a11y.CalendarDate{Year: d.Year, Month: d.Month, Day: 1}, a11y.CalendarDate{Year: d.Year, Month: d.Month, Day: a11y.DaysInMonth(d.Year, d.Month)}
}}

var yearPreset = PeriodPreset{ID: "year", Label: kit.Lit("Year"), Resolve: func(d a11y.CalendarDate) (a11y.CalendarDate, a11y.CalendarDate) {
	return a11y.CalendarDate{Year: d.Year, Month: 1, Day: 1}, a11y.CalendarDate{Year: d.Year, Month: 12, Day: 31}
}}

func TestPeriodLayoutZeroValueIsStacked(t *testing.T) {
	if PeriodLayout("") != PeriodStacked {
		t.Fatal("the zero PeriodLayout is not PeriodStacked, so existing pickers would change")
	}
	if p := (PeriodPickerOpts{Layout: "row"}).problems(); len(p) == 0 {
		t.Fatal("an unknown Layout has no misuse warning")
	}
}

func TestPeriodPickerInlineHasOneLivePeriodAndNoPresetsUntilOpened(t *testing.T) {
	value := rx.New(Period{Preset: "month", Start: "2026-03-01", End: "2026-03-31"})
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return PeriodPicker(ctx, PeriodPickerOpts{Label: kit.Lit("Report period"), Value: value, Layout: PeriodInline,
			Presets: []PeriodPreset{monthPreset, yearPreset}, ReferenceDay: a11y.CalendarDate{Year: 2026, Month: 3, Day: 15}, Granularity: PeriodMonth})
	})
	if n := len(dom.QueryAll(`[aria-live="polite"]`)); n != 1 {
		t.Fatalf("inline picker has %d polite live regions, want 1", n)
	}
	if n := len(dom.QueryAll(`[data-preset]`)); n != 0 {
		t.Fatalf("inline picker draws %d presets before it is opened, want 0", n)
	}
	trigger := dom.QueryAll(`[aria-haspopup="dialog"]`)
	if len(trigger) != 1 {
		t.Fatalf("inline picker with two presets has %d popover triggers, want 1", len(trigger))
	}
	if got, _ := trigger[0].Attr("aria-expanded"); got != "false" {
		t.Fatalf("popover trigger aria-expanded = %q, want false", got)
	}
	trigger[0].Click()
	dom.QueryAll(`[data-preset="year"]`)[0].Click()
	if got := value.Peek().Preset; got != "year" {
		t.Fatalf("preset chosen in the popover = %q, want year", got)
	}
	if got, _ := dom.QueryAll(`[aria-haspopup="dialog"]`)[0].Attr("aria-expanded"); got != "false" {
		t.Fatalf("popover aria-expanded after a choice = %q, want false", got)
	}
}

func TestPeriodPickerInlineIsPlainTextWithNothingToChoose(t *testing.T) {
	value := rx.New(Period{Preset: "month", Start: "2026-03-01", End: "2026-03-31"})
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return PeriodPicker(ctx, PeriodPickerOpts{Label: kit.Lit("Report period"), Value: value, Layout: PeriodInline,
			Presets: []PeriodPreset{monthPreset}, ReferenceDay: a11y.CalendarDate{Year: 2026, Month: 3, Day: 15}, Granularity: PeriodMonth,
			FormatPeriod: func(context.Context, Period) kit.Text { return kit.Lit("March 2026") }})
	})
	if n := len(dom.QueryAll(`[aria-haspopup="dialog"]`)); n != 0 {
		t.Fatalf("one preset and no custom range draws %d popover triggers, want none", n)
	}
	if got := dom.QueryAll(`[aria-live="polite"]`)[0].Text(); got != "March 2026" {
		t.Fatalf("live period = %q, want March 2026", got)
	}
}

func TestPeriodPickerInlineOffersCustomRangeInPopover(t *testing.T) {
	value := rx.New(Period{Preset: "month", Start: "2026-03-01", End: "2026-03-31"})
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return PeriodPicker(ctx, PeriodPickerOpts{Label: kit.Lit("Report period"), Value: value, Layout: PeriodInline,
			Presets: []PeriodPreset{monthPreset}, Custom: true, ReferenceDay: a11y.CalendarDate{Year: 2026, Month: 3, Day: 15}, Granularity: PeriodMonth})
	})
	if n := len(dom.QueryAll(`[aria-haspopup="dialog"]`)); n != 1 {
		t.Fatalf("custom range draws %d popover triggers, want 1", n)
	}
}

func TestPeriodPickerFormatPeriodReplacesRangeInBothLayouts(t *testing.T) {
	for _, layout := range []PeriodLayout{PeriodStacked, PeriodInline} {
		value := rx.New(Period{Preset: "month", Start: "2026-03-01", End: "2026-03-31"})
		dom := testkit.Mount(t, func(ctx context.Context) h.Node {
			return PeriodPicker(ctx, PeriodPickerOpts{Label: kit.Lit("Report period"), Value: value, Layout: layout,
				Presets: []PeriodPreset{monthPreset}, ReferenceDay: a11y.CalendarDate{Year: 2026, Month: 3, Day: 15}, Granularity: PeriodMonth,
				FormatPeriod: func(_ context.Context, p Period) kit.Text { return kit.Lit("March 2026") }})
		})
		group := dom.QueryAll(`[role="group"]`)[0].Text()
		if !strings.Contains(group, "March 2026") || strings.Contains(group, "2026-03-01") {
			t.Fatalf("layout %q: group text = %q, want the formatted period and no range dates", layout, group)
		}
	}
}

func TestPeriodPickerStepRespectsMaxInBothLayouts(t *testing.T) {
	for _, layout := range []PeriodLayout{PeriodStacked, PeriodInline} {
		for _, tc := range []struct {
			name, max, want string
		}{
			{"limit blocks the step", "2026-03-31", "2026-03-01"},
			{"no limit steps", "", "2026-04-01"},
		} {
			value := rx.New(Period{Preset: "month", Start: "2026-03-01", End: "2026-03-31"})
			dom := testkit.Mount(t, func(ctx context.Context) h.Node {
				return PeriodPicker(ctx, PeriodPickerOpts{Label: kit.Lit("Report period"), Value: value, Layout: layout, Max: tc.max,
					Presets: []PeriodPreset{monthPreset}, ReferenceDay: a11y.CalendarDate{Year: 2026, Month: 3, Day: 15}, Granularity: PeriodMonth})
			})
			buttons := dom.QueryAll("button")
			buttons[len(buttons)-1].Click()
			if got := value.Peek().Start; got != tc.want {
				t.Fatalf("layout %q, %s: start after next = %q, want %q", layout, tc.name, got, tc.want)
			}
		}
	}
}
