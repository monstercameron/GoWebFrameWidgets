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

func limitBoard(t *testing.T, change func(*BoardOpts[string])) *testkit.TestDOM {
	t.Helper()
	return testkit.Mount(t, func(ctx context.Context) h.Node {
		o := BoardOpts[string]{Common: kit.Common{ID: "b"}, Label: kit.Lit("Tasks"), Limit: 2,
			Lanes: []BoardLane[string]{{ID: "high", Label: kit.Lit("High"), Items: []string{"a", "b", "c", "d"}}, {ID: "low", Label: kit.Lit("Low"), Items: []string{"e"}}},
			Key:   func(s string) string { return s }, Card: func(_ context.Context, s string) h.Node { return h.Span(h.Attr("data-card", s), h.T(s)) },
			HandleLabel: func(s string) kit.Text { return kit.Lit("Move " + s) }, OnMove: func(BoardMove) {}}
		change(&o)
		return Board(ctx, o)
	})
}

func cardsOf(dom *testkit.TestDOM) string {
	var out strings.Builder
	for _, c := range dom.QueryAll("[data-card]") {
		out.WriteString(c.Text())
	}
	return out.String()
}

func TestBoardLimitShowsTheRestOnAsking(t *testing.T) {
	dom := limitBoard(t, func(*BoardOpts[string]) {})
	if got := cardsOf(dom); got != "abe" {
		t.Fatalf("got cards %q, want the first two of each lane, abe", got)
	}
	if got := dom.QueryAll("section h2")[0].Text(); got != "High4" {
		t.Errorf("got heading %q, want it to count all four cards", got)
	}
	if got := len(dom.QueryAll("#b-low-more")); got != 0 {
		t.Error("a lane without hidden cards has a button for more")
	}
	dom.QueryAll("#b-high-more")[0].Click()
	dom.Flush()
	if got := cardsOf(dom); got != "abcde" {
		t.Errorf("got cards %q after the button, want abcde", got)
	}
}

func TestBoardLimitShowsTheActiveCard(t *testing.T) {
	dom := limitBoard(t, func(o *BoardOpts[string]) { o.Active = rx.New("d") })
	if got := cardsOf(dom); got != "abde" {
		t.Errorf("got cards %q, want the moved card d past the limit, abde", got)
	}
}

func TestBoardWithoutItsMenuKeepsTheHandle(t *testing.T) {
	menus := func(hide bool) (menus, handles int) {
		dom := limitBoard(t, func(o *BoardOpts[string]) { o.HideMenu = hide })
		return len(dom.QueryAll(`li [aria-haspopup="menu"]`)), len(dom.QueryAll(`li [aria-label^="Move "]`)) + strings.Count(dom.HTML(), `aria-label="Move a"`)
	}
	if got, _ := menus(false); got != 3 {
		t.Fatalf("got %d menus, want one for each of 3 cards", got)
	}
	got, handles := menus(true)
	if got != 0 || handles == 0 {
		t.Errorf("got %d menus and %d handles with HideMenu, want no menu and a handle", got, handles)
	}
}

func TestBoardNewOptionProblems(t *testing.T) {
	ok := BoardOpts[string]{Label: kit.Lit("Tasks"), Lanes: []BoardLane[string]{{ID: "a", Label: kit.Lit("A")}}, Key: func(s string) string { return s },
		Card: func(context.Context, string) h.Node { return h.Fragment() }, HandleLabel: func(string) kit.Text { return kit.Lit("Move") }, OnMove: func(BoardMove) {}}
	base := len(boardProblems(ok))
	hidden, below := ok, ok
	hidden.HideMenu, hidden.MoveLabel = true, kit.Lit("Move to")
	below.Limit = -1
	for name, o := range map[string]BoardOpts[string]{"MoveLabel": hidden, "Limit": below} {
		if got := boardProblems(o); len(got) != base+1 || !strings.Contains(strings.Join(got, " "), name) {
			t.Errorf("%s: got problems %q, want one more, about %s", name, got, name)
		}
	}
}
