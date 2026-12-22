package widgets

import (
	"context"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/anim"
	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

var (
	// lightboxViewer fills the viewport, edge to edge. A fixed box with all four
	// insets at zero is the viewport, and it has no literal size to write. Its
	// background is opaque, so text on it is measured against dark, not the page
	// behind a translucent scrim. It sits in the dark scope the Lightbox sets.
	lightboxViewer = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("position: fixed; inset: 0; z-index: var(--fw-z-overlay); box-sizing: border-box; display: grid; grid-template-rows: auto minmax(0, 1fr); gap: var(--fw-space-sm); padding: max(var(--fw-space-sm), env(safe-area-inset-top)) var(--fw-inset-x) max(var(--fw-space-sm), env(safe-area-inset-bottom)); min-width: 0; overflow: hidden; color: var(--fw-fg); background: var(--fw-bg); font-family: var(--fw-font-body); touch-action: pan-y pinch-zoom"))
	}}
	lightboxBar = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; align-items: center; justify-content: space-between; gap: var(--fw-space-sm); min-width: 0"))
	}}
	lightboxCounter = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("min-width: 0; font-family: var(--fw-font-display); font-size: var(--fw-text-sm); font-variant-numeric: tabular-nums; color: var(--fw-fg)"))
	}}
	lightboxStage = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: grid; grid-template-columns: minmax(0, 1fr); align-items: center; gap: var(--fw-space-sm); min-width: 0; min-height: 0"),
			css.AttrSel(`[data-arrows="true"]`, css.Decls("grid-template-columns: auto minmax(0, 1fr) auto")))
	}}
	lightboxFigure = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: grid; grid-template-rows: minmax(0, 1fr) auto; justify-items: center; align-items: center; gap: var(--fw-space-sm); height: 100%; min-width: 0; min-height: 0; margin: 0"))
	}}
	// lightboxPicture is drawn at its own size and only ever shrunk to fit, so
	// it is never cropped and never enlarged past its natural size.
	lightboxPicture = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: block; width: auto; height: auto; max-width: 100%; max-height: 100%; min-width: 0; min-height: 0; object-fit: contain"))
	}}
	lightboxCaption = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("max-width: 100%; min-width: 0; overflow-wrap: anywhere; text-align: center; font-size: var(--fw-text-sm); line-height: var(--fw-leading-normal); color: var(--fw-fg)"))
	}}
	lightboxTrigger = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: inline-block; max-width: 100%; border-radius: var(--fw-radius-sm); color: inherit; text-decoration: none; cursor: zoom-in"), ds.FocusRing)
	}}
)

// stopPress keeps a press on a control or caption from reaching the viewer,
// where a press outside the picture closes it.
func stopPress(e h.Event) { e.StopPropagation() }

// Node renders the viewer. Put it once on the page: it draws into the modal
// portal and does nothing until a trigger, Open or the Index and Open signals
// show it.
func (l *Lightbox) Node(ctx context.Context) h.Node {
	mode := h.Attr("data-theme", "dark")
	if l.opts.Mode != nil {
		mode = h.BindAttr("data-theme", func(t *rx.Track) string {
			if m := l.opts.Mode(t); m != "" {
				return m
			}
			return "dark"
		})
	}
	return h.Portal(DefaultPortal, func(ctx context.Context) h.Node {
		return h.Div(mode, reachable(l.dlg.IsOpen),
			anim.If(l.open.Get, backdropMotion(l.opts.Common), func(context.Context) h.Node { return h.Div(scrim.Sheet(), l.dlg.Backdrop()) }),
			anim.If(l.open.Get, l.opts.Transition(ds.FadeTrans), func(ctx context.Context) h.Node { return l.viewer(ctx) }))
	})
}

// viewer is the dialog itself: the bar, the picture and its controls.
func (l *Lightbox) viewer(ctx context.Context) h.Node {
	label := kit.Msg("wg.gallery.title")
	if !l.opts.AriaLabel.Zero() {
		label = l.opts.AriaLabel
	}
	count := len(l.opts.Images)
	return h.Div(lightboxViewer.Sheet(), l.dlg.Dialog(), label.Attr(ctx, "aria-label"),
		h.OnKeyDown(func(e h.Event) { l.key(e, rtl(ctx)) }),
		h.OnPointerDown(l.pointerDown),
		h.OnPointerUp(func(e h.Event) { l.pointerUp(e, rtl(ctx)) }),
		h.OnPointerCancel(l.pointerCancel),
		l.bar(ctx),
		h.Div(lightboxStage.Sheet(), h.Attr("data-arrows", strconv.FormatBool(count > 1)),
			when(count > 1, func() h.Node { return l.arrow(ctx, -1) }),
			h.ForSlice(l.onScreen, func(i int) int { return i }, func(a, b int) bool { return a == b }, func(ctx context.Context, read rx.Read[int], _ rx.Read[int]) h.Node {
				return l.picture(ctx, read.Get(rx.Untracked()))
			}),
			when(count > 1, func() h.Node { return l.arrow(ctx, 1) })))
}

// bar holds the position, which is announced politely at each step, and Close.
func (l *Lightbox) bar(ctx context.Context) h.Node {
	items := []h.Item{lightboxBar.Sheet()}
	if len(l.opts.Images) > 1 {
		items = append(items, h.P(lightboxCounter.Sheet(), h.Role("status"), h.Aria("live", "polite"),
			h.ForSlice(l.onScreen, func(i int) int { return i }, func(a, b int) bool { return a == b }, func(ctx context.Context, read rx.Read[int], _ rx.Read[int]) h.Node {
				i := read.Get(rx.Untracked())
				return h.Span(h.T(kit.Msg("wg.gallery.position", i18n.Str("n", strconv.Itoa(i+1)), i18n.Str("total", strconv.Itoa(len(l.opts.Images)))).Resolve(ctx)))
			})))
	}
	items = append(items, kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{Attrs: []h.Item{h.OnPointerDown(stopPress)}}, Label: kit.Msg("wg.gallery.close"), Icon: "\u00d7", IconOnly: true, Variant: kit.Ghost, OnClick: l.dlg.Close}))
	return h.Div(items...)
}

// arrow is the Previous (delta -1) or Next (delta 1) button. It is disabled at
// the ends unless Loop is set, and it is always a button, so a swipe is never
// the only way to move.
func (l *Lightbox) arrow(ctx context.Context, delta int) h.Node {
	// The browser mirrors these characters in right-to-left text.
	label, icon := kit.Msg("wg.gallery.next"), "\u203a"
	if delta < 0 {
		label, icon = kit.Msg("wg.gallery.previous"), "\u2039"
	}
	common := kit.Common{Attrs: []h.Item{h.OnPointerDown(stopPress)}, Disabled: func(t *rx.Track) bool {
		i, ok := l.at(t)
		return l.opts.IsDisabled(t) || !ok || !l.canStep(i, delta)
	}}
	return kit.Button(ctx, kit.ButtonOpts{Common: common, Label: label, Icon: icon, IconOnly: true, Variant: kit.Secondary, OnClick: func() { l.step(delta) }})
}

// picture is the figure for picture i. The loader fetches the full size once
// the viewer shows the picture, and the neighbours follow when it has loaded.
func (l *Lightbox) picture(ctx context.Context, i int) h.Node {
	img := l.opts.Images[i]
	alt := galleryText(ctx, img.Alt)
	caption := galleryText(ctx, img.Caption)
	if caption == "" {
		caption = alt
	}
	state := l.state[i]
	items := []h.Item{lightboxFigure.Sheet(),
		h.ForSlice(func(t *rx.Track) []int { return []int{state.Get(t)} }, func(s int) int { return s }, func(a, b int) bool { return a == b }, func(ctx context.Context, read rx.Read[int], _ rx.Read[int]) h.Node {
			return l.shown(ctx, img, alt, read.Get(rx.Untracked()))
		}),
		h.Image(img.Src, "", l.imageOpts(img, true, h.Attr("hidden", ""), h.On("load", func(h.Event) { state.Set(lightboxReady) }), h.On("error", func(h.Event) { state.Set(lightboxFailed) }))...),
		h.ForSlice(func(t *rx.Track) []int {
			if state.Get(t) != lightboxReady {
				return nil
			}
			return l.neighbours(i)
		}, func(j int) int { return j }, func(a, b int) bool { return a == b }, func(ctx context.Context, read rx.Read[int], _ rx.Read[int]) h.Node {
			next := l.opts.Images[read.Get(rx.Untracked())]
			return h.Image(next.Src, "", l.imageOpts(next, true, h.Attr("hidden", ""))...)
		}),
	}
	if caption != "" {
		items = append(items, h.Figcaption(lightboxCaption.Sheet(), h.OnPointerDown(stopPress), h.T(caption)))
	}
	return h.Figure(items...)
}

// shown is the visible picture in its current state: the thumbnail while the
// full size loads, the full size once it has loaded, or the failure text.
func (l *Lightbox) shown(ctx context.Context, img LightboxImage, alt string, state int) h.Node {
	ref := h.Ref(l.pic)
	switch state {
	case lightboxReady:
		return h.Image(img.Src, alt, l.imageOpts(img, true, ref)...)
	case lightboxFailed:
		return h.P(imageGalleryPlaceholder.Sheet(), ref, h.T(kit.Msg("wg.gallery.failed").Resolve(ctx)))
	}
	if img.Thumb != "" {
		return h.Image(img.Thumb, alt, l.imageOpts(img, false, ref)...)
	}
	return h.P(imageGalleryPlaceholder.Sheet(), ref, h.T(kit.Msg("wg.lightbox.loading").Resolve(ctx)))
}

// imageOpts are the options for one picture: its intrinsic size, eager loading,
// the extra items and, for the full size, the responsive candidates.
func (l *Lightbox) imageOpts(img LightboxImage, full bool, items ...h.Item) []h.ImageOption {
	items = append([]h.Item{lightboxPicture.Sheet()}, items...)
	if full && img.SrcSet != "" {
		items = append(items, h.Attr("srcset", img.SrcSet))
	}
	// Eager loading matters here: a preloaded picture is hidden, and a lazy
	// image that is not displayed never fetches.
	opts := []h.ImageOption{h.ImagePriority(), h.ImageItems(items...)}
	if img.Width > 0 && img.Height > 0 {
		opts = append(opts, h.ImageSize(img.Width, img.Height))
	}
	return opts
}
