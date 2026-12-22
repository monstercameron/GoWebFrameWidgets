//go:build !js || !wasm

package widgets

import (
	"context"
	"strconv"
	"sync/atomic"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/app"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/router"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// These tests publish new data on another goroutine while a server draws the
// widget, as an rx.Resource does. Most need the race detector to fail.

// serveWhile renders a widget on a server. started runs publish on its own
// goroutine; the render ends after it.
func serveWhile(t *testing.T, publish func(), build func(ctx context.Context, start func()) h.Node) {
	t.Helper()
	done := make(chan struct{})
	var started atomic.Bool
	start := func() {
		if started.CompareAndSwap(false, true) {
			go func() { defer close(done); publish() }()
		}
	}
	mux := router.New()
	mux.HandleIndex(func(ctx context.Context, _ *router.Context) h.Node { return build(ctx, start) })
	testkit.RenderSSR(t, app.New(mux), "/")
	start()
	<-done
}

func TestSortableListItemsArriveWhileRowsAreDrawn(t *testing.T) {
	first := make([]string, 60)
	for i := range first {
		first[i] = strconv.Itoa(i)
	}
	for at := range 20 {
		order := rx.NewEqual(first, nil)
		serveWhile(t, func() {
			order.Set(first[:1])
			order.Set(first)
		}, func(ctx context.Context, start func()) h.Node {
			built := false
			calls := 0
			node := SortableList(ctx, SortableListOpts[string]{Label: kit.Lit("Tasks"), ItemsFn: order.Get, Key: func(s string) string { return s },
				HandleLabel: func(s string) kit.Text {
					if calls++; built && calls >= at {
						start()
					}
					return kit.Lit(s)
				}})
			built = true
			return node
		})
	}
}

func TestTreeSelectionArrivesWhileRowsAreDrawn(t *testing.T) {
	for at := range 20 {
		selected := rx.NewEqual([]string{"0"}, nil)
		serveWhile(t, func() {
			for i := range 5 {
				selected.Set([]string{strconv.Itoa(i + 1)})
			}
		}, func(ctx context.Context, start func()) h.Node {
			nodes := make([]TreeItem, 60)
			for i := range nodes {
				nodes[i] = TreeItem{ID: strconv.Itoa(i), Label: kit.Lit("Item"), Trailing: func(context.Context) h.Node {
					if i >= at {
						start()
					}
					return h.T("")
				}}
			}
			return Tree(ctx, TreeOpts{Label: kit.Lit("Files"), Nodes: nodes, SelectedIDs: selected})
		})
	}
}

// racePart is a row with rows below it.
type racePart struct {
	ID string
	N  int
}

func raceParts(n int) []racePart {
	return []racePart{{"a", n}, {"b", n}, {"c", n}}[:1+n%3]
}

// Each widget is drawn while its data or its state changes again and again.
func TestDataArrivesWhileWidgetsAreDrawn(t *testing.T) {
	names := func(n int) []string {
		out := make([]string, 5+n%4)
		for i := range out {
			out[i] = strconv.Itoa(i + n%3)
		}
		return out
	}
	self := func(s string) string { return s }
	key := func(p racePart) string { return p.ID }
	source := func(ctx context.Context) (TableRowSource[racePart], func(int)) {
		list := rx.NewKeyedList(raceParts(2), key)
		return KeyedTableRows(list, key, self), func(n int) { rx.Reconcile(ctx, list, raceParts(n)) }
	}
	table := func(ctx context.Context, o DataTableOpts[racePart]) h.Node {
		o.Title, o.Key, o.Selection, o.Selected = kit.Lit("Parts"), key, SelectMultiple, kit.NewList("a")
		o.Columns = []Column[racePart]{{ID: "n", Title: kit.Lit("Part"), Value: func(p racePart) string { return p.ID + strconv.Itoa(p.N) }, Sortable: true, Facet: true}}
		return DataTable(ctx, o)
	}
	for _, tc := range []struct {
		name string
		draw func(context.Context) (node h.Node, publish func(int))
	}{
		{"ShowMore", func(ctx context.Context) (h.Node, func(int)) {
			items := rx.NewEqual(names(1), nil)
			return ShowMore(ctx, ShowMoreOpts[string]{Limit: 4, Items: items.Get, Key: self, Render: func(_ context.Context, s string) h.Node { return h.T(s) }}),
				func(n int) { items.Set(names(n)) }
		}},
		{"NavRail", func(ctx context.Context) (h.Node, func(int)) {
			n := rx.New(1)
			return NavRail(ctx, NavRailOpts{GroupsFn: func(t *rx.Track) []NavGroup {
				var items []NavItem
				for _, s := range names(n.Get(t)) {
					items = append(items, NavItem{ID: s, Label: kit.Lit(s)})
				}
				return []NavGroup{{ID: "all", Items: items}}
			}}), n.Set
		}},
		{"Board", func(ctx context.Context) (h.Node, func(int)) {
			n := rx.New(1)
			return Board(ctx, BoardOpts[string]{Label: kit.Lit("Work"), Lane: rx.New("todo"), Key: self, Card: func(_ context.Context, s string) h.Node { return h.T(s) },
				LanesFn: func(t *rx.Track) []BoardLane[string] {
					return []BoardLane[string]{{ID: "todo", Label: kit.Lit("To do"), Items: names(n.Get(t))}, {ID: "done", Label: kit.Lit("Done")}}
				}}), n.Set
		}},
		{"windowed table", func(ctx context.Context) (h.Node, func(int)) {
			rows, publish := source(ctx)
			return table(ctx, DataTableOpts[racePart]{Source: rows, PageSize: 10, WindowRows: 5}), publish
		}},
		{"nested table", func(ctx context.Context) (h.Node, func(int)) {
			rows, publish := source(ctx)
			return table(ctx, DataTableOpts[racePart]{Source: rows, PageSize: 10, ExpandedIDs: kit.NewList("a", "ax", "b"), SubRows: func(p racePart) []racePart {
				if len(p.ID) > 2 {
					return nil
				}
				return []racePart{{p.ID + "x", p.N}, {p.ID + "y", p.N + 1}}
			}}), publish
		}},
		{"Dialog", func(ctx context.Context) (h.Node, func(int)) {
			open := rx.New(true)
			return Dialog(ctx, DialogOpts{SurfaceOpts: SurfaceOpts{Title: kit.Lit("Edit"), Open: open}}), func(n int) { open.Set(n%2 == 0) }
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for range 20 {
				var publish func(int)
				serveWhile(t, func() {
					for n := range 40 {
						publish(n)
					}
				}, func(ctx context.Context, start func()) (node h.Node) {
					node, publish = tc.draw(ctx)
					start()
					return node
				})
			}
		})
	}
}

// The pager counts the rows later than its caller, so it can know of more.
func TestTablePageStaysWithinTheRowsRead(t *testing.T) {
	testkit.Mount(t, func(ctx context.Context) h.Node {
		page := newTablePager(ctx, TableOpts[string]{PageSize: 10}, nil, func(*rx.Track) int { return 3 })
		if from, to := page.span(rx.Untracked(), 2); from != 0 || to != 2 {
			t.Errorf("got rows %d to %d of 2, want 0 to 2", from, to)
		}
		return page.nav
	})
}
