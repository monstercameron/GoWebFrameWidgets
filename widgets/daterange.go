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
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// DateRangePickerOpts parameterises DateRangePicker. Dates are written 2026-12-19.
type DateRangePickerOpts struct {
	kit.Common
	Label    kit.Text
	Start    *rx.Signal[string] // the first day of the range; nil keeps it inside
	End      *rx.Signal[string] // the last day; empty while only the first is chosen
	Min, Max string
	Monday   bool                              // weeks start on Monday instead of Sunday
	Off      func(date a11y.CalendarDate) bool // days that cannot be picked
	NoClear  bool                              // leaves out the Clear button
	OnChange func(start, end string)           // each time the range changes; end is empty until the second pick
}

var (
	rangeDay = ds.Lazy{Build: func() css.Sheet {
		return sized("height: var(--c-icon); padding: 0; cursor: pointer; border: var(--fw-line-clear); border-radius: var(--fw-radius-sm); font-variant-numeric: tabular-nums",
			motion(css.Transition("var(--fw-transition-fill)")),
			pointerHover("background: var(--fw-subtle-hover)"), ds.FocusRing, css.FocusVisible(ds.Decl("outline-offset: calc(-1 * var(--fw-focus-width))")...),
			ds.Attr(`[data-out="true"]`, "color: var(--fw-muted)"),
			ds.Attr(`[aria-current="date"]`, "border-color: var(--fw-border-strong); font-weight: var(--fw-weight-bold)"),
			ds.Attr(`[data-range="in"]`, "background: var(--fw-accent-tint); border-radius: 0"),
			ds.Attr(`[data-range="start"]`, "background: var(--fw-fg); color: var(--fw-bg)"),
			ds.Attr(`[data-range="end"]`, "background: var(--fw-fg); color: var(--fw-bg)"),
			ds.Attr(`[aria-disabled="true"]`, disabledLook+"; text-decoration: line-through"))
	}}
	rangeSum = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("margin: 0; font-variant-numeric: tabular-nums; color: var(--fw-fg-soft); min-height: var(--fw-space-lg)")
	}}
)

// DateRangePicker picks a first and a last day on one month grid: the first
// press sets the start, the second sets the end (the earlier day is always the
// start), and a third starts again. The arrow keys move by day and week, Page Up
// and Page Down by month, and the summary under the grid is a polite live
// region.
func DateRangePicker(ctx context.Context, o DateRangePickerOpts) h.Node {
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
	first := time.Sunday
	if o.Monday {
		first = time.Monday
	}
	report := func() {
		if o.OnChange != nil {
			o.OnChange(start.Peek(), end.Peek())
		}
	}
	picker := a11y.NewDatePicker(ctx, a11y.DatePickerOptions{
		Initial: parse(start.Peek()), Min: parse(o.Min), Max: parse(o.Max), FirstDayOfWeek: first, IDPrefix: id,
		DisabledFn: func(d a11y.CalendarDate, t *rx.Track) bool { return o.IsDisabled(t) || o.Off != nil && o.Off(d) },
		OnSelect: func(d a11y.CalendarDate) {
			day := d.ISO()
			s, e := start.Peek(), end.Peek()
			switch {
			case s == "" || e != "":
				start.Set(day)
				end.Set("")
			case day < s:
				start.Set(day)
				end.Set(s)
			default:
				end.Set(day)
			}
			report()
		},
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
		case e != "" && iso > s && iso < e:
			return "in"
		}
		return ""
	}
	prev, next := "‹", "›"
	if rtl(ctx) {
		prev, next = next, prev
	}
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
					row = append(row, h.Td(rangeDay.Sheet(), o.SizeAttr(), h.Attr("data-out", strconv.FormatBool(!c.InMonth)), picker.Cell(c.Date),
						h.BindAttr("data-range", func(t *rx.Track) string { return role(iso, t) }),
						h.OnKeyDown(func(e h.Event) {
							if e.Key() == "Enter" || e.Key() == " " {
								e.PreventDefault()
								picker.Select(c.Date)
							}
						}), h.T(strconv.Itoa(c.Date.Day)),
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
		s, e := start.Get(t), end.Get(t)
		switch {
		case s == "":
			return word(t, "wg.range.none")
		case e == "":
			return kit.Msg("wg.range.from", i18n.Str("start", s)).Resolve(ctx)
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
	if !o.NoClear {
		foot = append(foot, kit.Button(ctx, kit.ButtonOpts{Common: smaller(o.Common), Variant: kit.Ghost, Label: kit.Msg("wg.range.clear"),
			OnClick: func() {
				start.Set("")
				end.Set("")
				report()
			}}))
	}
	items = append(items, h.Div(calBox.Sheet(), colTight.Sheet(),
		h.Div(calHead.Sheet(), nav("wg.prevmonth", prev, picker.PrevMonth), h.Span(calTitle.Sheet(), h.ID(id+"-month"), h.Aria("live", "polite"), h.Text(title)), nav("wg.nextmonth", next, picker.NextMonth)),
		h.Table(calGrid.Sheet(), picker.Grid(), h.Aria("labelledby", id+"-month"), h.Thead(h.Tr(days...)), weeks),
		h.Div(foot...)), hint(ctx, o.Common, id))
	return o.Themed(h.Div(items...), false)
}
