//go:build !js || !wasm

package widgets

import (
	"context"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/app"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/router"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func virtualTestItems(n int) *rx.KeyedList[string, ListItem] {
	rows := make([]ListItem, n)
	for i := range rows {
		id := strconv.Itoa(i + 1)
		rows[i] = ListItem{ID: id, Label: kit.Lit("Row " + id), Disabled: i == 1}
	}
	return rx.NewKeyedListEqual(rows, func(it ListItem) string { return it.ID }, nil)
}

func virtualTestApp(items *rx.KeyedList[string, ListItem]) *app.App {
	mux := router.New()
	mux.Handle("/", func(ctx context.Context, _ *router.Context) h.Node {
		return VirtualList(ctx, VirtualListOpts{
			Common: kit.Common{ID: "data", AriaLabel: kit.Lit("Readings"), Description: kit.Lit("Choose a reading"), Mode: rx.Const("contrast")},
			Label:  kit.Lit("Overridden"), Items: items,
		})
	})
	return app.New(mux)
}

func wantVirtualAttr(t *testing.T, el *testkit.TestEl, name, want string) {
	t.Helper()
	if got, present := el.Attr(name); got != want || present != (want != "") {
		t.Errorf("%s: got %q (present %v), want %q", name, got, present, want)
	}
}

func TestVirtualListHydration(t *testing.T) {
	a := virtualTestApp(virtualTestItems(10000))
	ssr := testkit.RenderSSR(t, a, "/")
	if n := strings.Count(ssr.HTML, `role="option"`); n != 9 {
		t.Fatalf("SSR option count = %d, want 9", n)
	}
	if strings.Contains(ssr.HTML, "Row 10000") || strings.Count(ssr.HTML, `aria-label=`) != 1 {
		t.Errorf("got unbounded or incorrectly named SSR listbox, want one name and only the initial window")
	}
	dom := testkit.RoundTripHydrate(t, a, "/")
	box := dom.ByRole("listbox", "Readings")
	wantVirtualAttr(t, box, "aria-describedby", "data-desc")
	wantVirtualAttr(t, box, "aria-activedescendant", "data-option-1")
	if got := len(dom.QueryAll(`[data-theme="contrast"]`)); got != 1 {
		t.Errorf("contrast wrappers = %d, want 1", got)
	}
	for _, tc := range []struct {
		key  string
		want int
	}{
		{"ArrowDown", 3}, {"PageDown", 9}, {"PageDown", 15}, {"PageUp", 9},
		{"End", 10000}, {"ArrowDown", 10000}, {"ArrowUp", 9999}, {"Home", 1}, {"ArrowUp", 1},
	} {
		box.KeyDown(tc.key)
		pos := strconv.Itoa(tc.want)
		wantVirtualAttr(t, box, "aria-activedescendant", "data-option-"+pos)
		opts := dom.QueryAll("#data-option-" + pos)
		if len(opts) != 1 {
			t.Fatalf("after %s got %d mounted targets for %s, want 1", tc.key, len(opts), pos)
		}
		wantVirtualAttr(t, opts[0], "aria-posinset", pos)
		wantVirtualAttr(t, opts[0], "aria-setsize", "10000")
		if n := len(dom.QueryAll("[role=option]")); n > 12 {
			t.Fatalf("after %s got %d options, want at most 12", tc.key, n)
		}
	}
}

func TestVirtualListSelection(t *testing.T) {
	items := virtualTestItems(20)
	disabled := rx.New(false)
	selected := rx.New("1")
	var events []string
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return VirtualList(ctx, VirtualListOpts{
			Common: kit.Common{ID: "v", Disabled: disabled.Get}, Label: kit.Lit("Rows"),
			Items: items, Rows: 3, Overscan: 1, Selected: selected,
			OnSelect:   func(id string) { events = append(events, "select "+id) },
			OnActivate: func(id string) { events = append(events, "activate "+id) },
		})
	})
	box := dom.ByRole("listbox", "Rows")
	opts := dom.QueryAll("[role=option]")
	if len(opts) != 4 {
		t.Fatalf("got %d mounted options, want 4", len(opts))
	}
	wantVirtualAttr(t, opts[1], "aria-disabled", "true")
	opts[1].Click()
	opts[1].DblClick()
	wantVirtualAttr(t, box, "aria-activedescendant", "v-option-1")
	opts[2].Click()
	opts[2].DblClick()
	wantVirtualAttr(t, opts[2], "aria-selected", "true")
	box.KeyDown("ArrowUp")
	box.KeyDown(" ")
	box.KeyDown("End")
	box.KeyDown("Enter")
	if got := selected.Peek(); got != "20" {
		t.Fatalf("selected = %q, want 20", got)
	}
	disabled.Set(true)
	dom.Flush()
	wantVirtualAttr(t, box, "aria-disabled", "true")
	wantVirtualAttr(t, box, "tabindex", "-1")
	wantVirtualAttr(t, box, "aria-activedescendant", "")
	box.KeyDown("Home")
	box.KeyDown("Enter")
	dom.QueryAll("[role=option]")[0].Click()
	if got := selected.Peek(); got != "20" {
		t.Errorf("disabled selection = %q, want 20", got)
	}
	disabled.Set(false)
	selected.Set("19")
	dom.Flush()
	wantVirtualAttr(t, box, "tabindex", "0")
	wantVirtualAttr(t, dom.QueryAll("#v-option-19")[0], "aria-selected", "true")
	want := []string{"select 3", "activate 3", "select 1", "select 20", "activate 20"}
	if !slices.Equal(events, want) {
		t.Errorf("user events = %v, want %v", events, want)
	}
}

func TestVirtualListReactiveRows(t *testing.T) {
	items := virtualTestItems(50)
	label := rx.New("Changed")
	selected := rx.New("3")
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return VirtualList(ctx, VirtualListOpts{
			Common: kit.Common{ID: "v"}, Label: kit.Lit("Rows"), Items: items, Selected: selected, Empty: kit.Lit("No rows"),
		})
	})
	box := dom.ByRole("listbox")
	items.MoveKey("3", 0)
	items.UpdateKey("3", func(it *ListItem) { it.Label = kit.Fn(label.Get); it.Meta = kit.Lit("ready") })
	dom.Flush()
	row := dom.QueryAll("#v-option-3")[0]
	wantVirtualAttr(t, row, "aria-posinset", "1")
	wantVirtualAttr(t, row, "aria-selected", "true")
	if got := row.Text(); !strings.Contains(got, "Changed") || !strings.Contains(got, "ready") {
		t.Errorf("updated row = %q, want Changed and ready", got)
	}
	label.Set("Zulu")
	dom.Flush()
	if got := row.Text(); !strings.Contains(got, "Zulu") {
		t.Errorf("updated label = %q, want Zulu", got)
	}
	box.KeyDown("End")
	box.KeyDown("z")
	wantVirtualAttr(t, box, "aria-activedescendant", "v-option-3")
	items.UpdateKey("3", func(it *ListItem) { it.Disabled = true })
	dom.Flush()
	wantVirtualAttr(t, box, "aria-activedescendant", "v-option-1")
	box.KeyDown("End")
	items.SetAll(nil)
	dom.Flush()
	wantVirtualAttr(t, box, "aria-activedescendant", "")
	wantVirtualAttr(t, box, "tabindex", "-1")
	if n := len(dom.QueryAll("[role=option]")); n != 0 || !dom.ByText("No rows").Exists() {
		t.Fatalf("got %d options, want 0 and the empty message", n)
	}
	items.Append(ListItem{ID: "new", Label: kit.Lit("New row")})
	dom.Flush()
	wantVirtualAttr(t, box, "aria-activedescendant", "v-option-new")
	wantVirtualAttr(t, dom.ByRole("option"), "aria-setsize", "1")
	if len(dom.QueryAll("[role=status]")) != 0 {
		t.Error("got stale empty message, want none")
	}
}

func TestVirtualListScroll(t *testing.T) {
	items := virtualTestItems(200)
	var v *virtualList
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		v = newVirtualList(ctx, VirtualListOpts{
			Common: kit.Common{ID: "v"}, Label: kit.Lit("Rows"), Empty: kit.Lit("No rows"),
			Items: items, Selected: rx.New("1"),
		})
		return v.viewport(ctx)
	})
	box := dom.ByRole("listbox")
	// A partial row at each end needs one more mounted option. The DOM
	// model has no layout engine, so drive the same signal as OnScroll.
	v.top.Set(100.5 * v.height)
	dom.Flush()
	if got := len(dom.QueryAll("[role=option]")); got != 13 {
		t.Fatalf("got %d options, want 7 visible and 6 overscan", got)
	}
	wantVirtualAttr(t, box, "aria-activedescendant", "v-option-101")
	if got := len(dom.QueryAll("[aria-selected=true]")); got != 0 {
		t.Errorf("mounted selections = %d, want 0", got)
	}
	items.SetAll(nil)
	dom.Flush()
	wantVirtualAttr(t, box, "role", "group")
	items.SetAll(virtualTestItems(20).PeekAll())
	dom.Flush()
	wantVirtualAttr(t, box, "role", "listbox")
	wantVirtualAttr(t, box, "aria-activedescendant", "v-option-1")
}

func TestVirtualListProblems(t *testing.T) {
	if p := (VirtualListOpts{Label: kit.Lit("L"), Items: virtualTestItems(0)}).problems(); len(p) != 0 {
		t.Errorf("valid empty data got %v, want no problems", p)
	}
	p := (VirtualListOpts{Rows: -1}).problems()
	if len(p) != 3 {
		t.Errorf("got %v, want name, items and dimensions diagnostics", p)
	}
}

func BenchmarkVirtualListSSR(b *testing.B) {
	for _, n := range []int{100, 10000} {
		b.Run(strconv.Itoa(n), func(b *testing.B) {
			a := virtualTestApp(virtualTestItems(n))
			req := httptest.NewRequest("GET", "/", nil)
			var size int
			b.ReportAllocs()
			for b.Loop() {
				res, err := a.RenderToString(b.Context(), req)
				if err != nil {
					b.Fatal(err)
				}
				size = len(res.HTML)
			}
			b.ReportMetric(float64(size), "HTML-B")
		})
	}
}

func BenchmarkVirtualListWindow(b *testing.B) {
	for _, n := range []int{100, 10000} {
		b.Run(strconv.Itoa(n), func(b *testing.B) {
			ctx, owner := rx.NewRootContext(b.Context())
			defer owner.Dispose()
			v := newVirtualList(ctx, VirtualListOpts{Items: virtualTestItems(n)})
			b.ReportAllocs()
			for i := 0; b.Loop(); i++ {
				v.top.Set(float64(i%n) * v.height)
				v.keys(rx.Untracked())
			}
		})
	}
}
