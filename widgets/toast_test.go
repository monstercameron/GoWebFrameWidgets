//go:build !js || !wasm

package widgets

import (
	"context"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func TestToasterLifecycle(t *testing.T) {
	synctest.Test(t, testToasterLifecycle)
}

func testToasterLifecycle(t *testing.T) {
	var toast *Toaster
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		toast = NewToaster(ctx, ToasterOpts{Common: kit.Common{ID: "alerts"}, Max: 2, NewestFirst: true, Duration: -1})
		return h.Div(h.Div(h.ID("modal-root")), toast.Node(ctx))
	})
	check := func(n int) {
		t.Helper()
		dom.Flush()
		toast.mu.Lock()
		retained := len(toast.toasts)
		toast.mu.Unlock()
		if got := toast.Count(rx.Untracked()); got != n || retained != n || toast.list.PeekLen() != n {
			t.Fatalf("got %d live, %d retained, %d rows, want %d", got, retained, toast.list.PeekLen(), n)
		}
	}
	label := rx.New("Saving")
	called := ""
	item := Toast{ID: "save", Title: kit.Fn(label.Get), ActionLabel: kit.Lit("Open"), OnAction: func() { called = "old" }}
	toast.Show(item)
	check(1)
	label.Set("Saved")
	dom.Flush()
	if got := dom.QueryAll("#alerts")[0].Text(); !strings.Contains(got, "Saved") {
		t.Errorf("reactive title %q, want Saved", got)
	}
	item.Tone = ToneDanger
	toast.Show(item)
	item.OnAction = func() {
		called = "new"
		toast.Show(Toast{ID: "save", Title: kit.Lit("Opened")})
	}
	toast.Show(item)
	check(1)
	if got, _ := dom.QueryAll("#save")[0].Attr("role"); got != "alert" {
		t.Errorf("got role %q, want alert", got)
	}
	dom.QueryAll("#save button")[0].Click()
	check(1)
	if got := dom.QueryAll("#save")[0].Text(); called != "new" || !strings.Contains(got, "Opened") {
		t.Fatalf("action %q, card %q, want new and Opened", called, got)
	}
	id := toast.Show(Toast{Title: kit.Lit("Queued")})
	toast.Show(Toast{Title: kit.Lit("Last"), Duration: time.Second})
	check(2)
	toast.mu.Lock()
	evicted := toast.toasts["save"] == nil
	toast.mu.Unlock()
	if !evicted {
		t.Error("evicted notification retained")
	}
	<-time.After(time.Second)
	synctest.Wait()
	check(1)
	toast.Dismiss(id)
	check(0)
	toast.Show(item)
	toast.Clear()
	check(0)
}
