//go:build js && wasm

// Command images renders the pages the picture checks use: two galleries of
// ordinary files, and pictures that are only on the device, which the test page
// hands out through window.openPicture as promises of a Blob.
package main

import (
	"context"
	"errors"
	"maps"
	"strconv"
	"syscall/js"

	"github.com/monstercameron/GoWebFrameWerks/app"
	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/router"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
	"github.com/monstercameron/GoWebFrameWidgets/widgets"
)

// blob is a stored picture. An application's own store returns something like it.
type blob struct{ value js.Value }

func (b blob) JSBlob() (any, bool) { return b.value, true }

// openPicture waits for the test page to hand out picture name. It returns only
// when the promise settles, whatever happens to ctx, as a slow store may.
func openPicture(name string) (blob, error) {
	type result struct {
		blob blob
		err  error
	}
	done := make(chan result, 1)
	ok := js.FuncOf(func(_ js.Value, args []js.Value) any { done <- result{blob: blob{args[0]}}; return nil })
	failed := js.FuncOf(func(_ js.Value, args []js.Value) any { done <- result{err: errors.New(args[0].String())}; return nil })
	defer ok.Release()
	defer failed.Release()
	js.Global().Call("openPicture", name).Call("then", ok, failed)
	r := <-done
	return r.blob, r.err
}

// ground paints the page in the colours of the mode it shows.
var ground = ds.Lazy{Build: func() css.Sheet { return css.Style(css.Decls("background: var(--fw-bg); color: var(--fw-fg)")) }}

func receipt(i int) widgets.GalleryImage {
	n := strconv.Itoa(i + 1)
	return widgets.GalleryImage{Alt: kit.Lit("Receipt " + n), Caption: kit.Lit("Receipt from day " + n), Width: 600, Height: 900,
		Load: func(ctx context.Context) (h.PreviewURL, error) {
			b, err := openPicture("full-" + strconv.Itoa(i))
			if err != nil {
				return h.PreviewURL{}, err
			}
			return h.NewPreviewURL(ctx, b), nil
		}}
}

func main() {
	theme := rx.New("light")
	shell := func(ctx context.Context, body ...h.Item) h.Node {
		return h.Div(h.BindAttr("data-theme", theme.Get), ground.Sheet(), h.Main(append([]h.Item{h.ID("main"), ds.Page(), ds.ColStack}, body...)...), h.Div(h.ID("modal-root")))
	}
	js.Global().Set("setTheme", js.FuncOf(func(_ js.Value, args []js.Value) any { theme.Set(args[0].String()); return nil }))
	mux := router.New(router.WithHashMode())
	mux.HandleIndex(func(ctx context.Context, _ *router.Context) h.Node {
		files := []widgets.GalleryImage{
			{Src: "/full/tall.svg", Alt: kit.Lit("A tall picture"), Width: 600, Height: 1200},
			{Src: "/full/wide.svg", Alt: kit.Lit("A wide picture"), Caption: kit.Lit("The wide one"), Width: 1600, Height: 800},
			{Src: "/missing.svg", Alt: kit.Lit("A lost picture"), Width: 600, Height: 600},
		}
		return shell(ctx, h.H1(h.T("Field notes")),
			widgets.ImageGallery(ctx, widgets.ImageGalleryOpts{Common: kit.Common{ID: "first"}, Images: files}),
			widgets.ImageGallery(ctx, widgets.ImageGalleryOpts{Common: kit.Common{ID: "second"}, Images: files[:2], Fit: widgets.GalleryFitContain}))
	})
	mux.Handle("/device", func(ctx context.Context, _ *router.Context) h.Node {
		file := rx.New("")
		picture := rx.New(h.PreviewURL{})
		// The effect's scope owns the URL, so another file revokes the last one.
		rx.Effect(ctx, func(ctx context.Context, t *rx.Track) {
			var url h.PreviewURL
			if name := file.Get(t); name != "" {
				url = h.NewPreviewURL(ctx, blob{js.Global().Call("pictureBlob", name)})
			}
			picture.Set(url)
		})
		images := make([]widgets.GalleryImage, 4)
		for i := range images {
			images[i] = receipt(i)
			images[i].ThumbPreview = picture.Get
		}
		choose := func(id, label, name string) h.Node {
			return kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: id}, Label: kit.Lit(label), OnClick: func() { file.Set(name) }})
		}
		viewer := widgets.NewLightbox(ctx, widgets.LightboxOpts{Images: []widgets.LightboxImage{{Alt: images[0].Alt, Width: 600, Height: 900, Load: images[0].Load}}})
		return shell(ctx, h.H1(h.T("Receipts")),
			h.Div(ds.RowWrap, choose("choose", "Choose a picture", "wide"), choose("other", "Choose another", "tall"), choose("bad", "Choose a file that is not a picture", "bad"), choose("remove", "Remove", ""),
				kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: "to-arabic"}, Label: kit.Lit("Arabic"), OnClick: func() { i18n.SetLocale(ctx, "ar") }})),
			kit.Image(ctx, kit.ImageOpts{Common: kit.Common{ID: "natural"}, Preview: picture.Get, Alt: kit.Lit("Receipt"), Width: 800, Height: 400}),
			kit.Image(ctx, kit.ImageOpts{Common: kit.Common{ID: "crop"}, Preview: picture.Get, Alt: kit.Lit("Receipt, cropped"), Width: 800, Height: 400, Aspect: kit.ImageAspect16x9}),
			widgets.ImageGallery(ctx, widgets.ImageGalleryOpts{Common: kit.Common{ID: "receipts"}, Label: kit.Lit("Receipts"), Images: images}),
			h.P(viewer.Trigger(0, h.ID("single"), h.T("See the first receipt"))), viewer.Node(ctx))
	})
	b := i18n.NewBundle("en")
	for _, locale := range []string{"en", "ar"} {
		catalog := maps.Clone(kit.Catalog(locale))
		maps.Copy(catalog, widgets.Catalog(locale))
		b.AddCatalog(locale, i18n.Catalog{Messages: catalog, Plurals: kit.Plurals(locale)})
	}
	if err := app.New(mux, app.WithGlobalCSS(ds.Globals()...), app.WithI18n(i18n.Config{DefaultLocale: "en", Supported: []string{"en", "ar"}, Bundle: b})).Mount("#app"); err != nil {
		println(err.Error())
	}
}
