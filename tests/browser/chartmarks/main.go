//go:build js && wasm

// Command chartmarks renders the balance of the coming weeks as a step line, with
// a drop on every bill day, a label on the lowest point, a shaded part below the
// amount to keep and a lighter line to compare with. The browser suite looks at it
// in three colour modes, two reading directions and two widths, beside charts whose
// marks sit on the edges, crowd each other or stand on stacked areas.
package main

import (
	"context"
	"maps"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/app"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/router"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/charts"
	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

const jan1 = 1767225600 // 2026-01-01 00:00 UTC

func money(v float64) string { return "$" + strconv.FormatFloat(v, 'f', 0, 64) }

// drop hangs from the line at its point.
func drop(context.Context) h.Node {
	return h.Path(h.Attr("class", "drop"), h.Attr("d", "M0 1C-3 6-5 8-5 11a5 5 0 0 0 10 0C5 8 3 6 0 1Z"))
}

type bill struct {
	day    int
	amount float64
	name   string
}

// balance is a value for each of 35 days: pay on days 0 and 28, and the bills.
func balance(bills []bill, marked bool, lowest string) charts.Series {
	due := map[int]bill{}
	for _, b := range bills {
		due[b.day] = b
	}
	var s charts.Series
	left, low := 2100.0, 0
	for day := range 35 {
		if day == 28 {
			left += 1900
		}
		b, ok := due[day]
		left -= b.amount
		s.Points = append(s.Points, charts.Point{X: jan1 + float64(day)*86400, Y: left})
		if ok && marked {
			s.Marks = append(s.Marks, charts.Mark{Index: day, Label: kit.Lit(b.name), HideLabel: true, Draw: drop})
		}
		if left < s.Points[low].Y {
			low = day
		}
	}
	if marked {
		s.Marks = append(s.Marks, charts.Mark{Index: low, Label: kit.Lit(lowest + " " + money(s.Points[low].Y)), Tone: charts.ToneWarning})
	}
	return s
}

func main() {
	mux := router.New(router.WithHashMode())
	mux.HandleIndex(func(ctx context.Context, _ *router.Context) h.Node {
		bills := []bill{{3, 820, "Rent"}, {9, 140, "Power"}, {15, 430, "Trip"}, {21, 390, "Insurance"}, {30, 120, "Water"}}
		chart := func(id, locale, mode string) h.Node {
			dir, title, lowest, keep, names := "ltr", "Balance of the coming weeks", "Lowest", "Amount to keep", [2]string{"Balance", "Without the trip"}
			if locale == "ar" {
				dir, title, lowest, keep, names = "rtl", "الرصيد في الأسابيع القادمة", "الأدنى", "المبلغ المحفوظ", [2]string{"الرصيد", "بدون الرحلة"}
			}
			main, other := balance(bills, true, lowest), balance(append(append([]bill{}, bills[:2]...), bills[3:]...), false, "")
			main.Name, other.Name = kit.Lit(names[0]), kit.Lit(names[1])
			return h.Div(h.ID("wrap-"+id), h.Attr("dir", dir),
				charts.Line(i18n.WithLocale(ctx, locale), charts.LineOpts{Common: kit.Common{ID: id, Mode: rx.Const(mode)}, Title: kit.Lit(title),
					Series: rx.Const([]charts.Series{main, other}), XScale: charts.XTime, Curve: charts.CurveStep, FormatY: money,
					Styles:      []charts.LineStyle{{Fill: charts.LineFillStrong, FillFade: true}, {Weight: charts.StrokeThin}},
					Annotations: []charts.Annotation{{At: 500, Shade: charts.ShadeBelow, Tone: charts.ToneDanger, Label: kit.Lit(keep)}}}))
		}
		line := func(id string, o charts.LineOpts) h.Node {
			o.ID, o.Title = id, kit.Lit(id)
			return h.Div(h.ID("wrap-"+id), charts.Line(ctx, o))
		}
		run := func(name string, marks []charts.Mark, values ...float64) charts.Series {
			s := charts.Series{Name: kit.Lit(name), Marks: marks}
			for i, v := range values {
				s.Points = append(s.Points, charts.Point{X: float64(i), Y: v})
			}
			return s
		}
		edges := run("Edges", []charts.Mark{{Index: 0, Label: kit.Lit("The very first reading")}, {Index: 2, Label: kit.Lit("The lowest reading")},
			{Index: 4, Label: kit.Lit("The very last reading"), Tone: charts.ToneGood}}, 100, 60, 0, 70, 100)
		var crowd []charts.Mark
		for i := range 9 {
			crowd = append(crowd, charts.Mark{Index: i * 3, Label: kit.Lit("Mark number " + strconv.Itoa(i+1)), Tone: []charts.Tone{"", charts.ToneGood, charts.ToneWarning, charts.ToneDanger}[i%4]})
		}
		var many []float64
		for i := range 27 {
			many = append(many, float64(50+(i*17)%23))
		}
		low := rx.New(2)
		moving := func(t *rx.Track) []charts.Series {
			return []charts.Series{run("Moving", []charts.Mark{{Index: low.Get(t), Label: kit.Lit("Now"), Tone: charts.ToneDanger}}, 4, 9, 2, 7, 5)}
		}
		return h.Main(h.ID("main"), h.TabIndex(-1),
			chart("light", "en", "light"), chart("dark", "en", "dark"), chart("contrast", "en", "contrast"), chart("arabic", "ar", "light"),
			line("edges", charts.LineOpts{Series: rx.Const([]charts.Series{edges}), YDomain: charts.Domain{Min: 0, Max: 100}}),
			line("crowd", charts.LineOpts{Series: rx.Const([]charts.Series{run("Crowd", crowd, many...)})}),
			line("moving", charts.LineOpts{Series: moving}),
			h.Button(h.ID("move"), h.Type("button"), h.Click(func() { low.Set(3) }), h.T("Move the mark")),
			h.Div(h.ID("wrap-stack"), charts.Area(ctx, charts.AreaOpts{Common: kit.Common{ID: "stack"}, Title: kit.Lit("stack"), Stacked: true, Normalize: true, FillFade: true, Fill: charts.FillStrong,
				Series: rx.Const([]charts.Series{run("Rent", nil, 5, 5, 5, 5), run("Food", []charts.Mark{{Index: 2, Label: kit.Lit("Holiday")}}, 5, 5, 15, 5)}),
			})))
	})
	b := i18n.NewBundle("en")
	for _, locale := range []string{"en", "ar"} {
		catalog := maps.Clone(kit.Catalog(locale))
		maps.Copy(catalog, charts.Catalog(locale))
		b.AddCatalog(locale, i18n.Catalog{Messages: catalog, Plurals: kit.Plurals(locale)})
	}
	if err := app.New(mux, app.WithGlobalCSS(ds.Globals()...), app.WithI18n(i18n.Config{DefaultLocale: "en", Supported: []string{"en", "ar"}, Bundle: b})).Mount("#app"); err != nil {
		println(err.Error())
	}
}
