package pages

import (
	"context"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/a11y"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
	"github.com/monstercameron/GoWebFrameWidgets/widgets"
)

// periodPickerLab builds the PeriodPicker lab.
func periodPickerLab() *lab {
	params := []*param{
		content("label", "Label", "Report period"),
		choose("granularity", "Granularity", "month", "day", "week", "month", "quarter", "year"),
		choose("layout", "Layout", "stacked", "stacked", "inline"),
		toggle("formatPeriod", "Format period", false),
		toggle("custom", "Custom range", true),
		weekStartParam(),
	}
	return widgetLab("input", "periodpicker", "PeriodPicker", events(params, "OnChange"),
		func(ctx context.Context, l *lab) h.Node {
			value := rx.New(widgets.Period{})
			monthStep, yearStep, dayStep := widgets.PeriodMonth, widgets.PeriodYear, widgets.PeriodDay
			granularity := map[string]widgets.PeriodGranularity{
				"day": widgets.PeriodDay, "week": widgets.PeriodWeek, "month": widgets.PeriodMonth,
				"quarter": widgets.PeriodQuarter, "year": widgets.PeriodYear,
			}[l.s("granularity")]
			presets := []widgets.PeriodPreset{
				{ID: "month", Label: kit.Msg("wg.period.month"), StepGranularity: &monthStep, Resolve: func(d a11y.CalendarDate) (a11y.CalendarDate, a11y.CalendarDate) {
					s := a11y.CalendarDate{Year: d.Year, Month: d.Month, Day: 1}
					return s, a11y.CalendarDate{Year: d.Year, Month: d.Month, Day: a11y.DaysInMonth(d.Year, d.Month)}
				}},
				{ID: "year", Label: kit.Msg("wg.period.year"), StepGranularity: &yearStep, Resolve: func(d a11y.CalendarDate) (a11y.CalendarDate, a11y.CalendarDate) {
					return a11y.CalendarDate{Year: d.Year, Month: 1, Day: 1}, a11y.CalendarDate{Year: d.Year, Month: 12, Day: 31}
				}},
				{ID: "trailing", Label: kit.Msg("wg.period.trailing"), StepGranularity: &dayStep, Resolve: func(d a11y.CalendarDate) (a11y.CalendarDate, a11y.CalendarDate) {
					return d.AddDays(-364), d
				}},
			}
			o := widgets.PeriodPickerOpts{Common: demo(l), Label: l.text("label"), Value: value, Presets: presets,
				ReferenceDay: a11y.CalendarDate{Year: 2024, Month: 2, Day: 29}, Granularity: granularity, Custom: l.b("custom"), WeekStart: l.weekStart()}
			o.FormatDate = func(_ context.Context, d a11y.CalendarDate) kit.Text { return kit.Lit(d.ISO()) }
			o.Layout = map[string]widgets.PeriodLayout{"stacked": widgets.PeriodStacked, "inline": widgets.PeriodInline}[l.s("layout")]
			if l.b("formatPeriod") {
				o.FormatPeriod = func(_ context.Context, p widgets.Period) kit.Text {
					d, _ := a11y.ParseISO(p.Start)
					return kit.Lit(d.Month.String() + " " + strconv.Itoa(d.Year))
				}
			}
			if l.b("onChange") {
				o.OnChange = func(p widgets.Period) {
					l.logf("OnChange(" + strconv.Quote(p.Preset) + ", " + strconv.Quote(p.Start) + ", " + strconv.Quote(p.End) + ")")
				}
			}
			return widgets.PeriodPicker(ctx, o)
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.str("label", "Label")
			g.add("ReferenceDay", "a11y.CalendarDate{Year: 2024, Month: time.February, Day: 29}")
			g.add("Granularity", "widgets.Period"+map[string]string{"day": "Day", "week": "Week", "month": "Month", "quarter": "Quarter", "year": "Year"}[l.s("granularity")])
			g.add("Presets", `[]widgets.PeriodPreset{
				{ID: "month", Label: kit.Msg("wg.period.month"), StepGranularity: func() *widgets.PeriodGranularity { v := widgets.PeriodMonth; return &v }(), Resolve: func(d a11y.CalendarDate) (a11y.CalendarDate, a11y.CalendarDate) {
					start := a11y.CalendarDate{Year: d.Year, Month: d.Month, Day: 1}
					return start, a11y.CalendarDate{Year: d.Year, Month: d.Month, Day: a11y.DaysInMonth(d.Year, d.Month)}
				}},
				{ID: "year", Label: kit.Msg("wg.period.year"), StepGranularity: func() *widgets.PeriodGranularity { v := widgets.PeriodYear; return &v }(), Resolve: func(d a11y.CalendarDate) (a11y.CalendarDate, a11y.CalendarDate) {
					return a11y.CalendarDate{Year: d.Year, Month: time.January, Day: 1}, a11y.CalendarDate{Year: d.Year, Month: time.December, Day: 31}
				}},
				{ID: "trailing", Label: kit.Msg("wg.period.trailing"), StepGranularity: func() *widgets.PeriodGranularity { v := widgets.PeriodDay; return &v }(), Resolve: func(d a11y.CalendarDate) (a11y.CalendarDate, a11y.CalendarDate) {
					return d.AddDays(-364), d
				}},
            }`)
			g.from("layout", "Layout", map[string]string{"inline": "widgets.PeriodInline"})
			if l.b("formatPeriod") {
				g.add("FormatPeriod", `func(_ context.Context, p widgets.Period) kit.Text {
					d, _ := a11y.ParseISO(p.Start)
					return kit.Lit(d.Month.String() + " " + strconv.Itoa(d.Year))
				}`)
			}
			g.yes("custom", "Custom")
			g.weekStart()
			g.on("OnChange", "func(p widgets.Period) { /* reload once with the complete period */ }")
			return g.call("PeriodPicker", "PeriodPickerOpts")
		})
}

// periodPickerRef returns the API rows for PeriodPicker.
func periodPickerRef() []refRow {
	return []refRow{
		{"Label", "kit.Text", "none", "Names the period selector.", ""},
		{"FormatDate", "func(context.Context, a11y.CalendarDate) kit.Text", "ISO date", "Formats the spoken committed interval without changing date-only values.", ""},
		{"Value", "*rx.Signal[widgets.Period]", "nil (kept inside)", "The committed preset ID and inclusive date-only range.", ""},
		{"Presets", "[]widgets.PeriodPreset", "none", "Stable ID, localized label and caller supplied date resolver; each preset may set StepGranularity to override the selector's step size.", ""},
		{"Layout", "widgets.PeriodLayout", "PeriodStacked", "PeriodStacked draws the presets, then previous and next, then the range. PeriodInline draws previous, the period and next on one line; the period opens the presets and custom range in a popover, or is plain text when there is nothing to choose.", "layout"},
		{"FormatPeriod", "func(context.Context, widgets.Period) kit.Text", "range dates", "Formats the whole period in words, such as March 2026, in both layouts. Replaces the range text.", "formatPeriod"},
		{"ReferenceDay", "a11y.CalendarDate", "today", "Date-only anchor used by preset resolvers.", ""},
		{"Granularity", "widgets.PeriodGranularity", "PeriodDay", "PeriodDay, PeriodWeek, PeriodMonth, PeriodQuarter or PeriodYear.", ""},
		{"Min", "string", `""`, "Inclusive earliest allowed date.", ""},
		{"Max", "string", `""`, "Inclusive latest allowed date.", ""},
		{"Custom", "bool", "false", "Adds a custom range editor; incomplete edits stay local drafts.", ""},
		{"WeekStart", "*time.Weekday", "nil (Sunday)", "First day of the week in the custom range's calendar. PeriodWeek still steps by seven days.", "weekStart"},
		{"PrevLabel", "kit.Text", "granularity default", "Overrides the previous step button label (follows Granularity when unset).", ""},
		{"NextLabel", "kit.Text", "granularity default", "Overrides the next step button label (follows Granularity when unset).", ""},
		{"CancelLabel", "kit.Text", `"Cancel changes"`, "Names the custom draft cancel action.", ""},
		{"OnChange", "func(widgets.Period)", "nil", "One complete interval was committed.", ""},
		{"OnCancel", "func()", "nil", "The visitor discarded an incomplete custom edit.", ""},
	}
}
