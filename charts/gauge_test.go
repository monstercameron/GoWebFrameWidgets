//go:build !js || !wasm

package charts

import (
	"context"
	"regexp"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// siteDialFace is the face of the dial on the GoWebFrameWerks home page, copied
// from its source (site/page_home.go, dialFace) so the dial here stays the same.
const siteDialFace = `circle cx=200 cy=200 r=194 fill=var(--fw-dial-face) stroke=var(--fw-fg) stroke-width=4
circle cx=200 cy=200 r=182 fill=none stroke=var(--fw-steel) stroke-width=1
circle cx=200 cy=200 r=164 fill=none stroke=var(--fw-border-strong) stroke-width=14 stroke-dasharray=1.1,9.2044 transform=rotate(-90.192,200,200)
circle cx=200 cy=200 r=161 fill=none stroke=var(--fw-fg) stroke-width=20 stroke-dasharray=1.6,48.9796 transform=rotate(-90.285,200,200)
circle cx=200 cy=200 r=158 fill=none stroke=var(--fw-fg) stroke-width=26 stroke-dasharray=3,96.274 transform=rotate(-90.544,200,200)
circle cx=200 cy=132 r=30 fill=var(--fw-bg) stroke=var(--fw-border-strong) stroke-width=1
circle cx=200 cy=132 r=25 fill=none stroke=var(--fw-fg) stroke-width=6 stroke-dasharray=1,14.708 transform=rotate(-91.146,200,132)
rect x=146 y=256 width=108 height=44 rx=3 fill=var(--fw-bg) stroke=var(--fw-border-strong) stroke-width=1`

var attrPattern = regexp.MustCompile(`([a-z-]+)="([^"]*)"`)

// attrs lists an element's attributes except class, as name=value.
func attrs(tag string) map[string]string {
	out := map[string]string{}
	for _, m := range attrPattern.FindAllStringSubmatch(tag, -1) {
		if m[1] != "class" {
			out[m[1]] = m[2]
		}
	}
	return out
}

func TestGaugeDialMatchesTheSite(t *testing.T) {
	html := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Gauge(ctx, GaugeOpts{Title: kit.Lit("Dial"), Value: rx.Const(42.0), Still: true, Engraving: kit.Lit("GoWebFrameWerks")})
	}).HTML()
	svg := html[strings.Index(html, `viewBox="0 0 400 400"`):]
	tags := regexp.MustCompile(`<(circle|rect)\b[^>]*>`).FindAllString(svg, -1)
	var drawn []map[string]string
	for _, tag := range tags {
		drawn = append(drawn, attrs(tag))
	}
	for i, line := range strings.Split(siteDialFace, "\n") {
		want := map[string]string{}
		for _, f := range strings.Fields(line)[1:] {
			k, v, _ := strings.Cut(f, "=")
			want[k] = v
		}
		if i >= len(drawn) {
			t.Fatalf("the dial draws %d shapes, want at least %d", len(drawn), i+1)
		}
		for k, v := range want {
			if drawn[i][k] != v {
				t.Errorf("shape %d: %s = %q, want %q", i, k, drawn[i][k], v)
			}
		}
	}
	for _, want := range []string{
		`>×100<`, `>GoWebFrameWerks<`, `>042<`,
		`x1="200" x2="200" y1="137" y2="110"`, `x1="200" x2="200" y1="236" y2="42"`,
		`transform="rotate(15.12 200 132)"`, `transform="rotate(151.20 200 200)"`,
		`cx="200" cy="228" r="7"`, `cx="200" cy="200" r="11"`, `cx="200" cy="200" r="3"`,
		`role="img"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("the dial lacks %s", want)
		}
	}
	// The numerals run 0 to 90 round the face at radius 126.
	for _, want := range []string{`>0<`, `>10<`, `>50<`, `>90<`, `x="200.00" y="74.00"`, `x="200.00" y="326.00"`} {
		if !strings.Contains(html, want) {
			t.Errorf("the dial face lacks %s", want)
		}
	}
}

func TestGaugeReadoutPadsAndNames(t *testing.T) {
	for _, tc := range []struct {
		name   string
		o      GaugeOpts
		want   string
		wantIn string
	}{
		{"pads to three digits", GaugeOpts{Value: rx.Const(7.0), Still: true}, ">007<", "reading 007"},
		{"digits", GaugeOpts{Value: rx.Const(7.0), Digits: 5, Still: true}, ">00007<", "reading 00007"},
		{"invalid digits", GaugeOpts{Value: rx.Const(7.0), Digits: 10, Still: true}, ">007<", "reading 007"},
		{"negative reads zero", GaugeOpts{Value: rx.Const(-3.0), Still: true}, ">000<", "reading 000"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tc.o.Title = kit.Lit("Dial")
			html := testkit.Mount(t, func(ctx context.Context) h.Node { return Gauge(ctx, tc.o) }).HTML()
			for _, want := range []string{tc.want, tc.wantIn} {
				if !strings.Contains(html, want) {
					t.Errorf("output lacks %q", want)
				}
			}
		})
	}
}

func TestGaugeArcIsAMeter(t *testing.T) {
	html := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Gauge(ctx, GaugeOpts{Title: kit.Lit("Load"), Style: GaugeArc, Value: rx.Const(72.0), Still: true, Unit: kit.Lit("%"),
			Bands: []Band{{From: 0, To: 60, Tone: ToneGood, Label: kit.Lit("Normal")}, {From: 60, To: 100, Tone: ToneDanger, Label: kit.Lit("High")}}})
	}).HTML()
	for _, want := range []string{`role="meter"`, `aria-valuemin="0"`, `aria-valuemax="100"`, `aria-valuenow="72"`, "High", `data-tone="danger"`} {
		if !strings.Contains(html, want) {
			t.Errorf("the arc gauge lacks %s", want)
		}
	}
}

func TestGaugeTracksDisabledAndMeterBounds(t *testing.T) {
	disabled, value := rx.New(true), rx.New(125.0)
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Gauge(ctx, GaugeOpts{Common: kit.Common{ID: "load", Disabled: disabled.Get}, Style: GaugeArc, Still: true, Value: value.Get, DataToggle: true})
	})
	meter := one(t, dom, "[role=meter]")
	checkAttr(t, meter, "aria-label", "Untitled chart")
	checkAttr(t, meter, "aria-valuenow", "100")
	one(t, dom, "#load-show").Click()
	checkAttr(t, one(t, dom, "#load-table"), "data-open", "false")
	disabled.Set(false)
	value.Set(-2)
	dom.Flush()
	checkAttr(t, meter, "aria-valuenow", "0")
	one(t, dom, "#load-show").Click()
	checkAttr(t, one(t, dom, "#load-table"), "data-open", "true")
}
