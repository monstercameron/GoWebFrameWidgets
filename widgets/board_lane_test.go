//go:build !js || !wasm

package widgets

import (
	"context"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func boardLaneDOM(t *testing.T, lane *rx.Signal[string]) *testkit.TestDOM {
	t.Helper()
	lanes := []BoardLane[string]{
		{ID: "high", Label: kit.Lit("High"), Items: []string{"a", "b", "c"}},
		{ID: "normal", Label: kit.Lit("Normal"), Items: []string{"d"}},
		{ID: "low", Label: kit.Lit("Low")},
	}
	return testkit.Mount(t, func(ctx context.Context) h.Node {
		return Board(ctx, BoardOpts[string]{Common: kit.Common{ID: "b"}, Label: kit.Lit("Tasks"), Lanes: lanes, Lane: lane,
			Key: func(s string) string { return s }, Card: func(_ context.Context, s string) h.Node { return h.Span(h.T(s)) },
			HandleLabel: func(s string) kit.Text { return kit.Lit("Move " + s) }, OnMove: func(BoardMove) {}})
	})
}

func TestBoardLaneNamesEachLaneWithItsCount(t *testing.T) {
	dom := boardLaneDOM(t, rx.New("normal"))
	var got []string
	for _, b := range dom.QueryAll("#b-lanes button") {
		got = append(got, b.Text())
		if on, _ := b.Attr("aria-pressed"); (on == "true") != (b.Text() == "Normal, 1 card") {
			t.Errorf("%q has aria-pressed=%q", b.Text(), on)
		}
	}
	want := []string{"High, 3 cards", "Normal, 1 card", "Low, 0 cards"}
	if len(got) != len(want) {
		t.Fatalf("switch buttons = %q, want %q", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("button %d = %q, want %q", i, got[i], want[i])
		}
	}
}

func TestBoardLaneMarksOnlyTheChosenLaneShown(t *testing.T) {
	for _, tt := range []struct{ lane, shown string }{{"normal", "Normal"}, {"high", "High"}, {"nonsense", "High"}, {"", "High"}} {
		dom := boardLaneDOM(t, rx.New(tt.lane))
		var shown []string
		for _, s := range dom.QueryAll("section") {
			if v, _ := s.Attr("data-shown"); v != "true" && v != "false" {
				t.Errorf("lane %q: section has data-shown=%q", tt.lane, v)
			}
		}
		for _, h := range dom.QueryAll(`section[data-shown="true"] h2`) {
			shown = append(shown, strings.TrimRight(h.Text(), "0123456789"))
		}
		if len(shown) != 1 || shown[0] != tt.shown {
			t.Errorf("lane %q: shown lanes %q, want only %s", tt.lane, shown, tt.shown)
		}
	}
}

func TestBoardWithoutLaneIsUnchanged(t *testing.T) {
	dom := boardLaneDOM(t, nil)
	if n := len(dom.QueryAll("[data-shown]")); n != 0 {
		t.Errorf("%d lanes carry data-shown, want none without Lane", n)
	}
	if n := len(dom.QueryAll("#b-lanes")); n != 0 {
		t.Errorf("the lane switch is drawn without Lane")
	}
}

func TestBoardLaneKeepsEveryLaneInTheMoveMenu(t *testing.T) {
	dom := boardLaneDOM(t, rx.New("high"))
	if n := len(dom.QueryAll("section")); n != 3 {
		t.Fatalf("got %d lanes in the DOM, want all 3 so they stay drop and menu targets", n)
	}
}

func TestBoardLaneID(t *testing.T) {
	lanes := []BoardLane[string]{{ID: "a"}, {ID: "b"}}
	for _, tt := range []struct{ want, got string }{{"b", "b"}, {"a", "a"}, {"", "a"}, {"c", "a"}} {
		if got := boardLaneID(tt.want, lanes); got != tt.got {
			t.Errorf("boardLaneID(%q) = %q, want %q", tt.want, got, tt.got)
		}
	}
	if got := boardLaneID("a", []BoardLane[string](nil)); got != "" {
		t.Errorf("boardLaneID with no lanes = %q, want empty", got)
	}
}

func TestBoardNeighbour(t *testing.T) {
	for _, tt := range []struct{ index, n, want int }{{0, 3, 1}, {1, 3, 2}, {2, 3, 1}, {0, 1, -1}, {1, 2, 0}} {
		if got := boardNeighbour(tt.index, tt.n); got != tt.want {
			t.Errorf("boardNeighbour(%d, %d) = %d, want %d", tt.index, tt.n, got, tt.want)
		}
	}
}

func TestBoardVisibleLaneSkipsHiddenLanes(t *testing.T) {
	only := func(shown int) func(int) bool { return func(i int) bool { return i == shown } }
	for _, tt := range []struct {
		lane, step, shown, want int
	}{{1, 1, 1, 1}, {1, -1, 1, 1}, {0, 1, 2, 2}, {2, -1, 0, 0}, {0, 1, 0, 0}, {0, 0, 1, 0}, {2, 1, 1, 2}} {
		if got := boardVisibleLane(tt.lane, tt.step, 3, only(tt.shown)); got != tt.want {
			t.Errorf("boardVisibleLane(%d, %d) with lane %d shown = %d, want %d", tt.lane, tt.step, tt.shown, got, tt.want)
		}
	}
}
