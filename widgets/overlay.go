package widgets

import (
	"context"

	"github.com/monstercameron/GoWebFrameWerks/a11y"
	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
)

// mirrored swaps the two sides of a placement for right-to-left pages, so Start
// keeps meaning where reading starts.
func mirrored(ctx context.Context, p a11y.Placement) a11y.Placement {
	if !rtl(ctx) {
		return p
	}
	swap := map[a11y.Placement]a11y.Placement{
		a11y.BottomStart: a11y.BottomEnd, a11y.BottomEnd: a11y.BottomStart,
		a11y.TopStart: a11y.TopEnd, a11y.TopEnd: a11y.TopStart,
		a11y.RightStart: a11y.LeftStart, a11y.Right: a11y.Left, a11y.RightEnd: a11y.LeftEnd,
		a11y.LeftStart: a11y.RightStart, a11y.Left: a11y.Right, a11y.LeftEnd: a11y.RightEnd,
	}
	if q, ok := swap[p]; ok {
		return q
	}
	return p
}

// place returns the attributes that hold a popup beside its anchor. Call it from
// the builder that mounts the popup, so its listeners go away with it.
func place(ctx context.Context, anchor *h.ElRef, at a11y.Placement, matchWidth bool) []h.Item {
	return placeOffset(ctx, anchor, at, matchWidth, "--fw-space-2xs")
}

func placeOffset(ctx context.Context, anchor *h.ElRef, at a11y.Placement, matchWidth bool, offset string) []h.Item {
	return positionPopup(ctx, anchor, at, matchWidth, offset, false)
}

func positionPopup(ctx context.Context, anchor *h.ElRef, at a11y.Placement, matchWidth bool, offset string, menu bool) []h.Item {
	if !validOverlayOffset(offset) {
		offset = "--fw-space-2xs"
	}
	popup := &h.ElRef{}
	pos := a11y.PositionOverlay(ctx, anchor, popup, a11y.PositionOptions{
		Placement: mirrored(ctx, at), Offset: ds.Pixels(offset), Padding: ds.Pixels("--fw-space-sm"), Flip: true, Shift: true,
	})
	width := rx.New(0.0)
	style := pos.Style()
	if menu {
		// A transform makes a scrolling menu the containing block for its
		// fixed submenus and clips them. Keep the viewport as their origin.
		style = h.Items(css.BindPx("--w-menu-x", pos.X), css.BindPx("--w-menu-y", pos.Y))
	}
	items := []h.Item{h.Ref(popup), style, h.OnMount(func(context.Context, *h.ElRef) {
		if matchWidth {
			width.Set(anchor.BoundingRect().Width)
		}
		pos.Update()
		// The popup's size is known only once it has been laid out.
		rx.After(ctx, 0, pos.Update)
	})}
	if matchWidth {
		items = append(items, css.BindPx("--c-pop-w", width.Get))
	}
	return items
}

func validOverlayOffset(token string) bool {
	switch token {
	case "--fw-space-2xs", "--fw-space-xs", "--fw-space-sm", "--fw-space-md", "--fw-space-lg", "--fw-space-xl":
		return true
	default:
		return false
	}
}

// dismissal closes a popup on Escape and on a press outside it. inside goes on
// the element that holds both the trigger and the popup.
func dismissal(isOpen func() bool, close func(), focus *h.ElRef) (inside []h.Item) {
	pressed := false
	return []h.Item{
		// Captured, so it is noted before the document listener below runs.
		h.On("pointerdown", func(h.Event) { pressed = true }, h.Capture()),
		h.OnDocument("pointerdown", func(h.Event) {
			if !pressed && isOpen() {
				close()
			}
			pressed = false
		}),
		h.OnKeyDown(func(e h.Event) {
			if e.Key() != "Escape" || e.DefaultPrevented() || !isOpen() {
				return
			}
			e.PreventDefault()
			e.StopPropagation()
			close()
			if focus != nil {
				focus.Find("button").Focus()
			}
		}),
	}
}
