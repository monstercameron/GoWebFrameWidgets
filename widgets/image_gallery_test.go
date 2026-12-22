//go:build !js || !wasm

package widgets

import (
	"context"
	"reflect"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/app"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/router"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func TestImageGalleryResponsiveMediaAndCaptions(t *testing.T) {
	dom := mountImageGallery(t, func(ctx context.Context) h.Node {
		return ImageGallery(ctx, ImageGalleryOpts{Label: kit.Lit("Field notes"), Images: []GalleryImage{{
			Src: "/landscape.jpg", Alt: kit.Lit("Mountain ridge"), Caption: kit.Lit("A caption long enough to wrap without widening the gallery"),
			Width: 1200, Height: 800, Widths: []int{320, 640, 1200}, Sizes: "100vw",
		}}})
	})
	images := dom.QueryAll("[alt]")
	if len(images) != 1 {
		t.Fatalf("thumbnail images = %d, want 1", len(images))
	}
	if got, _ := images[0].Attr("srcset"); !strings.Contains(got, "320w") || !strings.Contains(got, "1200w") {
		t.Errorf("responsive srcset = %q, want 320w and 1200w candidates", got)
	}
	if got := dom.QueryAll("figcaption"); len(got) != 0 {
		t.Errorf("closed lightbox rendered %d figure captions, want none", len(got))
	}
	buttons := dom.QueryAll("button")
	if len(buttons) != 1 {
		t.Fatalf("thumbnail buttons = %d, want 1", len(buttons))
	}
	buttons[0].Click()
	dom.Flush()
	if got := dom.QueryAll("figcaption"); len(got) != 1 || !strings.Contains(got[0].Text(), "caption long enough") {
		t.Fatalf("lightbox caption = %v, want the full long caption", got)
	}
}

func TestImageGalleryBrokenMediaShowsAccessibleFallback(t *testing.T) {
	dom := mountImageGallery(t, func(ctx context.Context) h.Node {
		return ImageGallery(ctx, ImageGalleryOpts{Images: []GalleryImage{{Src: "/missing.jpg", Alt: kit.Lit("Missing field photo")}}})
	})
	image := dom.QueryAll("img")[0]
	if _, hidden := image.Attr("hidden"); hidden {
		t.Fatal("loaded image starts hidden")
	}
	if !dispatchGalleryImageError(t, image) {
		t.Fatal("testkit could not dispatch an image error event")
	}
	if _, hidden := image.Attr("hidden"); !hidden {
		t.Error("failed image remains visible")
	}
	fallback := dom.QueryAll(`[role="img"]`)
	if len(fallback) != 1 || !strings.Contains(fallback[0].Text(), "could not be loaded") {
		t.Fatalf("accessible image fallback = %v, want the failure message", fallback)
	}
	if _, hidden := fallback[0].Attr("hidden"); hidden {
		t.Error("failure fallback remains hidden")
	}
}

// TestKit exposes DispatchEvent with an internal event snapshot type. Resolve
// its zero value at runtime so this test can exercise the public event path
// without importing the framework's internal package.
func dispatchGalleryImageError(t *testing.T, image *testkit.TestEl) bool {
	t.Helper()
	dispatch := reflect.ValueOf(image).MethodByName("DispatchEvent")
	if !dispatch.IsValid() || dispatch.Type().NumIn() != 2 || dispatch.Type().In(0).Kind() != reflect.String {
		return false
	}
	dispatch.Call([]reflect.Value{reflect.ValueOf("error"), reflect.Zero(dispatch.Type().In(1))})
	return true
}

func TestImageGalleryNavigationAndFocusReturn(t *testing.T) {
	opened, changed, closed := -1, -1, 0
	dom := mountImageGallery(t, func(ctx context.Context) h.Node {
		return ImageGallery(ctx, ImageGalleryOpts{Images: []GalleryImage{
			{Src: "/one.jpg", Alt: kit.Lit("One"), Caption: kit.Lit("First")},
			{Src: "/two.jpg", Alt: kit.Lit("Two"), Caption: kit.Lit("Second")},
		}, OnOpen: func(i int) { opened = i }, OnChange: func(i int) { changed = i }, OnClose: func() { closed++ }})
	})
	thumb := dom.QueryAll("button")[1]
	thumbID, _ := thumb.Attr("id")
	user := testkit.NewUser(dom.Env())
	user.Click(thumb)
	dom.Flush()
	if opened != 1 {
		t.Fatalf("opened index = %d, want 1", opened)
	}
	if got := dom.FocusedID(); got == "" {
		t.Fatal("lightbox did not focus a control when it opened")
	}
	close := dom.ByRole("button", "Close image viewer")
	if close == nil {
		t.Fatal("lightbox close button was not found")
	}
	close.KeyDown("ArrowRight")
	dom.Flush()
	if changed != 0 || !strings.Contains(dom.QueryAll("figcaption")[0].Text(), "First") {
		t.Fatalf("wrapped selection = %d, caption %q; want index 0 and First", changed, dom.QueryAll("figcaption")[0].Text())
	}
	dom.QueryAll(`[role="dialog"]`)[0].KeyDown("Escape")
	dom.Flush()
	if closed != 1 {
		t.Fatalf("close events = %d, want 1", closed)
	}
	if got := dom.FocusedID(); got != thumbID {
		t.Fatalf("focus after close = %q, want opener %q", got, thumbID)
	}
}

func TestImageGalleryControlledStateAndSafeSource(t *testing.T) {
	selected, open := rx.New(0), rx.New(false)
	dom := mountImageGallery(t, func(ctx context.Context) h.Node {
		return ImageGallery(ctx, ImageGalleryOpts{Selected: selected, Open: open, Images: []GalleryImage{{Src: "javascript:blocked", Alt: kit.Lit("Unavailable"), Caption: kit.Lit("Record")}}})
	})
	if got := dom.QueryAll("[alt]"); len(got) != 1 {
		t.Fatalf("safe image count = %d, want one sanitized image element", len(got))
	} else if src, _ := got[0].Attr("src"); src != "about:blank" {
		t.Errorf("unsafe image source = %q, want about:blank", src)
	}
	dom.QueryAll("button")[0].Click()
	dom.Flush()
	if !open.Peek() || selected.Peek() != 0 {
		t.Fatalf("controlled state = (%t, %d), want (true, 0)", open.Peek(), selected.Peek())
	}
	if got := dom.QueryAll(`[role="dialog"]`); len(got) != 1 {
		t.Fatalf("dialog count = %d, want 1", len(got))
	}
}

func TestImageGalleryCatalogCoversEveryLocale(t *testing.T) {
	keys := []string{"wg.gallery.label", "wg.gallery.title", "wg.gallery.close", "wg.gallery.failed", "wg.gallery.empty", "wg.gallery.position", "wg.gallery.previous", "wg.gallery.next", "wg.gallery.open"}
	for _, locale := range []string{"en", "es", "ar"} {
		catalog := ImageGalleryCatalog(locale)
		for _, key := range keys {
			if catalog[key] == "" {
				t.Errorf("%s catalogue missing %s", locale, key)
			}
		}
	}
}

func TestImageGalleryCommonAriaLabelOverridesLabel(t *testing.T) {
	dom := mountImageGallery(t, func(ctx context.Context) h.Node {
		return ImageGallery(ctx, ImageGalleryOpts{Common: kit.Common{AriaLabel: kit.Lit("Survey photographs")}, Label: kit.Lit("Field notes")})
	})
	if dom.ByRole("group", "Survey photographs") == nil {
		t.Fatal("Common.AriaLabel did not name the gallery group")
	}
}

func mountImageGallery(t *testing.T, render func(context.Context) h.Node) *testkit.TestDOM {
	t.Helper()
	return testkit.Mount(t, func(ctx context.Context) h.Node {
		return h.Div(h.ID("modal-root"), render(ctx))
	})
}

func TestImageGallerySSRHydration(t *testing.T) {
	mux := router.New()
	mux.Handle("/", func(ctx context.Context, _ *router.Context) h.Node {
		return ImageGallery(ctx, ImageGalleryOpts{Common: kit.Common{ID: "field-gallery"}, Label: kit.Lit("Field notes"), Open: rx.New(true), Images: []GalleryImage{
			{Src: "/image-gallery/landscape-01.svg", Alt: kit.Lit("Coastal ridge"), Caption: kit.Lit("Morning survey")},
			{Src: "/image-gallery/landscape-02.svg", Alt: kit.Lit("Pine valley"), Caption: kit.Lit("North trail")},
		}})
	})
	application := app.New(mux, app.WithPortalSlots("modal-root"))
	ssr := testkit.RenderSSR(t, application, "/")
	if !strings.Contains(ssr.HTML, `aria-label="Field notes"`) || !strings.Contains(ssr.HTML, `alt="Coastal ridge"`) {
		t.Fatalf("SSR gallery missing its name or image alt text: %s", ssr.HTML)
	}
	dom := testkit.RoundTripHydrate(t, application, "/")
	if dom.ByRole("group", "Field notes") == nil {
		t.Fatal("hydrated gallery group was not found")
	}
	if dom.ByRole("dialog", "Image viewer") == nil {
		t.Fatal("hydrated lightbox dialog was not found")
	}
	for _, id := range []string{"field-gallery-thumb-0", "field-gallery-thumb-1"} {
		if got := dom.QueryAll("#" + id); len(got) != 1 {
			t.Errorf("hydrated thumbnail %s count = %d, want 1", id, len(got))
		}
	}
}

// The default Fit is the empty string, which must still crop: a thumbnail whose
// object-fit is not set is stretched to its box.
func TestImageGalleryFitReachesTheThumbnail(t *testing.T) {
	for _, tc := range []struct {
		name string
		fit  GalleryFit
		want string
	}{
		{"default", "", "cover"},
		{"cover", GalleryFitCover, "cover"},
		{"contain", GalleryFitContain, "contain"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dom := mountImageGallery(t, func(ctx context.Context) h.Node {
				return ImageGallery(ctx, ImageGalleryOpts{Fit: tc.fit, Images: []GalleryImage{{Src: "/a.jpg", Alt: kit.Lit("Survey")}}})
			})
			if got, _ := dom.QueryAll("img")[0].Attr("data-fit"); got != tc.want {
				t.Errorf("data-fit: got %q, want %q", got, tc.want)
			}
		})
	}
	var sheet strings.Builder
	for _, entry := range imageGalleryMedia.Sheet().StyleEntries() {
		sheet.WriteString(strings.ReplaceAll(entry.CSS, " ", ""))
	}
	for _, want := range []string{"object-fit:cover", `[data-fit="contain"]`, "object-fit:contain"} {
		if !strings.Contains(sheet.String(), want) {
			t.Errorf("thumbnail rules: got %s, want %s", sheet.String(), want)
		}
	}
}

// Src is the grid's picture when there is no Thumb, also beside a Load.
func TestImageGalleryDoesNotCallTheGridSourceIgnored(t *testing.T) {
	if !ds.Dev {
		t.Skip("production builds do not warn")
	}
	var warnings []string
	t.Cleanup(ds.SetWarnSink(func(s string) { warnings = append(warnings, s) }))
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return ImageGallery(ctx, ImageGalleryOpts{Images: []GalleryImage{{Src: "/small.jpg", Alt: kit.Lit("Receipt"),
			Load: func(context.Context) (h.PreviewURL, error) { return h.PreviewURL{}, nil }}}})
	})
	if got, _ := dom.QueryAll("img")[0].Attr("src"); got != "/small.jpg" {
		t.Errorf("grid picture: got src %q, want /small.jpg", got)
	}
	for _, got := range warnings {
		if strings.Contains(got, "ignored") {
			t.Errorf("got warning %q, want none about Src, which the grid shows", got)
		}
	}
}
