//go:build !js || !wasm

package charts

import (
	"context"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// slotBuild is one data change: the keys of its series, their pins and the
// slots they must get.
type slotBuild struct {
	keys []string
	pins []int
	want []int
}

func TestSlotAssignment(t *testing.T) {
	tests := []struct {
		name   string
		builds []slotBuild
	}{
		{"unkeyed series are positional", []slotBuild{{keys: []string{"", "", ""}, want: []int{0, 1, 2}}}},
		{"keyed series take slots in order", []slotBuild{{keys: []string{"0", "1", "2"}, want: []int{0, 1, 2}}}},
		{"keys do not depend on their text", []slotBuild{{keys: []string{"revenue", "cost"}, want: []int{0, 1}}}},
		{"unkeyed series keep their position beside a keyed one", []slotBuild{{keys: []string{"", "a", "b"}, want: []int{0, 1, 2}}}},
		{"a keyed series takes the free slot beside an unkeyed one", []slotBuild{{keys: []string{"a", "", "b"}, want: []int{0, 1, 2}}}},
		{"a pin wins and the rest take free slots", []slotBuild{{keys: []string{"a", "b"}, pins: []int{3, 0}, want: []int{2, 0}}}},
		{"a pin outside 1 to 8 is ignored", []slotBuild{{keys: []string{"a", "b"}, pins: []int{9, -1}, want: []int{0, 1}}}},
		{"a reordered key keeps its slot", []slotBuild{
			{keys: []string{"a", "b", "c"}, want: []int{0, 1, 2}},
			{keys: []string{"c", "a", "b"}, want: []int{2, 0, 1}},
		}},
		{"a returning key gets its old slot", []slotBuild{
			{keys: []string{"a", "b", "c"}, want: []int{0, 1, 2}},
			{keys: []string{"a", "c"}, want: []int{0, 2}},
			{keys: []string{"b"}, want: []int{1}},
		}},
		{"a departed slot is kept while a free one remains", []slotBuild{
			{keys: []string{"a", "b"}, want: []int{0, 1}},
			{keys: []string{"c"}, want: []int{2}},
		}},
		{"a departed slot is reused only when every slot is needed", []slotBuild{
			{keys: []string{"a", "b", "c", "d", "e", "f", "g", "h"}, want: []int{0, 1, 2, 3, 4, 5, 6, 7}},
			{keys: []string{"x"}, want: []int{0}},
			{keys: []string{"a"}, want: []int{0}},
		}},
		{"an unkeyed series takes a departed key's slot, and that key forgets it", []slotBuild{
			{keys: []string{"a", "b"}, want: []int{0, 1}},
			{keys: []string{"", "b"}, want: []int{0, 1}},
			{keys: []string{"b", "a"}, want: []int{1, 0}},
		}},
		{"past eight series, slots are shared by position", []slotBuild{
			{keys: []string{"", "", "", "", "", "", "", "", ""}, want: []int{0, 1, 2, 3, 4, 5, 6, 7, 0}},
		}},
		{"a repeated key counts as unkeyed after its first use", []slotBuild{
			{keys: []string{"a", "a"}, want: []int{0, 1}},
		}},
		{"an assignment repeated with the same keys does not move", []slotBuild{
			{keys: []string{"", "a", "b", ""}, want: []int{0, 1, 2, 3}},
			{keys: []string{"", "a", "b", ""}, want: []int{0, 1, 2, 3}},
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var s slotter
			for n, b := range tt.builds {
				got := s.assign(b.keys, b.pins)
				if !reflect.DeepEqual(got, b.want) {
					t.Fatalf("build %d: got slots %v for keys %q, want %v", n, got, b.keys, b.want)
				}
			}
		})
	}
}

// TestChartViewsAgreeOnSlots checks that a bar's marks, hatches and legend
// swatch draw series 2 in the same palette slot, and that a pin is honoured
// beside keyed series.
func TestChartViewsAgreeOnSlots(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Bar(ctx, BarOpts{Common: kit.Common{ID: "slot-views"}, Title: kit.Lit("Slots"),
			Labels: rx.Const(kit.Lits("Q1", "Q2")),
			Series: rx.Const([]Values{
				{Key: "revenue", Name: kit.Lit("Revenue"), Values: []float64{10, 20}},
				{Key: "cost", Name: kit.Lit("Cost"), Slot: 6, Values: []float64{4, 8}},
			})})
	})
	groups := dom.QueryAll("#slot-views-plot g[data-s]")
	if len(groups) != 2 {
		t.Fatalf("got %d series groups, want 2", len(groups))
	}
	for i, want := range []string{"1", "6"} {
		if got, _ := groups[i].Attr("data-s"); got != want {
			t.Errorf("series %d marks use palette %q, want %q", i, got, want)
		}
	}
	legend := dom.QueryAll("#slot-views-legend-1 svg")
	if len(legend) == 0 {
		t.Fatal("legend swatch for the pinned series is missing")
	}
	if got, _ := legend[0].Attr("data-s"); got != "6" {
		t.Errorf("legend swatch palette is %q, want 6", got)
	}
	html := dom.HTML()
	if !strings.Contains(html, "url(#slot-views-hatch-6)") {
		t.Errorf("the pinned series' bars are not hatched with its slot 6 pattern")
	}
}

// TestSlotPinProblems checks that a pin outside 1 to 8 is reported in
// development, and that a pin inside the range is not.
func TestSlotPinProblems(t *testing.T) {
	got := (BarOpts{Series: rx.Const([]Values{{Slot: 0}, {Slot: 9}, {Slot: -1}, {Slot: 8}})}).problems()
	want := []string{
		"Series[1].Slot 9 is outside 1 to 8, so the series takes its automatic colour",
		"Series[2].Slot -1 is outside 1 to 8, so the series takes its automatic colour",
	}
	for _, w := range want {
		if !slices.Contains(got, w) {
			t.Errorf("problems %q lack %q", got, w)
		}
	}
	if n := len(slotProblems([]Series{{Slot: 8}, {Slot: 1}}, "Series", func(s Series) int { return s.Slot })); n != 0 {
		t.Errorf("got %d problems for pins inside 1 to 8, want none", n)
	}
}
