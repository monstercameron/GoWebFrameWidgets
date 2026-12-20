package widgets

import (
	"slices"
	"testing"
)

func TestBoardMoveTarget(t *testing.T) {
	lanes := []int{2, 0, 4}
	for _, tt := range []struct{ lane, index, laneStep, itemStep, wantLane, wantIndex int }{
		{0, 1, 1, 0, 1, 0}, {1, 0, 1, 0, 2, 0}, {2, 2, 1, 0, 2, 2}, {0, 0, 0, -1, 0, 0}, {0, 1, 0, 1, 0, 2},
	} {
		lane, index := boardMoveTarget(lanes, tt.lane, tt.index, tt.laneStep, tt.itemStep)
		if lane != tt.wantLane || index != tt.wantIndex {
			t.Errorf("boardMoveTarget(%v): got (%d, %d), want (%d, %d)", tt, lane, index, tt.wantLane, tt.wantIndex)
		}
	}
}

func TestBoardLaneLengthsRetainsEmptyDropTargets(t *testing.T) {
	lanes := []BoardLane[string]{{ID: "a", Items: []string{"one"}}, {ID: "b"}}
	if got, want := boardLaneLengths(lanes), []int{1, 0}; len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Errorf("lane lengths: got %v, want %v", got, want)
	}
}

func TestBoardLaneStepFollowsReadingDirection(t *testing.T) {
	for _, tt := range []struct {
		key  string
		rtl  bool
		want int
	}{{"ArrowRight", false, 1}, {"ArrowLeft", false, -1}, {"ArrowRight", true, -1}, {"ArrowLeft", true, 1}} {
		if got := boardLaneStep(tt.key, tt.rtl); got != tt.want {
			t.Errorf("boardLaneStep(%q, %v): got %d, want %d", tt.key, tt.rtl, got, tt.want)
		}
	}
}

func TestApplyBoardMove(t *testing.T) {
	key := func(s string) string { return s }
	lanes := []BoardLane[string]{{ID: "a", Items: []string{"one", "two", "three"}}, {ID: "b", Items: []string{"four"}}, {ID: "c"}}
	for _, tt := range []struct {
		name    string
		move    BoardMove
		a, b, c []string
	}{
		{"forward", BoardMove{"one", "a", 0, "a", 2}, []string{"two", "three", "one"}, []string{"four"}, nil},
		{"backward", BoardMove{"three", "a", 2, "a", 0}, []string{"three", "one", "two"}, []string{"four"}, nil},
		{"append", BoardMove{"two", "a", 1, "b", 1}, []string{"one", "three"}, []string{"four", "two"}, nil},
		{"empty lane", BoardMove{"four", "b", 0, "c", 0}, []string{"one", "two", "three"}, nil, []string{"four"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := ApplyBoardMove(lanes, key, tt.move)
			if !ok || !slices.Equal(got[0].Items, tt.a) || !slices.Equal(got[1].Items, tt.b) || !slices.Equal(got[2].Items, tt.c) {
				t.Fatalf("move %+v produced %+v, accepted %v", tt.move, got, ok)
			}
			if !slices.Equal(lanes[0].Items, []string{"one", "two", "three"}) || !slices.Equal(lanes[1].Items, []string{"four"}) || len(lanes[2].Items) != 0 {
				t.Fatalf("move mutated undo snapshot: %+v", lanes)
			}
		})
	}
	for _, move := range []BoardMove{
		{"one", "a", 0, "a", 0}, {"two", "a", 0, "b", 0}, {"one", "a", -1, "b", 0}, {"one", "a", 3, "b", 0},
		{"one", "a", 0, "a", 3}, {"one", "a", 0, "b", 2}, {"one", "a", 0, "b", -1}, {"one", "a", 0, "missing", 0},
	} {
		if got, ok := ApplyBoardMove(lanes, key, move); ok || &got[0] != &lanes[0] {
			t.Errorf("invalid move %+v should return original lanes", move)
		}
	}
}
