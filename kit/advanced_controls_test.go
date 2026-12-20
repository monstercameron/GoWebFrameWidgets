//go:build !js || !wasm

package kit

import (
	"context"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"
)

func TestSignaturePadSSRAndExportEscaping(t *testing.T) {
	strokes := rx.NewEqual([]SignatureStroke{{{X: 12, Y: 30}, {X: 60, Y: 90}}}, nil)
	name := rx.New("Morgan <Lee>")
	changes := 0
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return SignaturePad(ctx, SignaturePadOpts{Label: Lit("Approval signature"), Name: name, Value: strokes, OnChange: func([]SignatureStroke) { changes++ }})
	})
	if _, ok := dom.ByRole("img", "Approval signature").Attr("viewBox"); !ok {
		t.Error("got no SVG viewBox, want a rendered signature surface")
	}
	if got := dom.ByLabel("Typed name").Value(); got != "Morgan <Lee>" {
		t.Errorf("got typed name %q, want Morgan <Lee>", got)
	}
	got := signatureSVG(strokes.Peek(), name.Peek())
	if !strings.Contains(got, "Morgan &lt;Lee&gt;") || !strings.Contains(got, "M12.00 30.00L60.00 90.00") {
		t.Errorf("got SVG %q, want escaped name and stroke path", got)
	}
	dom.ByRole("button", "Clear signature").Click()
	if len(strokes.Peek()) != 0 || name.Peek() != "" || changes != 1 {
		t.Errorf("got clear state (%d strokes, name %q, %d callbacks), want empty values and one callback", len(strokes.Peek()), name.Peek(), changes)
	}
}

func TestSignaturePadClonesStrokes(t *testing.T) {
	in := []SignatureStroke{{{X: 1, Y: 2}}}
	out := cloneSignatureStrokes(in)
	out[0][0].X = 9
	if got := in[0][0].X; got != 1 {
		t.Errorf("got source point x %v, want 1", got)
	}
}

func TestSignaturePadResizeScaleAndCancellation(t *testing.T) {
	for _, rect := range []h.Rect{{Left: 10, Top: 20, Width: 500, Height: 333.5}, {Left: 10, Top: 20, Width: 250, Height: 166.75}} {
		got := signaturePointAt(rect.Left+rect.Width/2, rect.Top+rect.Height/2, rect, 0.7)
		if got.X != 500 || got.Y != 333.5 || got.Pressure < 0.69 || got.Pressure > 0.71 {
			t.Errorf("got scaled point %+v, want center (500, 333.5) at pressure 0.7", got)
		}
	}
	input := []SignatureStroke{{{X: 1, Y: 1}}, {{X: 2, Y: 2}}}
	if got := len(signatureCancel(input)); got != 1 {
		t.Errorf("got %d strokes after cancellation, want 1", got)
	}
	if got := len(input); got != 2 {
		t.Errorf("got %d source strokes after cancellation, want 2", got)
	}
}

func TestTimeZoneSelectReferenceInstantAndSearchOptions(t *testing.T) {
	const winter, summer int64 = 1793512800, 1782864000
	zone := TimeZone{ID: "America/New_York", Name: Lit("New York"), OffsetAt: func(unix int64) int {
		if unix == summer {
			return -4 * 3600
		}
		return -5 * 3600
	}}
	for _, tc := range []struct {
		instant int64
		want    string
	}{{winter, "UTC−05:00"}, {summer, "UTC−04:00"}} {
		t.Run(tc.want, func(t *testing.T) {
			dom := testkit.Mount(t, func(ctx context.Context) h.Node {
				return TimeZoneSelect(ctx, TimeZoneSelectOpts{Label: Lit("Meeting time zone"), Zones: []TimeZone{zone}, ReferenceInstant: tc.instant})
			})
			if !dom.ByRole("combobox", "Meeting time zone").Exists() {
				t.Fatal("missing combobox")
			}
			label := timeZoneOptionLabel(context.Background(), zone, tc.instant).Getter(context.Background())(rx.Untracked())
			if !strings.Contains(label, tc.want) {
				t.Errorf("got option label %q, want offset %q", label, tc.want)
			}
			if got := formatUTCOffset(-19800); got != "UTC−05:30" {
				t.Errorf("got offset %q, want UTC−05:30", got)
			}
		})
	}
	value := rx.New("")
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return TimeZoneSelect(ctx, TimeZoneSelectOpts{Label: Lit("Meeting time zone"), Value: value, Zones: []TimeZone{
			{ID: "Asia/Tokyo", Name: Lit("Tokyo"), OffsetAt: func(int64) int { return 9 * 3600 }},
			{ID: "Europe/London", Name: Lit("London"), OffsetAt: func(int64) int { return 0 }},
		}, ReferenceInstant: winter})
	})
	field := dom.ByRole("combobox", "Meeting time zone")
	field.Input("Tokyo")
	field.KeyDown("ArrowDown")
	field.KeyDown("Enter")
	if got := value.Peek(); got != "Asia/Tokyo" {
		t.Errorf("got selected zone %q, want Asia/Tokyo", got)
	}
}

func TestAdvancedControlCataloguesHaveAllLocales(t *testing.T) {
	for _, locale := range []string{"en", "es", "ar"} {
		for _, catalog := range []map[string]string{SignatureCatalog(locale), TimeZoneCatalog(locale)} {
			for key, value := range catalog {
				if value == "" || strings.Contains(value, "Ø") || strings.Contains(value, "Ã") {
					t.Errorf("locale %s has invalid value for %s: %q", locale, key, value)
				}
			}
		}
	}
}
