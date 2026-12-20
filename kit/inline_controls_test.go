//go:build !js || !wasm

package kit

import (
	"context"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/testkit"
)

func TestChipSlotsToneAndLongLabel(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Chip(ctx, ChipOpts{Common: Common{ID: "state"}, Label: Lit("Calibration complete"), Tone: ChipSuccess, Removable: true, OnRemove: func() {}, RemoveLabel: Lit("Remove calibration result"), MaxText: 8, Leading: func(context.Context) h.Node { return h.Span(h.TestID("avatar"), h.T("A")) }})
	})
	if !dom.ByTestID("avatar").Exists() || !strings.Contains(dom.HTML(), `data-tone="success"`) || !strings.Contains(dom.HTML(), "Calibration complete") {
		t.Fatalf("chip slots, tone, or full label missing: %s", dom.HTML())
	}
	if !dom.ByRole("button", "Remove calibration result").Exists() {
		t.Fatalf("remove override missing: %s", dom.HTML())
	}
}

func TestLinkTypedDownloadAndTarget(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Link(ctx, LinkOpts{Common: Common{ID: "download"}, Label: Lit("Export"), Href: "/report.csv", Download: "report.csv"})
	})
	link := dom.QueryAll("#download")[0]
	if got, _ := link.Attr("download"); got != "report.csv" {
		t.Errorf("download %q, want report.csv", got)
	}
	if _, ok := link.Attr("target"); ok {
		t.Error("default target should be omitted")
	}
}

func TestKbdSequenceAndAccessibility(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Kbd(ctx, KbdOpts{Common: Common{ID: "shortcut", Description: Lit("Opens search")}, Steps: []KbdStep{{Keys: []string{"Ctrl", "+"}, Label: Lit("Control plus")}, {Keys: []string{"K"}, Label: Lit("K")}}})
	})
	if got := len(dom.QueryAll("#shortcut kbd")); got != 3 {
		t.Fatalf("got %d keycaps, want 3: %s", got, dom.HTML())
	}
	if !strings.Contains(dom.HTML(), "Control plus") || !strings.Contains(dom.HTML(), "Opens search") {
		t.Fatalf("spoken labels or description missing: %s", dom.HTML())
	}
}
