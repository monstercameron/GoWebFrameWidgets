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

func one(t *testing.T, dom *testkit.TestDOM, selector string) *testkit.TestEl {
	t.Helper()
	els := dom.QueryAll(selector)
	if len(els) != 1 {
		t.Fatalf("got %d matches for %q, want 1", len(els), selector)
	}
	return els[0]
}

func checkAttr(t *testing.T, el *testkit.TestEl, name, want string) {
	t.Helper()
	if got, ok := el.Attr(name); !ok || got != want {
		t.Errorf("got %s=%q (present %v), want %q", name, got, ok, want)
	}
}

// DispatchEvent's snapshot type is internal to the framework. A zero snapshot
// is enough for focus or a pointer at the plot origin.
func dispatchZero[T any](dispatch func(string, T) bool, event string) {
	var zero T
	dispatch(event, zero)
}

func TestLegendBeyond64Series(t *testing.T) {
	data := make([]Series, 66)
	for i := range data {
		data[i] = Series{Name: kit.Lit("Line " + strconv.Itoa(i)), Points: []Point{{0, float64(i)}}}
	}
	var toggles []int
	var active Active
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Line(ctx, LineOpts{
			Common: kit.Common{ID: "traffic"}, Title: kit.Lit("Traffic"), Series: rx.Const(data),
			OnToggle: func(i int, visible bool) {
				if !visible {
					toggles = append(toggles, i)
				}
			},
			OnActive: func(a Active) { active = a },
		})
	})
	first, last := one(t, dom, "#traffic-legend-0"), one(t, dom, "#traffic-legend-64")
	last.Click()
	checkAttr(t, first, "aria-pressed", "true")
	checkAttr(t, last, "aria-pressed", "false")
	if got := len(dom.QueryAll("#traffic-plot g[data-s]")); got != 65 {
		t.Errorf("got %d plotted series, want 65", got)
	}
	plot := one(t, dom, "#traffic-plot")
	plot.KeyDown("Home")
	if active.Series != 0 {
		t.Errorf("got first series %d, want 0", active.Series)
	}
	for range 64 {
		plot.KeyDown("ArrowDown")
	}
	if active.Series != 65 {
		t.Errorf("got final series %d, want 65 after skipping 64", active.Series)
	}
	first.Click()
	checkAttr(t, last, "aria-pressed", "false")
	if len(toggles) != 2 || toggles[0] != 64 || toggles[1] != 0 {
		t.Errorf("got hidden series %v, want [64 0]", toggles)
	}
	last.Click()
	checkAttr(t, first, "aria-pressed", "false")
	checkAttr(t, last, "aria-pressed", "true")
}

func TestLegendReconcilesReactiveData(t *testing.T) {
	original := samplePoints()
	reordered := []Series{original[1], original[0]}
	for _, tc := range []struct {
		name   string
		update []Series
		want   int
	}{
		{"shrink to hidden", original[:1], 1},
		{"reorder", reordered, 2},
		{"rename", []Series{{Name: kit.Lit("gamma"), Points: original[0].Points}, original[1]}, 2},
		{"only hidden drawable", []Series{original[0], {Name: original[1].Name}}, 1},
		{"clear", nil, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data := rx.New(&original)
			toggles := 0
			dom := testkit.Mount(t, func(ctx context.Context) h.Node {
				return Line(ctx, LineOpts{Common: kit.Common{ID: "weekly"}, Title: kit.Lit("Weekly"),
					Series:   func(t *rx.Track) []Series { return *data.Get(t) },
					OnToggle: func(int, bool) { toggles++ }})
			})
			one(t, dom, "#weekly-legend-0").Click()
			updated := samplePoints()
			updated[0].Points[0].Y = 23
			data.Set(&updated)
			dom.Flush()
			checkAttr(t, one(t, dom, "#weekly-legend-0"), "aria-pressed", "false")
			if !strings.Contains(one(t, dom, "table").Text(), "23") {
				t.Error("updated data missing from table")
			}
			data.Set(&tc.update)
			dom.Flush()
			if got := len(dom.QueryAll("#weekly-plot g[data-s]")); got != tc.want {
				t.Errorf("got %d plotted series, want %d", got, tc.want)
			}
			if got := strings.Contains(one(t, dom, "#weekly-auto").Text(), "No data"); got != (tc.want == 0) {
				t.Errorf("got empty description %v, want %v", got, tc.want == 0)
			}
			if len(tc.update) < 2 && len(dom.QueryAll("[aria-pressed]")) > 0 {
				t.Error("auto legend remained for fewer than two entries")
			}
			data.Set(&original)
			dom.Flush()
			checkAttr(t, one(t, dom, "#weekly-legend-0"), "aria-pressed", "true")
			if toggles != 1 {
				t.Errorf("got %d toggles, want 1 user action", toggles)
			}
		})
	}
}

func TestLegendKeepsLastDrawableSeries(t *testing.T) {
	c := kit.Common{ID: "test"}
	title := kit.Lit("Data")
	values := rx.Const([]Values{{Values: []float64{1, 2, 3}}, {Values: []float64{math.NaN()}}})
	for name, build := range map[string]func(context.Context) h.Node{
		"line": func(ctx context.Context) h.Node {
			return Line(ctx, LineOpts{Common: c, Title: title, Series: rx.Const([]Series{samplePoints()[0], {}})})
		},
		"pie": func(ctx context.Context) h.Node {
			return Pie(ctx, PieOpts{Common: c, Title: title, Values: rx.Const([]float64{2, 0})})
		},
		"bar": func(ctx context.Context) h.Node { return Bar(ctx, BarOpts{Common: c, Title: title, Series: values}) },
		"radar": func(ctx context.Context) h.Node {
			return Radar(ctx, RadarOpts{Common: c, Title: title, Series: values})
		},
	} {
		t.Run(name, func(t *testing.T) {
			dom := testkit.Mount(t, build)
			one(t, dom, "#test-legend-0").Click()
			checkAttr(t, one(t, dom, "#test-legend-0"), "aria-pressed", "true")
			checkAttr(t, one(t, dom, "#test-legend-1"), "aria-pressed", "false")
			if got := len(dom.QueryAll("#test-plot g[data-s]")); got != 1 {
				t.Errorf("got %d plotted series, want 1", got)
			}
		})
	}
}

func TestSparklineReferencesLiveCaption(t *testing.T) {
	title, desc := rx.New("Usage"), rx.New("Daily units")
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Sparkline(ctx, SparklineOpts{
			Common: kit.Common{ID: "usage", Description: kit.Fn(desc.Get)}, Title: kit.Fn(title.Get),
			Values: rx.Const([]float64{2, 3}),
		})
	})
	fig := one(t, dom, "#usage")
	checkAttr(t, fig, "aria-labelledby", "usage-title")
	checkAttr(t, fig, "aria-describedby", "usage-desc usage-auto")
	title.Set("Volume")
	desc.Set("Weekly units")
	dom.Flush()
	for id, want := range map[string]string{"usage-title": "Volume", "usage-desc": "Weekly units", "usage-auto": "sparkline"} {
		if got := one(t, dom, "#"+id).Text(); !strings.Contains(got, want) {
			t.Errorf("got %s text %q, want %q", id, got, want)
		}
	}
}

func TestDisabledChartTracksAllInteractions(t *testing.T) {
	disabled := rx.New(false)
	active, toggles := 0, 0
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Line(ctx, LineOpts{
			Common: kit.Common{ID: "test", Disabled: disabled.Get}, Title: kit.Lit("Load"), Series: rx.Const(samplePoints()), DataToggle: true,
			OnActive: func(Active) { active++ }, OnToggle: func(int, bool) { toggles++ },
		})
	})
	plot := one(t, dom, "#test-plot")
	status := one(t, dom, "[role=status]")
	dispatchZero(plot.DispatchEvent, "focus")
	plot.KeyDown("End")
	if active != 2 || status.Text() == "" {
		t.Fatalf("got %d callbacks and %q, want 2 and an announcement", active, status.Text())
	}
	disabled.Set(true)
	dom.Flush()
	checkAttr(t, plot, "aria-disabled", "true")
	checkAttr(t, plot, "data-disabled", "true")
	checkAttr(t, plot, "tabindex", "-1")
	dispatchZero(plot.DispatchEvent, "focus")
	plot.KeyDown("Home")
	dispatchZero(one(t, dom, "#test-plot rect[x='0']").DispatchEvent, "pointerdown")
	one(t, dom, "#test-legend-0").Click()
	one(t, dom, "#test-show").Click()
	checkAttr(t, one(t, dom, "#test-table"), "data-open", "false")
	if active != 2 || toggles != 0 || status.Text() != "" {
		t.Errorf("disabled chart got %d activations, %d toggles, %q, want 2, 0 and silence", active, toggles, status.Text())
	}
	disabled.Set(false)
	dom.Flush()
	checkAttr(t, plot, "aria-disabled", "false")
	checkAttr(t, plot, "data-disabled", "false")
	checkAttr(t, plot, "tabindex", "0")
	dispatchZero(one(t, dom, "#test-plot rect[x='0']").DispatchEvent, "pointerdown")
	plot.KeyDown("End")
	one(t, dom, "#test-show").Click()
	checkAttr(t, one(t, dom, "#test-table"), "data-open", "true")
	one(t, dom, "#test-legend-0").Click()
	if active != 4 || toggles != 1 {
		t.Errorf("enabled chart got %d activations and %d toggles, want 4 and 1", active, toggles)
	}
}

func TestCataloguesAreIndependent(t *testing.T) {
	for _, locale := range []string{"en", "es", "ar", "unknown"} {
		want := Catalog(locale)["ch.empty"]
		delete(Catalog(locale), "ch.empty")
		if got := Catalog(locale)["ch.empty"]; got != want || got == "" {
			t.Errorf("got %q for %q after delete, want %q", got, locale, want)
		}
	}
	CatalogEN()["ch.empty"] = "changed"
	if got := Catalog("en")["ch.empty"]; got != "No data to show" {
		t.Errorf("got %q after editing English catalogue, want original", got)
	}
}

func TestActiveIndexUsesSourcePosition(t *testing.T) {
	c := kit.Common{ID: "readings"}
	title := kit.Lit("Readings")
	var active Active
	log := func(a Active) { active = a }
	for name, build := range map[string]func(context.Context) h.Node{
		"sorted line": func(ctx context.Context) h.Node {
			return Line(ctx, LineOpts{Common: c, Title: title, OnActive: log, Series: rx.Const([]Series{{Points: []Point{{3, 9}, {math.NaN(), 4}, {1, 7}}}})})
		},
		"skipped spark values": func(ctx context.Context) h.Node {
			return Sparkline(ctx, SparklineOpts{Common: c, Title: title, OnActive: log, Values: rx.Const([]float64{math.NaN(), math.Inf(1), 7})})
		},
		"skipped pie slices": func(ctx context.Context) h.Node {
			return Pie(ctx, PieOpts{Common: c, Title: title, OnActive: log, Values: rx.Const([]float64{0, -1, 7})})
		},
	} {
		t.Run(name, func(t *testing.T) {
			active = Active{}
			dom := testkit.Mount(t, build)
			one(t, dom, "#readings-plot").KeyDown("Home")
			if active.Index != 2 || active.Value != 7 {
				t.Errorf("got active %+v, want source index 2 with value 7", active)
			}
		})
	}
}

func TestEmptyPieRecovers(t *testing.T) {
	loaded := rx.New(false)
	var active Active
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Pie(ctx, PieOpts{Common: kit.Common{ID: "parts"}, Title: kit.Lit("Parts"),
			Values: func(t *rx.Track) []float64 {
				if loaded.Get(t) {
					return []float64{2, 4}
				}
				return nil
			}, OnActive: func(a Active) { active = a }})
	})
	plot := one(t, dom, "#parts-plot")
	checkAttr(t, plot, "tabindex", "-1")
	if got := len(dom.QueryAll("[role=group]")); got != 1 {
		t.Errorf("got %d groups, want plot alone", got)
	}
	if got := one(t, dom, "#parts-auto").Text(); got != "No data to show" {
		t.Errorf("got %q, want empty description", got)
	}
	loaded.Set(true)
	dom.Flush()
	checkAttr(t, plot, "tabindex", "0")
	plot.KeyDown("End")
	if active.Index != 1 || active.Value != 4 {
		t.Errorf("got active %+v, want final slice", active)
	}
}
