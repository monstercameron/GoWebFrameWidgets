//go:build js && wasm

// Command calendarweek renders a Calendar with a week column, left to right and right to
// left, so that the browser suite can check where the summary sits on desktop and under
// its week on phones, and that the arrow, Home and End keys never land on it.
package main

import (
	"context"
	"maps"
	"strconv"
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

func main() {
	mux := router.New(router.WithHashMode())
	mux.HandleIndex(func(ctx context.Context, _ *router.Context) h.Node {
		today := a11y.CalendarDate{Year: 2026, Month: time.December, Day: 21}
		calendar := func(id, dir string) h.Node {
			return h.Div(h.Attr("dir", dir), widgets.Calendar(ctx, widgets.CalendarOpts{
				Common: kit.Common{ID: id}, Label: kit.Lit("Money " + dir), Month: rx.New("2026-12-01"), Today: &today,
				WeekContent: func(_ context.Context, first a11y.CalendarDate) h.Node {
					return h.P(h.T(strconv.Itoa(first.Day*120) + " in, " + strconv.Itoa(first.Day*45) + " out"))
				},
			}))
		}
		return h.Main(h.ID("main"), h.TabIndex(-1), calendar("cal-ltr", "ltr"), calendar("cal-rtl", "rtl"))
	})
	b := i18n.NewBundle("en")
	catalog := maps.Clone(kit.Catalog("en"))
	maps.Copy(catalog, widgets.Catalog("en"))
	b.AddCatalog("en", i18n.Catalog{Messages: catalog, Plurals: kit.Plurals("en")})
	if err := app.New(mux, app.WithGlobalCSS(ds.Globals()...), app.WithI18n(i18n.Config{DefaultLocale: "en", Supported: []string{"en"}, Bundle: b})).Mount("#app"); err != nil {
		println(err.Error())
	}
}
