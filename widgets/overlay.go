package widgets

import (
	"context"
	"math"
	"strconv"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/a11y"
	"github.com/monstercameron/GoWebFrameWerks/anim"
	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/web/graphics"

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

var popupPosition = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("position: fixed; top: var(--w-popup-y, 0); left: var(--w-popup-x, 0)"))
}}

// place returns the attributes that hold a popup beside its anchor. Call it from
// the builder that mounts the popup, so its listeners go away with it.
func place(ctx context.Context, phase rx.Read[anim.Phase], anchor *h.ElRef, at a11y.Placement, matchWidth bool) []h.Item {
	return placeOffset(ctx, phase, anchor, at, matchWidth, "--fw-space-2xs", anim.Transition{})
}

// overlayRect is a viewport-relative bounding box in CSS pixels.
type overlayRect struct{ left, top, right, bottom, w, h float64 }

// parsePxLength parses a CSS pixel length such as "56px" or "0". It returns
// (0, false) for relative or composite values like "3.5rem" or "calc(...)" so
// the caller can measure the resolved height in the DOM.
func parsePxLength(raw string) (float64, bool) {
	s := strings.TrimSpace(raw)
	if s == "" || s == "0" || s == "0px" {
		return 0, true
	}
	num, ok := strings.CutSuffix(s, "px")
	if !ok {
		return 0, false
	}
	v, err := strconv.ParseFloat(strings.TrimSpace(num), 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) || v < 0 {
		return 0, false
	}
	return v, true
}

// fitSubmenuOffsets keeps a nested menu inside the viewport. When neither the
// start nor the end side fits horizontally, it opens below its parent entry
// (or above when there is not enough vertical room above bottomInset) clamped
// within padding.
func fitSubmenuOffsets(anchor, popup overlayRect, vw, vh, posX, posY, gap, pad, bottomInset float64, isRTL bool) (float64, float64) {
	rightX := anchor.right + gap
	leftX := anchor.left - gap - popup.w
	fitsRight := rightX >= pad && rightX+popup.w <= vw-pad
	fitsLeft := leftX >= pad && leftX+popup.w <= vw-pad
	if fitsRight || fitsLeft {
		if posX >= pad && posX+popup.w <= vw-pad {
			return posX, posY
		}
		if (!isRTL && fitsRight) || (isRTL && !fitsLeft) {
			return rightX, posY
		}
		return leftX, posY
	}
	x := anchor.right - popup.w
	if isRTL {
		x = anchor.left
	}
	if x+popup.w > vw-pad {
		x = vw - pad - popup.w
	}
	if x < pad {
		x = pad
	}
	padBottom := pad + max(0, bottomInset)
	y := anchor.bottom + gap
	if y+popup.h > vh-padBottom {
		above := anchor.top - gap - popup.h
		if above >= pad {
			y = above
		} else {
			y = max(pad, vh-padBottom-popup.h)
		}
	}
	if y < pad {
		y = pad
	}
	return x, y
}

func placeOffset(ctx context.Context, phase rx.Read[anim.Phase], anchor *h.ElRef, at a11y.Placement, matchWidth bool, offset string, entrance anim.Transition) []h.Item {
	return placeOffsetWith(ctx, phase, anchor, at, matchWidth, offset, entrance, false)
}

func placeOffsetWith(ctx context.Context, phase rx.Read[anim.Phase], anchor *h.ElRef, at a11y.Placement, matchWidth bool, offset string, entrance anim.Transition, fitSubmenu bool) []h.Item {
	if !validOverlayOffset(offset) {
		offset = "--fw-space-2xs"
	}
	popup := &h.ElRef{}
	gap := ds.Pixels(offset)
	pad := ds.Pixels("--fw-space-sm")
	bottomSpace := bottomBarSpacePx()
	isRTL := rtl(ctx)
	pos := a11y.PositionOverlay(ctx, anchor, popup, a11y.PositionOptions{
		Placement: mirrored(ctx, at), Offset: gap, Padding: pad,
		Inset: a11y.EdgeInset{Bottom: bottomSpace}, Flip: true, Shift: true,
	})
	xGet, yGet := pos.X, pos.Y
	var subX, subY *rx.Signal[float64]
	if fitSubmenu {
		subX, subY = rx.New(pos.X(rx.Untracked())), rx.New(pos.Y(rx.Untracked()))
		xGet, yGet = subX.Get, subY.Get
	}
	// Update takes the popup's rect to be at the offsets of pos, but those reach
	// the page a moment after they are set. Two updates in a row would measure
	// the popup at its old place and move it off the screen, so the offsets are
	// written to the element first.
	update := func(el *h.ElRef) {
		applyPopupOffsets(el, pos.X(rx.Untracked()), pos.Y(rx.Untracked()))
		pos.Update()
		if fitSubmenu {
			x, y := computeSubmenuOffsets(anchor, el, pos.X(rx.Untracked()), pos.Y(rx.Untracked()), gap, pad, bottomSpace, isRTL)
			subX.Set(x)
			subY.Set(y)
			applyPopupOffsets(el, x, y)
		}
	}
	width := rx.New(0.0)
	// The framework's positioning transform competes with scale and slide
	// keyframes (Werks #118). Insets also keep nested menus viewport-relative.
	var moving *rx.Signal[bool]
	if len(entrance.Enter) > 0 {
		moving = rx.New(true)
	}
	settled := func(t *rx.Track) bool { return phase.Get(t) == anim.PhaseEntered && (moving == nil || !moving.Get(t)) }
	items := []h.Item{h.Ref(popup), popupPosition.Sheet(),
		h.BindAttr("data-popup-settled", flag(settled)),
		css.BindPx("--w-popup-x", xGet), css.BindPx("--w-popup-y", yGet),
		h.OnMount(func(ctx context.Context, el *h.ElRef) {
			if matchWidth {
				width.Set(anchor.BoundingRect().Width)
			}
			update(el)
			if fitSubmenu {
				rx.WatchSync(ctx, func(t *rx.Track) {
					px, py := pos.X(t), pos.Y(t)
					x, y := computeSubmenuOffsets(anchor, el, px, py, gap, pad, bottomSpace, isRTL)
					subX.Set(x)
					subY.Set(y)
				})
			}
			if moving != nil {
				reduced := anim.MotionPreference(ctx)
				if reduced(rx.Untracked()) {
					moving.Set(false)
				} else {
					run := graphics.Animate(el, entrance.Enter, graphics.AnimOptions{Duration: entrance.Duration, Easing: entrance.Easing, Fill: "backwards"})
					rx.OnCleanup(ctx, run.Cancel)
					run.OnFinish(func() { moving.Set(false) })
					rx.WatchSync(ctx, func(t *rx.Track) {
						if moving.Get(t) && (reduced(t) || phase.Get(t) == anim.PhaseExiting) {
							run.Cancel()
							moving.Set(false)
						}
					})
				}
			}
			// During entry, a shifted bounding box looks like a displaced
			// containing block. Measure again once the movement has settled.
			rx.WatchSync(ctx, func(t *rx.Track) {
				if settled(t) {
					update(el)
				}
			})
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
