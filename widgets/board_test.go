package widgets

import (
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

func TestBoardFindCardPreservesIdentityAcrossRegrouping(t *testing.T) {
	key := func(s string) string { return s }
	lanes := []BoardLane[string]{{ID: "todo", Items: []string{"a"}}, {ID: "doing", Items: []string{"b"}}}
	if got, want := boardFindCard(lanes, key, "b"), (boardLocation{1, 0}); got != want {
		t.Errorf("before regroup: got %+v, want %+v", got, want)
	}
	grouped := []BoardLane[string]{{ID: "priority-high", Items: []string{"b", "a"}}}
	if got, want := boardFindCard(grouped, key, "b"), (boardLocation{0, 0}); got != want {
		t.Errorf("after regroup: got %+v, want %+v", got, want)
	}
	if got, want := boardFindCard(grouped, key, "missing"), (boardLocation{-1, -1}); got != want {
		t.Errorf("missing active key: got %+v, want %+v", got, want)
	}
}
