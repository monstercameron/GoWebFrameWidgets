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
	if !toast.Has("save") {
		t.Fatal("Has(\"save\") = false while shown, want true")
	}
	if toast.Has("missing") {
		t.Fatal("Has(\"missing\") = true, want false")
	}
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
	if got := len(dom.QueryAll("#save")); got != 1 {
		t.Fatalf("got %d DOM nodes with id=save after replace, want 1", got)
	}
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
	if toast.Has("save") {
		t.Error("Has(\"save\") = true after eviction, want false")
	}
	<-time.After(time.Second)
	synctest.Wait()
	check(1)
	toast.Dismiss(id)
	check(0)
	if toast.Has(id) {
		t.Errorf("Has(%q) = true after dismiss, want false", id)
	}
	toast.Show(item)
	toast.Clear()
	check(0)
	if toast.Has(item.ID) {
		t.Errorf("Has(%q) = true after clear, want false", item.ID)
	}
}

func TestToasterLeavingEntryReleasesIDBeforeReshow(t *testing.T) {
	var toast *Toaster
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		toast = NewToaster(ctx, ToasterOpts{Common: kit.Common{ID: "alerts"}, Duration: -1})
		return h.Div(h.Div(h.ID("modal-root")), toast.Node(ctx))
	})
	toast.Show(Toast{ID: "outcome", Title: kit.Lit("Done"), ActionLabel: kit.Lit("Undo")})
	dom.Flush()
	first := toast.toasts["outcome"]
	if first == nil || first.leaving.Peek() {
		t.Fatalf("expected active entry with leaving=false, got %+v", first)
	}
	if got := len(dom.QueryAll("#outcome")); got != 1 {
		t.Fatalf("got %d #outcome elements before dismiss, want 1", got)
	}
	toast.Dismiss("outcome")
	dom.Flush()
	if !first.leaving.Peek() {
		t.Fatal("departed entry did not release its DOM id")
	}
	toast.Show(Toast{ID: "outcome", Title: kit.Lit("Undone")})
	dom.Flush()
	second := toast.toasts["outcome"]
	if second == nil || second == first || second.leaving.Peek() {
		t.Fatalf("expected fresh active entry, got %+v", second)
	}
	if got := len(dom.QueryAll("#outcome")); got != 1 {
		t.Fatalf("got %d #outcome elements after rapid re-show, want 1", got)
	}
}
