package widgets

import (
	"context"
	"strconv"
	"time"

	"github.com/monstercameron/GoWebFrameWerks/a11y"
	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/internal/feedback"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// DateRangePickerOpts parameterises DateRangePicker. Dates are written 2026-12-19.
type DateRangePickerOpts struct {
	kit.Common
	Label            kit.Text
	Start            *rx.Signal[string] // the first day of the range; nil keeps it inside
	End              *rx.Signal[string] // the last day; empty while only the first is chosen
	Min, Max         string
	MinDays, MaxDays int  // inclusive calendar days; zero leaves the bound unset
	Monday           bool // weeks start on Monday instead of Sunday; WeekStart takes any day
	// WeekStart is the first day of the week, such as time.Saturday. Nil follows Monday.
	WeekStart      *time.Weekday
	Off            func(date a11y.CalendarDate) bool // days that cannot be picked
	ExcludeOffDays bool                              // reject ranges crossing an Off day
	OnInvalidRange func(start, end string, reason RangeError)
	RangeStyle     RangeStyle
	NoClear        bool                    // leaves out the Clear button
	OnChange       func(start, end string) // each time the range changes; end is empty until the second pick
}

// RangeError identifies why a proposed date range was rejected.
type RangeError string

const (
	// RangeCrossesOffDay means an excluded day lies strictly inside the range.
	RangeCrossesOffDay RangeError = "crosses-off-day"
	// RangeTooShort means the inclusive range is shorter than MinDays.
	RangeTooShort RangeError = "too-short"
	// RangeTooLong means the inclusive range is longer than MaxDays.
	RangeTooLong RangeError = "too-long"
)

// RangeStyle controls how selected dates are distinguished in the grid.
type RangeStyle uint8

const (
	// RangeContinuous uses a continuous tinted band for interior dates.
	RangeContinuous RangeStyle = iota
	// RangeOutlined gives each selected date an outlined cell.
	RangeOutlined
)

var (
	rangeDay = ds.Lazy{Build: func() css.Sheet {
		return kit.SizedSheet(css.Decls("height: var(--c-icon); padding: 0; cursor: pointer; border: var(--fw-line-clear); border-radius: var(--fw-radius-sm); font-variant-numeric: tabular-nums"),
			motion(css.Transition("var(--fw-transition-fill)")),
			pointerHover(css.Decls("background: var(--fw-subtle-hover)")), ds.FocusRing, css.FocusVisible(css.Decls("outline-offset: calc(-1 * var(--fw-focus-width))")),
			css.AttrSel(`[data-out="true"]`, css.Decls("color: var(--fw-muted)")),
			css.AttrSel(`[aria-current="date"]`, css.Decls("border-color: var(--fw-border-strong); font-weight: var(--fw-weight-bold)")),
			css.AttrSel(`[data-range="in"]`, css.Decls("background: var(--fw-accent-tint); border-radius: 0")),
			css.AttrSel(`[data-range="start"]`, css.Decls("background: var(--fw-fg); color: var(--fw-bg)")),
			css.AttrSel(`[data-range="end"]`, css.Decls("background: var(--fw-fg); color: var(--fw-bg)")),
			css.AttrSel(`[aria-disabled="true"]`, css.Decls(disabledLook+"; text-decoration: line-through")))
	}}
	rangeSum = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("margin: 0; font-variant-numeric: tabular-nums; color: var(--fw-fg-soft); min-height: var(--fw-space-lg)"))
	}}
	rangeOutlined = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("border: var(--fw-line-default); background: transparent; border-radius: var(--fw-radius-sm)"),
			css.AttrSel(`[data-range="in"]`, css.Decls("background: transparent; border-radius: var(--fw-radius-sm)")),
			css.AttrSel(`[data-range="start"]`, css.Decls("background: var(--fw-surface); color: var(--fw-fg)")),
			css.AttrSel(`[data-range="end"]`, css.Decls("background: var(--fw-surface); color: var(--fw-fg)")))
	}}
)

// DateRangePicker picks a first and a last day on one month grid: the first
// press sets the start, the second sets the end (the earlier day is always the
// start), and a third starts again. The arrow keys move by day and week, Page Up
// and Page Down by month, and the summary under the grid is a polite live
// region.
func DateRangePicker(ctx context.Context, o DateRangePickerOpts) h.Node {
	return dateRangePicker(ctx, o, true)
}

// PeriodPicker already announces its committed, formatted interval. Its draft
// editor only announces the instructions for an incomplete range.
func dateRangePicker(ctx context.Context, o DateRangePickerOpts, announceComplete bool) h.Node {
	if ds.Dev {
		warn("DateRangePicker", o.Common, o.problems())
	}
	id := o.ElementID(ctx, "range")
	start, end := signal(o.Start, ""), signal(o.End, "")
	parse := func(s string) *a11y.CalendarDate {
		if d, ok := a11y.ParseISO(s); ok {
			return &d
		}
		return nil
	}
	first := firstWeekday(o.WeekStart, o.Monday)
	report := func() {
		if o.OnChange != nil {
			o.OnChange(start.Peek(), end.Peek())
		}
	}
	invalid := rx.New(RangeError(""))
	reject := func(a, b string) bool {
		startDate, startOK := a11y.ParseISO(a)
		endDate, endOK := a11y.ParseISO(b)
		if !startOK || !endOK {
			return false
		}
		if startDate.After(endDate) {
			startDate, endDate = endDate, startDate
			a, b = b, a
		}
		// Sub saturates at about 292 years. UTC midnight ordinals also
		// avoid a short or long local day changing the inclusive count.
		ordinal := func(d a11y.CalendarDate) int64 {
			return time.Date(d.Year, d.Month, d.Day, 0, 0, 0, 0, time.UTC).Unix() / 86400
		}
		days := int(ordinal(endDate)-ordinal(startDate)) + 1
		var reason RangeError
		switch {
		case o.MinDays > 0 && days < o.MinDays:
			reason = RangeTooShort
		case o.MaxDays > 0 && days > o.MaxDays:
			reason = RangeTooLong
		case o.ExcludeOffDays && o.Off != nil:
			for d := startDate.AddDays(1); d.Before(endDate); d = d.AddDays(1) {
				if o.Off(d) {
					reason = RangeCrossesOffDay
					break
				}
			}
		}
		if reason == "" {
			invalid.Set("")
			return false
		}
		invalid.Set(reason)
		if o.OnInvalidRange != nil {
			o.OnInvalidRange(a, b, reason)
		}
		return true
	}
	picker := a11y.NewDatePicker(ctx, a11y.DatePickerOptions{
		Initial: parse(start.Peek()), Min: parse(o.Min), Max: parse(o.Max), FirstDayOfWeek: first, IDPrefix: id,
		DisabledFn: func(d a11y.CalendarDate, t *rx.Track) bool { return o.IsDisabled(t) || o.Off != nil && o.Off(d) },
		OnSelect: func(d a11y.CalendarDate) {
			day := d.ISO()
			s, e := start.Peek(), end.Peek()
			switch {
			case s == "" || e != "":
				invalid.Set("")
				rx.Batch(ctx, func() { start.Set(day); end.Set("") })
			case day < s:
				if reject(s, day) {
					return
				}
				rx.Batch(ctx, func() { start.Set(day); end.Set(s) })
			default:
				if reject(s, day) {
					return
				}
				end.Set(day)
			}
			report()
		},
	})
	// Programmatic changes (including a cancelled report edit) should
	// display the new start without reporting a user selection.
	rx.WatchSync(ctx, func(t *rx.Track) {
		s := start.Get(t)
		if d := parse(s); d != nil {
			picker.SetViewMonth(*d)
		}
	})
	rx.WatchSync(ctx, func(t *rx.Track) {
		start.Get(t)
		end.Get(t)
		invalid.Set("")
	})
	locale := i18n.Locale(ctx)
	word := func(t *rx.Track, key string) string {
		locale(t)
		return kit.Msg(key).Resolve(ctx)
	}
	title := func(t *rx.Track) string {
		m := picker.ViewMonth(t)
		return word(t, "wg.month."+strconv.Itoa(int(m.Month))) + " " + strconv.Itoa(m.Year)
	}
	role := func(iso string, t *rx.Track) string {
		s, e := start.Get(t), end.Get(t)
		switch {
		case iso == s:
			return "start"
		case e != "" && iso == e:
			return "end"
		case s != "" && e != "" && iso > s && iso < e:
			return "in"
		}
		return ""
	}
	// The browser mirrors these characters in right-to-left text.
	prev, next := "‹", "›"
	nav := func(key, icon string, move func()) h.Node {
		return kit.Button(ctx, kit.ButtonOpts{Common: smaller(o.Common), Variant: kit.Ghost, IconOnly: true, Icon: icon, Label: kit.Msg(key), OnClick: move})
	}

	days := []h.Item{}
	for i := range 7 {
		n := (int(first) + i) % 7
		days = append(days, h.Th(calDow.Sheet(), h.Attr("scope", "col"), h.Text(func(t *rx.Track) string { return word(t, "wg.day."+strconv.Itoa(n)) })))
	}
	weeks := h.ForSlice(func(t *rx.Track) []string { return []string{picker.ViewMonth(t).ISO()} },
		func(s string) string { return s }, func(a, b string) bool { return a == b },
		func(context.Context, rx.Read[string], rx.Read[int]) h.Node {
			cells := picker.MonthGrid(rx.Untracked())
			rows := make([]h.Item, 0, 6)
			for week := 0; week+7 <= len(cells); week += 7 {
				row := make([]h.Item, 0, 7)
				for _, c := range cells[week : week+7] {
					iso := c.Date.ISO()
					cellStyle := rangeDay.Sheet()
					if o.RangeStyle == RangeOutlined {
						cellStyle = css.Style(rangeDay.Sheet(), rangeOutlined.Sheet())
					}
					row = append(row, h.Td(cellStyle, o.SizeAttr(), h.Attr("data-out", strconv.FormatBool(!c.InMonth)), picker.Cell(c.Date),
						// The headless model tracks the last pressed cell, even for a
						// rejected endpoint. Only the accepted interval is selected.
						h.BindAttr("aria-selected", func(t *rx.Track) string { return strconv.FormatBool(role(iso, t) != "") }),
						h.BindAttr("data-range", func(t *rx.Track) string { return role(iso, t) }),
						h.OnKeyDown(func(e h.Event) {
							if e.Key() == "Enter" || e.Key() == " " {
								e.PreventDefault()
								picker.Select(c.Date)
							}
						}), h.Span(calNumber.Sheet(), h.T(strconv.Itoa(c.Date.Day))),
						h.Span(ds.SrOnly, h.Text(func(t *rx.Track) string {
							switch role(iso, t) {
							case "start":
								return word(t, "wg.range.start")
							case "end":
								return word(t, "wg.range.end")
							case "in":
								return word(t, "wg.range.in")
							}
							return ""
						}))))
				}
				rows = append(rows, h.Tr(row...))
			}
			return h.Tbody(rows...)
		})
	summary := func(t *rx.Track) string {
		locale(t)
		s, e := start.Get(t), end.Get(t)
		switch {
		case s == "":
			return word(t, "wg.range.none")
		case e == "":
			return kit.Msg("wg.range.from", i18n.Str("start", s)).Resolve(ctx)
		}
		if !announceComplete {
			return ""
		}
		return kit.Msg("wg.range.between", i18n.Str("start", s), i18n.Str("end", e)).Resolve(ctx)
	}
	name := o.Label
	if !o.AriaLabel.Zero() {
		name = o.AriaLabel
	}
	items := box(ctx, o.Common, id, calStyle.Sheet())
	items = append(items, h.Role("group"))
	if !name.Zero() {
		items = append(items, name.Attr(ctx, "aria-label"), h.Span(ds.Strong, name.Node(ctx)))
	}
	foot := []h.Item{ds.RowBetween, h.P(rangeSum.Sheet(), h.Role("status"), h.Text(summary))}
	foot = append(foot, h.P(ds.SrOnly, h.Role("status"), h.Text(func(t *rx.Track) string {
		if reason := invalid.Get(t); reason != "" {
			return word(t, "wg.range.invalid."+string(reason))
		}
		return ""
	})))
	if !o.NoClear {
		foot = append(foot, kit.Button(ctx, kit.ButtonOpts{Common: smaller(o.Common), Variant: kit.Ghost, Label: kit.Msg("wg.range.clear"),
			OnClick: func() {
				rx.Batch(ctx, func() { start.Set(""); end.Set(""); invalid.Set("") })
				report()
			}}))
	}
	items = append(items, h.Div(calBox.Sheet(), colTight.Sheet(),
		h.Div(calHead.Sheet(), nav("wg.prevmonth", prev, picker.PrevMonth), h.Span(calTitle.Sheet(), h.ID(id+"-month"), h.Aria("live", "polite"), h.Text(title), feedback.Change(o.Common, func(t *rx.Track) string { return picker.ViewMonth(t).ISO() }, "scale")), nav("wg.nextmonth", next, picker.NextMonth)),
		h.Div(calScroll.Sheet(), h.Table(calGrid.Sheet(), picker.Grid(), h.Aria("multiselectable", "true"), h.Aria("labelledby", id+"-month"), h.Thead(h.Tr(days...)), weeks)),
		h.Div(foot...)), hint(ctx, o.Common, id))
	return o.Themed(h.Div(items...), false)
}
