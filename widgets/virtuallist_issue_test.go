//go:build !js || !wasm

package widgets

import (
	"context"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"
	"github.com/monstercameron/GoWebFrameWidgets/ds"
)

func TestVirtualListRefLayouts(t *testing.T) {
	items := virtualTestItems(20)
	selected := rx.New("2")
	ref := &VirtualListRef{}
	var v *virtualList
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		v = newVirtualList(ctx, VirtualListOpts{Items: items, Rows: 6, Overscan: 3, Layout: RowTwoLine, Selected: selected, Ref: ref})
		return v.viewport(ctx)
	})
	if got := len(dom.QueryAll("[role=option]")); got != 9 {
		t.Errorf("two-line initial mounted options = %d, want 9", got)
	}
	if got, want := v.height, ds.Pixels("--fw-touch-target")*2; got != want {
		t.Errorf("two-line row height got %v, want %v", got, want)
	}
	if !ref.ScrollToID("20", ScrollStart) {
		t.Fatal("ScrollToID existing ID = false, want true")
	}
	if got, want := v.top.Peek(), float64(14)*v.height; got != want {
		t.Errorf("start scroll top got %v, want %v", got, want)
	}
	before := v.top.Peek()
	if ref.ScrollToID("missing", ScrollCenter) {
		t.Fatal("ScrollToID absent ID = true, want false")
	}
	if got := v.top.Peek(); got != before {
		t.Errorf("absent target changed scroll top to %v, want %v", got, before)
	}
	if got := selected.Peek(); got != "2" {
		t.Errorf("scroll changed selection to %q, want 2", got)
	}
}
