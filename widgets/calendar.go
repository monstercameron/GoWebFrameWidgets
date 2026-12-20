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
	Label    kit.Text
	Value    *rx.Signal[string]
	Min, Max string
	Monday   bool                              // weeks start on Monday instead of Sunday
	Off      func(date a11y.CalendarDate) bool // days that cannot be picked
	Popup    bool                              // a button that opens the calendar
	OnChange func(date string)
}

var (
	calStyle = ds.Lazy{Build: func() css.Sheet {
		return sized("display: flex; flex-direction: column; gap: var(--fw-space-xs); width: var(--fw-size-calendar); max-width: 100%; font-size: var(--c-text); color: var(--fw-fg)")
	}}
	calBox = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("padding: var(--fw-space-sm); background: var(--fw-surface); border: var(--fw-line-subtle); border-radius: var(--fw-radius-md)")
	}}
	calPop  = ds.Lazy{Build: func() css.Sheet { return ds.SX("padding: var(--fw-space-sm)", floating.Sheet()) }}
	calHead = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("display: flex; align-items: center; justify-content: space-between; gap: var(--fw-space-xs)")
	}}
	calTitle = ds.Lazy{Build: func() css.Sheet { return ds.SX("font-weight: var(--fw-weight-semibold); text-align: center") }}
	calGrid  = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("width: 100%; table-layout: fixed; border-collapse: collapse; text-align: center")
	}}
	calDow = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("padding: var(--fw-space-2xs) 0; font-size: var(--fw-text-xs); font-weight: var(--fw-weight-semibold); color: var(--fw-muted)")
	}}
	calDay = ds.Lazy{Build: func() css.Sheet {
		return sized("height: var(--c-icon); padding: 0; cursor: pointer; border: var(--fw-line-clear); border-radius: var(--fw-radius-sm); font-variant-numeric: tabular-nums",
			motion(css.Transition("var(--fw-transition-fill)")),
			pointerHover("background: var(--fw-subtle-hover)"), ds.FocusRing, css.FocusVisible(ds.Decl("outline-offset: calc(-1 * var(--fw-focus-width))")...),
			ds.Attr(`[data-out="true"]`, "color: var(--fw-muted)"),
			ds.Attr(`[aria-current="date"]`, "border-color: var(--fw-border-strong); font-weight: var(--fw-weight-bold)"),
			ds.Attr(`[aria-selected="true"]`, "background: var(--fw-fg); color: var(--fw-bg)"),
			ds.Attr(`[aria-disabled="true"]`, disabledLook+"; text-decoration: line-through"))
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
	picker := a11y.NewDatePicker(ctx, a11y.DatePickerOptions{
		Initial: parse(value.Peek()), Min: parse(o.Min), Max: parse(o.Max), FirstDayOfWeek: first, IDPrefix: id,
		DisabledFn: func(d a11y.CalendarDate, t *rx.Track) bool { return o.IsDisabled(t) || o.Off != nil && o.Off(d) },
		OnSelect: func(d a11y.CalendarDate) {
			value.Set(d.ISO())
			if syncing {
				return
			}
			if o.OnChange != nil {
				o.OnChange(d.ISO())
			}
			if picked != nil {
				picked()
			}
		},
	})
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
	prev, next := "\u2039", "\u203a"
	if rtl(ctx) {
		prev, next = next, prev
	}
	nav := func(key, icon string, move func()) h.Node {
		return kit.Button(ctx, kit.ButtonOpts{Common: smaller(o.Common), Variant: kit.Ghost, IconOnly: true, Icon: icon, Label: kit.Msg(key), OnClick: move})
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
		weeks := h.ForSlice(func(t *rx.Track) []string { return []string{picker.ViewMonth(t).ISO()} },
			func(s string) string { return s }, func(a, b string) bool { return a == b },
			func(context.Context, rx.Read[string], rx.Read[int]) h.Node {
				cells := picker.MonthGrid(rx.Untracked())
				rows := make([]h.Item, 0, 6)
				for week := 0; week+7 <= len(cells); week += 7 {
					row := make([]h.Item, 0, 7)
					for _, c := range cells[week : week+7] {
						out := strconv.FormatBool(!c.InMonth)
						row = append(row, h.Td(calDay.Sheet(), o.SizeAttr(), h.Attr("data-out", out), picker.Cell(c.Date), h.OnKeyDown(func(e h.Event) {
							if e.Key() == "Enter" || e.Key() == " " {
								e.PreventDefault()
								picker.Select(c.Date)
							}
						}), h.T(strconv.Itoa(c.Date.Day))))
					}
					rows = append(rows, h.Tr(row...))
				}
				return h.Tbody(rows...)
			})
		return h.Fragment(head, h.Table(calGrid.Sheet(), picker.Grid(), h.Aria("labelledby", id+"-month"), h.Thead(h.Tr(days...)), weeks))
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
	choose := kit.Msg("wg.choosedate").Getter(ctx)
	if !name.Zero() {
		choose = name.Getter(ctx)
	}
	trigger := kit.Button(ctx, kit.ButtonOpts{
		Common: kit.Common{ID: id + "-open", Size: o.Size, SizeFn: o.SizeFn, Disabled: o.Disabled, Attrs: append([]h.Item{
			h.Aria("haspopup", "dialog"), h.BindAttr("aria-expanded", flag(open.Get)),
		}, o.Attrs...)},
		Variant: kit.Secondary, Icon: "\u25be", IconPos: kit.IconEnd,
		Label: kit.Fn(func(t *rx.Track) string {
			if v := value.Get(t); v != "" {
				return v
			}
			return choose(t)
		}),
		OnClick: func() { open.Set(!open.Peek()) },
	})
	panel := anim.If(open.Get, anim.Fade(anim.WithDuration(ds.Duration("--fw-duration-fast"))), func(ctx context.Context) h.Node {
		attrs := []h.Item{calPop.Sheet(), calStyle.Sheet(), o.SizeAttr(), h.Role("dialog"), h.Aria("labelledby", id+"-month")}
		attrs = append(attrs, place(ctx, anchor, a11y.BottomStart, false)...)
		return h.Div(append(attrs, body(ctx))...)
	})
	wrap := []h.Item{fit.Sheet(), h.ID(id), h.Ref(anchor), o.SizeAttr()}
	wrap = append(wrap, dismissal(open.Peek, func() { open.Set(false) }, anchor)...)
	return o.Themed(h.Span(append(wrap, trigger, panel)...), false)
}
