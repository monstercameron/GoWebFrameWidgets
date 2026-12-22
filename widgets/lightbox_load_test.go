//go:build !js || !wasm

package widgets

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
	"testing/synctest"

	"github.com/monstercameron/GoWebFrameWerks/app"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/router"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// A preview URL is always zero outside a browser, so these tests cover when Load
// is called, cancelled and reported. tests/browser/images.mjs covers the
// pictures and the life of their URLs.

// loadRecorder counts the calls of each picture's Load and keeps their contexts.
type loadRecorder struct {
	calls []int
	ctxs  []context.Context
	block chan struct{} // nil returns at once
}

func (r *loadRecorder) images(n int) []LightboxImage {
	out := make([]LightboxImage, n)
	for i := range out {
		out[i] = LightboxImage{Alt: kit.Lit("Receipt " + strconv.Itoa(i+1)), Load: func(ctx context.Context) (h.PreviewURL, error) {
			r.calls, r.ctxs = append(r.calls, i), append(r.ctxs, ctx)
			if r.block != nil {
				<-r.block // ignores ctx, as a slow store may
			}
			return h.PreviewURL{}, errors.New("not stored")
		}}
	}
	return out
}

func TestLightboxLoadRunsOnlyWhenShown(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		rec := &loadRecorder{}
		dom, viewer := lightboxFixture(t, LightboxOpts{Images: rec.images(3)})
		synctest.Wait()
		if len(rec.calls) != 0 {
			t.Fatalf("calls before opening: got %v, want none", rec.calls)
		}
		viewer.Open(1)
		dom.Flush()
		synctest.Wait()
		dom.Flush()
		if want := []int{1}; !slices.Equal(rec.calls, want) {
			t.Fatalf("calls after opening picture 2: got %v, want %v", rec.calls, want)
		}
		if got := dom.QueryAll(`[role="dialog"] figure p`); len(got) != 1 || !strings.Contains(got[0].Text(), "could not be loaded") {
			t.Errorf("a failed Load: got %v, want the failure text", got)
		}
		// Coming back to a picture that failed tries it again.
		dialog := dom.QueryAll(`[role="dialog"]`)[0]
		for _, key := range []string{"ArrowRight", "ArrowLeft"} {
			dialog.KeyDown(key)
			dom.Flush()
			synctest.Wait()
			dom.Flush()
		}
		if want := []int{1, 2, 1}; !slices.Equal(rec.calls, want) {
			t.Errorf("calls after leaving and coming back: got %v, want %v", rec.calls, want)
		}
	})
}

func TestLightboxLoadIsCancelledWhenNoLongerNeeded(t *testing.T) {
	for _, tc := range []struct {
		name  string
		leave func(*Lightbox)
	}{
		{"closed", func(l *Lightbox) { l.Close() }},
		{"moved on", func(l *Lightbox) { l.goTo(2) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				rec := &loadRecorder{block: make(chan struct{})}
				dom, viewer := lightboxFixture(t, LightboxOpts{Common: kit.Common{Motion: kit.Motion{Preset: kit.MotionNone}}, Images: rec.images(3)})
				viewer.Open(0)
				dom.Flush()
				synctest.Wait()
				if len(rec.ctxs) != 1 || rec.ctxs[0].Err() != nil {
					t.Fatalf("got %d calls, want one that is still running", len(rec.ctxs))
				}
				if got := dom.QueryAll(`[role="dialog"] figure p`); len(got) != 1 || got[0].Text() != "Loading the picture" {
					t.Errorf("while Load runs: got %v, want the loading text", got)
				}
				tc.leave(viewer)
				dom.Flush()
				synctest.Wait()
				if rec.ctxs[0].Err() == nil {
					t.Error("the context of a picture that is no longer needed was not cancelled")
				}
				// The late result changes nothing.
				close(rec.block)
				synctest.Wait()
				dom.Flush()
				if got := viewer.index.Peek(); tc.name == "moved on" && got != 2 {
					t.Errorf("index: got %d, want 2", got)
				}
			})
		})
	}
}

func TestLightboxLoadKeepsANeighbour(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		rec := &loadRecorder{block: make(chan struct{})}
		defer close(rec.block)
		dom, viewer := lightboxFixture(t, LightboxOpts{Images: rec.images(3)})
		viewer.Open(0)
		dom.Flush()
		synctest.Wait()
		viewer.goTo(1)
		dom.Flush()
		viewer.goTo(0)
		dom.Flush()
		synctest.Wait()
		if want := []int{0, 1}; !slices.Equal(rec.calls, want) || rec.ctxs[0].Err() != nil {
			t.Errorf("calls after a step and back: got %v, want %v with the first still running", rec.calls, want)
		}
	})
}

func TestLoadNeverRunsOnTheServer(t *testing.T) {
	rec := &loadRecorder{}
	mux := router.New()
	mux.Handle("/", func(ctx context.Context, _ *router.Context) h.Node {
		img := rec.images(1)[0]
		return ImageGallery(ctx, ImageGalleryOpts{Open: rx.New(true), Images: []GalleryImage{{Load: img.Load, ThumbPreview: rx.Const(h.PreviewURL{}), Alt: img.Alt}}})
	})
	ssr := testkit.RenderSSR(t, app.New(mux, app.WithPortalSlots("modal-root")), "/")
	if len(rec.calls) != 0 {
		t.Errorf("Load calls while rendering on the server: got %d, want 0", len(rec.calls))
	}
	if !strings.Contains(ssr.HTML, "Receipt 1") || strings.Contains(ssr.HTML, "could not be loaded</p>") {
		t.Errorf("got %s, want the viewer waiting for the picture", ssr.HTML)
	}
}

func TestLightboxTriggerWithoutAnAddressIsAButton(t *testing.T) {
	rec := &loadRecorder{}
	dom, _ := lightboxFixture(t, LightboxOpts{Images: rec.images(1)})
	if got := dom.QueryAll("a"); len(got) != 0 {
		t.Errorf("links: got %d, want none, for there is no file to link to", len(got))
	}
	dom.QueryAll(`button[type="button"][aria-haspopup="dialog"]`)[0].Click()
	dom.Flush()
	if got := dom.QueryAll(`[role="dialog"]`); len(got) != 1 {
		t.Errorf("dialogs after a press: got %d, want 1", len(got))
	}
}

func TestDevicePictureProblems(t *testing.T) {
	load := func(context.Context) (h.PreviewURL, error) { return h.PreviewURL{}, nil }
	thumb := rx.Const(h.PreviewURL{})
	alt := kit.Lit("Receipt")
	tests := []struct {
		name string
		got  []string
		want []string
	}{
		{"lightbox load", LightboxOpts{Images: []LightboxImage{{Load: load, ThumbPreview: thumb, Alt: alt}}}.problems(), nil},
		{"lightbox load and src", LightboxOpts{Images: []LightboxImage{{Src: "/a.jpg", Load: load, Alt: alt}}}.problems(), []string{"Images[0].Src and SrcSet are ignored with Load"}},
		{"lightbox two thumbs", LightboxOpts{Images: []LightboxImage{{Load: load, Thumb: "/a.jpg", ThumbPreview: thumb, Alt: alt}}}.problems(), []string{"Images[0].Thumb is ignored with ThumbPreview"}},
		{"gallery load", ImageGalleryOpts{Images: []GalleryImage{{Load: load, ThumbPreview: thumb, Alt: alt}}}.problems(), nil},
		{"gallery nothing in the grid", ImageGalleryOpts{Images: []GalleryImage{{Load: load, Alt: alt}}}.problems(), []string{"Images[0] has a Load and nothing to show in the grid: set ThumbPreview or Thumb"}},
	}
	for _, tt := range tests {
		if !reflect.DeepEqual(tt.got, tt.want) {
			t.Errorf("%s: got %q, want %q", tt.name, tt.got, tt.want)
		}
	}
}

func TestImageGalleryPendingThumbPreviewKeepsItsPlace(t *testing.T) {
	dom := mountImageGallery(t, func(ctx context.Context) h.Node {
		return ImageGallery(ctx, ImageGalleryOpts{Images: []GalleryImage{{ThumbPreview: rx.Const(h.PreviewURL{}), Load: (&loadRecorder{}).images(1)[0].Load, Alt: kit.Lit("Receipt")}}})
	})
	if got := dom.QueryAll(`button [aria-busy="true"]`); len(got) != 1 {
		t.Errorf("waiting thumbnails: got %d, want 1", len(got))
	}
	if got := dom.QueryAll("img"); len(got) != 0 {
		t.Errorf("images without a source: got %d, want none", len(got))
	}
}
