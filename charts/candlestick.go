package charts

import (
	"context"
	"math"
	"slices"
	"strconv"
	"time"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// Candle is one time-stamped open, high, low and close observation. Volume is
// optional and is shown when CandlestickOpts.ShowVolume is true.
type Candle struct {
	Key    string    // stable identity for caller-owned selections
	Time   time.Time // observation time; the horizontal scale uses UTC Unix seconds
	Open   float64   // first price in the interval
	High   float64   // highest price; at least Open and Close
	Low    float64   // lowest price; at most Open and Close
	Close  float64   // last price in the interval
	Volume float64   // traded volume, used only when ShowVolume is enabled
}

// CandlestickOpts parameterises Candlestick.
type CandlestickOpts struct {
	kit.Common
	Title       kit.Text
	Candles     rx.Getter[[]Candle]
	ShowVolume  bool
	DataToggle  bool
	FormatValue func(float64) string
	OnActive    func(Candle)
	OnActivate  func(Candle)
}

// Candlestick renders OHLC observations on an elapsed-time axis. Rising
// candles are hollow and marked with an up arrow; falling candles are filled
// and marked with a down arrow, so direction remains clear without color.
func Candlestick(ctx context.Context, o CandlestickOpts) h.Node {
	if ds.Dev {
		warn("Candlestick", o.Common, o.problems())
	}
	get := o.Candles
	if get == nil {
		get = rx.Const([]Candle(nil))
	}
	b := &candlestickChart{candles: get, showVolume: o.ShowVolume, format: o.FormatValue}
	return render(ctx, frameSpec{kind: "candlestick", c: o.Common, title: o.Title, toggle: o.DataToggle,
		build: b.build, onActivate: func(a Active) {
			if o.OnActivate != nil {
				if c, ok := b.source(a.Index); ok {
					o.OnActivate(c)
				}
			}
		}, onActive: func(a Active) {
			if o.OnActive != nil {
				if c, ok := b.source(a.Index); ok {
					o.OnActive(c)
				}
			}
		}})
}

// CandlestickCatalog returns the chart's translated labels for the requested
// locale. Applications may merge it with Catalog when building their bundle.
func CandlestickCatalog(locale string) map[string]string {
	switch locale {
	case "es":
		return map[string]string{"ch.kind.candlestick": "gráfico de velas", "ch.candle.date": "Fecha", "ch.candle.time": "Fecha y hora", "ch.candle.open": "Apertura", "ch.candle.high": "Máximo", "ch.candle.low": "Mínimo", "ch.candle.close": "Cierre", "ch.candle.volume": "Volumen", "ch.candle.direction": "Dirección", "ch.candle.rising": "Subida", "ch.candle.falling": "Bajada", "ch.candle.flat": "Sin cambio", "ch.candle.noVolume": "No disponible", "ch.candle.say": "{date}, {direction}. Apertura {open}, máximo {high}, mínimo {low}, cierre {close}, volumen {volume}.", "ch.candle.summary": "Gráfico de velas con {count} observaciones, desde {first} hasta {last}."}
	case "ar":
		return map[string]string{"ch.kind.candlestick": "مخطط شموع", "ch.candle.date": "التاريخ", "ch.candle.time": "التاريخ والوقت", "ch.candle.open": "الافتتاح", "ch.candle.high": "الأعلى", "ch.candle.low": "الأدنى", "ch.candle.close": "الإغلاق", "ch.candle.volume": "الحجم", "ch.candle.direction": "الاتجاه", "ch.candle.rising": "صعود", "ch.candle.falling": "هبوط", "ch.candle.flat": "دون تغيير", "ch.candle.noVolume": "غير متاح", "ch.candle.say": "{date}، {direction}. الافتتاح {open}، الأعلى {high}، الأدنى {low}، الإغلاق {close}، الحجم {volume}.", "ch.candle.summary": "مخطط شموع يعرض {count} ملاحظات من {first} إلى {last}."}
	default:
		return map[string]string{"ch.kind.candlestick": "candlestick chart", "ch.candle.date": "Date", "ch.candle.time": "Time", "ch.candle.open": "Open", "ch.candle.high": "High", "ch.candle.low": "Low", "ch.candle.close": "Close", "ch.candle.volume": "Volume", "ch.candle.direction": "Direction", "ch.candle.rising": "Rising", "ch.candle.falling": "Falling", "ch.candle.flat": "Unchanged", "ch.candle.noVolume": "Not shown", "ch.candle.say": "{date}, {direction}. Open {open}, high {high}, low {low}, close {close}, volume {volume}.", "ch.candle.summary": "Candlestick chart with {count} observations from {first} to {last}."}
	}
}

type candlestickChart struct {
	candles    rx.Getter[[]Candle]
	showVolume bool
	format     func(float64) string
}

func (c *candlestickChart) source(index int) (Candle, bool) {
	if c.candles == nil {
		return Candle{}, false
	}
	data := c.candles(rx.Untracked())
	valid := make([]Candle, 0, len(data))
	for _, item := range data {
		if validCandle(item, c.showVolume) {
			valid = append(valid, item)
		}
	}
	slices.SortStableFunc(valid, func(a, b Candle) int { return a.Time.Compare(b.Time) })
	if index < 0 || index >= len(valid) {
		return Candle{}, false
	}
	return valid[index], true
}

func validCandle(c Candle, volume bool) bool {
	if !finite(c.Open) || !finite(c.High) || !finite(c.Low) || !finite(c.Close) || c.Low > min(c.Open, c.Close) || c.High < max(c.Open, c.Close) || c.Low > c.High {
		return false
	}
	return !volume || (finite(c.Volume) && c.Volume >= 0)
}

func (c *candlestickChart) build(e *env) *model {
	data := c.candles(e.t)
	valid := make([]Candle, 0, len(data))
	for _, item := range data {
		if validCandle(item, c.showVolume) {
			valid = append(valid, item)
		}
	}
	if len(valid) == 0 {
		m := &model{w: e.w, h: e.height(), empty: true}
		cart := newCart(e, m.h)
		cart.emptyNote(m.w, m.h, e.msg("ch.empty"))
		m.body = cart.body
		m.table = tableData{corner: e.msg("ch.candle.date"), head: []string{e.msg("ch.candle.open"), e.msg("ch.candle.high"), e.msg("ch.candle.low"), e.msg("ch.candle.close"), e.msg("ch.candle.volume"), e.msg("ch.candle.direction")}}
		return m
	}
	// Preserve chronological order, while equal timestamps retain input order.
	slicesSortCandles(valid)
	xlo, xhi := float64(valid[0].Time.Unix()), float64(valid[len(valid)-1].Time.Unix())
	if xlo == xhi {
		xlo -= 1800
		xhi += 1800
	}
	ylo, yhi, vmax := math.Inf(1), math.Inf(-1), 0.0
	for _, item := range valid {
		ylo, yhi = math.Min(ylo, item.Low), math.Max(yhi, item.High)
		vmax = math.Max(vmax, item.Volume)
	}
	if ylo == yhi {
		ylo, yhi = ylo-1, yhi+1
	}
	times := make([]float64, len(valid))
	for i, item := range valid {
		times[i] = float64(item.Time.Unix())
	}
	timeFull := e.fullX(nil, nil, true, times)
	m := &model{w: e.w, h: e.height(), cross: true, flip: e.rtl, near: 'x'}
	cart := newCart(e, m.h)
	format := c.format
	if format == nil {
		format = e.value
	}
	labels := []string{format(ylo), format(yhi)}
	cart.margins(labels, "", e.msg("ch.candle.time"), m.h)
	volumeTop := cart.b
	priceBottom := cart.b
	if c.showVolume {
		gap := mt.gap * 2
		volumeHeight := math.Max((cart.b-cart.t)*0.22, mt.tickY*2)
		priceBottom = math.Max(cart.t+mt.tickY*3, cart.b-volumeHeight-gap)
		volumeTop = priceBottom + gap
	}
	sy := linear{ylo, yhi, priceBottom, cart.t}
	xCount := max(2, int((cart.r-cart.l)/mt.tickX))
	xTicks, xstep := timeTicks(float64(xlo), float64(xhi), xCount)
	sx := linear{xlo, xhi, cart.l, cart.r}
	yTicks, _, _, _ := niceExtent(ylo, yhi, max(2, int((priceBottom-cart.t)/mt.tickY)))
	cart.valueAxis(yTicks, sy, format, "", true)
	cart.numberAxis(xTicks, sx, func(v float64) string { return e.timeLabel(v, xstep) }, e.msg("ch.candle.time"), false)
	if c.showVolume {
		cart.add(mLine(st(chAxis.Sheet()), atf("x1", cart.l), atf("x2", cart.r), atf("y1", priceBottom), atf("y2", priceBottom)))
	}
	m.plot = [4]float64{cart.l, cart.t, cart.r, priceBottom}
	m.body = append(m.body, cart.body...)
	step := math.Inf(1)
	for i := 1; i < len(valid); i++ {
		d := float64(valid[i].Time.Unix() - valid[i-1].Time.Unix())
		if d > 0 {
			step = math.Min(step, d)
		}
	}
	if math.IsInf(step, 1) {
		step = xhi - xlo
	}
	bodyW := math.Min((cart.r-cart.l)*0.18, math.Max(mt.point*2, (cart.r-cart.l)*step/math.Max(xhi-xlo, 1)*0.62))
	if len(valid) == 1 {
		bodyW = math.Min((cart.r-cart.l)*0.18, mt.tickX)
	}
	volumeScale := linear{0, math.Max(vmax, 1), cart.b, volumeTop}
	m.grid = [][]cell{make([]cell, 0, len(valid))}
	m.table = tableData{corner: e.msg("ch.candle.date"), head: []string{e.msg("ch.candle.open"), e.msg("ch.candle.high"), e.msg("ch.candle.low"), e.msg("ch.candle.close"), e.msg("ch.candle.volume"), e.msg("ch.candle.direction")}}
	for i, item := range valid {
		x := cart.fx(sx.at(float64(item.Time.Unix())))
		yOpen, yClose := sy.at(item.Open), sy.at(item.Close)
		up := item.Close > item.Open
		direction, glyph, fill := e.msg("ch.candle.flat"), "•", "var(--fw-bg)"
		if up {
			direction, glyph = e.msg("ch.candle.rising"), "↑"
		} else if item.Close < item.Open {
			direction, glyph, fill = e.msg("ch.candle.falling"), "↓", "var(--fw-chart-2)"
		}
		stroke := "var(--fw-chart-1)"
		left := x - bodyW/2
		candle := mGroup(datumKey(item.Key, i), moving,
			mLine(atf("x1", x), atf("x2", x), atf("y1", sy.at(item.High)), atf("y2", sy.at(item.Low)), at("stroke", stroke), at("stroke-width", num(ds.Pixels("--fw-border-width-strong")))),
			mRect(atf("x", left), atf("y", math.Min(yOpen, yClose)), atf("width", bodyW), atf("height", math.Max(math.Abs(yClose-yOpen), mt.point)), at("fill", fill), at("stroke", stroke), at("stroke-width", num(ds.Pixels("--fw-border-width")))),
			txt(st(chTick.Sheet()), x, sy.at(item.High)-mt.tight, "middle", glyph))
		if c.showVolume && vmax > 0 && item.Volume > 0 {
			barY := volumeScale.at(item.Volume)
			candle.put(mRect(atf("x", left), atf("y", barY), atf("width", bodyW), atf("height", math.Max(cart.b-barY, mt.point)), at("fill", fill), at("stroke", stroke), at("stroke-width", num(ds.Pixels("--fw-border-width")))))
		}
		m.body = append(m.body, candle)
		date := timeFull(float64(item.Time.Unix()))
		volume := e.msg("ch.candle.noVolume")
		if c.showVolume {
			volume = format(item.Volume)
		}
		say := e.msg("ch.candle.say", "date", date, "direction", direction, "open", format(item.Open), "high", format(item.High), "low", format(item.Low), "close", format(item.Close), "volume", volume)
		m.grid[0] = append(m.grid[0], cell{x: x, y: sy.at(item.Close), key: item.Key, head: date, line: direction + ": " + format(item.Close), say: say, index: i, val: item.Close, valid: true, xval: float64(item.Time.Unix())})
		m.table.rows = append(m.table.rows, []string{date, format(item.Open), format(item.High), format(item.Low), format(item.Close), volume, direction})
		rowCells := make([]cell, len(m.table.head))
		for j := range rowCells {
			rowCells[j] = cell{key: item.Key, head: date, say: say, index: i, val: item.Close, valid: true}
		}
		m.table.cells = append(m.table.cells, rowCells)
	}
	if c.showVolume {
		anchor, labelX := "start", cart.l+mt.tight
		if e.rtl {
			anchor, labelX = "end", cart.r-mt.tight
		}
		m.body = append(m.body, txt(st(chAxisTx.Sheet()), labelX, volumeTop+mt.label/2, anchor, e.msg("ch.candle.volume")))
	}
	m.desc = e.msg("ch.candle.summary", "count", strconv.Itoa(len(valid)), "first", timeFull(times[0]), "last", timeFull(times[len(times)-1]))
	return m
}

func slicesSortCandles(v []Candle) {
	slices.SortStableFunc(v, func(a, b Candle) int { return a.Time.Compare(b.Time) })
}

func (o CandlestickOpts) problems() []string {
	var p []string
	p = append(p, unnamed(o.Title, o.Common)...)
	if o.Candles == nil {
		return append(p, "Candles is nil, so there is no data; pass rx.Const(candles) or a getter")
	}
	for i, c := range o.Candles(rx.Untracked()) {
		if !validCandle(c, o.ShowVolume) {
			p = append(p, "Candles["+strconv.Itoa(i)+"] has an impossible OHLC tuple or invalid shown volume, so it is skipped")
			if len(p) >= 4 {
				break
			}
		}
	}
	return p
}
