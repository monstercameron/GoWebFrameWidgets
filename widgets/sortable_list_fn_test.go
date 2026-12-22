//go:build !js || !wasm

package widgets

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// sortableFixture mounts a SortableList over an order that the caller owns, and
// counts how often each card is drawn.
type sortableFixture struct {
	dom    *testkit.TestDOM
	order  *rx.Signal[[]string]
	moves  [][2]int
	drawn  map[string]int
	commit func(from, to int)
}

func mountSortable(t *testing.T, locale string, buttons bool, apply bool, items ...string) *sortableFixture {
	f := &sortableFixture{order: rx.NewEqual(items, slices.Equal[[]string]), drawn: map[string]int{}}
	f.commit = func(from, to int) { f.order.Set(sortableMoved(f.order.Peek(), from, to)) }
	f.dom = testkit.Mount(t, func(ctx context.Context) h.Node {
		bundle := i18n.NewBundle("en")
		for _, l := range []string{"en", "es", "ar"} {
			bundle.AddCatalog(l, i18n.Catalog{Messages: BoardCatalog(l)})
		}
		ctx = i18n.WithLocaleSignal(i18n.WithBundle(ctx, bundle), rx.New(locale))
		return SortableList(ctx, SortableListOpts[string]{
			Common: kit.Common{ID: "tasks"}, Label: kit.Lit("Tasks"), ItemsFn: f.order.Get, MoveButtons: buttons,
			Key:  func(s string) string { return s },
			Card: func(_ context.Context, s string) h.Node { f.drawn[s]++; return h.T(s) },
			OnMove: func(from, to int) {
				f.moves = append(f.moves, [2]int{from, to})
				if apply {
					f.commit(from, to)
				}
			},
		})
	})
	return f
}

func (f *sortableFixture) live() string {
	return strings.TrimSpace(f.dom.ByRole("list").Text())
}

func TestSortableListMoveButtonsNamesInEveryLanguage(t *testing.T) {
	for locale, want := range map[string][2]string{
		"en": {"Move up: b", "Move down: b"},
		"es": {"Subir: b", "Bajar: b"},
		"ar": {"نقل إلى أعلى: b", "نقل إلى أسفل: b"},
	} {
		f := mountSortable(t, locale, true, true, "a", "b", "c")
		for _, name := range want {
			if !f.dom.ByRole("button", name).Exists() {
				t.Errorf("%s: no button named %q in %s", locale, name, f.dom.HTML())
			}
		}
	}
}

func TestSortableListMoveButtonsAreOptIn(t *testing.T) {
	f := mountSortable(t, "en", false, true, "a", "b")
	if f.dom.ByRole("button", "Move up: a").Exists() || f.dom.ByRole("button", "Move down: a").Exists() {
		t.Error("move buttons drawn without MoveButtons")
	}
}

func TestSortableListMoveButtonsMoveAndAnnounceOnce(t *testing.T) {
	f := mountSortable(t, "en", true, true, "a", "b", "c")
	f.dom.ByRole("button", "Move down: a").Click()
	if got := f.order.Peek(); strings.Join(got, "") != "bac" {
		t.Fatalf("order = %v, want [b a c]", got)
	}
	if len(f.moves) != 1 || f.moves[0] != [2]int{0, 1} {
		t.Errorf("moves = %v, want [[0 1]]", f.moves)
	}
	if n := strings.Count(f.dom.Text(), "a, position 2 of 3"); n != 1 {
		t.Errorf("announcement appears %d times, want once, in %q", n, f.dom.Text())
	}
	if f.drawn["a"] != 1 || f.drawn["b"] != 1 || f.drawn["c"] != 1 {
		t.Errorf("cards drawn %v, want each once: a new order moves the rows", f.drawn)
	}
}

func TestSortableListButtonAtTheEndHandsTheFocusOn(t *testing.T) {
	f := mountSortable(t, "en", true, true, "a", "b", "c")
	f.dom.ByRole("button", "Move up: c").Click()
	if got := f.dom.FocusedID(); got != "tasks-item-1-up" {
		t.Fatalf("focus after a move up that does not reach the top = %q, want tasks-item-1-up", got)
	}
	f.dom.ByRole("button", "Move up: c").Click()
	if got := strings.Join(f.order.Peek(), ""); got != "cab" {
		t.Fatalf("order = %q, want cab", got)
	}
	up := f.dom.ByRole("button", "Move up: c")
	if v, _ := up.Attr("aria-disabled"); v != "true" {
		t.Errorf("Move up at the top: aria-disabled = %q, want true", v)
	}
	if got := f.dom.FocusedID(); got != "tasks-item-0-down" {
		t.Errorf("focus after reaching the top = %q, want the Move down button of the row", got)
	}
	down := f.dom.ByRole("button", "Move down: c")
	if v, _ := down.Attr("aria-disabled"); v != "false" {
		t.Errorf("Move down at the top: aria-disabled = %q, want false", v)
	}
}

func TestSortableListButtonsAtTheEndsDoNothing(t *testing.T) {
	f := mountSortable(t, "en", true, true, "a", "b")
	f.dom.ByRole("button", "Move up: a").Click()
	f.dom.ByRole("button", "Move down: b").Click()
	if len(f.moves) != 0 {
		t.Errorf("moves = %v, want none from a disabled end", f.moves)
	}
}

func TestSortableListFocusSurvivesAnOrderThatArrivesLater(t *testing.T) {
	f := mountSortable(t, "en", true, false, "a", "b", "c")
	f.dom.ByRole("button", "Move down: a").Click()
	if len(f.moves) != 1 {
		t.Fatalf("moves = %v, want one", f.moves)
	}
	f.commit(0, 1)
	f.dom.Flush()
	if got := f.dom.FocusedID(); got != "tasks-item-1-down" {
		t.Errorf("focus after the order arrives = %q, want the same button, at its new position", got)
	}
	if f.drawn["a"] != 1 {
		t.Errorf("card a drawn %d times, want once", f.drawn["a"])
	}
	if !strings.Contains(f.dom.Text(), "a, position 2 of 3") {
		t.Errorf("live region lost its announcement: %q", f.dom.Text())
	}
}

func TestSortableListKeyboardMoveWithItemsFn(t *testing.T) {
	f := mountSortable(t, "en", false, true, "a", "b", "c")
	handle := f.dom.ByRole("button", "Move item: a")
	handle.KeyDown(" ")
	handle.KeyDown("ArrowDown")
	handle.KeyDown("ArrowDown")
	handle.KeyDown("Enter")
	if got := strings.Join(f.order.Peek(), ""); got != "bca" {
		t.Fatalf("order = %q, want bca", got)
	}
	if got := f.dom.FocusedID(); got != "tasks-item-2-move" {
		t.Errorf("focus = %q, want the handle at its new position", got)
	}
}

func TestSortableListGrabFollowsItsItemWhenTheOrderChanges(t *testing.T) {
	f := mountSortable(t, "en", false, true, "a", "b", "c")
	handle := f.dom.ByRole("button", "Move item: b")
	handle.KeyDown(" ")
	f.order.Set([]string{"x", "a", "b", "c"}) // something is added above the grabbed item
	f.dom.Flush()
	handle.KeyDown("ArrowDown")
	handle.KeyDown("Enter")
	if len(f.moves) != 1 || f.moves[0] != [2]int{2, 3} {
		t.Errorf("moves = %v, want [[2 3]]: the grab moves b, not whatever sits at its old index", f.moves)
	}
	if got := strings.Join(f.order.Peek(), ""); got != "xacb" {
		t.Errorf("order = %q, want xacb", got)
	}
}

func TestSortableListGrabEndsWhenItsItemIsGone(t *testing.T) {
	f := mountSortable(t, "en", false, true, "a", "b", "c")
	handle := f.dom.ByRole("button", "Move item: b")
	handle.KeyDown(" ")
	f.order.Set([]string{"a", "c"})
	f.dom.Flush()
	f.dom.ByRole("button", "Move item: a").KeyDown("Enter")
	if len(f.moves) != 0 {
		t.Errorf("moves = %v, want none: nothing is grabbed", f.moves)
	}
	if v, _ := f.dom.ByRole("button", "Move item: a").Attr("aria-pressed"); v != "false" {
		t.Errorf("aria-pressed = %q, want false", v)
	}
}

func TestSortableListItemsPathIsUnchangedWithButtons(t *testing.T) {
	var moves [][2]int
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return SortableList(ctx, SortableListOpts[string]{
			Common: kit.Common{ID: "s"}, Label: kit.Lit("Tasks"), Items: []string{"a", "b", "c"}, MoveButtons: true,
			Key: func(s string) string { return s }, Card: func(_ context.Context, s string) h.Node { return h.T(s) },
			OnMove: func(from, to int) { moves = append(moves, [2]int{from, to}) },
		})
	})
	dom.ByRole("button", "Move up: b").Click()
	if len(moves) != 1 || moves[0] != [2]int{1, 0} {
		t.Errorf("moves = %v, want [[1 0]]", moves)
	}
	if got := dom.FocusedID(); got != "s-item-0-down" {
		t.Errorf("focus = %q, want the Move down button of the row that reached the top", got)
	}
}

func TestSortableListWithoutItemsFnKeepsItsHTML(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return SortableList(ctx, SortableListOpts[string]{
			Common: kit.Common{ID: "s"}, Label: kit.Lit("Tasks"), Items: []string{"a"},
			Key: func(s string) string { return s }, Card: func(_ context.Context, s string) h.Node { return h.T(s) },
		})
	})
	if html := dom.HTML(); strings.Contains(html, "Move up") || strings.Contains(html, "data-moves") {
		t.Errorf("a list without MoveButtons has move parts: %s", html)
	}
}
