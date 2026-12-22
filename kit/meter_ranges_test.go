//go:build !js || !wasm

package kit

import (
	"context"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/app"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/router"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"
)

// TestMeterNamesARangeOnlyWhenItHasRanges renders each meter on the server and
// hydrates it, so both renders must agree on whether the line is there. The
// spans are the readout in the header and, after it, the line under the bar.
func TestMeterNamesARangeOnlyWhenItHasRanges(t *testing.T) {
	for _, tc := range []struct {
		name string
		opts MeterOpts
		// at0, at50 and at100 are the line at those values; "" means no element.
		at0, at50, at100 string
	}{
		{"no options", MeterOpts{}, "", "", ""},
		{"optimum alone", MeterOpts{Optimum: F(100)}, "", "", ""},
		{"labels for ranges it lacks", MeterOpts{LowLabel: Lit("Empty"), HighLabel: Lit("Full")}, "", "", ""},
		{"middle label alone", MeterOpts{MidLabel: Lit("Of $9,300")}, "Of $9,300", "Of $9,300", "Of $9,300"},
		{"low alone", MeterOpts{Low: F(20)}, "Low range", "Middle range", "Middle range"},
		{"high alone", MeterOpts{High: F(80)}, "Middle range", "Middle range", "High range"},
		{"low and high", MeterOpts{Low: F(20), High: F(80)}, "Low range", "Middle range", "High range"},
		{"all three", MeterOpts{Low: F(20), High: F(80), Optimum: F(0)}, "Good range", "Use caution", "Outside preferred range"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			value := rx.New(0.0)
			o := tc.opts
			o.Common.ID, o.Label, o.Value = "saved", Lit("Saved so far"), value.Get
			mux := router.New()
			mux.HandleIndex(func(ctx context.Context, _ *router.Context) h.Node { return Meter(ctx, o) })
			dom := testkit.RoundTripHydrate(t, app.New(mux), "/")
			for _, step := range []struct {
				value         float64
				reading, want string
			}{{0, "0", tc.at0}, {50, "50", tc.at50}, {100, "100", tc.at100}} {
				value.Set(step.value)
				if got := attrOf(t, dom.QueryAll("meter")[0], "aria-valuetext"); got != step.reading {
					t.Errorf("at %v got aria-valuetext %q, want %q", step.value, got, step.reading)
				}
				spans := dom.QueryAll("span")
				if step.want == "" {
					if len(spans) != 1 {
						t.Errorf("at %v got %d spans, want only the readout: %q", step.value, len(spans), spans[len(spans)-1].Text())
					}
					continue
				}
				if len(spans) != 2 {
					t.Fatalf("at %v got %d spans, want the readout and the range", step.value, len(spans))
				}
				if got := spans[1].Text(); got != step.want {
					t.Errorf("at %v got range %q, want %q", step.value, got, step.want)
				}
			}
		})
	}
}
