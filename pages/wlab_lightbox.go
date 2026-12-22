package pages

import (
	"context"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
	"github.com/monstercameron/GoWebFrameWidgets/widgets"
)

// lightboxLab demonstrates the viewer from a row of triggers, the way an article uses it.
func lightboxLab() *lab {
	params := []*param{
		choose("images", "Images", "3", "1", "2", "3", "4"),
		choose("preload", "Preload", "default", "default", "none", "2"),
		toggle("loop", "Loop", false),
		toggle("load", "Images[0].Load", false),
		flagParam("noSwipe", "NoSwipe", false, true).in("behaviour"),
	}
	return widgetLab("overlay", "lightbox", "Lightbox", events(params, "OnChange", "OnToggle"),
		func(ctx context.Context, l *lab) h.Node {
			o := widgets.LightboxOpts{Common: demo(l), Images: lightboxFixture(l.num("images")), Loop: l.b("loop"), NoSwipe: l.b("noSwipe"),
				Preload: lightboxPreload(l.s("preload"))}
			var picker h.Item = h.None()
			if l.b("load") {
				picture := newDevicePicture(ctx)
				picker = picture.field(ctx, "lab-lightbox-file")
				o.Images[0].Src, o.Images[0].Load = "", picture.load
			}
			if l.b("onChange") {
				o.OnChange = func(index int) { l.logf("OnChange(" + strconv.Itoa(index) + ")") }
			}
			if l.b("onToggle") {
				o.OnToggle = func(open bool) { l.logf("OnToggle(" + strconv.FormatBool(open) + ")") }
			}
			viewer := widgets.NewLightbox(ctx, o)
			triggers := []h.Item{kit.Button(ctx, kit.ButtonOpts{Common: demo(l), Label: kit.Lit("Open the pictures"), Variant: kit.Secondary, OnClick: func() { viewer.Open(0) }})}
			for i := range o.Images {
				triggers = append(triggers, viewer.Trigger(i, h.T("Picture "+strconv.Itoa(i+1))))
			}
			return wide(h.Div(ds.ColStack, picker, h.Div(lightboxTriggers.Sheet(), h.Div(triggers...))), viewer.Node(ctx))
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			count, _ := strconv.Atoi(l.sT(t, "images"))
			g.add("Images", lightboxSource(count, l.bT(t, "load")))
			g.from("preload", "Preload", map[string]string{"none": "-1", "2": "2"})
			g.yes("loop", "Loop")
			g.yes("noSwipe", "NoSwipe")
			g.on("OnChange", "func(index int) { /* the current picture changed */ }")
			g.on("OnToggle", "func(open bool) { /* the viewer was shown or hidden */ }")
			before := ""
			if l.bT(t, "load") {
				before = deviceFileCode + deviceLoadCode + "\n"
			}
			return before + "viewer := " + g.render("widgets.NewLightbox(ctx, widgets.LightboxOpts") + "\n\n// Once per page, anywhere in the body:\nviewer.Node(ctx)\n\n// Any element can open a picture, and a link keeps working before the client loads:\nviewer.Trigger(0, h.T(\"First picture\"))\n\n// Or from code:\n// viewer.Open(0)\n// viewer.Close()"
		})
}

// lightboxFixture is the first count sample pictures, with captions.
func lightboxFixture(count int) []widgets.LightboxImage {
	items := imageGalleryFixture(count, false)
	out := make([]widgets.LightboxImage, len(items))
	for i, item := range items {
		out[i] = widgets.LightboxImage{Src: item.Src, Alt: item.Alt, Caption: item.Caption, Width: item.Width, Height: item.Height}
	}
	return out
}

// lightboxSource writes the fixture as the Go literal a reader would type.
func lightboxSource(count int, load bool) string {
	items := lightboxFixture(count)
	out := "[]widgets.LightboxImage{\n"
	for i, item := range items {
		source := "Src: " + strconv.Quote(item.Src)
		if load && i == 0 {
			source = "Load: load"
		}
		out += "\t{" + source + ", Alt: kit.Lit(" + strconv.Quote(item.Alt.Resolve(context.Background())) + "), Caption: kit.Lit(" + strconv.Quote(item.Caption.Resolve(context.Background())) + "), Width: 1200, Height: 800},\n"
	}
	return out + "}"
}

// lightboxPreload maps the lab's choice to Preload: zero is the default.
func lightboxPreload(choice string) int {
	switch choice {
	case "none":
		return -1
	case "2":
		return 2
	}
	return 0
}

// LightboxRef lists every Lightbox option for a standalone reference.
func LightboxRef() []refRow {
	return []refRow{
		{"Images", "[]widgets.LightboxImage", "empty", "Src, Thumb, SrcSet, Alt, Caption, Width and Height for each picture. Alt is required. A picture on the person's device has a Load (func(context.Context) (h.PreviewURL, error)) instead of Src, called when the picture is shown or preloaded, and optionally a ThumbPreview (rx.Getter[h.PreviewURL]) instead of Thumb. The viewer revokes a URL made in the context Load is given. The server needs app.WithImagePreviews().", "images"},
		{"Index", "*rx.Signal[int]", "nil (0)", "Current picture. The viewer's own buttons and keys write to it.", ""},
		{"Open", "*rx.Signal[bool]", "nil (closed)", "Whether the viewer is shown. Set it to open or close from code.", ""},
		{"NoSwipe", "bool", "false", "Turns off swiping between pictures. The buttons and keys still move between them.", "noSwipe"},
		{"Preload", "int", "1", "Neighbours on each side loaded once the current picture has loaded. Zero is the default of 1; a negative number loads none.", "preload"},
		{"Loop", "bool", "false", "Next on the last picture goes to the first, and Previous on the first goes to the last.", "loop"},
		{"OnChange", "func(int)", "nil", "The current picture changed, with its zero-based index.", "onChange"},
		{"OnToggle", "func(bool)", "nil", "The viewer was shown (true) or hidden (false).", "onToggle"},
	}
}

// lightboxTriggers lays the demo's triggers out in a row that wraps.
var lightboxTriggers = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("display: flex; flex-wrap: wrap; gap: var(--fw-space-sm); align-items: center"))
}}
