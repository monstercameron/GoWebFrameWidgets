package pages

import (
	"context"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/charts"
)

// chartOpts maps each chart lab to the options it documents.
var chartOpts = map[string]any{
	"combo":       charts.ComboOpts{},
	"waterfall":   charts.WaterfallOpts{},
	"treemap":     charts.TreemapOpts{},
	"boxplot":     charts.BoxPlotOpts{},
	"rangeband":   charts.RangeBandOpts{},
	"candlestick": charts.CandlestickOpts{},
	"line":        charts.LineOpts{}, "area": charts.AreaOpts{}, "scatter": charts.ScatterOpts{}, "bar": charts.BarOpts{}, "pie": charts.PieOpts{},
	"sparkline": charts.SparklineOpts{}, "gauge": charts.GaugeOpts{}, "heatmap": charts.HeatmapOpts{}, "histogram": charts.HistogramOpts{},
	"radar": charts.RadarOpts{}, "funnel": charts.FunnelOpts{}, "sankey": charts.SankeyOpts{},
	"sharebar": charts.ShareBarOpts{},
}

func TestChartAPITablesListEveryOption(t *testing.T) {
	for _, l := range chartLabs() {
		opts, ok := chartOpts[l.id]
		if !ok {
			t.Errorf("%s: add its options type to chartOpts", l.id)
			continue
		}
		var listed []string
		for _, r := range chartRef[l.id] {
			listed = append(listed, r.Name)
			if r.Key != "" && l.byKey[r.Key] == nil {
				t.Errorf("%s: row %s names a parameter %q that the lab does not have", l.id, r.Name, r.Key)
			}
		}
		real := fields(reflect.TypeOf(opts))
		for _, f := range real {
			if !slices.Contains(listed, f) {
				t.Errorf("%s: the API table leaves out %s", l.id, f)
			}
		}
		for _, name := range listed {
			if !slices.Contains(real, name) {
				t.Errorf("%s: the API table lists %s, which the options do not have", l.id, name)
			}
		}
		// Every option that takes a choice has a parameter named after it.
		for _, p := range l.params {
			if p.group == "events" || p.group == "rawevents" || p.group == "common" {
				continue
			}
			if p.key == "labels" || p.key == "series" || p.key == "values" || p.key == "cells" || p.key == "samples" {
				continue
			}
			name := strings.ToUpper(p.key[:1]) + p.key[1:]
			if !slices.Contains(real, name) && p.group != "" && l.byKey[p.key] != nil && !slices.Contains(listed, name) {
				t.Errorf("%s: parameter %s is not a field", l.id, p.key)
			}
		}
	}
}

func TestChartLabsDemonstrateEvents(t *testing.T) {
	for _, l := range chartLabs() {
		t.Run(l.id, func(t *testing.T) {
			if len(l.byKey) != len(l.params) {
				t.Fatal("two parameters share a key")
			}
			checkCode(t, l, "defaults")
			events := 0
			for _, p := range l.params {
				if p.group == "events" || p.group == "rawevents" {
					events++
				}
				if p.kind == pFlag {
					p.on.Set(true)
				}
			}
			if events == 0 {
				t.Fatal("no event demo")
			}
			code := checkCode(t, l, "every switch on")
			if !strings.Contains(code, "Attrs: []h.Item{") {
				t.Errorf("code lacks the browser events\n%s", code)
			}
			if !strings.Contains(code, chartCtor(l)+"(ctx, ") {
				t.Errorf("code does not call %s\n%s", chartCtor(l), code)
			}
			for _, p := range l.params {
				switch p.kind {
				case pChoice:
					def := p.str.Peek()
					for _, o := range p.opts {
						p.str.Set(o.Value)
						checkCode(t, l, p.key+"="+o.Value)
						// Every choice builds a chart.
						ctx, owner := rx.NewRootContext(context.Background())
						l.preview(ctx, l)
						owner.Dispose()
					}
					p.str.Set(def)
				case pText:
					def := p.str.Peek()
					p.str.Set(`a // "b" } )`)
					checkCode(t, l, p.key+" holding punctuation")
					p.str.Set(def)
				}
			}
		})
	}
}
