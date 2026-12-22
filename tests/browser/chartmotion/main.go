//go:build js && wasm

// Command chartmotion renders every chart from one amount that a slider sets, as in
// "what if I pay 50 more a month?". The browser suite changes the amount, the number of
// points, the order of the categories, the locale and the motion, and checks that the
// marks stay the same elements while they move, and end where a new chart draws them.
package main

import (
	"cmp"
	"context"
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/monstercameron/GoWebFrameWerks/app"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/router"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/charts"
	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// state is what the suite sets through the controls of the page.
type state struct {
	amount   *rx.Signal[float64]
	points   *rx.Signal[int]
	reversed *rx.Signal[bool]
	empty    *rx.Signal[bool]
}

// wave is the value of point j of series i for an amount.
func wave(amount float64, i, j int) float64 {
	return 50 + 30*math.Sin(float64(j)/3+float64(i)) + amount*(0.3+0.1*float64((i+j)%5))
}

func (s state) values(t *rx.Track, i int) []float64 {
	a, n := s.amount.Get(t), s.points.Get(t)
	if s.empty.Get(t) {
		return nil
	}
	out := make([]float64, n)
	for j := range out {
		out[j] = math.Round(wave(a, i, j)*10) / 10
	}
	return out
}

func (s state) series(t *rx.Track) []charts.Series {
	out := make([]charts.Series, 2)
	for i := range out {
		out[i] = charts.Series{Key: "s" + strconv.Itoa(i), Name: kit.Lit("Plan " + strconv.Itoa(i+1))}
		for j, v := range s.values(t, i) {
			out[i].Points = append(out[i].Points, charts.Point{X: float64(j), Y: v})
		}
	}
	if s.reversed.Get(t) {
		slices.Reverse(out)
	}
	return out
}

// bars are up to twelve categories, with their keys, in the order of the reversed switch.
func (s state) bars(t *rx.Track) (keys []string, labels []kit.Text, series []charts.Values) {
	n := min(s.points.Get(t), 12)
	series = []charts.Values{{Key: "in", Name: kit.Lit("In")}, {Key: "out", Name: kit.Lit("Out")}}
	in, out := s.values(t, 0), s.values(t, 1)
	for k := range n {
		j := k
		if s.reversed.Get(t) {
			j = n - 1 - k
		}
		keys = append(keys, "k"+strconv.Itoa(j))
		labels = append(labels, kit.Lit("C"+strconv.Itoa(j)))
		if len(in) > 0 {
			series[0].Values = append(series[0].Values, in[j])
			series[1].Values = append(series[1].Values, out[j])
		}
	}
	return keys, labels, series
}

func (s state) five(t *rx.Track) []float64 { v := s.values(t, 0); return v[:min(5, len(v))] }

var fiveLabels = rx.Const(kit.Lits("Rent", "Food", "Fun", "Travel", "Other"))

// all names every chart of the page and how to draw it.
func (s state) all() map[string]func(context.Context, kit.Common) h.Node {
	title := kit.Lit("Forecast")
	labels := func(t *rx.Track) []kit.Text { _, l, _ := s.bars(t); return l }
	keys := func(t *rx.Track) []string { k, _, _ := s.bars(t); return k }
	values := func(t *rx.Track) []charts.Values { _, _, v := s.bars(t); return v }
	bar := func(o charts.BarOpts) func(context.Context, kit.Common) h.Node {
		return func(ctx context.Context, c kit.Common) h.Node {
			o.Common, o.Title, o.Labels, o.Keys, o.Series = c, title, labels, keys, values
			return charts.Bar(ctx, o)
		}
	}
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	return map[string]func(context.Context, kit.Common) h.Node{
		"line": func(ctx context.Context, c kit.Common) h.Node {
			return charts.Line(ctx, charts.LineOpts{Common: c, Title: title, Series: s.series})
		},
		"smooth": func(ctx context.Context, c kit.Common) h.Node {
			return charts.Line(ctx, charts.LineOpts{Common: c, Title: title, Series: s.series, Curve: charts.CurveSmooth, Markers: true, Legend: charts.LegendInline,
				Annotations: []charts.Annotation{{At: 60, Label: kit.Lit("Goal")}, {At: 20, To: 40}}})
		},
		"marks": func(ctx context.Context, c kit.Common) h.Node {
			return charts.Line(ctx, charts.LineOpts{Common: c, Title: title, Styles: []charts.LineStyle{{Fill: charts.LineFillStandard, FillFade: true}},
				Annotations: []charts.Annotation{{At: 45, Shade: charts.ShadeBelow, Tone: charts.ToneDanger, Label: kit.Lit("Floor")}},
				Series: func(t *rx.Track) []charts.Series {
					list := s.series(t)
					if len(list[0].Points) > 4 {
						list[0].Marks = []charts.Mark{{Index: 1, Label: kit.Lit("Start")}, {Index: 3, Label: kit.Lit("Own"), HideLabel: true, Draw: func(context.Context) h.Node {
							return h.Path(h.Attr("d", "M-6 -6H6V6H-6Z"), h.Attr("data-own", "true"))
						}}}
					}
					return list
				}})
		},
		"area": func(ctx context.Context, c kit.Common) h.Node {
			return charts.Area(ctx, charts.AreaOpts{Common: c, Title: title, Series: s.series, Stacked: true})
		},
		"scatter": func(ctx context.Context, c kit.Common) h.Node {
			return charts.Scatter(ctx, charts.ScatterOpts{Common: c, Title: title, Series: s.series})
		},
		"spark": func(ctx context.Context, c kit.Common) h.Node {
			return charts.Sparkline(ctx, charts.SparklineOpts{Common: c, Title: title, Area: true, Values: func(t *rx.Track) []float64 { return s.values(t, 0) }})
		},
		"bar":     bar(charts.BarOpts{ShowValues: true}),
		"stacked": bar(charts.BarOpts{Stacked: true, ValueLabels: charts.BarLabelsCombined}),
		"rows":    bar(charts.BarOpts{Horizontal: true}),
		"histogram": func(ctx context.Context, c kit.Common) h.Node {
			return charts.Histogram(ctx, charts.HistogramOpts{Common: c, Title: title, Samples: func(t *rx.Track) []float64 { return s.values(t, 0) }, Edges: []float64{0, 40, 80, 120, 160}})
		},
		"combo": func(ctx context.Context, c kit.Common) h.Node {
			return charts.Combo(ctx, charts.ComboOpts{Common: c, Title: title, Series: func(t *rx.Track) []charts.ComboSeries {
				list := s.series(t)
				return []charts.ComboSeries{{Key: "a", Name: list[0].Name, Kind: charts.ComboBar, Points: list[0].Points}, {Key: "b", Name: list[1].Name, Kind: charts.ComboLine, Points: list[1].Points}}
			}})
		},
		"waterfall": func(ctx context.Context, c kit.Common) h.Node {
			return charts.Waterfall(ctx, charts.WaterfallOpts{Common: c, Title: title, Opening: 40, Steps: func(t *rx.Track) []charts.WaterfallStep {
				a := s.amount.Get(t)
				return []charts.WaterfallStep{{Key: "a", Label: kit.Lit("Pay"), Value: 30 + a}, {Key: "b", Label: kit.Lit("Rent"), Value: -20}, {Key: "c", Label: kit.Lit("Sum"), Kind: charts.WaterfallSubtotal}}
			}})
		},
		"range": func(ctx context.Context, c kit.Common) h.Node {
			return charts.RangeBand(ctx, charts.RangeBandOpts{Common: c, Title: title, Series: func(t *rx.Track) []charts.RangeSeries {
				var out []charts.RangeSeries
				for _, one := range s.series(t) {
					band := charts.RangeSeries{Key: one.Key, Name: one.Name}
					for _, p := range one.Points {
						band.Points = append(band.Points, charts.RangePoint{X: p.X, Low: p.Y - 10, High: p.Y + 10, Center: p.Y, HasCenter: true})
					}
					out = append(out, band)
				}
				return out
			}})
		},
		"box": func(ctx context.Context, c kit.Common) h.Node {
			return charts.BoxPlot(ctx, charts.BoxPlotOpts{Common: c, Title: title, Summaries: func(t *rx.Track) []charts.FiveNumberSummary {
				a := s.amount.Get(t)
				return []charts.FiveNumberSummary{{Min: 1, Q1: 5 + a/10, Median: 8 + a/10, Q3: 12 + a/10, Max: 30, Outliers: []float64{35 + a/20}}, {Min: 2, Q1: 6, Median: 9, Q3: 14, Max: 28}}
			}})
		},
		"candles": func(ctx context.Context, c kit.Common) h.Node {
			return charts.Candlestick(ctx, charts.CandlestickOpts{Common: c, Title: title, ShowVolume: true, Candles: func(t *rx.Track) []charts.Candle {
				var out []charts.Candle
				for j, v := range s.values(t, 0) {
					out = append(out, charts.Candle{Key: "d" + strconv.Itoa(j), Time: start.AddDate(0, 0, j), Open: v, High: v + 9, Low: v - 6, Close: v + 4 - float64(j%3)*3, Volume: 100 + v})
				}
				return out
			}})
		},
		"pie": func(ctx context.Context, c kit.Common) h.Node {
			return charts.Pie(ctx, charts.PieOpts{Common: c, Title: title, Donut: true, ShowPercent: true, Labels: fiveLabels, Values: s.five})
		},
		"radar": func(ctx context.Context, c kit.Common) h.Node {
			return charts.Radar(ctx, charts.RadarOpts{Common: c, Title: title, Axes: fiveLabels, Series: func(t *rx.Track) []charts.Values {
				return []charts.Values{{Key: "x", Name: kit.Lit("You"), Values: s.five(t)}}
			}})
		},
		"funnel": func(ctx context.Context, c kit.Common) h.Node {
			return charts.Funnel(ctx, charts.FunnelOpts{Common: c, Title: title, Labels: fiveLabels, Values: func(t *rx.Track) []float64 {
				a := s.amount.Get(t)
				return []float64{300, 200 + a/2, 100 + a/2, 40 + a/4}
			}})
		},
		"heat": func(ctx context.Context, c kit.Common) h.Node {
			return charts.Heatmap(ctx, charts.HeatmapOpts{Common: c, Title: title, ShowValues: true, XLabels: fiveLabels, YLabels: rx.Const(kit.Lits("A", "B")),
				Scale: charts.HeatDiverging, Center: 60, Domain: charts.Domain{Min: 0, Max: 140},
				Cells: func(t *rx.Track) [][]float64 { return [][]float64{s.five(t), s.five(t)} }})
		},
		"treemap": func(ctx context.Context, c kit.Common) h.Node {
			return charts.Treemap(ctx, charts.TreemapOpts{Common: c, Title: title, Nodes: func(t *rx.Track) []charts.TreemapNode {
				var out []charts.TreemapNode
				for j, v := range s.five(t) {
					out = append(out, charts.TreemapNode{ID: "n" + strconv.Itoa(j), Weight: v})
				}
				return out
			}})
		},
		"sankey": func(ctx context.Context, c kit.Common) h.Node {
			return charts.Sankey(ctx, charts.SankeyOpts{Common: c, Title: title,
				Nodes: rx.Const([]charts.SankeyNode{{ID: "Pay"}, {ID: "Rent", Column: 1}, {ID: "Save", Column: 1}}),
				Links: func(t *rx.Track) []charts.SankeyLink {
					a := s.amount.Get(t)
					return []charts.SankeyLink{{Source: "Pay", Target: "Rent", Value: 100}, {Source: "Pay", Target: "Save", Value: 10 + a}}
				}})
		},
		"share": func(ctx context.Context, c kit.Common) h.Node {
			return charts.ShareBar(ctx, charts.ShareBarOpts{Common: c, Label: title, OnPick: func(string) {}, Shares: func(t *rx.Track) []charts.Share {
				var out []charts.Share
				for j, v := range s.five(t) {
					out = append(out, charts.Share{ID: "p" + strconv.Itoa(j), Label: kit.Lit("Part " + strconv.Itoa(j)), Value: v})
				}
				return out
			}})
		},
	}
}

func main() {
	mux := router.New()
	mux.HandleIndex(func(ctx context.Context, rc *router.Context) h.Node {
		n, _ := strconv.Atoi(cmp.Or(rc.PeekQuery("points"), "24"))
		s := state{amount: rx.New(20.0), points: rx.New(n), reversed: rx.New(false), empty: rx.New(false)}
		motion := kit.Motion{Preset: kit.MotionPreset(rc.PeekQuery("motion"))}
		mode, locale := cmp.Or(rc.PeekQuery("mode"), "light"), cmp.Or(rc.PeekQuery("locale"), "en")
		ctx = i18n.WithLocale(ctx, locale)
		copies, hidden := rx.New(0), rx.New(rc.PeekQuery("hidden") != "")
		button := func(id string, fn func()) h.Node { return h.Button(h.ID(id), h.Type("button"), h.T(id), h.Click(fn)) }
		items := []h.Item{h.ID("main"), h.TabIndex(-1), h.Attr("dir", map[bool]string{true: "rtl", false: "ltr"}[locale == "ar"]),
			h.Input(h.ID("amount"), h.Type("range"), h.Attr("min", "0"), h.Attr("max", "100"), h.Attr("step", "any"), h.Aria("label", "Amount"), h.BindFloatValue(s.amount)),
			button("fewer", func() { s.points.Update(func(n int) int { return n - 3 }) }),
			button("more", func() { s.points.Update(func(n int) int { return n + 3 }) }),
			button("reverse", func() { s.reversed.Update(func(b bool) bool { return !b }) }),
			button("clear", func() { s.empty.Update(func(b bool) bool { return !b }) }),
			button("hide", func() { hidden.Update(func(b bool) bool { return !b }) }),
			button("copy", func() { copies.Update(func(n int) int { return n + 1 }) })}
		only := "," + rc.PeekQuery("only") + ","
		all := s.all()
		for _, name := range slices.Sorted(maps.Keys(all)) {
			draw := all[name]
			if only != ",," && !strings.Contains(only, ","+name+",") {
				continue
			}
			common := func(id string) kit.Common { return kit.Common{ID: id, Motion: motion, Mode: rx.Const(mode)} }
			items = append(items, h.Div(h.ID("wrap-"+name), h.BindBoolAttr("hidden", hidden.Get), draw(ctx, common(name))),
				// A chart mounted from the present data, to compare the marks with.
				h.Div(h.ID("copy-"+name), h.If(func(t *rx.Track) bool { return copies.Get(t)%2 == 1 }, func(ctx context.Context) h.Node {
					return draw(i18n.WithLocale(ctx, locale), common(name+"-new"))
				})))
		}
		return h.Main(items...)
	})
	b := i18n.NewBundle("en")
	for _, locale := range []string{"en", "ar"} {
		catalog := maps.Clone(kit.Catalog(locale))
		for _, more := range []map[string]string{charts.Catalog(locale), charts.CandlestickCatalog(locale), charts.ComboWaterfallCatalog(locale), charts.SankeyCatalog(locale), charts.TreemapCatalog(locale)} {
			maps.Copy(catalog, more)
		}
		b.AddCatalog(locale, i18n.Catalog{Messages: catalog, Plurals: kit.Plurals(locale)})
	}
	if err := app.New(mux, app.WithGlobalCSS(ds.Globals()...), app.WithI18n(i18n.Config{DefaultLocale: "en", Supported: []string{"en", "ar"}, Bundle: b})).Mount("#app"); err != nil {
		println(err.Error())
	}
}
