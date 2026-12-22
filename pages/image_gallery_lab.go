package pages

import (
	"context"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
	"github.com/monstercameron/GoWebFrameWidgets/widgets"
)

func imageGalleryLab() *lab {
	params := []*param{
		content("label", "Label", "Field notes"),
		choose("images", "Images", "4", "0", "1", "4"),
		choose("columns", "Columns", "", "", "compact", "roomy"),
		choose("gap", "Gap", "sm", "none", "xs", "sm", "md", "lg", "xl"),
		choose("fit", "Fit", "cover", "cover", "contain"),
		toggle("longCaptions", "Long captions", false),
	}
	params[2].opts[0].Label = kit.Lit("default")
	return widgetLab("data", "imagegallery", "ImageGallery", events(params, "OnOpen", "OnChange", "OnClose"),
		func(ctx context.Context, l *lab) h.Node {
			o := widgets.ImageGalleryOpts{Common: demo(l), Label: l.text("label"), Images: imageGalleryFixture(l.num("images"), l.b("longCaptions")),
				Columns: widgets.GalleryColumns(l.s("columns")), Gap: gapFromLab(l.s("gap")), Fit: widgets.GalleryFit(l.enum("fit", "cover"))}
			if l.b("onOpen") {
				o.OnOpen = func(index int) { l.logf("OnOpen(" + strconv.Itoa(index) + ")") }
			}
			if l.b("onChange") {
				o.OnChange = func(index int) { l.logf("OnChange(" + strconv.Itoa(index) + ")") }
			}
			if l.b("onClose") {
				o.OnClose = func() { l.logf("OnClose()") }
			}
			return wide(widgets.ImageGallery(ctx, o))
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.str("label", "Label")
			count, _ := strconv.Atoi(l.sT(t, "images"))
			g.add("Images", imageGallerySource(count, l.bT(t, "longCaptions")))
			g.from("columns", "Columns", map[string]string{"compact": "widgets.GalleryColumnsCompact", "roomy": "widgets.GalleryColumnsRoomy"})
			g.from("gap", "Gap", map[string]string{"none": "widgets.GapNone", "xs": "widgets.GapXS", "sm": "widgets.GapSM", "md": "widgets.GapMD", "lg": "widgets.GapLG", "xl": "widgets.GapXL"})
			g.from("fit", "Fit", map[string]string{"contain": "widgets.GalleryFitContain"})
			g.on("OnOpen", "func(index int) { /* thumbnail opened */ }")
			g.on("OnChange", "func(index int) { /* selected image changed */ }")
			g.on("OnClose", "func() { /* viewer closed */ }")
			return g.call("ImageGallery", "ImageGalleryOpts")
		})
}

func imageGalleryFixture(count int, long bool) []widgets.GalleryImage {
	if count < 0 {
		count = 0
	}
	if count > 4 {
		count = 4
	}
	items := make([]widgets.GalleryImage, count)
	for i := range items {
		caption := []string{"Coastal path at first light", "A quiet line through the pines", "Stone detail from the north wall", "The last light across the valley"}[i]
		if long {
			caption += ". A longer field note checks that the thumbnail can wrap freely and the viewer keeps the full description readable at narrow widths and high zoom."
		}
		items[i] = widgets.GalleryImage{Src: imageGallerySample(i), Alt: kit.Lit("Landscape study " + strconv.Itoa(i+1)), Caption: kit.Lit(caption), Width: 1200, Height: 800,
			Sizes: "100vw"}
	}
	return items
}

func imageGallerySample(index int) string {
	return "/image-gallery/landscape-0" + strconv.Itoa(index+1) + ".svg"
}

func imageGallerySource(count int, long bool) string {
	items := imageGalleryFixture(count, long)
	var out string
	out += "[]widgets.GalleryImage{\n"
	for _, item := range items {
		out += "\t{Src: " + strconv.Quote(item.Src) + ", Alt: kit.Lit(" + strconv.Quote(item.Alt.Resolve(context.Background())) + "), Caption: kit.Lit(" + strconv.Quote(item.Caption.Resolve(context.Background())) + "), Width: 1200, Height: 800, Sizes: \"100vw\"},\n"
	}
	out += "}"
	return out
}

// ImageGalleryRef lists every ImageGallery option for a standalone reference.
func ImageGalleryRef() []refRow {
	return []refRow{
		{"Label", "kit.Text", "Image gallery", "Names the group of thumbnails. The gallery is a group, not a landmark, so two on a page may share a name.", "label"},
		{"Images", "[]widgets.GalleryImage", "empty", "Src, Alt, Caption, intrinsic Width and Height, responsive Widths and Sizes.", "images"},
		{"Columns", "widgets.GalleryColumns", "GalleryColumnsDefault", "Default, GalleryColumnsCompact or GalleryColumnsRoomy thumbnail density.", "columns"},
		{"Gap", "widgets.Gap", "GapSM", "GapNone, GapXS, GapSM, GapMD, GapLG or GapXL token spacing between thumbnails.", "gap"},
		{"Fit", "widgets.GalleryFit", "GalleryFitCover", "GalleryFitCover or GalleryFitContain.", "fit"},
		{"Selected", "*rx.Signal[int]", "nil (0)", "Controlled selected image index; user changes write to the signal.", ""},
		{"Open", "*rx.Signal[bool]", "nil (closed)", "Controlled lightbox visibility.", ""},
		{"OnOpen", "func(int)", "nil", "A thumbnail opened the lightbox, with its zero-based index.", "onOpen"},
		{"OnChange", "func(int)", "nil", "The selected image changed, with its zero-based index.", "onChange"},
		{"OnClose", "func()", "nil", "The lightbox closed.", "onClose"},
	}
}
