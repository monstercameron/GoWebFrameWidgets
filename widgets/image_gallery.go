package widgets

import (
	"context"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/internal/feedback"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// GalleryImage is a photograph or illustration in an ImageGallery.
type GalleryImage struct {
	Src     string   // Source URL of the full image.
	Alt     kit.Text // Accessible image description; an empty value marks a decorative image.
	Caption kit.Text // Visible thumbnail caption and lightbox description.
	Width   int      // Intrinsic width used to reserve image space.
	Height  int      // Intrinsic height used to reserve image space.
	Widths  []int    // Responsive source widths used by h.Image's srcset builder.
	Sizes   string   // Browser sizes hint for the responsive source set.
}

// GalleryColumns selects the minimum thumbnail width used by an ImageGallery.
type GalleryColumns string

const (
	// GalleryColumnsDefault uses the stock responsive thumbnail width.
	GalleryColumnsDefault GalleryColumns = ""
	// GalleryColumnsCompact fits more thumbnails across the available width.
	GalleryColumnsCompact GalleryColumns = "compact"
	// GalleryColumnsRoomy uses larger thumbnail columns.
	GalleryColumnsRoomy GalleryColumns = "roomy"
)

// GalleryFit controls how media fills its reserved thumbnail and lightbox area.
type GalleryFit string

const (
	// GalleryFitCover fills the image area and crops overflow.
	GalleryFitCover GalleryFit = ""
	// GalleryFitContain keeps the whole image visible inside its area.
	GalleryFitContain GalleryFit = "contain"
)

// ImageGalleryOpts parameterises ImageGallery.
type ImageGalleryOpts struct {
	kit.Common
	Label    kit.Text         // Accessible name for the thumbnail region.
	Images   []GalleryImage   // Images in display and navigation order.
	Columns  GalleryColumns   // Minimum thumbnail width preset.
	Gap      Gap              // Token-backed space between thumbnails.
	Fit      GalleryFit       // How images fit their reserved area.
	Selected *rx.Signal[int]  // Optional controlled index; user navigation writes to it.
	Open     *rx.Signal[bool] // Optional controlled lightbox visibility.
	OnOpen   func(index int)  // Called when a thumbnail opens the lightbox.
	OnChange func(index int)  // Called when navigation changes the selected index.
	OnClose  func()           // Called when the lightbox closes.
}

var (
	imageGalleryRoot = ds.Lazy{Build: func() css.Sheet {
		return kit.SizedSheet(css.Decls("display: grid; grid-template-columns: repeat(auto-fill, minmax(min(100%, var(--w-gallery-thumb)), 1fr)); gap: var(--w-gallery-gap); min-width: 0; color: var(--fw-fg); --w-gallery-thumb: var(--fw-size-slide); --w-gallery-gap: var(--fw-space-sm)"),
			css.AttrSel(`[data-columns="compact"]`, css.Decls("--w-gallery-thumb: var(--fw-size-slide)")),
			css.AttrSel(`[data-columns="roomy"]`, css.Decls("--w-gallery-thumb: var(--fw-size-panel)")),
			css.AttrSel(`[data-gap="none"]`, css.Decls("--w-gallery-gap: 0")),
			css.AttrSel(`[data-gap="xs"]`, css.Decls("--w-gallery-gap: var(--fw-space-xs)")),
			css.AttrSel(`[data-gap="sm"]`, css.Decls("--w-gallery-gap: var(--fw-space-sm)")),
			css.AttrSel(`[data-gap="md"]`, css.Decls("--w-gallery-gap: var(--fw-space-md)")),
			css.AttrSel(`[data-gap="lg"]`, css.Decls("--w-gallery-gap: var(--fw-space-lg)")),
			css.AttrSel(`[data-gap="xl"]`, css.Decls("--w-gallery-gap: var(--fw-space-xl)")),
		)
	}}
	imageGalleryTile = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: grid; grid-template-rows: auto 1fr; width: 100%; min-width: 0; padding: 0; overflow: hidden; text-align: start; color: var(--fw-fg); background: var(--fw-surface); border: var(--fw-line-default); border-radius: var(--fw-radius-md); font: inherit; cursor: pointer;"),
			ds.FocusRing, css.FocusVisible(css.Decls("outline-offset: var(--fw-focus-offset)")),
			pointerHover(css.Decls("border-color: var(--fw-focus); background: var(--fw-subtle-hover)")),
			css.Active(css.Decls("transform: scale(var(--fw-scale-press))")), motion(css.Transition("var(--fw-transition-control)")))
	}}
	imageGalleryMedia = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: block; width: 100%; aspect-ratio: var(--fw-ratio-well); object-fit: var(--w-gallery-fit); background: var(--fw-surface-elev)"),
			css.AttrSel(`[data-fit="contain"]`, css.Decls("--w-gallery-fit: contain")),
			css.AttrSel(`[data-fit="cover"]`, css.Decls("--w-gallery-fit: cover")))
	}}
	imageGalleryCaption = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("min-width: 0; padding: var(--fw-space-sm); overflow-wrap: anywhere; font-size: var(--fw-text-sm); line-height: var(--fw-leading-normal)"))
	}}
	imageGalleryPlaceholder = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: grid; place-items: center; min-height: var(--fw-size-slide); padding: var(--fw-space-sm); box-sizing: border-box; color: var(--fw-muted); background: var(--fw-surface-elev); text-align: center; overflow-wrap: anywhere"))
	}}
	imageGalleryLightbox = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: grid; grid-template-columns: auto minmax(0, 1fr) auto; align-items: center; gap: var(--fw-space-sm); min-width: 0"))
	}}
	imageGalleryFigure = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: grid; gap: var(--fw-space-sm); min-width: 0; max-height: var(--fw-size-dialog-lg); overflow: auto"))
	}}
	imageGalleryLargeMedia = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: block; width: 100%; max-height: var(--fw-size-dialog); aspect-ratio: var(--fw-ratio-well); object-fit: var(--w-gallery-fit); background: var(--fw-surface-elev)"),
			css.AttrSel(`[data-fit="contain"]`, css.Decls("--w-gallery-fit: contain")), css.AttrSel(`[data-fit="cover"]`, css.Decls("--w-gallery-fit: cover")))
	}}
)

// ImageGallery presents responsive thumbnails and opens them in a keyboard
// navigable modal. The dialog model owns focus trapping and restores focus to
// the thumbnail that opened it, including after moving between images.
func ImageGallery(ctx context.Context, o ImageGalleryOpts) h.Node {
	if ds.Dev {
		warn("ImageGallery", o.Common, o.problems())
	}
	return perLocale(ctx, func(ctx context.Context) h.Node {
		return imageGallery(ctx, o)
	})
}

func imageGallery(ctx context.Context, o ImageGalleryOpts) h.Node {
	id := o.ElementID(ctx, "gallery")
	selected := o.Selected
	if selected == nil {
		selected = rx.New(0)
	}
	open := o.Open
	if open == nil {
		open = rx.New(false)
	}
	count := len(o.Images)
	thumbRefs := make([]*h.ElRef, count)
	for i := range thumbRefs {
		thumbRefs[i] = &h.ElRef{}
	}
	openedFrom := -1
	set := func(index int) {
		if count == 0 || o.IsDisabled(rx.Untracked()) {
			return
		}
		index = (index%count + count) % count
		if selected.Peek() != index {
			selected.Set(index)
			if o.OnChange != nil {
				o.OnChange(index)
			}
		}
	}
	step := func(delta int) { set(selected.Peek() + delta) }
	cols := string(o.Columns)
	if cols == "" {
		cols = "default"
	}
	gap := o.Gap
	if gap == "" {
		gap = GapSM
	}
	fit := o.Fit
	if fit == "" {
		fit = GalleryFitCover
	}

	items := box(ctx, o.Common, id, imageGalleryRoot.Sheet())
	items = append(items, h.Attr("data-columns", cols), h.Attr("data-gap", string(gap)))
	label := o.Label
	if !o.AriaLabel.Zero() {
		label = o.AriaLabel
	}
	if label.Zero() {
		label = kit.Msg("wg.gallery.label")
	}
	items = append(items, h.Role("region"))
	if o.AriaLabel.Zero() {
		items = append(items, label.Attr(ctx, "aria-label"))
	}
	for i, img := range o.Images {
		i, img := i, img
		alt := galleryText(ctx, img.Alt)
		caption := galleryText(ctx, img.Caption)
		broken := rx.New(false)
		thumbItems := []h.Item{imageGalleryTile.Sheet(), h.ID(id + "-thumb-" + strconv.Itoa(i)), h.Ref(thumbRefs[i]), h.Type("button"), h.Attr("data-fit", string(fit)), h.Aria("haspopup", "dialog"), h.BindAttr("aria-label", func(t *rx.Track) string {
			if caption != "" {
				return caption
			}
			if alt != "" {
				return alt
			}
			return kit.Msg("wg.gallery.open").Resolve(ctx)
		}), h.DisabledIf(o.Disabled), h.Click(func() {
			set(i)
			openedFrom = i
			open.Set(true)
			if o.OnOpen != nil {
				o.OnOpen(i)
			}
		})}
		thumbItems = append(thumbItems, galleryImage(ctx, img, broken, false, fit))
		if !img.Caption.Zero() {
			thumbItems = append(thumbItems, h.Span(imageGalleryCaption.Sheet(), h.T(caption)))
		}
		items = append(items, h.Button(thumbItems...))
	}
	items = append(items, hint(ctx, o.Common, id))

	keyDown := func(e h.Event) {
		if o.IsDisabled(rx.Untracked()) || count < 2 {
			return
		}
		switch e.Key() {
		case "ArrowLeft":
			step(map[bool]int{true: 1, false: -1}[rtl(ctx)])
		case "ArrowRight":
			step(map[bool]int{true: -1, false: 1}[rtl(ctx)])
		default:
			return
		}
		e.PreventDefault()
	}

	dialog := Dialog(ctx, DialogOpts{SurfaceOpts: SurfaceOpts{
		Common: kit.Common{ID: id + "-lightbox", Mode: o.Mode, Size: o.Size, SizeFn: o.SizeFn, Disabled: o.Disabled},
		Open:   open, Title: kit.Msg("wg.gallery.title"), Dismissible: false,
		OnOpenChange: func(v bool) {
			open.Set(v)
			if !v && o.OnClose != nil {
				o.OnClose()
			}
			if !v {
				i := openedFrom
				if i < 0 || i >= len(thumbRefs) {
					i = selected.Peek()
				}
				if i >= 0 && i < len(thumbRefs) && thumbRefs[i] != nil && thumbRefs[i].IsConnected() {
					thumbRefs[i].Focus()
				}
				openedFrom = -1
			}
		},
		Body: func(ctx context.Context) h.Node {
			closeCommon := kit.Common{Size: o.Size, SizeFn: o.SizeFn, Disabled: o.Disabled, Attrs: []h.Item{h.OnKeyDown(keyDown)}}
			return h.Div(feedback.Change(o.Common, selected.Get, "fade"), kit.Button(ctx, kit.ButtonOpts{Common: closeCommon, Label: kit.Msg("wg.gallery.close"), Variant: kit.Ghost, OnClick: func() { open.Set(false) }}),
				h.ForSlice(func(t *rx.Track) []int { return []int{selected.Get(t)} }, func(i int) int { return i }, func(a, b int) bool { return a == b }, func(ctx context.Context, read rx.Read[int], _ rx.Read[int]) h.Node {
					i := read.Get(rx.Untracked())
					if i < 0 || i >= count {
						return h.P(h.T(kit.Msg("wg.gallery.empty").Resolve(ctx)))
					}
					img := o.Images[i]
					caption := galleryText(ctx, img.Caption)
					alt := galleryText(ctx, img.Alt)
					broken := rx.New(false)
					prevIcon, nextIcon := "‹", "›"
					if rtl(ctx) {
						prevIcon, nextIcon = nextIcon, prevIcon
					}
					captionItems := []h.Item{imageGalleryFigure.Sheet(), galleryImage(ctx, img, broken, true, fit)}
					if caption != "" {
						captionItems = append(captionItems, h.Figcaption(h.T(caption)))
					} else if alt != "" {
						captionItems = append(captionItems, h.Figcaption(h.T(alt)))
					}
					return h.Div(imageGalleryLightbox.Sheet(),
						kit.Button(ctx, kit.ButtonOpts{Common: galleryNavCommon(o.Common, count, keyDown), Label: kit.Msg("wg.gallery.previous"), Icon: prevIcon, IconOnly: true, Variant: kit.Secondary, OnClick: func() { step(-1) }}),
						h.Figure(captionItems...),
						kit.Button(ctx, kit.ButtonOpts{Common: galleryNavCommon(o.Common, count, keyDown), Label: kit.Msg("wg.gallery.next"), Icon: nextIcon, IconOnly: true, Variant: kit.Secondary, OnClick: func() { step(1) }}),
						h.P(h.Role("status"), h.Aria("live", "polite"), h.T(kit.Msg("wg.gallery.position", i18n.Str("n", strconv.Itoa(i+1)), i18n.Str("total", strconv.Itoa(count))).Resolve(ctx))))
				}))
		},
	}})
	return o.Themed(h.Div(h.Div(items...), dialog), true)
}

func galleryText(ctx context.Context, value kit.Text) string {
	if value.Zero() {
		return ""
	}
	return value.Resolve(ctx)
}

func galleryFailure(ctx context.Context, broken rx.Getter[bool]) h.Node {
	message := kit.Msg("wg.gallery.failed").Resolve(ctx)
	return h.Div(imageGalleryPlaceholder.Sheet(), h.Role("img"), h.Attr("aria-label", message), h.HiddenIf(func(t *rx.Track) bool { return !broken(t) }), h.T(message))
}

func galleryImage(ctx context.Context, img GalleryImage, broken *rx.Signal[bool], large bool, fit GalleryFit) h.Node {
	style := imageGalleryMedia.Sheet()
	if large {
		style = imageGalleryLargeMedia.Sheet()
	}
	return h.Div(h.Image(img.Src, galleryText(ctx, img.Alt), h.ImageSize(img.Width, img.Height), h.ImageWidths(img.Widths...), h.ImageSizes(img.Sizes), h.ImageItems(style, h.Attr("data-fit", string(fit)), h.HiddenIf(broken.Get), h.On("error", func(h.Event) { broken.Set(true) }))), galleryFailure(ctx, broken.Get))
}

func galleryNavCommon(c kit.Common, count int, keyDown func(h.Event)) kit.Common {
	return kit.Common{Size: c.Size, SizeFn: c.SizeFn, Disabled: func(t *rx.Track) bool { return c.IsDisabled(t) || count < 2 }, Attrs: []h.Item{h.OnKeyDown(keyDown)}}
}

func (o ImageGalleryOpts) problems() []string {
	if o.Columns != GalleryColumnsDefault && o.Columns != GalleryColumnsCompact && o.Columns != GalleryColumnsRoomy {
		return []string{"Columns must be GalleryColumnsDefault, GalleryColumnsCompact or GalleryColumnsRoomy"}
	}
	if o.Fit != GalleryFitCover && o.Fit != GalleryFitContain {
		return []string{"Fit must be GalleryFitCover or GalleryFitContain"}
	}
	if o.Gap != GapNone && o.Gap != GapXS && o.Gap != GapSM && o.Gap != GapMD && o.Gap != GapLG && o.Gap != GapXL {
		return []string{"Gap must be GapNone, GapXS, GapSM, GapMD, GapLG or GapXL"}
	}
	return nil
}
