//go:build js && wasm

// Command calendar renders a Calendar whose day counts arrive after the month is drawn,
// so that the browser suite can check that the marks and the accessible names follow the
// data while the focus stays on the day or the month button. A PeriodPicker shares its first weekday. The
// query sets the locale and, with start, that weekday as a number.
package main

import (
	"context"
	"maps"
	"strconv"
	"strings"
	"time"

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

// parseCounts reads counts by date, written 2026-12-03=1,2026-12-08=2.
func parseCounts(s string) map[string]int {
	counts := map[string]int{}
	for pair := range strings.SplitSeq(s, ",") {
		date, count, _ := strings.Cut(pair, "=")
		if n, err := strconv.Atoi(count); err == nil {
			counts[date] = n
		}
	}
	return counts
}

func main() {
	mux := router.New(router.WithHashMode())
	mux.HandleIndex(func(ctx context.Context, r *router.Context) h.Node {
		if locale := r.Query(rx.Untracked(), "locale"); locale != "" {
			i18n.SetLocale(ctx, locale)
		}
		i18n.SyncDocumentLang(ctx)
		var weekStart *time.Weekday
		if n, err := strconv.Atoi(r.Query(rx.Untracked(), "start")); err == nil {
			day := time.Weekday(n)
			weekStart = &day
		}
		today := a11y.CalendarDate{Year: 2026, Month: time.December, Day: 21}
		counts := rx.NewEqual(map[string]int{}, maps.Equal[map[string]int])
		return h.Main(ds.Page(), h.ID("main"), h.TabIndex(-1), h.Attr("data-theme", "light"), h.H1(h.T("Calendar")),
			// The suite plays the server: it writes the counts here, without focusing it.
			h.Input(h.ID("counts"), h.Aria("label", "Counts"), h.OnInput(func(e h.Event) { counts.Set(parseCounts(e.Value())) })),
			widgets.Calendar(ctx, widgets.CalendarOpts{
				Common: kit.Common{ID: "todos"}, Label: kit.Lit("To-dos"), Month: rx.New("2026-12-01"), Today: &today, WeekStart: weekStart,
				DayMetaFn: func(t *rx.Track, day a11y.CalendarDate) widgets.CalendarDayMeta {
					return widgets.CalendarDayMeta{Count: counts.Get(t)[day.ISO()]}
				},
			}),
			widgets.PeriodPicker(ctx, widgets.PeriodPickerOpts{
				Common: kit.Common{ID: "period"}, Label: kit.Lit("Period"), Custom: true, WeekStart: weekStart,
				Value: rx.New(widgets.Period{Start: "2026-12-01", End: "2026-12-31"}),
			}),
		)
	})
	b := i18n.NewBundle("en")
	for _, code := range []string{"en", "es", "ar"} {
		messages := maps.Clone(kit.Catalog(code))
		maps.Copy(messages, widgets.Catalog(code))
		plurals := kit.Plurals(code)
		maps.Copy(plurals, widgets.Plurals(code))
		b.AddCatalog(code, i18n.Catalog{Messages: messages, Plurals: plurals})
	}
	if err := app.New(mux, app.WithGlobalCSS(ds.Globals()...), app.WithI18n(i18n.Config{DefaultLocale: "en", Supported: []string{"en", "es", "ar"}, Bundle: b})).Mount("#app"); err != nil {
		println(err.Error())
	}
}
