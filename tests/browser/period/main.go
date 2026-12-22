//go:build js && wasm

// Command period renders two PeriodPickers in the inline layout: one in a 320 px
// column, with a long period name, and one with the usual name, so that the browser
// suite can check that the period stays on one line, and that a step announces it.
package main

import (
	"context"
	"maps"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/a11y"
	"github.com/monstercameron/GoWebFrameWerks/app"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/router"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
	"github.com/monstercameron/GoWebFrameWidgets/widgets"
)

// month resolves the calendar month of the reference day.
var month = widgets.PeriodPreset{ID: "month", Label: kit.Lit("Month"), Resolve: func(d a11y.CalendarDate) (a11y.CalendarDate, a11y.CalendarDate) {
	return a11y.CalendarDate{Year: d.Year, Month: d.Month, Day: 1}, a11y.CalendarDate{Year: d.Year, Month: d.Month, Day: a11y.DaysInMonth(d.Year, d.Month)}
}}

// year resolves the calendar year of the reference day.
var year = widgets.PeriodPreset{ID: "year", Label: kit.Lit("Year"), Resolve: func(d a11y.CalendarDate) (a11y.CalendarDate, a11y.CalendarDate) {
	return a11y.CalendarDate{Year: d.Year, Month: 1, Day: 1}, a11y.CalendarDate{Year: d.Year, Month: 12, Day: 31}
}}

func main() {
	mux := router.New(router.WithHashMode())
	mux.HandleIndex(func(ctx context.Context, _ *router.Context) h.Node {
		reference := a11y.CalendarDate{Year: 2026, Month: 3, Day: 15}
		short, long := rx.New(widgets.Period{}), rx.New(widgets.Period{})
		monthWords := func(_ context.Context, p widgets.Period) kit.Text {
			d, _ := a11y.ParseISO(p.Start)
			return kit.Lit(d.Month.String() + " " + strconv.Itoa(d.Year))
		}
		longWords := func(_ context.Context, p widgets.Period) kit.Text {
			d, _ := a11y.ParseISO(p.Start)
			return kit.Lit("From the first day of " + d.Month.String() + " " + strconv.Itoa(d.Year) + " to the last day of the same month, as one report")
		}
		return h.Div(h.H1(h.T("Periods")),
			h.Div(h.ID("narrow"),
				widgets.PeriodPicker(ctx, widgets.PeriodPickerOpts{Common: kit.Common{ID: "inline"}, Label: kit.Lit("Report period"), Value: short, Layout: widgets.PeriodInline,
					Presets: []widgets.PeriodPreset{month, year}, ReferenceDay: reference, Granularity: widgets.PeriodMonth, FormatPeriod: monthWords}),
				widgets.PeriodPicker(ctx, widgets.PeriodPickerOpts{Common: kit.Common{ID: "long"}, Label: kit.Lit("Long period"), Value: long, Layout: widgets.PeriodInline,
					Presets: []widgets.PeriodPreset{month, year}, ReferenceDay: reference, Granularity: widgets.PeriodMonth, FormatPeriod: longWords})))
	})
	b := i18n.NewBundle("en")
	catalog := maps.Clone(kit.Catalog("en"))
	maps.Copy(catalog, widgets.Catalog("en"))
	plurals := kit.Plurals("en")
	maps.Copy(plurals, widgets.Plurals("en"))
	b.AddCatalog("en", i18n.Catalog{Messages: catalog, Plurals: plurals})
	if err := app.New(mux, app.WithGlobalCSS(ds.Globals()...), app.WithI18n(i18n.Config{DefaultLocale: "en", Supported: []string{"en"}, Bundle: b})).Mount("#app"); err != nil {
		println(err.Error())
	}
}
