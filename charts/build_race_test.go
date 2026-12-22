//go:build !js || !wasm

package charts

import (
	"context"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/app"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/router"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// A server can draw a chart while an rx.Resource publishes other data and other
// series on its own goroutine. For the race detector.
func TestChartDataArrivesWhileTheChartIsDrawn(t *testing.T) {
	labels := rx.Const([]kit.Text{kit.Lit("Jan"), kit.Lit("Feb"), kit.Lit("Mar")})
	runs := func(data rx.Getter[int]) rx.Getter[[]Values] {
		return func(t *rx.Track) []Values {
			n := float64(data(t))
			out := []Values{{Key: "a", Name: kit.Lit("A"), Values: []float64{n, 2, 3}}, {Key: "b", Name: kit.Lit("B"), Values: []float64{3, n, 1}}}
			return out[:1+int(n)%2]
		}
	}
	for _, tc := range []struct {
		name string
		draw func(context.Context, rx.Getter[int]) h.Node
	}{
		{"Bar", func(ctx context.Context, data rx.Getter[int]) h.Node {
			return Bar(ctx, BarOpts{Title: kit.Lit("Sales"), Labels: labels, Series: runs(data)})
		}},
		{"Line", func(ctx context.Context, data rx.Getter[int]) h.Node {
			return Line(ctx, LineOpts{Title: kit.Lit("Load"), Series: func(t *rx.Track) []Series {
				n := float64(data(t))
				return []Series{{Key: "a", Name: kit.Lit("A"), Points: []Point{{X: 1, Y: n}, {X: 2, Y: 4}, {X: 3, Y: n / 2}}}, {Key: "b", Name: kit.Lit("B"), Points: []Point{{X: 1, Y: 2}, {X: 3, Y: n}}}}[int(n)%2:]
			}})
		}},
		{"ShareBar", func(ctx context.Context, data rx.Getter[int]) h.Node {
			return ShareBar(ctx, ShareBarOpts{Label: kit.Lit("Disk"), Shares: func(t *rx.Track) []Share {
				return []Share{{ID: "a", Label: kit.Lit("A"), Value: float64(data(t))}, {ID: "b", Label: kit.Lit("B"), Value: 3}}
			}})
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for range 10 {
				data, done := rx.New(1), make(chan struct{})
				mux := router.New()
				mux.HandleIndex(func(ctx context.Context, _ *router.Context) h.Node {
					go func() {
						defer close(done)
						for i := range 20 {
							data.Set(i + 2)
						}
					}()
					return tc.draw(ctx, data.Get)
				})
				testkit.RenderSSR(t, app.New(mux), "/")
				<-done
			}
		})
	}
}
