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

// Period is a complete date-only reporting interval with its stable preset ID.
type Period struct {
	Preset string
	Start  string // inclusive YYYY-MM-DD
	End    string // inclusive YYYY-MM-DD
}

// PeriodPreset defines a stable preset and resolves it relative to a date.
type PeriodPreset struct {
	ID              string
	Label           kit.Text
	Resolve         func(reference a11y.CalendarDate) (start, end a11y.CalendarDate)
	StepGranularity *PeriodGranularity // nil uses PeriodPickerOpts.Granularity
}

// PeriodGranularity determines how previous and next shift the reference date.
type PeriodGranularity uint8

const (
	// PeriodDay shifts one calendar day.
	PeriodDay PeriodGranularity = iota
	// PeriodWeek shifts seven calendar days.
	PeriodWeek
	// PeriodMonth shifts one calendar month and clamps its day.
	PeriodMonth
	// PeriodQuarter shifts three calendar months.
	PeriodQuarter
	// PeriodYear shifts one calendar year and clamps leap days.
	PeriodYear
)

// PeriodLayout selects how a PeriodPicker arranges its controls.
type PeriodLayout string

// The layouts. The zero value is PeriodStacked.
const (
	// PeriodStacked draws the presets, a row with previous and next, and the
	// range, one under another.
	PeriodStacked PeriodLayout = ""
	// PeriodInline draws previous, the period and next on one line. The period
	// opens the presets and the custom range in a popover, or is plain text
	// when there is nothing to choose.
	PeriodInline PeriodLayout = "inline"
)

// PeriodPickerOpts configures a report period selector.
type PeriodPickerOpts struct {
	kit.Common
	Label        kit.Text
	FormatDate   func(context.Context, a11y.CalendarDate) kit.Text
	FormatPeriod func(context.Context, Period) kit.Text // the whole period in words; replaces the range text in both layouts
	Layout       PeriodLayout
	Value        *rx.Signal[Period]
	Presets      []PeriodPreset
	ReferenceDay a11y.CalendarDate
	Granularity  PeriodGranularity
	Min, Max     string // inclusive date-only limits
	Custom       bool
	// WeekStart is the first day of the week in the custom range's calendar. Nil is
	// Sunday. PeriodWeek steps move by seven days whatever it is.
	WeekStart   *time.Weekday
	PrevLabel   kit.Text // overrides the granularity-aware previous button label
	NextLabel   kit.Text // overrides the granularity-aware next button label
	CancelLabel kit.Text
	OnChange    func(Period)
	OnCancel    func()
}

var periodPickerStyle = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("display: flex; flex-direction: column; gap: var(--fw-space-sm); max-width: 100%"))
}}

var (
	// periodInlineStyle is the one line of PeriodInline. It is positioned so
	// the visually hidden live region inside it stays inside the widget.
	periodInlineStyle = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("position: relative; display: flex; align-items: center; gap: var(--fw-space-xs); flex-wrap: nowrap; min-width: 0; max-width: 100%"))
	}}
	// periodInlineLabel reserves a stable slot so previous and next stay under
	// the pointer as the month length changes, while shrinking on narrow screens.
	periodInlineLabel = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("flex: 0 1 var(--fw-size-review-list); display: flex; justify-content: center; min-width: 0; max-width: 100%"))
	}}
	// periodPlainLabel wraps long periods instead of cutting off the year on narrow screens.
	periodPlainLabel = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: block; flex: 1 1 auto; min-width: 0; max-width: 100%; overflow-wrap: break-word; white-space: normal; text-align: center"))
	}}
	// periodTrigger wraps long period labels instead of truncating with an ellipsis.
	periodTrigger = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("min-width: 0; max-width: 100%; overflow-wrap: break-word; white-space: normal; text-align: center"))
	}}
)

// PeriodPicker chooses stable report presets, steps the current interval, or
// accepts a custom range. Partial custom edits remain drafts until complete.
func PeriodPicker(ctx context.Context, o PeriodPickerOpts) h.Node {
	if ds.Dev {
		warn("PeriodPicker", o.Common, o.problems())
	}
	id := o.ElementID(ctx, "period")
	value := signal(o.Value, Period{})
	day := o.ReferenceDay
	if !day.Valid() {
		day = a11y.Today()
	}
	draftStart, draftEnd := rx.New(""), rx.New("")
	valid := func(p Period) bool {
		s, sok := a11y.ParseISO(p.Start)
		e, eok := a11y.ParseISO(p.End)
		return sok && eok && !s.After(e) && (o.Min == "" || p.Start >= o.Min) && (o.Max == "" || p.End <= o.Max)
	}
	if o.Value == nil || value.Peek().Start == "" || value.Peek().End == "" {
		if len(o.Presets) > 0 && o.Presets[0].Resolve != nil {
			s, e := o.Presets[0].Resolve(day)
			p := Period{Preset: o.Presets[0].ID, Start: s.ISO(), End: e.ISO()}
			if valid(p) {
				value.Set(p)
			}
		}
	}
	restore := func(p Period) {
		rx.Batch(ctx, func() { draftStart.Set(p.Start); draftEnd.Set(p.End) })
	}
	if o.Custom {
		rx.WatchSync(ctx, func(t *rx.Track) { restore(value.Get(t)) })
	}
	commit := func(p Period) bool {
		if !valid(p) {
			return false
		}
		if value.Peek() == p {
			restore(p)
			return true
		}
		value.Set(p)
		if o.OnChange != nil {
			o.OnChange(p)
		}
		return true
	}
	shift := func(date a11y.CalendarDate, direction int, granularity PeriodGranularity) a11y.CalendarDate {
		switch granularity {
		case PeriodDay:
			return date.AddDays(direction)
		case PeriodWeek:
			return date.AddDays(direction * 7)
		case PeriodMonth, PeriodQuarter, PeriodYear:
			months := direction
			if granularity == PeriodQuarter {
				months *= 3
			} else if granularity == PeriodYear {
				months *= 12
			}
			first := time.Date(date.Year, date.Month+time.Month(months), 1, 0, 0, 0, 0, time.UTC)
			y, m, _ := first.Date()
			d := date.Day
			if max := a11y.DaysInMonth(y, m); d > max {
				d = max
			}
			return a11y.CalendarDate{Year: y, Month: m, Day: d}
		default:
			return date
		}
	}
	// Step the resolver's reference, not the first day of its output.
	// Recompute from the original anchor so February cannot lose a day
	// on a round trip from the 29th, 30th or 31st.
	type position struct {
		period Period
		anchor a11y.CalendarDate
		offset int
	}
	pos := position{}
	resolve := func(preset PeriodPreset, date a11y.CalendarDate) Period {
		s, e := preset.Resolve(date)
		return Period{Preset: preset.ID, Start: s.ISO(), End: e.ISO()}
	}
	step := func(direction int) {
		p := value.Peek()
		if p.Preset != "" {
			for _, preset := range o.Presets {
				if preset.ID == p.Preset && preset.Resolve != nil {
					if pos.period != p {
						// An external selection can be anchored to either end of a rolling interval.
						first, ok := a11y.ParseISO(p.Start)
						if !ok {
							return
						}
						anchor := first
						if resolve(preset, day) == p {
							anchor = day
						} else if last, ok := a11y.ParseISO(p.End); ok && resolve(preset, last) == p {
							anchor = last
						}
						pos = position{period: p, anchor: anchor}
					}
					granularity := o.Granularity
					if preset.StepGranularity != nil {
						granularity = *preset.StepGranularity
					}
					offset := pos.offset + direction
					next := resolve(preset, shift(pos.anchor, offset, granularity))
					if commit(next) {
						pos.offset = offset
						pos.period = next
					}
					return
				}
			}
		}
		s, sok := a11y.ParseISO(p.Start)
		e, eok := a11y.ParseISO(p.End)
		if !sok || !eok {
			return
		}
		newStart, newEnd := shift(s, direction, o.Granularity), shift(e, direction, o.Granularity)
		commit(Period{Preset: p.Preset, Start: newStart.ISO(), End: newEnd.ISO()})
	}
	periodLabel := func(t *rx.Track) string {
		p := value.Get(t)
		start, sok := a11y.ParseISO(p.Start)
		end, eok := a11y.ParseISO(p.End)
		if !sok || !eok {
			return ""
		}
		if o.FormatPeriod != nil {
			return o.FormatPeriod(ctx, p).Getter(ctx)(t)
		}
		startText, endText := p.Start, p.End
		if o.FormatDate != nil {
			startText = o.FormatDate(ctx, start).Getter(ctx)(t)
			endText = o.FormatDate(ctx, end).Getter(ctx)(t)
		}
		return kit.Msg("wg.period.range", i18n.Str("start", startText), i18n.Str("end", endText)).Getter(ctx)(t)
	}
	// open is the inline layout's popover. Its choices close it when committed.
	open := rx.New(false)
	presetButtons := func(dismiss func()) []h.Item {
		buttons := make([]h.Item, 0, len(o.Presets))
		for _, preset := range o.Presets {
			preset := preset
			common := smaller(o.Common)
			common.Attrs = []h.Item{h.Attr("data-preset", preset.ID), h.BindAttr("aria-pressed", func(t *rx.Track) string { return strconv.FormatBool(value.Get(t).Preset == preset.ID) })}
			buttons = append(buttons, kit.Button(ctx, kit.ButtonOpts{Common: common, Variant: kit.Ghost, Label: preset.Label,
				OnClick: func() {
					if preset.Resolve == nil {
						return
					}
					p := resolve(preset, day)
					if commit(p) {
						pos = position{period: p, anchor: day}
						dismiss()
					}
				}}))
		}
		return buttons
	}
	customParts := func(dismiss func()) []h.Item {
		parts := []h.Item{dateRangePicker(ctx, DateRangePickerOpts{
			Common: inner(o.Common), Label: kit.Msg("wg.period.custom"), Start: draftStart, End: draftEnd, Min: o.Min, Max: o.Max, WeekStart: o.WeekStart,
			OnChange: func(start, end string) {
				if start != "" && end != "" && commit(Period{Preset: "custom", Start: start, End: end}) {
					dismiss()
				}
			},
		}, false)}
		cancelLabel := o.CancelLabel
		if cancelLabel.Zero() {
			cancelLabel = kit.Msg("wg.period.cancel")
		}
		return append(parts, kit.Button(ctx, kit.ButtonOpts{Common: smaller(o.Common), Variant: kit.Ghost, Label: cancelLabel, OnClick: func() {
			restore(value.Peek())
			if o.OnCancel != nil {
				o.OnCancel()
			}
			dismiss()
		}}))
	}
	prevLabel, nextLabel := periodStepLabels(o)
	noop := func() {}
	parts := append(box(ctx, o.Common, id, periodPickerStyle.Sheet()), h.Role("group"))
	if !o.Label.Zero() {
		parts = append(parts, o.Label.Attr(ctx, "aria-label"))
	}
	if o.Layout == PeriodInline {
		closeChoices := func() { open.Set(false) }
		prev := kit.Button(ctx, kit.ButtonOpts{Common: smaller(o.Common), Variant: kit.Ghost, IconOnly: true, Icon: "\u2039", Label: prevLabel, OnClick: func() { step(-1) }})
		next := kit.Button(ctx, kit.ButtonOpts{Common: smaller(o.Common), Variant: kit.Ghost, IconOnly: true, Icon: "\u203a", Label: nextLabel, OnClick: func() { step(1) }})
		var period h.Node
		if len(o.Presets) > 1 || o.Custom {
			trigger := smaller(o.Common)
			trigger.Attrs = []h.Item{periodTrigger.Sheet()}
			period = h.Span(periodInlineLabel.Sheet(), Popover(ctx, PopoverOpts{Common: trigger, Open: open, Label: kit.Fn(periodLabel), Variant: kit.Ghost, PanelWidth: PopoverWidthLg,
				Body: func(context.Context) h.Node {
					body := []h.Item{periodPickerStyle.Sheet()}
					if len(o.Presets) > 0 {
						body = append(body, h.Div(append([]h.Item{ds.RowWrap}, presetButtons(closeChoices)...)...))
					}
					if o.Custom {
						body = append(body, customParts(closeChoices)...)
					}
					return h.Div(body...)
				}}))
		} else {
			// With nothing to choose, the period is only text.
			period = h.Span(periodInlineLabel.Sheet(), h.Span(periodPlainLabel.Sheet(), h.Text(periodLabel)))
		}
		// The one polite live region: it speaks the period after a step or a choice.
		parts = append(parts, h.Div(periodInlineStyle.Sheet(), prev, period, next, h.Span(ds.SrOnly, h.Aria("live", "polite"), h.Text(periodLabel))))
		return o.Themed(h.Div(parts...), false)
	}
	if !o.Label.Zero() {
		parts = append(parts, h.Span(ds.Strong, o.Label.Node(ctx)))
	}
	parts = append(parts, h.Div(append([]h.Item{ds.RowWrap}, presetButtons(noop)...)...), h.Div(ds.RowWrap, kit.Button(ctx, kit.ButtonOpts{Common: smaller(o.Common), Variant: kit.Ghost, Label: prevLabel, OnClick: func() { step(-1) }}), kit.Button(ctx, kit.ButtonOpts{Common: smaller(o.Common), Variant: kit.Ghost, Label: nextLabel, OnClick: func() { step(1) }})), h.P(ds.Muted, h.Role("status"), h.Text(periodLabel), feedback.Change(o.Common, func(t *rx.Track) string { p := value.Get(t); return p.Start + ":" + p.End }, "scale")))
	if o.Custom {
		parts = append(parts, customParts(noop)...)
	}
	return o.Themed(h.Div(parts...), false)
}

func periodStepLabels(o PeriodPickerOpts) (prev, next kit.Text) {
	suffix := ""
	switch o.Granularity {
	case PeriodDay:
		suffix = ".day"
	case PeriodWeek:
		suffix = ".week"
	case PeriodMonth:
		suffix = ".month"
	case PeriodQuarter:
		suffix = ".quarter"
	case PeriodYear:
		suffix = ".year"
	}
	prev = o.PrevLabel
	if prev.Zero() {
		prev = kit.Msg("wg.period.previous" + suffix)
	}
	next = o.NextLabel
	if next.Zero() {
		next = kit.Msg("wg.period.next" + suffix)
	}
	return prev, next
}
