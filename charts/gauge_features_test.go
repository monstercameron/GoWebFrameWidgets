//go:build !js || !wasm

package charts

import (
	"context"
	"math"
	"strconv"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func TestGaugeCalibratedFormattedReadout(t *testing.T) {
	for _, tc := range []struct {
		revolution float64
		midpoint   string
	}{{50, ">25<"}, {1000, ">500<"}} {
		html := testkit.Mount(t, func(ctx context.Context) h.Node {
			return Gauge(ctx, GaugeOpts{Title: kit.Lit("Pressure"), Value: rx.Const(12.5), Still: true, Revolution: tc.revolution,
				DialScale: DialScaleCalibrated, DialReadout: DialReadoutFormatted, Unit: kit.Lit("kPa"), FormatValue: func(v float64) string { return "12.5" }})
		}).HTML()
		for _, want := range []string{tc.midpoint, ">12.5 kPa<", "reading 12.5 kPa"} {
			if !strings.Contains(html, want) {
				t.Errorf("Revolution %v output lacks %q", tc.revolution, want)
			}
		}
	}
}

func TestGaugeRingUnavailableAndBounds(t *testing.T) {
	for _, tc := range []struct {
		name        string
		unavailable bool
		want        string
	}{
		{"available", false, `aria-valuenow="100"`},
		{"unavailable", true, `Unavailable`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			html := testkit.Mount(t, func(ctx context.Context) h.Node {
				return Gauge(ctx, GaugeOpts{Title: kit.Lit("Score"), Style: GaugeRing, Value: rx.Const(140.0), Min: 0, Max: 100,
					Unavailable: tc.unavailable, Sublabel: kit.Lit("Credit score"), Still: true})
			}).HTML()
			if !strings.Contains(html, tc.want) {
				t.Fatalf("output lacks %q", tc.want)
			}
			if tc.unavailable && strings.Contains(html, `aria-valuenow=`) {
				t.Fatal("unavailable ring exposes a numeric value")
			}
			if !strings.Contains(html, "Credit score") {
				t.Fatal("ring lacks its sublabel")
			}
		})
	}
}

func TestGaugeRingProgressEndpoints(t *testing.T) {
	for _, tc := range []struct {
		name        string
		value, want float64
	}{
		{"zero", 0, 2 * math.Pi * 92},
		{"middle", 50, math.Pi * 92},
		{"maximum", 100, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			html := testkit.Mount(t, func(ctx context.Context) h.Node {
				return Gauge(ctx, GaugeOpts{Title: kit.Lit("Score"), Style: GaugeRing, Value: rx.Const(tc.value), Min: 0, Max: 100, Still: true})
			}).HTML()
			marker := `stroke-dashoffset="`
			start := strings.Index(html, marker)
			if start < 0 {
				t.Fatal("ring lacks stroke dash offset")
			}
			start += len(marker)
			end := strings.IndexByte(html[start:], '"')
			got, err := strconv.ParseFloat(html[start:start+end], 64)
			if err != nil || math.Abs(got-tc.want) > 1e-6 {
				t.Fatalf("stroke dash offset = %v, want %v", got, tc.want)
			}
		})
	}
}
