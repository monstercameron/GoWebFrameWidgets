package widgets

import (
	"context"
	"slices"
	"strconv"
	"sync"

	"github.com/monstercameron/GoWebFrameWerks/a11y"
	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
)

// openSurfaces lists the modal surfaces on screen, in the order they opened. The key
// is the app mount or the request that renders them; the entry goes with its last
// surface.
var openSurfaces = struct {
	sync.Mutex
	in map[*rx.Runtime][]*surfaceOrder
}{in: map[*rx.Runtime][]*surfaceOrder{}}

// surfaceOrder puts one modal surface above those that opened before it. Portals
// append their contents as they are mounted, so without it the order in the document
// decides, and a dialog mounted before a drawer opens under it (FW-063).
type surfaceOrder struct {
	runtime *rx.Runtime
	place   *rx.Signal[int] // how many surfaces it is above
	open    bool
	parts   int // the parts on screen: the backdrop and the panel, also while they leave
}

// The holder is a stacking context of its own, so its popups stay with it. The highest
// place is still below the toasts.
var surfaceHolder = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("position: relative; z-index: min(var(--fw-z-overlay) + var(--w-surface-place, 0), var(--fw-z-toast) - 1)"))
}}

// newSurfaceOrder follows a surface that is on screen while isOpen says so.
func newSurfaceOrder(ctx context.Context, isOpen rx.Getter[bool]) *surfaceOrder {
	s := &surfaceOrder{place: rx.New(0)}
	s.runtime, _ = rx.RuntimeFromContext(ctx)
	rx.WatchSync(ctx, func(t *rx.Track) {
		was := s.open
		s.open = isOpen(t)
		if s.open && !was {
			s.move(true)
		} else if !s.open && s.parts == 0 {
			s.move(false)
		}
	})
	rx.OnCleanup(ctx, func() { s.move(false) })
	return s
}

// holder goes on the element that holds the surface and its backdrop.
func (s *surfaceOrder) holder() h.Item {
	return h.Items(surfaceHolder.Sheet(), css.BindProp("--w-surface-place", func(t *rx.Track) string { return strconv.Itoa(s.place.Get(t)) }))
}

// part keeps the place of the surface until what ctx owns has left the screen, so one
// that fades out does not drop below the next.
func (s *surfaceOrder) part(ctx context.Context) {
	s.parts++
	rx.OnCleanup(ctx, func() {
		s.parts--
		if s.parts == 0 && !s.open {
			s.move(false)
		}
	})
}

// move takes the surface out of the order, puts it on top when it opens, and counts
// the places again.
func (s *surfaceOrder) move(top bool) {
	if s.runtime == nil {
		return
	}
	openSurfaces.Lock()
	order := slices.DeleteFunc(slices.Clone(openSurfaces.in[s.runtime]), func(o *surfaceOrder) bool { return o == s })
	if top {
		order = append(order, s)
	}
	if len(order) == 0 {
		delete(openSurfaces.in, s.runtime)
	} else {
		openSurfaces.in[s.runtime] = order
	}
	openSurfaces.Unlock()
	for i, o := range order {
		o.place.Set(i)
	}
}

// surfaceShown is given to the contents of a surface and turns true once the surface
// is on screen.
var surfaceShown = rx.NewKey[*rx.Signal[bool]]()

// within returns the context for the contents of a surface, and the item that goes on
// its panel after the dialog's own, whose focus trap has to start first.
func within(ctx context.Context) (context.Context, h.Item) {
	shown := rx.New(false)
	return rx.Provide(ctx, surfaceShown, shown), h.OnMount(func(context.Context, *h.ElRef) { shown.Set(true) })
}

// follow opens and closes dlg with open. The contents of a surface mount before the
// surface itself, so one inside another that is open from the start waits for the
// outer one. The outer focus trap would come second and make it inert (FW-063).
func follow(ctx context.Context, open *rx.Signal[bool], dlg *a11y.Dialog) {
	outer, inside := rx.Use(ctx, surfaceShown)
	rx.WatchSync(ctx, func(t *rx.Track) {
		if open.Get(t) && (!inside || outer.Get(t)) {
			dlg.Show()
		} else {
			dlg.Close()
		}
	})
}
