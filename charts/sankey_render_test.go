//go:build !js || !wasm

package charts

import (
	"context"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func mountSankey(t *testing.T, o SankeyOpts) *testkit.TestDOM {
	t.Helper()
	o.Common, o.Title = kit.Common{ID: "flow"}, kit.Lit("Flow")
	return testkit.Mount(t, func(ctx context.Context) h.Node { return Sankey(ctx, o) })
}

func TestSankeyFormatValue(t *testing.T) {
	yen := func(v float64) string { return "¥" + strconv.FormatFloat(v, 'f', 0, 64) }
	for _, tt := range []struct {
		name   string
		format func(float64) string
		want   string
	}{
		{"unset writes a locale number", nil, "14,400.5"},
		{"set writes the unit", yen, "¥14400"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dom := mountSankey(t, SankeyOpts{
				Nodes:       rx.Const([]SankeyNode{{ID: "pay", Label: kit.Lit("Pay")}, {ID: "rent", Label: kit.Lit("Rent")}}),
				Links:       rx.Const([]SankeyLink{{"pay", "rent", 14400.5}}),
				FormatValue: tt.format,
			})
			if got := one(t, dom, "#flow-table tbody tr").Text(); !strings.HasSuffix(got, tt.want) {
				t.Errorf("table row got %q, want it to end in %q", got, tt.want)
			}
			plot := one(t, dom, "#flow-plot")
			plot.KeyDown("Home")
			dom.Flush()
			html := dom.HTML()
			for _, want := range []string{"Rent " + tt.want, "Pay to Rent: " + tt.want} { // tooltip, announcement
				if !strings.Contains(html, want) {
					t.Errorf("output lacks %q", want)
				}
			}
		})
	}
}

func TestSankeyNodeSlot(t *testing.T) {
	links := []SankeyLink{{"in", "spent", 3}, {"in", "kept", 1}}
	for _, tt := range []struct {
		name  string
		slots [3]int
		want  []string // two links, both the colour of "in", then the three nodes
	}{
		{"zero is automatic", [3]int{}, []string{"1", "1", "1", "2", "3"}},
		{"a pin colours its node and the rest stay automatic", [3]int{0, 0, 7}, []string{"1", "1", "1", "2", "7"}},
		{"a pinned source colours its links", [3]int{5, 0, 0}, []string{"5", "5", "5", "1", "2"}},
		{"automatic nodes avoid a pinned slot", [3]int{0, 0, 1}, []string{"2", "2", "2", "3", "1"}},
		{"pins may share a slot", [3]int{0, 4, 4}, []string{"1", "1", "1", "4", "4"}},
		{"pins outside 1 to 8 are ignored", [3]int{0, 9, -1}, []string{"1", "1", "1", "2", "3"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dom := mountSankey(t, SankeyOpts{Links: rx.Const(links), Nodes: rx.Const([]SankeyNode{
				{ID: "in", Slot: tt.slots[0]}, {ID: "spent", Slot: tt.slots[1]}, {ID: "kept", Slot: tt.slots[2]}})})
			var got []string
			for _, g := range dom.QueryAll("#flow-plot g[data-s]") {
				s, _ := g.Attr("data-s")
				got = append(got, s)
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("got slots %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSankeySlotProblems(t *testing.T) {
	got := (SankeyOpts{Nodes: rx.Const([]SankeyNode{{Slot: 0}, {Slot: 9}, {Slot: 8}, {Slot: -1}})}).problems()
	want := []string{
		"Nodes[1].Slot 9 is outside 1 to 8, so its colour is automatic",
		"Nodes[3].Slot -1 is outside 1 to 8, so its colour is automatic",
	}
	if !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
	if got := (SankeyOpts{}).problems(); len(got) != 0 {
		t.Errorf("got %q without nodes, want none", got)
	}
}
