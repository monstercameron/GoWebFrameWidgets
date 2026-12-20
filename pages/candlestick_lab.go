package pages

import (
	"context"
	"strconv"
	"time"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWidgets/charts"
)

// CandlestickLab is the standalone OHLC chart lab. Merge it into chartLabs
// when the shared chart registry is updated.
func CandlestickLab() *lab {
	return newLab("candlestick", "Candlestick", chartEvents([]*param{
		cText("title", "Title", "Example market prices"),
		cChoice("values", "Example", "market", "market", "sparse", "flat"),
		cFlag("showVolume", "Show volume", true),
		cFlag("dataToggle", "Data toggle", false),
	}, "OnActive", "OnActivate"), func(ctx context.Context, l *lab) h.Node {
		o := charts.CandlestickOpts{Common: cdemo(l), Title: l.txt("title"), Candles: rx.Const(candlestickLabData(l.s("values"))), ShowVolume: l.b("showVolume"), DataToggle: l.b("dataToggle")}
		if l.b("onActive") {
			o.OnActive = func(c charts.Candle) {
				l.logf("OnActive(" + c.Time.Format(time.RFC3339) + ", close " + strconv.FormatFloat(c.Close, 'f', -1, 64) + ")")
			}
		}
		if l.b("onActivate") {
			o.OnActivate = func(c charts.Candle) { l.logf("OnActivate(" + c.Key + ", " + c.Time.Format(time.RFC3339) + ")") }
		}
		return cwide(charts.Candlestick(ctx, o))
	}, func(t *rx.Track, l *lab) string {
		g := chartSource(t, l)
		g.str("title", "Title")
		g.add("Candles", `rx.Const([]charts.Candle{{Key:"open",Time:time.Date(2026,time.March,2,14,30,0,0,time.UTC),Open:100,High:108,Low:98,Close:105,Volume:1200},{Key:"close",Time:time.Date(2026,time.March,2,15,0,0,0,time.UTC),Open:105,High:106,Low:99,Close:101,Volume:940}})`)
		g.yes("showVolume", "ShowVolume")
		g.yes("dataToggle", "DataToggle")
		g.on("OnActive", "func(c charts.Candle) { /* inspected candle */ }")
		g.on("OnActivate", "func(c charts.Candle) { /* deliberate selection */ }")
		return g.call("Candlestick")
	})
}

func candlestickLabData(preset string) []charts.Candle {
	base := time.Date(2026, time.March, 2, 14, 30, 0, 0, time.UTC)
	values := []charts.Candle{
		{Key: "open", Open: 100, High: 108, Low: 98, Close: 105, Volume: 1200},
		{Key: "mid", Open: 105, High: 106, Low: 99, Close: 101, Volume: 940},
		{Key: "late", Open: 101, High: 112, Low: 100, Close: 110, Volume: 1500},
		{Key: "last", Open: 110, High: 111, Low: 104, Close: 106, Volume: 760},
	}
	for i := range values {
		values[i].Time = base.Add(time.Duration(i) * 30 * time.Minute)
	}
	if preset == "sparse" {
		values[2].Time = values[2].Time.Add(3 * time.Hour)
	}
	if preset == "flat" {
		values = []charts.Candle{{Key: "flat", Time: base, Open: 100, High: 103, Low: 98, Close: 100, Volume: 1000}}
	}
	return values
}

// CandlestickCatalog returns this lab's labels for merging into the pages catalogue.
func CandlestickCatalog(locale string) map[string]string {
	switch locale {
	case "es":
		return map[string]string{"lab.candlestick.title": "Precios de mercado de ejemplo", "lab.candlestick.example": "Ejemplo", "lab.candlestick.showVolume": "Mostrar volumen", "lab.candlestick.dataToggle": "Alternar datos"}
	case "ar":
		return map[string]string{"lab.candlestick.title": "أسعار سوق تجريبية", "lab.candlestick.example": "مثال", "lab.candlestick.showVolume": "عرض الحجم", "lab.candlestick.dataToggle": "تبديل البيانات"}
	default:
		return map[string]string{"lab.candlestick.title": "Example market prices", "lab.candlestick.example": "Example", "lab.candlestick.showVolume": "Show volume", "lab.candlestick.dataToggle": "Data toggle"}
	}
}

// CandlestickReference documents every public Candlestick option for catalogue merging.
func CandlestickReference() []refRow {
	return []refRow{
		r("Title", "kit.Text", "none", "Visible and accessible chart name.", "title"),
		r("Candles", "rx.Getter[[]charts.Candle]", "required", "Chronological observations. Impossible OHLC tuples are skipped; equal timestamps preserve input order.", "values"),
		r("ShowVolume", "bool", "false", "Adds a lower volume panel. Volume must be finite and nonnegative when shown.", "showVolume"),
		r("DataToggle", "bool", "false", "Offers the accessible data table switch; the table remains available to assistive technology.", "dataToggle"),
		r("FormatValue", "func(float64) string", "locale number", "Formats OHLC and volume values in the axis, tooltip and table.", ""),
		r("OnActive", "func(charts.Candle)", "nil", "Reports the candle reached while inspecting with keyboard or pointer.", "onActive"),
		r("OnActivate", "func(charts.Candle)", "nil", "Reports deliberate Enter, click, touch or accessible table activation.", "onActivate"),
	}
}
