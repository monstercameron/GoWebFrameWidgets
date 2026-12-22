package pages

import (
	"context"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// imageAspectCode maps a lab choice to its kit.ImageAspect constant.
var imageAspectCode = map[string]string{
	"square": "kit.ImageAspectSquare", "4-3": "kit.ImageAspect4x3", "3-2": "kit.ImageAspect3x2",
	"16-9": "kit.ImageAspect16x9", "16-10": "kit.ImageAspect16x10",
}

// imageLab shows a light and a dark picture from public/. Both are lazy, so the
// one that is hidden is never downloaded; the event log shows when the shown
// one loads or fails.
func imageLab() *lab {
	return newLab("image", "Image", []*param{
		textParam("src", "Src", "/image-gallery/landscape-01.svg", true).in("content"),
		flagParam("preview", "Preview", false, true).in("content"),
		textParam("darkSrc", "DarkSrc", "/image-gallery/landscape-02.svg", true).in("content"),
		textParam("narrowSrc", "NarrowSrc", "", true).in("content"),
		textParam("alt", "Alt", "Coastal ridge at morning", false).in("content"),
		flagParam("decorative", "Decorative", false, true).in("content"),
		choiceParam("width", "Width", "800", true, "400", "800", "1200").in("appearance"),
		choiceParam("height", "Height", "600", true, "300", "600", "800").in("appearance"),
		choiceParam("aspect", "Aspect", "", true, "", "square", "4-3", "3-2", "16-9", "16-10").in("appearance"),
		choiceParam("fit", "Fit", "", true, "", "cover", "contain").in("appearance"),
		choiceParam("position", "Position", "", true, "", "center", "top").in("appearance"),
		flagParam("priority", "Priority", false, true).in("behaviour"),
		flagParam("dimInDark", "DimInDark", false, true).in("appearance"),
		callback("onLoad", "OnLoad"),
		callback("onError", "OnError"),
		browser(onClick, true), browser(onPointer, false),
	}, func(ctx context.Context, l *lab) h.Node {
		o := kit.ImageOpts{
			Common:     l.common(),
			Src:        l.s("src"),
			DarkSrc:    l.s("darkSrc"),
			NarrowSrc:  l.s("narrowSrc"),
			Alt:        l.text("alt"),
			Decorative: l.b("decorative"),
			Width:      l.num("width"),
			Height:     l.num("height"),
			Aspect:     kit.ImageAspect(l.s("aspect")),
			Fit:        kit.ImageFit(l.s("fit")),
			Position:   kit.ImagePosition(l.s("position")),
			Priority:   l.b("priority"),
			DimInDark:  l.b("dimInDark"),
		}
		if l.b("onLoad") {
			o.OnLoad = func() { l.logf("OnLoad()") }
		}
		if l.b("onError") {
			o.OnError = func() { l.logf("OnError()") }
		}
		if !l.b("preview") {
			return kit.Image(ctx, o)
		}
		picture := newDevicePicture(ctx)
		o.Src, o.DarkSrc, o.NarrowSrc, o.Priority, o.Preview = "", "", "", false, picture.url.Get
		return h.Div(ds.ColStack, picture.field(ctx, "lab-image-file"), kit.Image(ctx, o))
	}, func(t *rx.Track, l *lab) string {
		g := &literal{}
		g.add("Common", l.commonCode(t))
		preview := l.bT(t, "preview")
		if preview {
			g.add("Preview", "picture.Get")
		} else {
			l.imageSources(t, g)
		}
		if l.bT(t, "decorative") {
			g.add("Decorative", "true")
		} else {
			g.add("Alt", quote(l.sT(t, "alt")))
		}
		g.add("Width", l.sT(t, "width"))
		g.add("Height", l.sT(t, "height"))
		if a := l.sT(t, "aspect"); a != "" {
			g.add("Aspect", imageAspectCode[a])
		}
		switch l.sT(t, "fit") {
		case "cover":
			g.add("Fit", "kit.ImageFitCover")
		case "contain":
			g.add("Fit", "kit.ImageFitContain")
		}
		switch l.sT(t, "position") {
		case "center":
			g.add("Position", "kit.ImagePositionCenter")
		case "top":
			g.add("Position", "kit.ImagePositionTop")
		}
		if l.bT(t, "priority") && !preview {
			g.add("Priority", "true")
		}
		if l.bT(t, "dimInDark") {
			g.add("DimInDark", "true")
		}
		l.addCallback(t, g, "onLoad", "OnLoad", "func() { /* the picture loaded */ }")
		l.addCallback(t, g, "onError", "OnError", "func() { /* the picture failed */ }")
		code := g.render("kit.Image(ctx, kit.ImageOpts")
		if preview {
			return deviceFileCode + devicePictureCode + "\n" + code
		}
		return code
	})
}

// imageSources adds the addresses of the pictures to the generated code.
func (l *lab) imageSources(t *rx.Track, g *literal) {
	g.add("Src", strconv.Quote(l.sT(t, "src")))
	if d := l.sT(t, "darkSrc"); d != "" {
		g.add("DarkSrc", strconv.Quote(d))
	}
	if n := l.sT(t, "narrowSrc"); n != "" {
		g.add("NarrowSrc", strconv.Quote(n))
	}
}
