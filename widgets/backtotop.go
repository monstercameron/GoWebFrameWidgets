package widgets

import (
	"context"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/anim"
	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// BackToTopOpts parameterises BackToTop.
type BackToTopOpts struct {
	kit.Common
	// Scroller is the ID of the element that scrolls when it is a pane rather
	// than the window. Empty means the window.
	Scroller string
}

// backToTopMarkSheet keeps the mark out of the layout: it has no size and no
// margin, and it sits at the start of the scroller.
var backToTopMarkSheet = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("position: absolute; inset-block-start: 0; inset-inline-start: 0; width: 0; height: 0; margin: 0; padding: 0; border: 0; pointer-events: none"))
}}

// backToTopSheet fixes the button at the end edge of the viewport, above the
// safe area and above a bottom bar. The bar sets --w-bottom-bar-space on the
// page root; without it the offset is zero. The button is hidden while its
// data-shown is "false", so it is neither drawn nor focusable then.
var backToTopSheet = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("position: fixed; inset-block-end: calc(max(var(--fw-space-md), env(safe-area-inset-bottom)) + var(--w-bottom-bar-space, var(--fw-inset-bar))); inset-inline-end: max(var(--fw-space-md), env(safe-area-inset-right)); z-index: var(--fw-z-sticky)"),
		css.AttrSel(`[data-shown="false"]`, css.Decls("display: none")))
}}

// BackToTop is a button that appears once the reader has scrolled well down a
// long list, and moves focus back to the top. It is built from two parts: Top
// marks the start of the content, and Node or Button is the control. The button
// is shown while the mark is more than --fw-size-backtotop-reveal above the top
// of the scroller. It is hidden until the client has measured the scroll, so
// the server's HTML does not show it, and without an IntersectionObserver it
// stays hidden.
type BackToTop struct {
	opts  BackToTopOpts
	mark  *h.ElRef
	shown *rx.Signal[bool]
}

// NewBackToTop creates the mark and the button that scrolls to it. Put Top at
// the start of the scrolling content, and Button wherever it should float.
func NewBackToTop(ctx context.Context, o BackToTopOpts) *BackToTop {
	if ds.Dev {
		var p []string
		if strings.ContainsAny(o.Scroller, " \t\r\n") {
			p = append(p, "Scroller is an element ID, so it cannot contain spaces")
		}
		warn("BackToTop", o.Common, p)
	}
	return &BackToTop{opts: o, mark: &h.ElRef{}, shown: rx.New(false)}
}

// Top is the invisible mark at the start of the content. It takes no space and
// is not a tab stop, but it can take focus, which is how the button moves the
// reader back to the top. The scroller must be positioned, as any absolutely
// positioned content in a scroller must be.
func (b *BackToTop) Top() h.Node {
	return h.Div(h.TabIndex(-1), h.Ref(b.mark), backToTopMarkSheet.Sheet(), h.OnMount(func(ctx context.Context, el *h.ElRef) {
		watchBackToTop(ctx, el, b.opts.Scroller, b.shown)
	}))
}

// Node renders the button with the default label, "Back to top".
func (b *BackToTop) Node(ctx context.Context) h.Node {
	return b.Button(ctx, kit.Msg("wg.backtotop"))
}

// Button is the control that scrolls to the mark. It is shown only while the
// mark is far above the view. Pressing it moves focus to the mark; under
// reduced motion the scroll is instant.
func (b *BackToTop) Button(ctx context.Context, label kit.Text) h.Node {
	reduced := anim.MotionPreference(ctx)
	common := b.opts.Common
	common.Attrs = append(append([]h.Item{}, common.Attrs...), backToTopSheet.Sheet(), h.BindAttr("data-shown", func(t *rx.Track) string {
		if b.shown.Get(t) {
			return "true"
		}
		return "false"
	}))
	return kit.Button(ctx, kit.ButtonOpts{Common: common, Label: label, Variant: kit.Secondary, Shape: kit.ShapePill, OnClick: func() {
		scrollToMark(b.mark, !reduced(rx.Untracked()))
	}})
}
