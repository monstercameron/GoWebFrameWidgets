//go:build !js || !wasm

package charts

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/monstercameron/GoWebFrameWerks/app"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/router"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func sampleCandles() []Candle {
	start := time.Date(2026, time.March, 2, 14, 30, 0, 0, time.UTC)
	return []Candle{
		{Key: "late", Time: start.Add(2 * time.Hour), Open: 15, High: 17, Low: 13, Close: 14, Volume: 40},
		{Key: "invalid", Time: start.Add(time.Hour), Open: 12, High: 11, Low: 10, Close: 11, Volume: 50},
		{Key: "early", Time: start, Open: 10, High: 13, Low: 9, Close: 12, Volume: 30},
	}
}

func TestCandlestickRendersTimeVolumeAndAccessibleData(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		ctx = i18n.WithBundle(ctx, candlestickTestBundle())
		return Candlestick(ctx, CandlestickOpts{Common: kit.Common{ID: "market"}, Title: kit.Lit("Market prices"), Candles: rx.Const(sampleCandles()), ShowVolume: true})
	})
	html := dom.HTML()
	for _, want := range []string{"Market prices", "candlestick chart", "Time", "Volume", "Direction", "Rising", "Falling", "<table", "scope=\"row\"", "\u2191", "\u2193"} {
		if !strings.Contains(html, want) {
			t.Errorf("output lacks %q", want)
		}
	}
	if strings.Contains(html, "invalid") {
		t.Error("an impossible OHLC candle was rendered")
	}
	if strings.Index(html, "late") >= 0 {
		t.Error("the stable candle key was unexpectedly exposed in the data view")
	}
}

func TestCandlestickRoundTripHydration(t *testing.T) {
	b := candlestickTestBundle()
	mux := router.New()
	mux.Handle("/", func(ctx context.Context, _ *router.Context) h.Node {
		return Candlestick(ctx, CandlestickOpts{Common: kit.Common{ID: "market"}, Title: kit.Lit("Market prices"), Candles: rx.Const(sampleCandles()), ShowVolume: true})
	})
	a := app.New(mux, app.WithI18n(i18n.Config{DefaultLocale: "en", Supported: []string{"en", "es", "ar"}, Bundle: b}))
	dom := testkit.RoundTripHydrate(t, a, "/")
	if html := dom.HTML(); !strings.Contains(html, "Market prices") || !strings.Contains(html, "Direction") {
		t.Error("hydrated chart lost its accessible title or table")
	}
}

func TestCandlestickKeyboardInspectsAndActivates(t *testing.T) {
	var inspected, activated []Candle
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Candlestick(ctx, CandlestickOpts{Common: kit.Common{ID: "market"}, Title: kit.Lit("Market prices"), Candles: rx.Const(sampleCandles()),
			OnActive: func(c Candle) { inspected = append(inspected, c) }, OnActivate: func(c Candle) { activated = append(activated, c) }})
	})
	plot := oneCandlestick(t, dom, "#market-plot")
	plot.KeyDown("Home")
	plot.KeyDown("ArrowRight")
	plot.KeyDown("Enter")
	if len(inspected) < 2 || inspected[0].Key != "early" || inspected[len(inspected)-1].Key != "late" {
		t.Fatalf("got inspected keys %v, want early then late", candleKeys(inspected))
	}
	if len(activated) != 1 || activated[0].Key != "late" {
		t.Fatalf("got activated keys %v, want [late]", candleKeys(activated))
	}
}

func oneCandlestick(t *testing.T, dom *testkit.TestDOM, selector string) *testkit.TestEl {
	t.Helper()
	els := dom.QueryAll(selector)
	if len(els) != 1 {
		t.Fatalf("got %d matches for %q, want 1", len(els), selector)
	}
	return els[0]
}

func TestCandlestickTimeScalePreservesIrregularGaps(t *testing.T) {
	data := sampleCandles()[0:1]
	start := time.Date(2026, time.March, 2, 14, 30, 0, 0, time.UTC)
	data = []Candle{{Key: "a", Time: start, Open: 10, High: 11, Low: 9, Close: 10}, {Key: "b", Time: start.Add(time.Hour), Open: 11, High: 12, Low: 10, Close: 11}, {Key: "c", Time: start.Add(5 * time.Hour), Open: 12, High: 13, Low: 11, Close: 12}}
	model := (&candlestickChart{candles: rx.Const(data)}).build(&env{w: 640, size: kit.SizeMd, locale: "en"})
	if len(model.grid) != 1 || len(model.grid[0]) != 3 {
		t.Fatalf("got %d candle cells, want 3", len(model.grid[0]))
	}
	firstGap := model.grid[0][1].x - model.grid[0][0].x
	secondGap := model.grid[0][2].x - model.grid[0][1].x
	if firstGap == 0 || secondGap/firstGap < 3.9 || secondGap/firstGap > 4.1 {
		t.Errorf("got time pixel gaps %v and %v; want roughly 1:4", firstGap, secondGap)
	}
}

func TestCandlestickRTLAndLocale(t *testing.T) {
	html := testkit.Mount(t, func(ctx context.Context) h.Node {
		ctx = i18n.WithLocale(ctx, "ar")
		ctx = i18n.WithBundle(ctx, candlestickTestBundle())
		return Candlestick(ctx, CandlestickOpts{Title: kit.Lit("السوق"), Candles: rx.Const(sampleCandles())})
	}).HTML()
	for _, want := range []string{"مخطط شموع", "الافتتاح", "الاتجاه"} {
		if !strings.Contains(html, want) {
			t.Errorf("Arabic output lacks %q", want)
		}
	}
}

func candlestickTestBundle() *i18n.Bundle {
	b := i18n.NewBundle("en")
	for _, locale := range []string{"en", "es", "ar"} {
		b.AddMessages(locale, Catalog(locale))
	}
	return b
}

func candleKeys(candles []Candle) []string {
	keys := make([]string, len(candles))
	for i := range candles {
		keys[i] = candles[i].Key
	}
	return keys
}
