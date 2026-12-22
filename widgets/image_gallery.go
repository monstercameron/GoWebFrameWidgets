package widgets

import (
	"context"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// GalleryImage is a photograph or illustration in an ImageGallery. A picture on
// the person's own device has no address: give it a ThumbPreview for the grid and
// a Load for the viewer. See LightboxImage for when Load runs, who revokes its
// URL and what the Content-Security-Policy needs.
type GalleryImage struct {
	Src          string                                          // Source URL of the full image, shown in the viewer.
	Thumb        string                                          // Smaller source for the grid; empty uses Src.
	ThumbPreview rx.Getter[h.PreviewURL]                         // Picture for the grid from the device, instead of Thumb and Src; its place is kept while it is zero. The application owns the URL.
	Load         func(ctx context.Context) (h.PreviewURL, error) // Fetches the full image from the device when the viewer shows it, instead of Src.
	Alt          kit.Text                                        // Accessible image description; an empty value marks a decorative image.
	Caption      kit.Text                                        // Visible thumbnail caption and lightbox description.
	Width        int                                             // Intrinsic width used to reserve image space.
	Height       int                                             // Intrinsic height used to reserve image space.
	Widths       []int                                           // Responsive source widths used by h.Image's srcset builder.
	Sizes        string                                          // Browser sizes hint for the responsive source set.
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

// GalleryFit controls how thumbnails fill their reserved area. The viewer always
// shows a whole picture.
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
	Label    kit.Text         // Accessible name for the group of thumbnails.
	Images   []GalleryImage   // Images in display and navigation order.
	Columns  GalleryColumns   // Minimum thumbnail width preset.
	Gap      Gap              // Token-backed space between thumbnails.
	Fit      GalleryFit       // How thumbnails fit their reserved area.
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
		return css.Style(css.Decls("display: block; width: 100%; aspect-ratio: var(--fw-ratio-well); object-fit: cover; background: var(--fw-surface-elev)"),
			css.AttrSel(`[data-fit="contain"]`, css.Decls("object-fit: contain")))
	}}
	imageGalleryCaption = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("min-width: 0; padding: var(--fw-space-sm); overflow-wrap: anywhere; font-size: var(--fw-text-sm); line-height: var(--fw-leading-normal)"))
	}}
	imageGalleryPlaceholder = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: grid; place-items: center; min-height: var(--fw-size-slide); padding: var(--fw-space-sm); box-sizing: border-box; color: var(--fw-muted); background: var(--fw-surface-elev); text-align: center; overflow-wrap: anywhere"))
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
	images := make([]LightboxImage, count)
	for i, img := range o.Images {
		images[i] = LightboxImage{Src: img.Src, Load: img.Load, Thumb: img.Thumb, ThumbPreview: img.ThumbPreview, Alt: img.Alt, Caption: img.Caption, Width: img.Width, Height: img.Height}
		if img.Load != nil {
			images[i].Src = "" // beside a Load it is only the grid's picture
		}
	}
	viewer := NewLightbox(ctx, LightboxOpts{Common: kit.Common{Mode: o.Mode, Size: o.Size, SizeFn: o.SizeFn, Disabled: o.Disabled}, Images: images,
		Index: selected, Open: open, Loop: true, OnChange: o.OnChange, OnToggle: func(v bool) {
			if !v && o.OnClose != nil {
				o.OnClose()
			}
		}})
	cols := string(o.Columns)
	if cols == "" {
		cols = "default"
	}
	gap := o.Gap
	if gap == "" {
		gap = GapSM
	}
	// GalleryFitCover is the empty string, so the attribute spells it out.
	fit := "cover"
	if o.Fit == GalleryFitContain {
		fit = "contain"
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
	// A group names the thumbnails without adding a landmark: a feed or an
	// article can hold many galleries, and landmarks need unique names.
	items = append(items, h.Role("group"))
	if o.AriaLabel.Zero() {
		items = append(items, label.Attr(ctx, "aria-label"))
	}
	for i, img := range o.Images {
		i, img := i, img
		alt := galleryText(ctx, img.Alt)
		caption := galleryText(ctx, img.Caption)
		tile := &h.ElRef{}
		thumbItems := []h.Item{imageGalleryTile.Sheet(), h.ID(id + "-thumb-" + strconv.Itoa(i)), h.Ref(tile), h.Type("button"), h.Attr("data-fit", fit), h.Aria("haspopup", "dialog"), h.BindAttr("aria-label", func(t *rx.Track) string {
			if caption != "" {
				return caption
			}
			if alt != "" {
				return alt
			}
			return kit.Msg("wg.gallery.open").Resolve(ctx)
		}), h.DisabledIf(o.Disabled), h.Click(func() {
			viewer.openFrom(i, tile)
			if o.OnOpen != nil {
				o.OnOpen(i)
			}
		})}
		thumbItems = append(thumbItems, galleryImage(ctx, img, fit))
		if !img.Caption.Zero() {
			thumbItems = append(thumbItems, h.Span(imageGalleryCaption.Sheet(), h.T(caption)))
		}
		items = append(items, h.Button(thumbItems...))
	}
	if count == 0 {
		items = append(items, h.P(h.T(kit.Msg("wg.gallery.empty").Resolve(ctx))))
	}
	items = append(items, hint(ctx, o.Common, id))
	return o.Themed(h.Div(h.Div(items...), viewer.Node(ctx)), true)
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

// galleryImage is the picture of a tile. A picture from the device that is not
// there yet, or has only a Load, leaves an empty box of the same size.
func galleryImage(ctx context.Context, img GalleryImage, fit string) h.Node {
	alt := galleryText(ctx, img.Alt)
	src := img.Src
	if img.Thumb != "" {
		src = img.Thumb
	}
	switch {
	case img.ThumbPreview != nil:
		return h.Key(img.ThumbPreview, func(ctx context.Context, p h.PreviewURL) h.Node {
			if p.IsZero() {
				return h.Div(imageGalleryMedia.Sheet(), h.Aria("busy", "true"))
			}
			return galleryMedia(ctx, fit, func(items ...h.Item) h.Node {
				return h.ImagePreview(p, alt, h.ImageSize(img.Width, img.Height), h.ImageItems(items...))
			})
		})
	case src == "" && img.Load != nil:
		return h.Div(imageGalleryMedia.Sheet())
	}
	return galleryMedia(ctx, fit, func(items ...h.Item) h.Node {
		return h.Image(src, alt, h.ImageSize(img.Width, img.Height), h.ImageWidths(img.Widths...), h.ImageSizes(img.Sizes), h.ImageItems(items...))
	})
}

// galleryMedia pairs a thumbnail with the text that replaces it when it fails.
func galleryMedia(ctx context.Context, fit string, picture func(items ...h.Item) h.Node) h.Node {
	broken := rx.New(false)
	return h.Div(picture(imageGalleryMedia.Sheet(), h.Attr("data-fit", fit), h.HiddenIf(broken.Get), h.On("error", func(h.Event) { broken.Set(true) })), galleryFailure(ctx, broken.Get))
}

func (o ImageGalleryOpts) problems() []string {
	for i, img := range o.Images {
		if img.Load != nil && img.ThumbPreview == nil && img.Thumb == "" && img.Src == "" {
			return []string{"Images[" + strconv.Itoa(i) + "] has a Load and nothing to show in the grid: set ThumbPreview or Thumb"}
		}
	}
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
