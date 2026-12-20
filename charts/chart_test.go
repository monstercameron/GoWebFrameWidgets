//go:build !js || !wasm

package charts

import (
	"context"
	"maps"
	"math"
	"strconv"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func TestChartIsAFigureWithNameAndTable(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Line(ctx, LineOpts{Title: kit.Lit("Weekly traffic"), Common: kit.Common{Description: kit.Lit("Requests per day")}, Series: rx.Const(samplePoints())})
	})
	html := dom.HTML()
	for _, want := range []string{"<figure", `aria-labelledby="`, `aria-describedby="`, "Weekly traffic", "Requests per day", `role="group"`, `tabindex="0"`,
		"<table", "<caption", `scope="col"`, `scope="row"`, "alpha", "beta"} {
		if !strings.Contains(html, want) {
			t.Errorf("output lacks %q", want)
		}
	}
	// Every data value is in the table, not only in the picture.
	for _, v := range []string{">2<", ">5<", ">8<", ">6<"} {
		if !strings.Contains(html, v) {
			t.Errorf("the table lacks %s", v)
		}
	}
}

func TestZeroOptionsWithDataRender(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node { return Line(ctx, LineOpts{Series: rx.Const(samplePoints())}) })
	if !strings.Contains(dom.HTML(), "<svg") {
		t.Error("zero options with data draw nothing")
	}
}

func TestEmptyDataSaysSo(t *testing.T) {
	for name, build := range map[string]func(ctx context.Context) h.Node{
		"line": func(ctx context.Context) h.Node { return Line(ctx, LineOpts{Title: kit.Lit("T")}) },
		"bar": func(ctx context.Context) h.Node {
			return Bar(ctx, BarOpts{Title: kit.Lit("T"), Series: rx.Const([]Values{})})
		},
		"pie": func(ctx context.Context) h.Node {
			return Pie(ctx, PieOpts{Title: kit.Lit("T"), Values: rx.Const([]float64{})})
		},
		"heat":  func(ctx context.Context) h.Node { return Heatmap(ctx, HeatmapOpts{Title: kit.Lit("T")}) },
		"hist":  func(ctx context.Context) h.Node { return Histogram(ctx, HistogramOpts{Title: kit.Lit("T")}) },
		"radar": func(ctx context.Context) h.Node { return Radar(ctx, RadarOpts{Title: kit.Lit("T")}) },
	} {
		t.Run(name, func(t *testing.T) {
			if html := testkit.Mount(t, build).HTML(); !strings.Contains(html, "No data") {
				t.Errorf("an empty chart does not say there is no data")
			}
		})
	}
}

func TestLegendHidesSeries(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Line(ctx, LineOpts{Title: kit.Lit("T"), Series: rx.Const(samplePoints())})
	})
	if n := strings.Count(dom.HTML(), `aria-pressed="true"`); n != 2 {
		t.Fatalf("got %d pressed legend buttons, want 2", n)
	}
	dom.QueryAll("#kit-chart-1-legend-0")[0].Click()
	html := dom.HTML()
	if n := strings.Count(html, `aria-pressed="true"`); n != 1 {
		t.Errorf("got %d pressed legend buttons after a click, want 1", n)
	}
	// The last visible series stays: a chart never goes blank by a click.
	dom.QueryAll("#kit-chart-1-legend-1")[0].Click()
	if n := strings.Count(dom.HTML(), `aria-pressed="true"`); n != 1 {
		t.Errorf("hiding the last series left %d pressed, want 1", n)
	}
}

func TestRTLMirrorsChart(t *testing.T) {
	render := func(locale string) string {
		return testkit.Mount(t, func(ctx context.Context) h.Node {
			return Line(i18n.WithLocale(ctx, locale), LineOpts{Title: kit.Lit("T"), Series: rx.Const(samplePoints())})
		}).HTML()
	}
	ltr, rtl := render("en"), render("ar")
	if !strings.Contains(ltr, `text-anchor="end"`) {
		t.Error("left-to-right value labels are not end-anchored at the axis")
	}
	if !strings.Contains(rtl, `text-anchor="start"`) {
		t.Error("right-to-left value labels are not start-anchored: the y axis did not move to the right")
	}
	if !strings.Contains(rtl, "مخطط") && !strings.Contains(rtl, "T,") {
		t.Errorf("the Arabic chart has no Arabic name")
	}
	if ltr == rtl {
		t.Error("the two locales render the same chart")
	}
}

func TestDocumentedMisuse(t *testing.T) {
	good := rx.Const(samplePoints())
	for _, tc := range []struct {
		name string
		got  []string
		want string
	}{
		{"no name", LineOpts{Series: good}.problems(), "accessible name"},
		{"no series", LineOpts{Title: kit.Lit("T")}.problems(), "Series"},
		{"bad curve", LineOpts{Title: kit.Lit("T"), Series: good, Curve: Curve(9)}.problems(), "Curve"},
		{"inverted domain", LineOpts{Title: kit.Lit("T"), Series: good, YDomain: Domain{Min: 5, Max: 1}}.problems(), "Max"},
		{"nan value", LineOpts{Title: kit.Lit("T"), Series: rx.Const([]Series{{Name: kit.Lit("a"), Points: []Point{{1, math.NaN()}}}})}.problems(), "not a number"},
		{"unknown axis", LineOpts{Title: kit.Lit("T"), Series: good, Annotations: []Annotation{{Axis: Axis(7), At: 1}}}.problems(), "axis"},
		{"negative pie", PieOpts{Title: kit.Lit("T"), Values: rx.Const([]float64{1, -2})}.problems(), "negative"},
		{"ragged heatmap", HeatmapOpts{Title: kit.Lit("T"), Cells: rx.Const([][]float64{{1, 2}, {3}})}.problems(), "ragged"},
		{"no heat data", HeatmapOpts{Title: kit.Lit("T")}.problems(), "Cells"},
		{"arc band without label", GaugeOpts{Title: kit.Lit("T"), Value: rx.Const(1.0), Style: GaugeArc, Bands: []Band{{From: 0, To: 5, Tone: ToneGood}}}.problems(), "Label"},
		{"arc option on dial", GaugeOpts{Title: kit.Lit("T"), Value: rx.Const(1.0), Unit: kit.Lit("kPa")}.problems(), "GaugeArc"},
		{"digits", GaugeOpts{Title: kit.Lit("T"), Value: rx.Const(1.0), Digits: 12}.problems(), "Digits"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if !strings.Contains(strings.Join(tc.got, "\n"), tc.want) {
				t.Errorf("got %q, want a problem mentioning %q", tc.got, tc.want)
			}
		})
	}
	if p := (LineOpts{Title: kit.Lit("T"), Series: good}).problems(); len(p) != 0 {
		t.Errorf("a correct chart reports %q", p)
	}
}

func TestMessagesAreCompleteInEveryLocale(t *testing.T) {
	en := Catalog("en")
	for _, loc := range []string{"es", "ar"} {
		got := Catalog(loc)
		for k := range en {
			if got[k] == "" {
				t.Errorf("%s lacks %s", loc, k)
			}
		}
		for k := range got {
			if en[k] == "" {
				t.Errorf("%s has %s, which English does not", loc, k)
			}
		}
	}
	for k, v := range en {
		if !strings.HasPrefix(k, "ch.") {
			t.Errorf("key %s does not start with ch.", k)
		}
		if v == "" {
			t.Errorf("%s is empty", k)
		}
	}
	_ = maps.Keys(en)
}

// luminance is the WCAG relative luminance of a #RRGGBB colour.
func luminance(t *testing.T, hex string) float64 {
	t.Helper()
	if len(hex) != 7 || hex[0] != '#' {
		t.Fatalf("%q is not #RRGGBB", hex)
	}
	var l float64
	for i, w := range []float64{0.2126, 0.7152, 0.0722} {
		v, err := strconv.ParseUint(hex[1+2*i:3+2*i], 16, 8)
		if err != nil {
			t.Fatal(err)
		}
		c := float64(v) / 255
		if c <= 0.03928 {
			c /= 12.92
		} else {
			c = math.Pow((c+0.055)/1.055, 2.4)
		}
		l += w * c
	}
	return l
}

func contrast(t *testing.T, a, b string) float64 {
	la, lb := luminance(t, a), luminance(t, b)
	return (math.Max(la, lb) + 0.05) / (math.Min(la, lb) + 0.05)
}

// TestPaletteReadsOnEverySurface keeps every series colour at 3:1 or better
// (the WCAG minimum for graphics) against every surface, in every mode.
func TestPaletteReadsOnEverySurface(t *testing.T) {
	byName := map[string]ds.Token{}
	for _, tok := range ds.Themed() {
		byName[tok.Name] = tok
	}
	surfaces := []string{"--fw-bg", "--fw-surface", "--fw-surface-alt", "--fw-surface-elev"}
	for _, mode := range []string{"light", "dark", "contrast"} {
		pick := func(tok ds.Token) string {
			switch mode {
			case "dark":
				return tok.Dark
			case "contrast":
				return tok.Contrast
			}
			return tok.Light
		}
		for i := 1; i <= 8; i++ {
			name := "--fw-chart-" + strconv.Itoa(i)
			series, ok := byName[name]
			if !ok {
				t.Fatalf("%s is not a token", name)
			}
			for _, s := range surfaces {
				if got := contrast(t, pick(series), pick(byName[s])); got < 3 {
					t.Errorf("%s on %s in %s is %.2f:1, want at least 3:1", name, s, mode, got)
				}
			}
		}
	}
}

// TestPaletteColoursDiffer keeps two series from sharing a colour.
func TestPaletteColoursDiffer(t *testing.T) {
	seen := map[string]string{}
	for _, tok := range ds.Themed() {
		if !strings.HasPrefix(tok.Name, "--fw-chart-") || len(tok.Name) != len("--fw-chart-1") {
			continue
		}
		for _, c := range []string{"light:" + tok.Light, "dark:" + tok.Dark, "contrast:" + tok.Contrast} {
			if prev, dup := seen[c]; dup {
				t.Errorf("%s and %s share %s", prev, tok.Name, c)
			}
			seen[c] = tok.Name
		}
	}
	if len(seen) != 24 {
		t.Errorf("got %d palette colours, want 24", len(seen))
	}
}
