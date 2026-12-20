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

// PeriodPickerOpts configures a report period selector.
type PeriodPickerOpts struct {
	kit.Common
	Label        kit.Text
	FormatDate   func(context.Context, a11y.CalendarDate) kit.Text
	Value        *rx.Signal[Period]
	Presets      []PeriodPreset
	ReferenceDay a11y.CalendarDate
	Granularity  PeriodGranularity
	Min, Max     string // inclusive date-only limits
	Custom       bool
	CancelLabel  kit.Text
	OnChange     func(Period)
	OnCancel     func()
}

var periodPickerStyle = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("display: flex; flex-direction: column; gap: var(--fw-space-sm); max-width: 100%"))
}}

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
				}
			}}))
	}
	previous := kit.Button(ctx, kit.ButtonOpts{Common: smaller(o.Common), Variant: kit.Ghost, Label: kit.Msg("wg.period.previous"), OnClick: func() { step(-1) }})
	next := kit.Button(ctx, kit.ButtonOpts{Common: smaller(o.Common), Variant: kit.Ghost, Label: kit.Msg("wg.period.next"), OnClick: func() { step(1) }})
	periodLabel := func(t *rx.Track) string {
		p := value.Get(t)
		start, sok := a11y.ParseISO(p.Start)
		end, eok := a11y.ParseISO(p.End)
		if !sok || !eok {
			return ""
		}
		startText, endText := p.Start, p.End
		if o.FormatDate != nil {
			startText = o.FormatDate(ctx, start).Getter(ctx)(t)
			endText = o.FormatDate(ctx, end).Getter(ctx)(t)
		}
		return kit.Msg("wg.period.range", i18n.Str("start", startText), i18n.Str("end", endText)).Getter(ctx)(t)
	}
	parts := append(box(ctx, o.Common, id, periodPickerStyle.Sheet()), h.Role("group"))
	if !o.Label.Zero() {
		parts = append(parts, o.Label.Attr(ctx, "aria-label"), h.Span(ds.Strong, o.Label.Node(ctx)))
	}
	parts = append(parts, h.Div(append([]h.Item{ds.RowWrap}, buttons...)...), h.Div(ds.RowWrap, previous, next), h.P(ds.Muted, h.Role("status"), h.Text(periodLabel), feedback.Change(o.Common, func(t *rx.Track) string { p := value.Get(t); return p.Start + ":" + p.End }, "scale")))
	if o.Custom {
		parts = append(parts, dateRangePicker(ctx, DateRangePickerOpts{
			Common: inner(o.Common), Label: kit.Msg("wg.period.custom"), Start: draftStart, End: draftEnd, Min: o.Min, Max: o.Max,
			OnChange: func(start, end string) {
				if start != "" && end != "" {
					commit(Period{Preset: "custom", Start: start, End: end})
				}
			},
		}, false))
		cancelLabel := o.CancelLabel
		if cancelLabel.Zero() {
			cancelLabel = kit.Msg("wg.period.cancel")
		}
		parts = append(parts, kit.Button(ctx, kit.ButtonOpts{Common: smaller(o.Common), Variant: kit.Ghost, Label: cancelLabel, OnClick: func() {
			restore(value.Peek())
			if o.OnCancel != nil {
				o.OnCancel()
			}
		}}))
	}
	return o.Themed(h.Div(parts...), false)
}
