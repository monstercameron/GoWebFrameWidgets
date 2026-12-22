//go:build !js || !wasm

package charts

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

const jul1 = 1782864000 // 2026-07-01 00:00 UTC

func timedLine(points ...float64) []Series {
	a := Series{Name: kit.Lit("Owned")}
	b := Series{Name: kit.Lit("Owed")}
	for i, x := range points {
		a.Points = append(a.Points, Point{X: x, Y: 1000 * float64(i+1)})
		b.Points = append(b.Points, Point{X: x, Y: 400 * float64(i+1)})
	}
	return []Series{a, b}
}

func buildLine(o *xyChart, w float64) *model {
	return o.build(&env{w: w, size: kit.SizeMd, locale: "en"})
}

func TestTimeShowsNoClockWhenEveryPointIsAtMidnight(t *testing.T) {
	midnight := timedLine(jul1, jul1+31*86400)
	m := buildLine(&xyChart{kind: xyLine, xscale: XTime, series: rx.Const(midnight)}, 640)
	for _, got := range []string{m.grid[0][0].head, m.grid[0][0].say, m.table.rows[0][0]} {
		if strings.Contains(got, "12:") || strings.Contains(got, "AM") {
			t.Errorf("got %q, want a date without a time", got)
		}
	}
	if !strings.Contains(m.grid[0][0].head, "Jul 1, 2026") {
		t.Errorf("got %q, want the date", m.grid[0][0].head)
	}
	// One point away from midnight brings the time back for every point.
	mixed := timedLine(jul1, jul1+31*86400, jul1+31*86400+3600*14)
	m = buildLine(&xyChart{kind: xyLine, xscale: XTime, series: rx.Const(mixed)}, 640)
	if got := m.grid[0][0].head; !strings.Contains(got, ":") {
		t.Errorf("got %q, want the time while a point is not at midnight", got)
	}
}

func TestFormatXFullServesTooltipAnnouncementAndTableOnly(t *testing.T) {
	data := timedLine(jul1, jul1+31*86400)
	full := func(v float64) string { return "FULL" + time0(v).Format("2006-01-02") }
	axis := func(v float64) string { return "AXIS" + time0(v).Format("01") }
	m := buildLine(&xyChart{kind: xyLine, xscale: XTime, series: rx.Const(data), fmtX: axis, fmtXFull: full}, 640)
	if got := m.grid[0][1]; got.head != "FULL2026-08-01" || !strings.Contains(got.say, "FULL2026-08-01") {
		t.Errorf("got head %q say %q, want FormatXFull", got.head, got.say)
	}
	if got := m.table.rows[1][0]; got != "FULL2026-08-01" {
		t.Errorf("got table x %q, want FormatXFull", got)
	}
	// FormatX alone serves everything, as before.
	m = buildLine(&xyChart{kind: xyLine, xscale: XTime, series: rx.Const(data), fmtX: axis}, 640)
	if got := m.grid[0][1].head; got != "AXIS08" || m.table.rows[1][0] != "AXIS08" {
		t.Errorf("got %q, want FormatX where FormatXFull is unset", got)
	}
	html := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Line(ctx, LineOpts{Common: kit.Common{ID: "xfull"}, Title: kit.Lit("Net worth"), Series: rx.Const(data), XScale: XTime, FormatX: axis, FormatXFull: full})
	}).HTML()
	if !strings.Contains(html, "AXIS07") || !strings.Contains(html, "FULL2026-07-01") {
		t.Error("got markup without both the axis and the full format")
	}
}

func TestOtherTimeChartsLeaveOutMidnight(t *testing.T) {
	noClock := func(name string, got ...string) {
		t.Helper()
		for _, s := range got {
			if strings.Contains(s, ":") || !strings.Contains(s, "2026") {
				t.Errorf("%s: got %q, want a date without a time", name, s)
			}
		}
	}
	combo := (ComboOpts{Series: rx.Const([]ComboSeries{{Name: kit.Lit("a"), Kind: ComboLine, Points: []Point{{X: jul1, Y: 1}, {X: jul1 + 86400, Y: 2}}}}), XScale: XTime}).build(&env{w: 640, size: kit.SizeMd, locale: "en"})
	noClock("combo", combo.table.rows[0][0])
	band := (RangeBandOpts{Series: rx.Const([]RangeSeries{{Name: kit.Lit("a"), Points: []RangePoint{{X: jul1, Low: 1, High: 2}, {X: jul1 + 86400, Low: 2, High: 3}}}}), XScale: XTime}).build(&env{w: 640, size: kit.SizeMd, locale: "en"})
	noClock("rangeband", band.table.rows[0][0])
	day1 := time.Unix(jul1, 0).UTC()
	candles := (&candlestickChart{candles: rx.Const([]Candle{{Time: day1, Open: 1, High: 2, Low: 1, Close: 2}, {Time: day1.Add(24 * time.Hour), Open: 2, High: 3, Low: 2, Close: 3}})}).build(&env{w: 640, size: kit.SizeMd, locale: "en"})
	noClock("candlestick", candles.table.rows[0][0], candles.grid[0][0].head, candles.desc)
	full := func(float64) string { return "FULL" }
	combo = (ComboOpts{Series: rx.Const([]ComboSeries{{Name: kit.Lit("a"), Kind: ComboLine, Points: []Point{{X: jul1, Y: 1}}}}), XScale: XTime, FormatXFull: full}).build(&env{w: 640, size: kit.SizeMd, locale: "en"})
	band = (RangeBandOpts{Series: rx.Const([]RangeSeries{{Name: kit.Lit("a"), Points: []RangePoint{{X: jul1, Low: 1, High: 2}}}}), XScale: XTime, FormatXFull: full}).build(&env{w: 640, size: kit.SizeMd, locale: "en"})
	if combo.table.rows[0][0] != "FULL" || band.table.rows[0][0] != "FULL" {
		t.Errorf("got %q and %q, want FormatXFull in the tables", combo.table.rows[0][0], band.table.rows[0][0])
	}
}
