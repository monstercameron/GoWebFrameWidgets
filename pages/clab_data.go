package pages

import (
	"math"
	"strconv"
	"strings"

	"github.com/monstercameron/GoWebFrameWidgets/charts"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// The data presets of the chart labs. They are computed, not random, so a lab
// looks the same on every load and in every test.

// wave is a smooth series: a trend plus a cycle, with a phase so series differ.
func wave(i int, base, amp, phase float64) float64 {
	return math.Round((base+amp*math.Sin(float64(i)/3+phase)+float64(i)*amp/12)*10) / 10
}

func xySeries(name string, n int, base, amp, phase float64) charts.Series {
	pts := make([]charts.Point, n)
	for i := range pts {
		pts[i] = charts.Point{X: float64(i + 1), Y: wave(i, base, amp, phase)}
	}
	return charts.Series{Name: kit.Lit(name), Points: pts}
}

// timeBase is 2025-01-01 00:00 UTC, in seconds since the epoch.
const timeBase = 1735689600

// seriesPreset returns the named preset of Line, Area and Scatter. With asTime
// the x values become hours counted from timeBase.
func seriesPreset(name string, asTime bool) []charts.Series {
	var out []charts.Series
	switch name {
	case "weekly":
		out = []charts.Series{xySeries("Requests", 7, 40, 18, 0), xySeries("Cache hits", 7, 28, 12, 1.5)}
	case "daily":
		out = []charts.Series{xySeries("Requests", 30, 60, 20, 0), xySeries("Cache hits", 30, 40, 14, 1), xySeries("Errors", 30, 12, 6, 2.5)}
	case "monthly":
		out = []charts.Series{
			{Name: kit.Lit("Owned"), Points: monthlyPoints(182000, 187500, 191200, 189800, 196400, 203900)},
			{Name: kit.Lit("Owed"), Points: monthlyPoints(94000, 93100, 92300, 91400, 90600, 89700)},
		}
	case "single":
		out = []charts.Series{xySeries("Latency", 12, 120, 30, 0.5)}
	case "many":
		for i := range 8 {
			out = append(out, xySeries("Node "+strconv.Itoa(i+1), 8, 30+float64(i)*9, 10, float64(i)))
		}
	case "negative":
		out = []charts.Series{xySeries("Net change", 14, 0, 30, 0), xySeries("Forecast", 14, -6, 18, 2)}
	case "staggered":
		out = []charts.Series{
			{Name: kit.Lit("Baseline"), Points: []charts.Point{{X: 1, Y: 2}, {X: 3, Y: 2}}},
			{Name: kit.Lit("Additional"), Points: []charts.Point{{X: 2, Y: 6}, {X: 3, Y: 6}}},
		}
	case "balance":
		// The coming weeks of an account: the bills are marked, and so is the low point.
		out = []charts.Series{
			{Name: kit.Lit("Balance"), Points: monthlyPoints(92, 92, 71, 71, 58, 58, 34, 34, 88, 88), Marks: []charts.Mark{
				{Index: 6, Label: kit.Lit("Lowest 34"), Tone: charts.ToneWarning},
				{Index: 2, Label: kit.Lit("Rent"), HideLabel: true},
				{Index: 4, Label: kit.Lit("Power"), HideLabel: true},
			}},
			{Name: kit.Lit("Without the trip"), Points: monthlyPoints(92, 92, 80, 80, 74, 74, 63, 63, 97, 97)},
		}
	case "outage":
		out = []charts.Series{{Name: kit.Lit("Sensor"), Points: []charts.Point{{X: 1, Y: 4}, {X: 2, Y: 6}, {X: 3, Y: math.NaN()}, {X: 4, Y: 5}}}}
	}
	if asTime {
		step := 3.0 * 3600
		if name == "monthly" {
			step = 31 * 86400 // one point a month, at midnight UTC
		}
		for _, s := range out {
			for i := range s.Points {
				s.Points[i].X = timeBase + (s.Points[i].X-1)*step
			}
		}
	}
	return out
}

// monthlyPoints are readings one unit of x apart, from 1.
func monthlyPoints(values ...float64) []charts.Point {
	pts := make([]charts.Point, len(values))
	for i, v := range values {
		pts[i] = charts.Point{X: float64(i + 1), Y: v}
	}
	return pts
}

var seriesPresets = []string{"weekly", "monthly", "daily", "single", "many", "negative", "staggered", "outage", "balance", "empty"}

// scatterPreset returns clusters of points.
func scatterPreset(name string, asTime bool) []charts.Series {
	cluster := func(label string, n int, cx, cy, spread, phase float64) charts.Series {
		pts := make([]charts.Point, n)
		for i := range pts {
			a := float64(i)*2.4 + phase
			r := spread * math.Sqrt(float64(i+1)/float64(n))
			pts[i] = charts.Point{X: math.Round((cx+r*math.Cos(a))*10) / 10, Y: math.Round((cy+r*math.Sin(a))*10) / 10}
		}
		return charts.Series{Name: kit.Lit(label), Points: pts}
	}
	var out []charts.Series
	switch name {
	case "clusters":
		out = []charts.Series{cluster("Group A", 24, 30, 40, 14, 0), cluster("Group B", 24, 65, 60, 16, 1), cluster("Group C", 18, 50, 20, 10, 2)}
	case "single":
		out = []charts.Series{cluster("Samples", 40, 50, 50, 30, 0)}
	case "many":
		for i := range 8 {
			out = append(out, cluster("Run "+strconv.Itoa(i+1), 10, 20+float64(i)*8, 30+float64(i%3)*15, 9, float64(i)))
		}
	}
	if asTime {
		for _, s := range out {
			for i := range s.Points {
				s.Points[i].X = timeBase + s.Points[i].X*3600
			}
		}
	}
	return out
}

var scatterPresets = []string{"clusters", "single", "many", "empty"}

// categories are the labels and values of the categorical presets.
type categories struct {
	labels []string
	series []charts.Values
}

func categoryKeys(labels []string) []string {
	keys := make([]string, len(labels))
	for i, label := range labels {
		keys[i] = strings.ToLower(strings.ReplaceAll(label, " ", "-"))
	}
	return keys
}

func valuesOf(name string, v ...float64) charts.Values {
	return charts.Values{Name: kit.Lit(name), Values: v}
}

// categoryPreset returns the named preset of Bar and Radar.
func categoryPreset(name string) categories {
	switch name {
	case "quarterly":
		return categories{[]string{"Q1", "Q2", "Q3", "Q4"}, []charts.Values{valuesOf("North", 42, 55, 61, 70), valuesOf("South", 30, 38, 52, 49), valuesOf("West", 22, 31, 28, 44)}}
	case "single":
		return categories{[]string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"}, []charts.Values{valuesOf("Visits", 120, 148, 135, 160, 172, 96, 84)}}
	case "negative":
		return categories{[]string{"Jan", "Feb", "Mar", "Apr", "May", "Jun"}, []charts.Values{valuesOf("Profit", 12, -8, 15, 22, -5, 18), valuesOf("Loss", -4, -10, -2, -6, -12, -3)}}
	case "many":
		labels := []string{"Alpha", "Beta", "Gamma", "Delta", "Epsilon", "Zeta"}
		var s []charts.Values
		for i := range 8 {
			s = append(s, valuesOf("Series "+strconv.Itoa(i+1), 20+float64(i)*3, 35-float64(i), 28+float64(i%3)*6, 40-float64(i)*2, 25+float64(i), 33))
		}
		return categories{labels, s}
	case "long":
		return categories{[]string{"Kubernetes control plane", "Container registry", "Object storage gateway", "Message broker"}, []charts.Values{valuesOf("Cost", 320, 180, 260, 90)}}
	case "mixed":
		return categories{[]string{"Temperature (°C)", "Latency (ms)", "Cost ($)"}, []charts.Values{valuesOf("Current profile", 0, 250, 500)}}
	}
	return categories{}
}

var categoryPresets = []string{"quarterly", "single", "negative", "many", "long", "mixed", "empty"}

// shares are the presets of Pie, Funnel and Histogram.
func sharePreset(name string) ([]string, []float64) {
	switch name {
	case "traffic":
		return []string{"Search", "Direct", "Social", "Referral", "Email"}, []float64{420, 310, 160, 90, 45}
	case "budget":
		return []string{"Rent", "Food", "Travel", "Savings"}, []float64{1200, 640, 310, 500}
	case "two":
		return []string{"Passed", "Failed"}, []float64{94, 6}
	case "funnel":
		return []string{"Visited", "Signed up", "Activated", "Subscribed", "Renewed"}, []float64{12000, 4800, 2900, 1100, 640}
	}
	return nil, nil
}

var sharePresets = []string{"traffic", "budget", "two", "empty"}
var funnelPresets = []string{"funnel", "two", "empty"}

// samplePreset returns the measurements of Histogram.
func samplePreset(name string) []float64 {
	if name == "boundaries" {
		return []float64{0, 10, 30}
	}
	n := map[string]int{"normal": 200, "small": 24, "skewed": 300}[name]
	out := make([]float64, n)
	for i := range out {
		// A sum of three phases tends to a bell; squaring it skews the shape.
		f := float64(i)
		v := 50 + 8*math.Sin(f*1.7) + 7*math.Sin(f*0.61+1) + 6*math.Sin(f*2.9+2)
		if name == "skewed" {
			v = 8 + math.Pow(math.Abs(v-35), 1.45)/3
		}
		out[i] = math.Round(v*10) / 10
	}
	return out
}

var samplePresets = []string{"normal", "small", "skewed", "boundaries", "empty"}

// gridPreset returns the cells of Heatmap with their labels.
func gridPreset(name string) (xs, ys []string, cells [][]float64) {
	switch name {
	case "week":
		xs = []string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"}
		ys = []string{"Morning", "Noon", "Evening", "Night"}
	case "big":
		for i := range 12 {
			xs = append(xs, "W"+strconv.Itoa(i+1))
		}
		for i := range 8 {
			ys = append(ys, "Row "+strconv.Itoa(i+1))
		}
	default:
		return nil, nil, nil
	}
	cells = make([][]float64, len(ys))
	for y := range cells {
		cells[y] = make([]float64, len(xs))
		for x := range cells[y] {
			cells[y][x] = math.Round(50 + 40*math.Sin(float64(x)*0.9+float64(y)*1.3))
		}
	}
	return xs, ys, cells
}

var gridPresets = []string{"week", "big", "empty"}

// sparkPreset returns the values of Sparkline.
func sparkPreset(name string) []float64 {
	n := map[string]int{"short": 8, "long": 60}[name]
	out := make([]float64, n)
	for i := range out {
		out[i] = wave(i, 50, 14, 0)
	}
	return out
}

var sparkPresets = []string{"short", "long", "empty"}
