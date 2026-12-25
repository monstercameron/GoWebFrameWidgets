package widgets

import (
	"context"
	"strconv"
	"sync"
	"time"

	"github.com/monstercameron/GoWebFrameWerks/a11y"
	"github.com/monstercameron/GoWebFrameWerks/anim"
	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/internal/feedback"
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
	DayMeta    func(a11y.CalendarDate) CalendarDayMeta // read once, when a month is drawn
	// DayMetaFn is DayMeta for data that changes or arrives late. The mark and the
	// accessible name of a day are read again whenever something it tracked changes,
	// in place, so the focus stays where it is. It runs more than once for each day
	// shown, so look the day up rather than compute it. It replaces DayMeta.
	DayMetaFn  func(t *rx.Track, day a11y.CalendarDate) CalendarDayMeta
	DayContent func(context.Context, a11y.CalendarDate) h.Node
	WeekLabel  kit.Text // the header of the week column; zero reads "Week"
	// WeekContent draws a summary for each week, such as its totals. It is built twice
	// per week, once for the column and once for the phone line, so it must not put an
	// element ID in its output.
	WeekContent func(ctx context.Context, first a11y.CalendarDate) h.Node
	Events      []CalendarEvent
	View        *rx.Signal[CalendarView]
	Min, Max    string
	Monday      bool // weeks start on Monday instead of Sunday; WeekStart takes any day
	// WeekStart is the first day of the week, such as time.Saturday. Nil follows Monday.
	WeekStart *time.Weekday
	Off       func(date a11y.CalendarDate) bool // days that cannot be picked
	Popup     bool                              // a button that opens the calendar
	// Fluid fills the container, up to a comfortable width, and puts DayContent on a
	// line of its own below the number, so that a day has room for an amount. From
	// about 30rem on the cells are taller, with the number in the corner; in less
	// room they are compact.
	Fluid    bool
	OnChange func(date string)
	// Selected reports whether a day is selected when multiple days can be
	// chosen. When non-nil, it sets aria-selected on every day and
	// aria-multiselectable="true" on the grid; otherwise Value alone controls
	// aria-selected.
	Selected func(t *rx.Track, day a11y.CalendarDate) bool
	// OnPress is called when a day cell is activated by pointer or keyboard,
	// reporting the ISO date and whether Ctrl/Meta or Shift was held.
	// OnChange continues to fire as before.
	OnPress func(CalendarPress)
}

// CalendarPress describes a day press along with modifier keys held at the time.
type CalendarPress struct {
	Date  string
	Ctrl  bool // Ctrl or Meta (Cmd)
	Shift bool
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
		return kit.SizedSheet(css.Decls("container-type: inline-size; contain-intrinsic-inline-size: var(--fw-size-calendar); display: flex; flex-direction: column; gap: var(--fw-space-xs); width: var(--fw-size-calendar); max-width: 100%; font-size: var(--c-text); color: var(--fw-fg)"),
			css.AttrSel(`[data-fluid="true"]`, css.Decls("width: 100%; max-width: var(--fw-size-calendar-fluid)")))
	}}
	calBox = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("padding: var(--fw-space-sm); background: var(--fw-surface); border: var(--fw-line-subtle); border-radius: var(--fw-radius-md)"))
	}}
	calPop  = ds.Lazy{Build: func() css.Sheet { return css.Style(floating.Sheet(), css.Decls("padding: var(--fw-space-sm)")) }}
	calHead = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; align-items: center; justify-content: space-between; gap: var(--fw-space-xs)"),
			css.Container(calNarrow(), css.Decls("flex-wrap: wrap")))
	}}
	calTitle = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("font-weight: var(--fw-weight-semibold); text-align: center"),
			css.Container(calNarrow(), css.Decls("order: -1; flex-basis: 100%")))
	}}
	// calScroll lets a month whose seven columns do not fit scroll in its own box. It
	// is positioned, so that the hidden words in the cells scroll with them.
	calScroll = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("position: relative; min-width: 0; overflow-x: auto"))
	}}
	calGrid = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("width: 100%; min-width: var(--fw-size-calendar-days); table-layout: fixed; border-collapse: collapse; text-align: center"),
			css.AttrSel(`[data-fluid="true"]`, css.Decls("min-width: var(--fw-size-calendar-days-wide)")))
	}}
	// calNumber is the number of a day. It is in the corner of a roomy cell.
	calNumber = ds.Lazy{Build: func() css.Sheet { return css.Style(css.Decls("white-space: nowrap")) }}
	// calContent is DayContent in a Fluid calendar, on a line of its own.
	calContent = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("font-size: var(--fw-text-xs); overflow-wrap: break-word"), css.Container(calRoomy(), css.Decls("padding-block-start: var(--fw-space-2xs); font-size: var(--fw-text-sm)")))
	}}
	calDow = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("padding: var(--fw-space-2xs) 0; font-size: var(--fw-text-xs); font-weight: var(--fw-weight-semibold); color: var(--fw-muted); white-space: nowrap"),
			css.AttrSel(`[data-fluid="true"]`, css.Container(calRoomy(), css.Decls("padding-inline: var(--fw-space-xs); text-align: start"))))
	}}
	calCount = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("font-size: var(--fw-text-xs); line-height: var(--fw-leading-none); color: var(--fw-muted)"),
			css.AttrSel(`[data-fluid="true"]`, css.Decls("padding-inline-start: var(--fw-space-2xs)")))
	}}
	// calWide widens the grid for the week column; the attribute makes it win over calStyle's width.
	calWide = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.AttrSel(`[data-week-summary="true"]`, css.Decls("width: var(--fw-size-calendar-week)"), css.AttrSel(`[data-fluid="true"]`, css.Decls("width: 100%"))))
	}}
	calWeekHead = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("width: var(--fw-size-calendar-week-col); text-align: end"), css.Media(ds.BelowMD, css.Decls("display: none")))
	}}
	calWeekCell = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("width: var(--fw-size-calendar-week-col); padding: var(--fw-space-2xs); text-align: end; font-size: var(--fw-text-sm); color: var(--fw-fg-soft); font-variant-numeric: tabular-nums; overflow-wrap: break-word"),
			css.Media(ds.BelowMD, css.Decls("display: none")))
	}}
	// calWeekLine is the summary under its week on phones: a row across the seven days.
	calWeekLine = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: none"), css.Media(ds.BelowMD, css.Decls("display: table-row")))
	}}
	calWeekLineCell = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("padding: var(--fw-space-2xs) var(--fw-space-xs) var(--fw-space-xs); text-align: start; font-size: var(--fw-text-sm); color: var(--fw-fg-soft); overflow-wrap: break-word"))
	}}
	calDay = ds.Lazy{Build: func() css.Sheet {
		return kit.SizedSheet(css.Decls("height: var(--c-icon); padding: 0; cursor: pointer; border: var(--fw-line-clear); border-radius: var(--fw-radius-sm); font-variant-numeric: tabular-nums"),
			motion(css.Transition("var(--fw-transition-fill)")),
			css.AttrSel(`[data-fluid="true"]`, css.Container(calRoomy(), css.Decls("height: var(--fw-size-calendar-cell); padding: var(--fw-space-2xs) var(--fw-space-xs); vertical-align: top; text-align: start; border: var(--fw-line-subtle)"))),
			pointerHover(css.Decls("background: var(--fw-subtle-hover)")), ds.FocusRing, css.FocusVisible(css.Decls("outline-offset: calc(-1 * var(--fw-focus-width))")),
			css.AttrSel(`[data-out="true"]`, css.Decls("color: var(--fw-muted)")),
			css.AttrSel(`[aria-current="date"]`, css.Decls("border-color: var(--fw-border-strong); font-weight: var(--fw-weight-bold)")),
			css.AttrSel(`[data-today="true"]`, css.Decls("box-shadow: inset 0 0 0 var(--fw-border-width) var(--fw-border-strong)")),
			css.AttrSel(`[aria-selected="true"]`, css.Decls("background: var(--fw-fg); color: var(--fw-bg)")),
			css.AttrSel(`[aria-disabled="true"]`, css.Decls(disabledLook+"; text-decoration: line-through")))
	}}
)

// calNarrow is a calendar with no room for the name of a month between its two
// buttons, and calRoomy one with room for more than the number in a cell. Both go
// by the calendar's own width, as it often stands in a column.
func calNarrow() string { return "(max-width: " + ds.Value("--fw-size-calendar-narrow") + ")" }
func calRoomy() string  { return "(min-width: " + ds.Value("--fw-size-calendar-roomy") + ")" }

// Calendar picks a day from a month grid. The arrow keys move by day and week,
// Page Up and Page Down by month.
func Calendar(ctx context.Context, o CalendarOpts) h.Node {
	if ds.Dev {
		warn("Calendar", o.Common, o.problems())
	}
	id := o.ElementID(ctx, "cal")
	value := signal(o.Value, "")
	if o.Popup {
		o.Fluid = false // the panel over the page has a width of its own
	}
	fluid := h.Group()
	if o.Fluid {
		fluid = h.Attr("data-fluid", "true")
	}
	parse := func(s string) *a11y.CalendarDate {
		if d, ok := a11y.ParseISO(s); ok {
			return &d
		}
		return nil
	}
	first := firstWeekday(o.WeekStart, o.Monday)
	syncing := false
	var picked func()
	var picker *a11y.DatePicker
	picker = a11y.NewDatePicker(ctx, a11y.DatePickerOptions{
		Initial: parse(value.Peek()), Min: parse(o.Min), Max: parse(o.Max), FirstDayOfWeek: first, IDPrefix: id,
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
	// A controlled month may be distant or outside the available bounds.
	// Let the date picker resolve it without walking through intervening months.
	if o.Month != nil {
		rx.WatchSync(ctx, func(t *rx.Track) {
			if month := parse(o.Month.Get(t)); month != nil && !o.IsDisabled(t) {
				picker.SetViewMonth(*month)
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
					picker.SetViewMonth(*month)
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
		return kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{Size: kit.SizeSm, Disabled: func(t *rx.Track) bool { return o.ReadOnly || o.IsDisabled(t) || value.Get(t) == "" }}, Variant: kit.Ghost, Label: label,
			OnClick: func() {
				if o.ReadOnly || value.Peek() == "" {
					return
				}
				value.Set("")
				if o.OnChange != nil {
					o.OnChange("")
				}
			}})
	}
	// The browser mirrors these characters in right-to-left text.
	prev, next := "\u2039", "\u203a"
	nav := func(key, icon string, move func()) h.Node {
		return kit.Button(ctx, kit.ButtonOpts{Common: smaller(o.Common), Variant: kit.Ghost, IconOnly: true, Icon: icon, Label: kit.Msg(key), OnClick: func() { monthChanged(move) }})
	}
	name := o.Label
	if !o.AriaLabel.Zero() {
		name = o.AriaLabel
	}

	eventsByMonth := make(map[string][]string)
	eventsByID := make(map[string]CalendarEvent, len(o.Events))
	counts := make(map[string]int)
	for _, event := range o.Events {
		if _, ok := a11y.ParseISO(event.Date); !ok {
			continue
		}
		counts[event.Date]++
		if o.View != nil {
			key := event.Date[:7]
			eventsByMonth[key] = append(eventsByMonth[key], event.ID)
			eventsByID[event.ID] = event
		}
	}
	body := func(context.Context) h.Node {
		head := h.Div(calHead.Sheet(), nav("wg.prevmonth", prev, picker.PrevMonth), h.Span(calTitle.Sheet(), h.ID(id+"-month"), h.Aria("live", "polite"), h.Text(title), feedback.Change(o.Common, func(t *rx.Track) string { return picker.ViewMonth(t).ISO() }, "scale")), nav("wg.nextmonth", next, picker.NextMonth))
		days := []h.Item{}
		for i := range 7 {
			n := (int(first) + i) % 7
			days = append(days, h.Th(calDow.Sheet(), fluid, h.Attr("scope", "col"), h.Text(func(t *rx.Track) string { return word(t, "wg.day."+strconv.Itoa(n)) })))
		}
		if o.WeekContent != nil {
			label := o.WeekLabel
			if label.Zero() {
				label = kit.Msg("wg.calendar.week")
			}
			days = append(days, h.Th(calDow.Sheet(), calWeekHead.Sheet(), h.Attr("scope", "col"), h.Attr("data-week-part", "head"), label.Node(ctx)))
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
						drawn := CalendarDayMeta{}
						if o.DayMeta != nil && o.DayMetaFn == nil {
							drawn = o.DayMeta(c.Date)
						}
						metaOf := func(t *rx.Track) CalendarDayMeta {
							meta := drawn
							if o.DayMetaFn != nil {
								meta = o.DayMetaFn(t, c.Date)
							}
							if meta.Count == 0 {
								meta.Count = counts[c.Date.ISO()]
							}
							return meta
						}
						label := func(t *rx.Track) string {
							locale(t)
							meta := metaOf(t)
							text := c.Date.ISO()
							if o.FormatDate != nil {
								text = o.FormatDate(ctx, c.Date).Resolve(ctx)
							}
							if !meta.Label.Zero() {
								text += ", " + meta.Label.Getter(ctx)(t)
							}
							if o.Today != nil && o.Today.Equal(c.Date) {
								text += ", " + kit.Msg("wg.calendar.today").Resolve(ctx)
							}
							if meta.Count > 0 {
								text += ", " + calendarEventCount(ctx, meta.Count)
							}
							return text
						}
						emitPress := func(e h.Event) {
							if o.OnPress == nil || o.ReadOnly || o.IsDisabled(rx.Untracked()) || (o.Off != nil && o.Off(c.Date)) {
								return
							}
							o.OnPress(CalendarPress{
								Date:  c.Date.ISO(),
								Ctrl:  e.CtrlKey() || e.MetaKey(),
								Shift: e.ShiftKey(),
							})
						}
						children := []h.Item{picker.Cell(c.Date), h.BindAttr("aria-selected", func(t *rx.Track) string {
							if o.Selected != nil {
								return strconv.FormatBool(o.Selected(t, c.Date))
							}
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
						}), h.On("mousedown", func(e h.Event) {
							if e.ShiftKey() {
								e.PreventDefault()
							}
						}), h.On("click", func(e h.Event) {
							emitPress(e)
						}), h.OnKeyDown(func(e h.Event) {
							if e.Key() == "Enter" || e.Key() == " " {
								e.PreventDefault()
								picker.Select(c.Date)
								emitPress(e)
							}
						}), h.Span(calNumber.Sheet(), h.T(strconv.Itoa(c.Date.Day)))}
						if o.DayContent != nil && !o.Fluid {
							children = append(children, o.DayContent(ctx, c.Date))
						}
						count := func(t *rx.Track) string {
							if n := metaOf(t).Count; n > 0 {
								return strconv.Itoa(n)
							}
							return ""
						}
						// A mark that can change keeps its element, empty while there is nothing to count.
						if o.DayMetaFn != nil {
							children = append(children, h.Span(calCount.Sheet(), fluid, h.Aria("hidden", "true"), h.Text(count)))
						} else if n := count(rx.Untracked()); n != "" {
							children = append(children, h.Span(calCount.Sheet(), fluid, h.Aria("hidden", "true"), h.T(n)))
						}
						if o.DayContent != nil && o.Fluid {
							children = append(children, h.Div(calContent.Sheet(), o.DayContent(ctx, c.Date)))
						}
						cellItems := []h.Item{calDay.Sheet(), fluid, o.SizeAttr(), h.Attr("data-out", out), h.Attr("data-today", strconv.FormatBool(o.Today != nil && o.Today.Equal(c.Date))), h.BindAttr("aria-label", label)}
						row = append(row, h.Td(append(cellItems, children...)...))
					}
					// The summary is a row header, not a day: it has no date and takes no focus.
					var line h.Node
					if o.WeekContent != nil {
						start := cells[week].Date
						row = append(row, h.Td(calWeekCell.Sheet(), h.Attr("role", "rowheader"), h.Attr("data-week-part", "cell"), o.WeekContent(ctx, start)))
						line = h.Tr(calWeekLine.Sheet(), h.Attr("data-week-part", "line"),
							h.Td(calWeekLineCell.Sheet(), h.Attr("role", "rowheader"), h.Attr("colspan", "7"), h.Attr("data-week-part", "line-cell"), o.WeekContent(ctx, start)))
					}
					rows = append(rows, h.Tr(row...))
					if line != nil {
						rows = append(rows, line)
					}
				}
				return h.Tbody(rows...)
			})
		// The grid handles navigation after the key leaves its cell.
		gridAttrs := []h.Item{calGrid.Sheet(), fluid, picker.Grid(), h.OnKeyDown(func(h.Event) {
			if o.Month != nil {
				o.Month.Set(picker.ViewMonth(rx.Untracked()).ISO())
			}
		}), h.Aria("labelledby", id+"-month"), h.Aria("readonly", strconv.FormatBool(o.ReadOnly))}
		if o.Selected != nil {
			gridAttrs = append(gridAttrs, h.Aria("multiselectable", "true"))
		}
		grid := h.Div(calScroll.Sheet(), h.Table(append(gridAttrs, h.Thead(h.Tr(days...)), weeks)...))
		content := []h.Item{head}
		if o.View != nil {
			viewButtons := h.Div(ds.RowWrap, kit.Button(ctx, kit.ButtonOpts{Common: smaller(o.Common), Variant: kit.Ghost, Label: kit.Msg("wg.calendar.grid"), OnClick: func() { o.View.Set(CalendarGrid) }}),
				kit.Button(ctx, kit.ButtonOpts{Common: smaller(o.Common), Variant: kit.Ghost, Label: kit.Msg("wg.calendar.agenda"), OnClick: func() { o.View.Set(CalendarAgenda) }}))
			agenda := h.ForSlice(func(t *rx.Track) []string {
				return eventsByMonth[picker.ViewMonth(t).ISO()[:7]]
			}, func(a string) string { return a }, func(a, b string) bool { return a == b }, func(ctx context.Context, id rx.Read[string], _ rx.Read[int]) h.Node {
				event := eventsByID[id.Peek()]
				content := []h.Item{h.Attr("data-event-id", event.ID), h.Span(ds.Muted, h.T(event.Date)), h.Span(event.Label.Node(ctx))}
				if event.Body != nil {
					content = append(content, event.Body(ctx))
				}
				return h.Li(content...)
			})
			content = append(content, viewButtons, h.If(func(t *rx.Track) bool { return o.View.Get(t) == CalendarAgenda },
				func(context.Context) h.Node {
					return h.Ul(kit.Msg("wg.calendar.agenda").Attr(ctx, "aria-label"), agenda)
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
	items = append(items, fluid)
	items = append(items, weekColumn(o)...)
	if !o.Popup {
		if !name.Zero() {
			items = append(items, name.Attr(ctx, "aria-label"), h.Span(ds.Strong, name.Node(ctx)))
		}
		items = append(items, h.Div(calBox.Sheet(), colTight.Sheet(), body(ctx)), hint(ctx, o.Common, id))
		return o.Themed(h.Div(items...), o.Fluid)
	}

	open := rx.New(false)
	anchor := &h.ElRef{}
	picked = func() {
		open.Set(false)
		anchor.Find("button").Focus()
	}
	trigger := kit.Button(ctx, kit.ButtonOpts{
		Common: kit.Common{ID: id + "-open", Motion: o.Motion, Size: o.Size, SizeFn: o.SizeFn, Disabled: o.Disabled, Attrs: append([]h.Item{
			h.Aria("haspopup", "dialog"), h.BindAttr("aria-expanded", flag(open.Get)),
		}, o.Attrs...)},
		Variant: kit.Secondary, Icon: "\u25be", IconPos: kit.IconEnd,
		Label:   kit.Fn(dateLabel),
		OnClick: func() { open.Set(!open.Peek()) },
	})
	panel := anim.Presence(open.Get, o.Transition(anim.Fade(anim.WithDuration(ds.Duration("--fw-duration-fast")))), func(ctx context.Context, phase rx.Read[anim.Phase]) h.Node {
		attrs := append([]h.Item{calPop.Sheet(), calStyle.Sheet(), o.SizeAttr(), h.Role("dialog"), h.Aria("labelledby", id+"-month")}, weekColumn(o)...)
		placement := o.Placement
		attrs = append(attrs, place(ctx, phase, anchor, placement, false)...)
		return h.Div(append(attrs, body(ctx))...)
	})
	wrap := []h.Item{fit.Sheet(), h.ID(id), h.Ref(anchor), o.SizeAttr()}
	wrap = append(wrap, dismissal(open.Peek, func() { open.Set(false) }, anchor)...)
	return o.Themed(h.Span(append(wrap, trigger, panel)...), false)
}

// firstWeekday is the first column of a month grid. A pointer tells Sunday,
// which is zero, from a WeekStart that is not set. A value outside the week
// wraps around, as it does in the framework's date picker.
func firstWeekday(start *time.Weekday, monday bool) time.Weekday {
	switch {
	case start != nil:
		return (*start%7 + 7) % 7
	case monday:
		return time.Monday
	}
	return time.Sunday
}

// widgetPlurals holds this package's own plural forms, for an application that
// has not merged Plurals into its bundle.
var widgetPlurals = sync.OnceValue(func() *i18n.Bundle {
	b := i18n.NewBundle("en")
	for _, locale := range []string{"en", "es", "ar"} {
		b.AddPlurals(locale, Plurals(locale))
	}
	return b
})

// calendarEventCount is a day's count in words, such as "1 event". The digits
// are the ones the day shows.
func calendarEventCount(ctx context.Context, n int) string {
	const key = "wg.calendar.events"
	if s := i18n.Plural(ctx, key, float64(n), i18n.Int("count", n)); s != key {
		return s
	}
	return i18n.Plural(i18n.WithBundle(ctx, widgetPlurals()), key, float64(n), i18n.Int("count", n))
}

// weekColumn widens the grid for a week column and marks it. It adds nothing
// when there is no week column, so the HTML of a plain calendar does not change.
func weekColumn(o CalendarOpts) []h.Item {
	if o.WeekContent == nil {
		return nil
	}
	return []h.Item{calWide.Sheet(), h.Attr("data-week-summary", "true")}
}
