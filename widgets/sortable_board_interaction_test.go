//go:build !js || !wasm

package widgets

import (
	"context"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func TestSortableListKeyboardMoveAndCancel(t *testing.T) {
	var moves [][2]int
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return SortableList(ctx, SortableListOpts[string]{
			Common: kit.Common{ID: "tasks"}, Label: kit.Lit("Tasks"), Items: []string{"a", "b"},
			Key: func(s string) string { return s }, Card: func(_ context.Context, s string) h.Node { return h.T(s) },
			OnMove: func(from, to int) { moves = append(moves, [2]int{from, to}) },
		})
	})
	handle := dom.ByRole("button", "Move item: a")
	handle.KeyDown(" ")
	handle.KeyDown("ArrowDown")
	handle.KeyDown("Escape")
	if len(moves) != 0 {
		t.Errorf("cancelled move callback count = %d, want 0", len(moves))
	}
	if got := dom.FocusedID(); got != "tasks-item-0-move" {
		t.Errorf("focus after cancellation = %q, want the starting handle", got)
	}
	handle.KeyDown(" ")
	handle.KeyDown("ArrowDown")
	handle.KeyDown("Enter")
	if len(moves) != 1 || moves[0] != [2]int{0, 1} {
		t.Errorf("committed moves = %v, want [[0 1]]", moves)
	}
	if got := dom.FocusedID(); got != "tasks-item-1-move" {
		t.Errorf("focus after commit = %q, want destination handle", got)
	}
}

func TestSortableListKeyboardMoveAtBoundaryRetainsFocusAndCanCancel(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return SortableList(ctx, SortableListOpts[string]{
			Common: kit.Common{ID: "boundary"}, Label: kit.Lit("Tasks"), Items: []string{"a", "b"},
			Key: func(s string) string { return s }, Card: func(_ context.Context, s string) h.Node { return h.T(s) }, OnMove: func(int, int) {},
		})
	})
	handle := dom.ByRole("button", "Move item: b")
	handle.KeyDown(" ")
	handle.KeyDown("ArrowDown")
	handle.KeyDown("Enter")
	if got := dom.FocusedID(); got != "boundary-item-1-move" {
		t.Fatalf("focus after boundary commit = %q, want original handle", got)
	}
	handle.KeyDown(" ")
	handle.KeyDown("ArrowUp")
	handle.KeyDown("Escape")
	if got := dom.FocusedID(); got != "boundary-item-1-move" {
		t.Fatalf("focus after cancel = %q, want origin handle", got)
	}
}

func TestBoardKeyboardMoveLastCardIntoEmptyLane(t *testing.T) {
	var moves []BoardMove
	active := rx.New("")
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Board(ctx, BoardOpts[string]{
			Common: kit.Common{ID: "board"}, Label: kit.Lit("Tasks"), Active: active,
			Lanes: []BoardLane[string]{{ID: "todo", Label: kit.Lit("To do"), Items: []string{"only"}}, {ID: "done", Label: kit.Lit("Done")}},
			Key:   func(s string) string { return s }, Card: func(_ context.Context, s string) h.Node { return h.T(s) },
			OnMove: func(move BoardMove) { moves = append(moves, move) },
		})
	})
	handle := dom.ByRole("button", "Move card: only")
	handle.KeyDown(" ")
	handle.KeyDown("ArrowRight")
	handle.KeyDown("Enter")
	if len(moves) != 1 || moves[0].CardID != "only" || moves[0].FromLane != "todo" || moves[0].ToLane != "done" || moves[0].ToIndex != 0 {
		t.Errorf("move callback = %v, want last card moved into empty lane", moves)
	}
	if got := active.Peek(); got != "" {
		t.Errorf("active key after commit = %q, want empty", got)
	}
}

func TestBoardKeyboardCancellationDoesNotCommit(t *testing.T) {
	moved := false
	active := rx.New("")
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Board(ctx, BoardOpts[string]{
			Common: kit.Common{ID: "board-cancel"}, Label: kit.Lit("Tasks"), Active: active,
			Lanes: []BoardLane[string]{{ID: "todo", Label: kit.Lit("To do"), Items: []string{"a"}}, {ID: "done", Label: kit.Lit("Done")}},
			Key:   func(s string) string { return s }, Card: func(_ context.Context, s string) h.Node { return h.T(s) },
			OnMove: func(BoardMove) { moved = true },
		})
	})
	dom.ByRole("button", "Move card: a").KeyDown(" ")
	dom.ByRole("button", "Move card: a").KeyDown("ArrowRight")
	dom.ByRole("button", "Move card: a").KeyDown("Escape")
	if moved {
		t.Error("cancelled board move invoked OnMove")
	}
	if got := active.Peek(); got != "" {
		t.Errorf("active key after cancellation = %q, want empty", got)
	}
	if got := dom.FocusedID(); got != "board-cancel-todo-0-move" {
		t.Errorf("focus after cancellation = %q, want the starting handle", got)
	}
}

func TestBoardKeyboardMoveForwardWithinLaneCommitsFinalIndex(t *testing.T) {
	var moves []BoardMove
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Board(ctx, BoardOpts[string]{
			Common: kit.Common{ID: "board-forward"}, Label: kit.Lit("Tasks"),
			Lanes: []BoardLane[string]{{ID: "todo", Label: kit.Lit("To do"), Items: []string{"a", "b", "c"}}},
			Key:   func(s string) string { return s }, Card: func(_ context.Context, s string) h.Node { return h.T(s) },
			OnMove: func(move BoardMove) { moves = append(moves, move) },
		})
	})
	dom.ByRole("button", "Move card: a").KeyDown(" ")
	dom.ByRole("button", "Move card: a").KeyDown("ArrowDown")
	dom.ByRole("button", "Move card: a").KeyDown("Enter")
	if len(moves) != 1 || moves[0].FromIndex != 0 || moves[0].ToIndex != 1 || moves[0].FromLane != "todo" || moves[0].ToLane != "todo" {
		t.Fatalf("forward move callbacks = %#v, want one same-lane move from index 0 to final index 1", moves)
	}
}

func TestBoardControlledRegroupRetainsActiveCardAndFocus(t *testing.T) {
	lanes := []BoardLane[string]{{ID: "todo", Label: kit.Lit("To do"), Items: []string{"a"}}, {ID: "done", Label: kit.Lit("Done")}}
	active := rx.New("")
	snapshot := rx.NewEqual(lanes, nil)
	key := func(s string) string { return s }
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Board(ctx, BoardOpts[string]{
			Common: kit.Common{ID: "reactive-board"}, Label: kit.Lit("Tasks"), LanesFn: snapshot.Get, Active: active, Key: key, Card: func(_ context.Context, s string) h.Node { return h.T(s) },
			HandleLabel: func(s string) kit.Text { return kit.Lit("Move " + s) }, MoveLabel: kit.Lit("Move to"), Empty: kit.Lit("Empty"),
			OnMove: func(move BoardMove) {
				next, ok := ApplyBoardMove(snapshot.Peek(), key, move)
				if !ok {
					t.Fatalf("invalid proposal %+v", move)
				}
				snapshot.Set(next)
			},
		})
	})
	handle := dom.ByRole("button", "Move a")
	handle.KeyDown(" ")
	handle.KeyDown("ArrowRight")
	handle.KeyDown("Enter")
	if got := active.Peek(); got != "a" {
		t.Fatalf("active key after regroup = %q, want %q", got, "a")
	}
	if got := dom.FocusedID(); got != "reactive-board-done-0-move" {
		t.Fatalf("focus after regroup = %q, want destination card", got)
	}
}

func TestBoardRefreshesSameKeyAndRespectsDisabled(t *testing.T) {
	locked := rx.New(false)
	title := rx.New("First")
	moves := 0
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Board(ctx, BoardOpts[string]{
			Common: kit.Common{Disabled: locked.Get}, Label: kit.Lit("Work"),
			LanesFn: func(track *rx.Track) []BoardLane[string] {
				return []BoardLane[string]{{ID: "a", Label: kit.Lit("A"), Items: []string{title.Get(track)}}, {ID: "b", Label: kit.Lit("B")}}
			},
			Key:         func(string) string { return "fixed" },
			Card:        func(_ context.Context, s string) h.Node { return h.Output(h.T(s)) },
			HandleLabel: func(s string) kit.Text { return kit.Lit("Move " + s) },
			OnMove:      func(BoardMove) { moves++ },
		})
	})
	title.Set("Revised")
	dom.Flush()
	if got := dom.QueryAll("output"); len(got) != 1 || got[0].Text() != "Revised" {
		t.Fatalf("stale card: %s", dom.Text())
	}
	handle := dom.ByRole("button", "Move Revised")
	handle.KeyDown(" ")
	handle.KeyDown("ArrowRight")
	locked.Set(true)
	dom.Flush()
	if got, _ := handle.Attr("aria-pressed"); got != "false" {
		t.Errorf("locked handle pressed = %q, want false", got)
	}
	handle.KeyDown("Enter")
	if moves != 0 {
		t.Errorf("disabled board committed %d moves", moves)
	}
	for _, button := range dom.QueryAll("button") {
		if _, ok := button.Attr("disabled"); !ok {
			t.Errorf("enabled board button %q", button.Text())
		}
	}
}
