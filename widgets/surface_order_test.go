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

func TestSurfacesAreOrderedByWhenTheyOpen(t *testing.T) {
	var a, b, c *surfaceOrder
	first, second, third := rx.New(false), rx.New(false), rx.New(true)
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		a, b, c = newSurfaceOrder(ctx, first.Get), newSurfaceOrder(ctx, second.Get), newSurfaceOrder(ctx, third.Get)
		return h.Div()
	})
	above := func(top, below *surfaceOrder, when string) {
		t.Helper()
		dom.Flush()
		if got, under := top.place.Peek(), below.place.Peek(); got <= under {
			t.Errorf("%s: place = %d, want above %d", when, got, under)
		}
	}
	first.Set(true)
	above(a, c, "mounted first, opened second")
	second.Set(true)
	above(b, a, "opened last")
	first.Set(false)
	first.Set(true)
	above(a, b, "opened again")
	above(b, c, "the ones below keep their order")

	// Repeated openings over one that stays do not climb towards the toasts.
	for range 30 {
		first.Set(false)
		dom.Flush()
		first.Set(true)
		dom.Flush()
	}
	if got := a.place.Peek(); got != 2 {
		t.Errorf("place after opening 30 times over two surfaces = %d, want 2", got)
	}
	for _, open := range []*rx.Signal[bool]{first, second, third} {
		open.Set(false)
	}
	dom.Flush()
	openSurfaces.Lock()
	defer openSurfaces.Unlock()
	if got := len(openSurfaces.in[a.runtime]); got != 0 {
		t.Errorf("surfaces kept after all have closed = %d, want 0", got)
	}
}

func TestSurfaceOrderIsPerAppAndGoesWithIt(t *testing.T) {
	mount := func() (*surfaceOrder, context.Context, *rx.Owner) {
		ctx, owner := rx.NewRootContext(context.Background())
		s := newSurfaceOrder(ctx, rx.Const(true))
		return s, ctx, owner
	}
	one, _, ownerOne := mount()
	two, _, ownerTwo := mount()
	if one.runtime == nil || one.runtime == two.runtime {
		t.Fatal("two apps share a runtime")
	}
	if got := two.place.Peek(); got != 0 {
		t.Errorf("place in the second app = %d, want 0", got)
	}
	ownerOne.Dispose()
	ownerTwo.Dispose()
	openSurfaces.Lock()
	defer openSurfaces.Unlock()
	if len(openSurfaces.in[one.runtime])+len(openSurfaces.in[two.runtime]) != 0 {
		t.Error("surfaces of an app that is gone are kept")
	}
}

func TestDialogMountedOpenInADrawerOpensAfterIt(t *testing.T) {
	var opened []string
	report := func(name string) func(bool) {
		return func(open bool) {
			if open {
				opened = append(opened, name)
			}
		}
	}
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Drawer(ctx, DrawerOpts{SurfaceOpts: SurfaceOpts{Open: rx.New(true), Title: kit.Lit("Edit"), OnOpenChange: report("drawer"),
			Body: func(ctx context.Context) h.Node {
				return Dialog(ctx, DialogOpts{SurfaceOpts: SurfaceOpts{Open: rx.New(true), Title: kit.Lit("Ask"), OnOpenChange: report("dialog")}})
			}}})
	})
	dom.Flush()
	if len(opened) != 2 || opened[0] != "drawer" || opened[1] != "dialog" {
		t.Errorf("opened = %v, want [drawer dialog]", opened)
	}
	if got := len(dom.QueryAll(`[role="dialog"]`)); got != 2 {
		t.Errorf("surfaces on screen = %d, want 2", got)
	}
}

// On a server a signal can open the surface on another goroutine while the request ends.
func TestSurfaceThatOpensAfterItsOwnerIsGoneIsNotKept(t *testing.T) {
	ctx, owner := rx.NewRootContext(context.Background())
	s := newSurfaceOrder(ctx, rx.Const(false))
	owner.Dispose()
	s.move(true) // the opening decided before the cleanup ran
	openSurfaces.Lock()
	defer openSurfaces.Unlock()
	if got := len(openSurfaces.in[s.runtime]); got != 0 {
		t.Errorf("surfaces kept for a request that has ended = %d, want 0", got)
	}
}
