package kit

import (
	"context"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
)

// ImageAspect is a crop box named after a --fw-ratio-* token. The zero value
// keeps the picture's own proportions, taken from Width and Height.
type ImageAspect string

// The crop boxes an Image can take.
const (
	ImageAspectSquare ImageAspect = "square" // --fw-ratio-square
	ImageAspect4x3    ImageAspect = "4-3"    // --fw-ratio-4-3
	ImageAspect3x2    ImageAspect = "3-2"    // --fw-ratio-3-2
	ImageAspect16x9   ImageAspect = "16-9"   // --fw-ratio-16-9
	ImageAspect16x10  ImageAspect = "16-10"  // --fw-ratio-16-10
)

// ImageFit says how a picture fills its Aspect box. The zero value is
// ImageFitCover, which crops the picture to fill the box.
type ImageFit string

// The fits an Image can take.
const (
	ImageFitCover   ImageFit = "cover"
	ImageFitContain ImageFit = "contain" // letterboxed, the whole picture visible
)

// ImagePosition says which part of a cropped picture stays in its box. The
// zero value is ImagePositionCenter.
type ImagePosition string

// The positions an Image can take.
const (
	ImagePositionCenter ImagePosition = "center"
	ImagePositionTop    ImagePosition = "top" // keeps the top edge, for screenshots and portraits
)

// aspectRatios maps each crop box to its token. The order is the stylesheet's.
var aspectRatios = []struct {
	aspect ImageAspect
	token  string
}{
	{ImageAspectSquare, "--fw-ratio-square"},
	{ImageAspect4x3, "--fw-ratio-4-3"},
	{ImageAspect3x2, "--fw-ratio-3-2"},
	{ImageAspect16x9, "--fw-ratio-16-9"},
	{ImageAspect16x10, "--fw-ratio-16-10"},
}

// ImageOpts parameterises Image.
//
// Common supplies Mode, Motion, Description, Attrs and ID. The frame around the
// pictures carries Motion and Attrs, so an entrance plays once whichever
// picture is showing. Size, Disabled and AriaLabel do not apply to a picture;
// its accessible name is Alt.
//
// Two pictures can stand for one image, one per colour mode. Each is an <img>
// and the one that is not showing is display:none, so a lazy picture that is
// hidden is never downloaded. The light picture is the default. Dark mode shows
// the dark one, and so does contrast mode, whose ground is black. The choice
// follows the nearest data-theme, so a Mode on the picture or a theme around
// it both work.
//
// Preview shows a picture from the person's own device, such as a file they
// chose, which has no address and so no Src. While it is zero, as it is on the
// server and until the application has read the file, the picture keeps its
// place. The application owns the URL: make it with file.PreviewURL(ctx) or
// h.NewPreviewURL(ctx, src) in a scope that lives as long as the picture, whose
// end revokes it. The default Content-Security-Policy blocks such a picture:
// pass app.WithImagePreviews() to the application's Handler, or add
// "img-src 'self' blob:" to a policy of your own.
type ImageOpts struct {
	Common
	Src           string                  // the picture; the light one when DarkSrc is set
	Preview       rx.Getter[h.PreviewURL] // a picture from the device, instead of Src and the other sources
	DarkSrc       string                  // shown in dark and contrast modes instead of Src
	NarrowSrc     string                  // shown below the md breakpoint, phones, instead of Src
	DarkNarrowSrc string                  // shown below the md breakpoint in dark modes, instead of DarkSrc
	Widths        []int                   // widths the files behind Src and DarkSrc are built at, as name-720w.ext
	Sizes         string                  // the sizes attribute for Widths, for example "(min-width: 48rem) 50vw, 100vw"
	Alt           Text                    // what the picture shows; the light and dark pictures share it
	Decorative    bool                    // the picture carries no meaning, so its alt text is empty
	Width         int                     // intrinsic width in pixels; with Height it reserves the box
	Height        int                     // intrinsic height in pixels
	Aspect        ImageAspect             // a crop box from the --fw-ratio-* tokens; zero keeps the picture's proportions
	Fit           ImageFit                // how the picture fills an Aspect box; zero crops it to fill
	Position      ImagePosition           // which part stays when cropping; zero is the centre
	Priority      bool                    // fetch now with high priority: use once per page, for the picture above the fold
	DimInDark     bool                    // darken the picture in dark mode, through --fw-filter-dim
	OnLoad        func()                  // the picture loaded
	OnError       func()                  // the picture failed to load
}

// Image shows a picture with its size reserved, loaded lazily unless Priority
// is set. A light and a dark picture switch with the colour mode, and phones
// can get a different crop. A Preview shows a picture from the device instead.
// The pictures sit in one block frame.
func Image(ctx context.Context, o ImageOpts) h.Node {
	if ds.Dev {
		warn("Image", o.Common, o.Alt, o.problems())
		if o.Priority && o.Preview == nil {
			ds.CheckPriority()
		}
	}
	id := o.ElementID(ctx, "img")
	// The key is the alt text, so the picture is rebuilt when the language or
	// a computed Alt changes.
	alt := o.Alt.Getter(ctx)
	return h.ForSlice(func(t *rx.Track) []string { return []string{alt(t)} },
		func(s string) string { return s },
		func(a, b string) bool { return a == b },
		func(ctx context.Context, _ rx.Read[string], _ rx.Read[int]) h.Node {
			return o.Themed(o.frame(ctx, id), true)
		})
}

// frame builds the block that holds the pictures, the description and the
// motion. With DarkSrc it holds the light and the dark picture.
func (o ImageOpts) frame(ctx context.Context, id string) h.Node {
	alt := o.Alt.Resolve(ctx)
	if o.Decorative {
		alt = ""
	}
	items := []h.Item{imageFrame.Sheet()}
	items = append(items, o.MotionItems()...)
	items = append(items, o.Attrs...)
	var by h.Item
	var described h.Node
	if !o.Description.Zero() {
		described, by = Description(ctx, descID(id), o.Description)
	}
	switch {
	case o.Preview != nil:
		items = append(items, h.Key(o.Preview, func(_ context.Context, p h.PreviewURL) h.Node { return o.preview(id, p, alt, by) }))
	case o.DarkSrc == "":
		items = append(items, o.variant(id, o.Src, o.NarrowSrc, "", alt, by))
	default:
		items = append(items,
			o.variant(id, o.Src, o.NarrowSrc, "light", alt, by),
			o.variant(id+"-dark", o.DarkSrc, o.DarkNarrowSrc, "dark", alt, by))
	}
	if described != nil {
		items = append(items, described)
	}
	return h.Div(items...)
}

// preview builds the picture from the device. Without a URL it is an empty
// drawing of the picture's size, which keeps the box and the name. An img
// without a source would keep them too, but browsers draw it as a broken one.
func (o ImageOpts) preview(id string, p h.PreviewURL, alt string, by h.Item) h.Node {
	items := o.pictureItems(id, "", by)
	if p.IsZero() {
		items = append(items, h.Attr("data-pending", "true"), h.Aria("busy", "true"))
		if o.Width > 0 && o.Height > 0 {
			w, ht := strconv.Itoa(o.Width), strconv.Itoa(o.Height)
			items = append(items, h.Width(w), h.Height(ht), h.ViewBox("0 0 "+w+" "+ht))
		}
		if alt == "" {
			items = append(items, h.Aria("hidden", "true"))
		} else {
			items = append(items, h.Role("img"), h.Aria("label", alt))
		}
		return h.Svg(items...)
	}
	return h.ImagePreview(p, alt, h.ImageSize(o.Width, o.Height), h.ImageItems(items...))
}

// pictureItems are the attributes and events of one img element.
func (o ImageOpts) pictureItems(id, theme string, by h.Item) []h.Item {
	items := []h.Item{h.ID(id), imageSheet.Sheet()}
	if theme != "" {
		items = append(items, h.Attr("data-image", theme))
	}
	if o.Aspect != "" {
		items = append(items, h.Attr("data-aspect", string(o.Aspect)))
	}
	if o.Fit != "" {
		items = append(items, h.Attr("data-fit", string(o.Fit)))
	}
	if o.Position != "" {
		items = append(items, h.Attr("data-position", string(o.Position)))
	}
	if o.DimInDark {
		items = append(items, h.Attr("data-dim", "true"))
	}
	if by != nil {
		items = append(items, by)
	}
	if o.OnLoad != nil {
		items = append(items, h.On("load", func(h.Event) { o.OnLoad() }))
	}
	if o.OnError != nil {
		items = append(items, h.On("error", func(h.Event) { o.OnError() }))
	}
	return items
}

// variant builds one picture. theme is "light", "dark" or empty for a picture
// that is always shown. A narrow source wraps it in a picture element.
func (o ImageOpts) variant(id, src, narrow, theme, alt string, by h.Item) h.Node {
	items := o.pictureItems(id, theme, by)
	var priority h.ImageOption
	switch {
	case o.Priority && theme == "":
		priority = h.ImagePriority()
	case o.Priority && theme == "light":
		// The dark picture is lazy and hidden, so it is never fetched; only the
		// visible one carries the hint.
		items = append(items, h.Attr("fetchpriority", "high"))
	}
	opts := []h.ImageOption{h.ImageSize(o.Width, o.Height), h.ImageWidths(o.Widths...), h.ImageSizes(o.Sizes), h.ImageItems(items...)}
	if priority != nil {
		opts = append(opts, priority)
	}
	img := h.Image(src, alt, opts...)
	if narrow == "" {
		return img
	}
	pictureItems := []h.Item{imageSheet.Sheet()}
	if theme != "" {
		pictureItems = append(pictureItems, h.Attr("data-image", theme))
	}
	return h.Picture(append(pictureItems,
		h.Source(h.Attr("media", ds.BelowMD), h.Srcset(narrow)),
		img)...)
}

// imageFrame is the block that holds the pictures of an Image.
var imageFrame = ds.Lazy{Build: func() css.Sheet { return css.Style(css.Decls("display: block")) }}

// imageSheet is the box of a picture: a block, cropped to its Aspect box when
// it has one, and shown or hidden by the colour mode it belongs to. Each rule
// is an attribute test on the picture's own element, so the nearest data-theme
// decides, not an ancestor's.
var imageSheet = ds.Lazy{Build: func() css.Sheet {
	rules := []css.Rule{css.Decls("display: block")}
	for _, r := range aspectRatios {
		rules = append(rules, css.AttrSel(`[data-aspect="`+string(r.aspect)+`"]`,
			css.Decls("aspect-ratio: var("+r.token+"); inline-size: 100%; block-size: auto; object-fit: cover")))
	}
	return css.Style(append(rules,
		css.AttrSel(`[data-image="light"]`, css.Decls("display: var(--fw-image-light-display)")),
		css.AttrSel(`[data-image="dark"]`, css.Decls("display: var(--fw-image-dark-display)")),
		css.AttrSel(`[data-dim="true"]`, css.Decls("filter: var(--fw-filter-dim)")),
		css.AttrSel(`[data-pending="true"]`, css.Decls("max-inline-size: 100%; block-size: auto; background: var(--fw-surface-elev)")),
		css.AttrSel(`[data-fit="contain"]`, css.Decls("object-fit: contain")),
		css.AttrSel(`[data-position="top"]`, css.Decls("object-position: top")),
	)...)
}}
