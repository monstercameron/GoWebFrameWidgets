package widgets

import (
	"context"
	"strconv"
	"time"

	"github.com/monstercameron/GoWebFrameWerks/a11y"
	"github.com/monstercameron/GoWebFrameWerks/anim"
	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// CalendarOpts parameterises Calendar. Dates are written 2026-12-19.
type CalendarOpts struct {
	kit.Common
	Label      kit.Text
	Clearable  bool
	ClearLabel kit.Text
	FormatDate func(context.Context, a11y.CalendarDate) kit.Text
	Placement  a11y.Placement
	Value      *rx.Signal[string]
	Month      *rx.Signal[string] // displayed month, written as YYYY-MM-DD on its first day
	Today      *a11y.CalendarDate
	ReadOnly   bool
	DayMeta    func(a11y.CalendarDate) CalendarDayMeta
	DayContent func(context.Context, a11y.CalendarDate) h.Node
	Events     []CalendarEvent
	View       *rx.Signal[CalendarView]
	Min, Max   string
	Monday     bool                              // weeks start on Monday instead of Sunday
	Off        func(date a11y.CalendarDate) bool // days that cannot be picked
	Popup      bool                              // a button that opens the calendar
	OnChange   func(date string)
}

// CalendarDayMeta adds a short accessible label and a compact count to a day.
type CalendarDayMeta struct {
	Label kit.Text
	Count int
}

// CalendarEvent is one keyed agenda item attached to a date.
type CalendarEvent struct {
	ID    string
	Date  string // YYYY-MM-DD
	Label kit.Text
	Body  func(context.Context) h.Node
}

// CalendarView selects the calendar grid or its agenda list.
type CalendarView uint8

const (
	// CalendarGrid shows the month grid.
	CalendarGrid CalendarView = iota
	// CalendarAgenda shows event items grouped by date.
	CalendarAgenda
)

var (
	calStyle = ds.Lazy{Build: func() css.Sheet {
		return kit.SizedSheet(css.Decls("display: flex; flex-direction: column; gap: var(--fw-space-xs); width: var(--fw-size-calendar); max-width: 100%; font-size: var(--c-text); color: var(--fw-fg)"))
	}}
	calBox = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("padding: var(--fw-space-sm); background: var(--fw-surface); border: var(--fw-line-subtle); border-radius: var(--fw-radius-md)"))
	}}
	calPop  = ds.Lazy{Build: func() css.Sheet { return css.Style(floating.Sheet(), css.Decls("padding: var(--fw-space-sm)")) }}
	calHead = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; align-items: center; justify-content: space-between; gap: var(--fw-space-xs)"))
	}}
	calTitle = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("font-weight: var(--fw-weight-semibold); text-align: center"))
	}}
	calGrid = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("width: 100%; table-layout: fixed; border-collapse: collapse; text-align: center"))
	}}
	calDow = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("padding: var(--fw-space-2xs) 0; font-size: var(--fw-text-xs); font-weight: var(--fw-weight-semibold); color: var(--fw-muted)"))
	}}
	calCount = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("font-size: var(--fw-text-xs); line-height: var(--fw-leading-none); color: var(--fw-muted)"))
	}}
	calDay = ds.Lazy{Build: func() css.Sheet {
		return kit.SizedSheet(css.Decls("height: var(--c-icon); padding: 0; cursor: pointer; border: var(--fw-line-clear); border-radius: var(--fw-radius-sm); font-variant-numeric: tabular-nums"),
			motion(css.Transition("var(--fw-transition-fill)")),
			pointerHover(css.Decls("background: var(--fw-subtle-hover)")), ds.FocusRing, css.FocusVisible(css.Decls("outline-offset: calc(-1 * var(--fw-focus-width))")),
			css.AttrSel(`[data-out="true"]`, css.Decls("color: var(--fw-muted)")),
			css.AttrSel(`[aria-current="date"]`, css.Decls("border-color: var(--fw-border-strong); font-weight: var(--fw-weight-bold)")),
			css.AttrSel(`[data-today="true"]`, css.Decls("box-shadow: inset 0 0 0 var(--fw-border-width) var(--fw-border-strong)")),
			css.AttrSel(`[aria-selected="true"]`, css.Decls("background: var(--fw-fg); color: var(--fw-bg)")),
			css.AttrSel(`[aria-disabled="true"]`, css.Decls(disabledLook+"; text-decoration: line-through")))
	}}
)

// Calendar picks a day from a month grid. The arrow keys move by day and week,
// Page Up and Page Down by month.
func Calendar(ctx context.Context, o CalendarOpts) h.Node {
	if ds.Dev {
		warn("Calendar", o.Common, o.problems())
	}
	id := o.ElementID(ctx, "cal")
	value := signal(o.Value, "")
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
	syncing := false
	var picked func()
	var picker *a11y.DatePicker
	var setMonth func(a11y.CalendarDate)
	var newPicker func(*a11y.CalendarDate) *a11y.DatePicker
	newPicker = func(initial *a11y.CalendarDate) *a11y.DatePicker {
		return a11y.NewDatePicker(ctx, a11y.DatePickerOptions{
			Initial: initial, Min: parse(o.Min), Max: parse(o.Max), FirstDayOfWeek: first, IDPrefix: id,
			DisabledFn: func(d a11y.CalendarDate, t *rx.Track) bool { return o.IsDisabled(t) || o.Off != nil && o.Off(d) },
			OnSelect: func(d a11y.CalendarDate) {
				if syncing || o.ReadOnly {
					return
				}
				value.Set(d.ISO())
				if o.Month != nil {
					o.Month.Set(picker.ViewMonth(rx.Untracked()).ISO())
				}
				if o.OnChange != nil {
					o.OnChange(d.ISO())
				}
				if picked != nil {
					picked()
				}
			},
		})
	}
	picker = newPicker(parse(value.Peek()))
	setMonth = func(target a11y.CalendarDate) {
		target = a11y.CalendarDate{Year: target.Year, Month: target.Month, Day: 1}
		for i := 0; i < 120000; i++ {
			current := picker.ViewMonth(rx.Untracked())
			if current.Equal(target) {
				return
			}
			if current.Before(target) {
				picker.NextMonth()
				continue
			}
			picker.PrevMonth()
		}
	}
	if o.Month != nil {
		if month := parse(o.Month.Peek()); month != nil {
			setMonth(*month)
		}
		rx.WatchSync(ctx, func(t *rx.Track) {
			if month := parse(o.Month.Get(t)); month != nil {
				setMonth(*month)
			}
		})
	}
	// Code can pick a day by setting Value; that is not the user's doing.
	rx.WatchSync(ctx, func(t *rx.Track) {
		d := parse(value.Get(t))
		if d == nil {
			return
		}
		if now := picker.Selected(rx.Untracked()); now == nil || !now.Equal(*d) {
			syncing = true
			picker.Select(*d)
			syncing = false
			if o.Month != nil {
				if month := parse(o.Month.Peek()); month != nil {
					setMonth(*month)
				}
			}
		}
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
	dateLabel := func(t *rx.Track) string {
		locale(t)
		s := value.Get(t)
		d, ok := a11y.ParseISO(s)
		if !ok {
			return kit.Msg("wg.choosedate").Resolve(ctx)
		}
		if o.FormatDate != nil {
			return o.FormatDate(ctx, d).Resolve(ctx)
		}
		return s
	}
	monthChanged := func(move func()) {
		move()
		if o.Month != nil {
			o.Month.Set(picker.ViewMonth(rx.Untracked()).ISO())
		}
	}
	clearButton := func() h.Node {
		label := o.ClearLabel
		if label.Zero() {
			label = kit.Msg("wg.calendar.clear")
		}
		return kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{Size: kit.SizeSm, Disabled: func(t *rx.Track) bool { return o.IsDisabled(t) || value.Get(t) == "" }}, Variant: kit.Ghost, Label: label,
			OnClick: func() {
				if value.Peek() == "" {
					return
				}
				value.Set("")
				if o.OnChange != nil {
					o.OnChange("")
				}
			}})
	}
	prev, next := "\u2039", "\u203a"
	if rtl(ctx) {
		prev, next = next, prev
	}
	nav := func(key, icon string, move func()) h.Node {
		return kit.Button(ctx, kit.ButtonOpts{Common: smaller(o.Common), Variant: kit.Ghost, IconOnly: true, Icon: icon, Label: kit.Msg(key), OnClick: func() { monthChanged(move) }})
	}
	name := o.Label
	if !o.AriaLabel.Zero() {
		name = o.AriaLabel
	}

	body := func(context.Context) h.Node {
		head := h.Div(calHead.Sheet(), nav("wg.prevmonth", prev, picker.PrevMonth), h.Span(calTitle.Sheet(), h.ID(id+"-month"), h.Aria("live", "polite"), h.Text(title)), nav("wg.nextmonth", next, picker.NextMonth))
		days := []h.Item{}
		for i := range 7 {
			n := (int(first) + i) % 7
			days = append(days, h.Th(calDow.Sheet(), h.Attr("scope", "col"), h.Text(func(t *rx.Track) string { return word(t, "wg.day."+strconv.Itoa(n)) })))
		}
		weeks := h.ForSlice(func(t *rx.Track) []string {
			return []string{picker.ViewMonth(t).ISO()}
		},
			func(s string) string { return s }, func(a, b string) bool { return a == b },
			func(context.Context, rx.Read[string], rx.Read[int]) h.Node {
				cells := picker.MonthGrid(rx.Untracked())
				rows := make([]h.Item, 0, 6)
				for week := 0; week+7 <= len(cells); week += 7 {
					row := make([]h.Item, 0, 7)
					for _, c := range cells[week : week+7] {
						out := strconv.FormatBool(!c.InMonth)
						meta := CalendarDayMeta{}
						if o.DayMeta != nil {
							meta = o.DayMeta(c.Date)
						}
						if meta.Count == 0 {
							for _, event := range o.Events {
								if event.Date == c.Date.ISO() {
									meta.Count++
								}
							}
						}
						label := func(t *rx.Track) string {
							locale(t)
							text := c.Date.ISO()
							if o.FormatDate != nil {
								text = o.FormatDate(ctx, c.Date).Resolve(ctx)
							}
							if !meta.Label.Zero() {
								text += ", " + meta.Label.Resolve(ctx)
							}
							if o.Today != nil && o.Today.Equal(c.Date) {
								text += ", " + kit.Msg("wg.calendar.today").Resolve(ctx)
							}
							if meta.Count > 0 {
								text += ", " + kit.Msg("wg.calendar.events", i18n.Int("count", meta.Count)).Resolve(ctx)
							}
							return text
						}
						children := []h.Item{picker.Cell(c.Date), h.BindAttr("aria-selected", func(t *rx.Track) string {
							return strconv.FormatBool(value.Get(t) == c.Date.ISO())
						}), h.BindAttr("aria-current", func(_ *rx.Track) string {
							if o.Today != nil {
								if o.Today.Equal(c.Date) {
									return "date"
								}
								return ""
							}
							if c.Today {
								return "date"
							}
							return ""
						}), h.OnKeyDown(func(e h.Event) {
							if e.Key() == "Enter" || e.Key() == " " {
								e.PreventDefault()
								picker.Select(c.Date)
							}
						}), h.T(strconv.Itoa(c.Date.Day))}
						if o.DayContent != nil {
							children = append(children, o.DayContent(ctx, c.Date))
						}
						if meta.Count > 0 {
							children = append(children, h.Span(calCount.Sheet(), h.Aria("hidden", "true"), h.T(strconv.Itoa(meta.Count))))
						}
						cellItems := []h.Item{calDay.Sheet(), o.SizeAttr(), h.Attr("data-out", out), h.Attr("data-today", strconv.FormatBool(o.Today != nil && o.Today.Equal(c.Date))), h.BindAttr("aria-label", label), h.OnKeyDown(func(h.Event) {
							if o.Month != nil {
								o.Month.Set(picker.ViewMonth(rx.Untracked()).ISO())
							}
						})}
						row = append(row, h.Td(append(cellItems, children...)...))
					}
					rows = append(rows, h.Tr(row...))
				}
				return h.Tbody(rows...)
			})
		grid := h.Table(calGrid.Sheet(), picker.Grid(), h.Aria("labelledby", id+"-month"), h.Aria("readonly", strconv.FormatBool(o.ReadOnly)), h.Thead(h.Tr(days...)), weeks)
		content := []h.Item{head}
		if o.View != nil {
			viewButtons := h.Div(ds.RowWrap, kit.Button(ctx, kit.ButtonOpts{Common: smaller(o.Common), Variant: kit.Ghost, Label: kit.Msg("wg.calendar.grid"), OnClick: func() { o.View.Set(CalendarGrid) }}),
				kit.Button(ctx, kit.ButtonOpts{Common: smaller(o.Common), Variant: kit.Ghost, Label: kit.Msg("wg.calendar.agenda"), OnClick: func() { o.View.Set(CalendarAgenda) }}))
			agenda := h.ForSlice(func(t *rx.Track) []string {
				m := picker.ViewMonth(t)
				ids := make([]string, 0, len(o.Events))
				for _, event := range o.Events {
					if d, ok := a11y.ParseISO(event.Date); ok && d.Year == m.Year && d.Month == m.Month {
						ids = append(ids, event.ID)
					}
				}
				return ids
			}, func(a string) string { return a }, func(a, b string) bool { return a == b }, func(_ context.Context, id rx.Read[string], _ rx.Read[int]) h.Node {
				for _, event := range o.Events {
					if event.ID == id.Peek() {
						content := []h.Item{h.Span(ds.Muted, h.T(event.Date)), h.Span(h.T(event.Label.Resolve(ctx)))}
						if event.Body != nil {
							content = append(content, event.Body(ctx))
						}
						return h.Li(append([]h.Item{h.Attr("data-event-id", event.ID)}, content...)...)
					}
				}
				return h.Li()
			})
			content = append(content, viewButtons, h.If(func(t *rx.Track) bool { return o.View.Get(t) == CalendarAgenda },
				func(context.Context) h.Node {
					return h.Ul(h.Aria("label", kit.Msg("wg.calendar.agenda").Resolve(ctx)), agenda)
				}), h.If(func(t *rx.Track) bool { return o.View.Get(t) != CalendarAgenda },
				func(context.Context) h.Node { return grid }))
		} else {
			content = append(content, grid)
		}
		if o.Clearable {
			content = append(content, clearButton())
		}
		return h.Fragment(content...)
	}

	items := box(ctx, o.Common, id, calStyle.Sheet())
	items = append(items, h.Role("group"))
	if !o.Popup {
		if !name.Zero() {
			items = append(items, name.Attr(ctx, "aria-label"), h.Span(ds.Strong, name.Node(ctx)))
		}
		items = append(items, h.Div(calBox.Sheet(), colTight.Sheet(), body(ctx)), hint(ctx, o.Common, id))
		return o.Themed(h.Div(items...), false)
	}

	open := rx.New(false)
	anchor := &h.ElRef{}
	picked = func() {
		open.Set(false)
		anchor.Find("button").Focus()
	}
	trigger := kit.Button(ctx, kit.ButtonOpts{
		Common: kit.Common{ID: id + "-open", Size: o.Size, SizeFn: o.SizeFn, Disabled: o.Disabled, Attrs: append([]h.Item{
			h.Aria("haspopup", "dialog"), h.BindAttr("aria-expanded", flag(open.Get)),
		}, o.Attrs...)},
		Variant: kit.Secondary, Icon: "\u25be", IconPos: kit.IconEnd,
		Label:   kit.Fn(dateLabel),
		OnClick: func() { open.Set(!open.Peek()) },
	})
	panel := anim.If(open.Get, anim.Fade(anim.WithDuration(ds.Duration("--fw-duration-fast"))), func(ctx context.Context) h.Node {
		attrs := []h.Item{calPop.Sheet(), calStyle.Sheet(), o.SizeAttr(), h.Role("dialog"), h.Aria("labelledby", id+"-month")}
		placement := o.Placement
		attrs = append(attrs, place(ctx, anchor, placement, false)...)
		return h.Div(append(attrs, body(ctx))...)
	})
	wrap := []h.Item{fit.Sheet(), h.ID(id), h.Ref(anchor), o.SizeAttr()}
	wrap = append(wrap, dismissal(open.Peek, func() { open.Set(false) }, anchor)...)
	return o.Themed(h.Span(append(wrap, trigger, panel)...), false)
}
