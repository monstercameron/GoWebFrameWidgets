//go:build !js || !wasm

package widgets

import (
	"context"
	"strconv"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func TestStatFormatsFractionalDeltaAndKeepsToneReactive(t *testing.T) {
	delta := rx.New(0.125)
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Stat(ctx, StatOpts{Label: kit.Lit("Yield"), Value: kit.Lit("12.4"), Delta: delta.Get, UpIsBad: true,
			FormatDelta: func(_ context.Context, value float64) kit.Text {
				return kit.Lit(strings.ReplaceAll(strconv.FormatFloat(value*100, 'f', 1, 64), ".", ",") + "%")
			}, Note: kit.Lit("since yesterday"), ValueSize: StatValueCompact})
	})
	if got := dom.Text(); !strings.Contains(got, "12,5%") || strings.Contains(got, "↑") {
		t.Fatalf("got %q, want a formatted delta without the built-in arrow", got)
	}
	if !strings.Contains(dom.HTML(), "data-good=\"false\"") {
		t.Fatalf("got %s, want positive delta to be bad when UpIsBad is set", dom.HTML())
	}
	delta.Set(0)
	if got := dom.Text(); !strings.Contains(got, "0,0%") {
		t.Fatalf("got %q, want formatted zero", got)
	}
	if strings.Contains(dom.HTML(), "data-good=\"true\"") || strings.Contains(dom.HTML(), "data-good=\"false\"") {
		t.Fatalf("got %s, want zero to have neutral tone", dom.HTML())
	}
	delta.Set(-0.125)
	if !strings.Contains(dom.HTML(), "data-good=\"true\"") {
		t.Fatalf("got %s, want negative delta to be good when UpIsBad is set", dom.HTML())
	}
}

func TestStatNoteRendersWithoutDelta(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Stat(ctx, StatOpts{Label: kit.Lit("Cycle"), Value: kit.Lit("4"), Note: kit.Lit("since reset")})
	})
	if got := dom.Text(); !strings.Contains(got, "since reset") || strings.Contains(got, "↑") || strings.Contains(got, "= 0") {
		t.Fatalf("got %q, want note without an empty change indicator", got)
	}
}

func TestDescriptionsContentSpanAndValueFallback(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		row := GapXS
		col := GapXL
		return Descriptions(ctx, DescriptionsOpts{Columns: 3, RowGap: &row, ColumnGap: &col, Items: []Description{
			{Term: kit.Lit("State"), Value: kit.Lit("ignored"), Content: func(context.Context) h.Node { return h.Span(h.TestID("status"), h.T("Calibrated")) }},
			{Term: kit.Lit("Notes"), Value: kit.Lit("Full row"), Span: -1},
		}})
	})
	html := dom.HTML()
	if strings.Count(html, "<dt") != 2 || strings.Count(html, "<dd") != 2 || strings.Contains(dom.Text(), "ignored") {
		t.Fatalf("got %s, want one term/value pair per entry and rich content instead of fallback", html)
	}
	if !strings.Contains(html, "data-span=\"3\"") || !strings.Contains(html, "data-row-gap=\"xs\"") || !strings.Contains(html, "data-column-gap=\"xl\"") {
		t.Fatalf("got %s, want full-row span and token gap presets", html)
	}
}

func TestTimelineSemanticTimeMarkersAndLastStem(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Timeline(ctx, TimelineOpts{Newest: true, MarkerSize: TimelineMarkerLarge, Items: []Moment{
			{Time: kit.Lit("08:00"), DateTime: "2026-12-18T08:00:00Z", Title: kit.Lit("First"), Marker: MomentMarkerDot},
			{Time: kit.Lit("09:00"), DateTime: "not a time", Title: kit.Lit("Second"), Marker: MomentMarkerWarning},
			{DateTime: "2026-12-18T10:00:00Z", Title: kit.Lit("No time"), Marker: MomentMarkerCheck},
		}})
	})
	html := dom.HTML()
	if strings.Index(dom.Text(), "No time") > strings.Index(dom.Text(), "First") {
		t.Fatalf("got %q, want newest item first", dom.Text())
	}
	if !strings.Contains(html, "datetime=\"2026-12-18T08:00:00Z\">08:00</time>") || strings.Contains(html, "datetime=\"not a time\"") || strings.Contains(html, "datetime=\"2026-12-18T10:00:00Z\"") {
		t.Fatalf("got %s, want only valid timestamps attached to visible time text", html)
	}
	if !strings.Contains(html, "data-marker-size=\"large\"") || !strings.Contains(html, "aria-hidden=\"true\"") || strings.Count(html, "data-last=\"true\"") != 1 {
		t.Fatalf("got %s, want hidden decorative markers and exactly one terminal stem", html)
	}
}
