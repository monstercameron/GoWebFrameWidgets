//go:build !js || !wasm

package widgets

import (
	"context"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// lightboxFixture is a viewer with a trigger for each picture, mounted under a
// modal root the way a page mounts it.
func lightboxFixture(t *testing.T, o LightboxOpts) (*testkit.TestDOM, *Lightbox) {
	t.Helper()
	var viewer *Lightbox
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		viewer = NewLightbox(ctx, o)
		var triggers []h.Item
		for i := range o.Images {
			triggers = append(triggers, viewer.Trigger(i, h.Span(h.T("Picture "+strconv.Itoa(i+1)))))
		}
		return h.Div(h.ID("modal-root"), h.Div(triggers...), viewer.Node(ctx))
	})
	return dom, viewer
}

func lightboxImages(n int) []LightboxImage {
	out := make([]LightboxImage, n)
	for i := range out {
		out[i] = LightboxImage{Src: "/full/" + strconv.Itoa(i) + ".jpg", Thumb: "/thumb/" + strconv.Itoa(i) + ".jpg", Alt: kit.Lit("Picture " + strconv.Itoa(i+1)), Caption: kit.Lit("Caption " + strconv.Itoa(i+1)), Width: 1200, Height: 800}
	}
	return out
}

// dispatchLightboxEvent fires a DOM event on an element, as the browser would
// after an image loads or fails.
func dispatchLightboxEvent(t *testing.T, el *testkit.TestEl, name string) {
	t.Helper()
	dispatch := reflect.ValueOf(el).MethodByName("DispatchEvent")
	if !dispatch.IsValid() {
		t.Fatalf("testkit element has no DispatchEvent to fire %q", name)
	}
	dispatch.Call([]reflect.Value{reflect.ValueOf(name), reflect.Zero(dispatch.Type().In(1))})
}

func TestLightboxClosedRequestsNoPicture(t *testing.T) {
	dom, _ := lightboxFixture(t, LightboxOpts{Images: lightboxImages(2)})
	if got := dom.QueryAll("img"); len(got) != 0 {
		t.Fatalf("closed viewer rendered %d images, want none: no full-size request before opening", len(got))
	}
	if got := dom.QueryAll(`[role="dialog"]`); len(got) != 0 {
		t.Fatalf("closed viewer rendered %d dialogs, want none", len(got))
	}
	triggers := dom.QueryAll(`a[aria-haspopup="dialog"]`)
	if len(triggers) != 2 {
		t.Fatalf("triggers = %d, want one link per picture", len(triggers))
	}
	if href, _ := triggers[1].Attr("href"); href != "/full/1.jpg" {
		t.Errorf("trigger href = %q, want the full-size source so the link works before the client loads", href)
	}
}

func TestLightboxShowsThumbThenFullSizeAndPreloadsNeighbours(t *testing.T) {
	var shown []int
	dom, _ := lightboxFixture(t, LightboxOpts{Images: lightboxImages(3), OnToggle: func(open bool) {
		if open {
			shown = append(shown, 1)
		}
	}})
	dom.QueryAll("a")[1].Click()
	dom.Flush()
	if len(shown) != 1 {
		t.Fatalf("OnToggle(open) calls = %d, want 1", len(shown))
	}
	if got := dom.QueryAll(`[role="dialog"]`); len(got) != 1 {
		t.Fatalf("dialog count after trigger = %d, want 1", len(got))
	}
	if got := dom.QueryAll(`img[src="/full/1.jpg"]`); len(got) != 1 {
		t.Fatalf("full-size loader for the opened picture = %d, want 1", len(got))
	}
	if got := dom.QueryAll(`img[src="/thumb/1.jpg"]`); len(got) != 1 {
		t.Fatalf("thumbnail placeholder = %d, want 1 while the full size loads", len(got))
	}
	if got := dom.QueryAll(`img[src="/full/0.jpg"]`); len(got) != 0 {
		t.Fatal("neighbour loaded before the current picture finished loading")
	}
	dispatchLightboxEvent(t, dom.QueryAll(`img[src="/full/1.jpg"]`)[0], "load")
	dom.Flush()
	if got := dom.QueryAll(`img[src="/full/1.jpg"]`); len(got) < 1 {
		t.Fatal("full size is not shown after it loaded")
	}
	for _, src := range []string{"/full/0.jpg", "/full/2.jpg"} {
		if got := dom.QueryAll(`img[src="` + src + `"]`); len(got) == 0 {
			t.Errorf("neighbour %s was not preloaded after the current picture loaded", src)
		}
	}
}

func TestLightboxFailedPictureShowsText(t *testing.T) {
	dom, _ := lightboxFixture(t, LightboxOpts{Images: lightboxImages(1)})
	dom.QueryAll("a")[0].Click()
	dom.Flush()
	dispatchLightboxEvent(t, dom.QueryAll(`img[src="/full/0.jpg"]`)[0], "error")
	dom.Flush()
	if got := dom.QueryAll(`[role="dialog"] p`); len(got) == 0 || !strings.Contains(got[0].Text(), "could not be loaded") {
		t.Fatalf("failed picture text = %v, want the could-not-be-loaded message", got)
	}
}

func TestLightboxOneImageHasNoStepControls(t *testing.T) {
	dom, _ := lightboxFixture(t, LightboxOpts{Images: lightboxImages(1)})
	dom.QueryAll("a")[0].Click()
	dom.Flush()
	for _, b := range dom.QueryAll("button") {
		if name, _ := b.Attr("aria-label"); name != "Close image viewer" {
			t.Errorf("one-picture viewer has a %q button, want only Close", name)
		}
	}
	if got := dom.QueryAll(`[role="status"]`); len(got) != 0 {
		t.Errorf("one-picture viewer rendered %d status regions, want no position counter", len(got))
	}
}

func TestLightboxKeysStepAndLoopWraps(t *testing.T) {
	var changes []int
	selected := rx.New(0)
	dom, _ := lightboxFixture(t, LightboxOpts{Images: lightboxImages(3), Index: selected, Loop: true, OnChange: func(i int) { changes = append(changes, i) }})
	dom.QueryAll("a")[0].Click()
	dom.Flush()
	dialog := dom.QueryAll(`[role="dialog"]`)[0]
	dialog.KeyDown("ArrowLeft")
	dom.Flush()
	if selected.Peek() != 2 || len(changes) != 1 || changes[0] != 2 {
		t.Fatalf("ArrowLeft from picture 1 with Loop: index %d, changes %v; want 2 and [2]", selected.Peek(), changes)
	}
	dialog.KeyDown("Home")
	dom.Flush()
	if selected.Peek() != 0 {
		t.Errorf("Home index = %d, want 0", selected.Peek())
	}
	dialog.KeyDown("End")
	dom.Flush()
	if selected.Peek() != 2 {
		t.Errorf("End index = %d, want 2", selected.Peek())
	}
}

func TestLightboxStopsAtEndsWithoutLoop(t *testing.T) {
	selected := rx.New(0)
	dom, _ := lightboxFixture(t, LightboxOpts{Images: lightboxImages(2), Index: selected})
	dom.QueryAll("a")[0].Click()
	dom.Flush()
	dom.QueryAll(`[role="dialog"]`)[0].KeyDown("ArrowLeft")
	dom.Flush()
	if selected.Peek() != 0 {
		t.Errorf("ArrowLeft on the first picture moved to %d, want it to stay at 0", selected.Peek())
	}
	previous := dom.QueryAll(`button[aria-label="Previous image"]`)
	if len(previous) != 1 {
		t.Fatalf("Previous buttons = %d, want 1 on a two-picture viewer", len(previous))
	}
	if _, disabled := previous[0].Attr("disabled"); !disabled {
		t.Error("Previous is not disabled on the first picture")
	}
}

func TestLightboxTriggerOutOfRangeRendersNoLink(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		viewer := NewLightbox(ctx, LightboxOpts{Images: lightboxImages(1)})
		return h.Div(viewer.Trigger(4, h.T("Missing")))
	})
	if got := dom.QueryAll("a"); len(got) != 0 {
		t.Errorf("out-of-range trigger rendered %d links, want none", len(got))
	}
}

func TestLightboxOpenSignalIsControlled(t *testing.T) {
	open := rx.New(false)
	var toggles []bool
	dom, viewer := lightboxFixture(t, LightboxOpts{Images: lightboxImages(1), Open: open, OnToggle: func(v bool) { toggles = append(toggles, v) }})
	viewer.Open(0)
	dom.Flush()
	if !open.Peek() {
		t.Fatal("Open(0) did not set the Open signal")
	}
	if got := dom.QueryAll(`[role="dialog"]`); len(got) != 1 {
		t.Fatalf("dialog count after Open = %d, want 1", len(got))
	}
	viewer.Close()
	dom.Flush()
	if open.Peek() || len(toggles) != 2 || toggles[0] != true || toggles[1] != false {
		t.Errorf("after Close: open=%t toggles=%v, want closed and [true false]", open.Peek(), toggles)
	}
}

func TestLightboxProblems(t *testing.T) {
	tests := []struct {
		name string
		opts LightboxOpts
		want int
	}{
		{"empty", LightboxOpts{}, 1},
		{"missing alt and source", LightboxOpts{Images: []LightboxImage{{Src: "/a.jpg"}, {Alt: kit.Lit("b")}}}, 2},
		{"complete", LightboxOpts{Images: []LightboxImage{{Src: "/a.jpg", Alt: kit.Lit("a")}}}, 0},
	}
	for _, tt := range tests {
		if got := len(tt.opts.problems()); got != tt.want {
			t.Errorf("%s: problems = %d (%v), want %d", tt.name, got, tt.opts.problems(), tt.want)
		}
	}
}

func TestLightboxNeighbours(t *testing.T) {
	tests := []struct {
		name    string
		opts    LightboxOpts
		current int
		want    []int
	}{
		{"default radius", LightboxOpts{Images: lightboxImages(5)}, 2, []int{1, 3}},
		{"radius two", LightboxOpts{Images: lightboxImages(5), Preload: 2}, 2, []int{1, 3, 0, 4}},
		{"first picture", LightboxOpts{Images: lightboxImages(5)}, 0, []int{1}},
		{"loop wraps", LightboxOpts{Images: lightboxImages(5), Loop: true}, 0, []int{4, 1}},
		{"preload none", LightboxOpts{Images: lightboxImages(5), Preload: -1}, 2, nil},
		{"short list", LightboxOpts{Images: lightboxImages(2), Preload: 3}, 0, []int{1}},
	}
	for _, tt := range tests {
		l := &Lightbox{opts: tt.opts}
		if got := l.neighbours(tt.current); !reflect.DeepEqual(got, tt.want) {
			t.Errorf("%s: neighbours(%d) = %v, want %v", tt.name, tt.current, got, tt.want)
		}
	}
}

func TestLightboxCanStep(t *testing.T) {
	plain := &Lightbox{opts: LightboxOpts{Images: lightboxImages(2)}}
	looped := &Lightbox{opts: LightboxOpts{Images: lightboxImages(2), Loop: true}}
	tests := []struct {
		name string
		l    *Lightbox
		cur  int
		step int
		want bool
	}{
		{"next from first", plain, 0, 1, true},
		{"next from last", plain, 1, 1, false},
		{"previous from first", plain, 0, -1, false},
		{"next from last with loop", looped, 1, 1, true},
	}
	for _, tt := range tests {
		if got := tt.l.canStep(tt.cur, tt.step); got != tt.want {
			t.Errorf("%s: canStep(%d, %d) = %t, want %t", tt.name, tt.cur, tt.step, got, tt.want)
		}
	}
}

func TestImageGalleryThumbnailSourceIsSeparateFromFullSize(t *testing.T) {
	dom := mountImageGallery(t, func(ctx context.Context) h.Node {
		return ImageGallery(ctx, ImageGalleryOpts{Images: []GalleryImage{{Src: "/full/a.jpg", Thumb: "/small/a.jpg", Alt: kit.Lit("Survey")}}})
	})
	if got := dom.QueryAll(`img[src="/small/a.jpg"]`); len(got) != 1 {
		t.Fatal("grid did not use the thumbnail source")
	}
	if got := dom.QueryAll(`img[src="/full/a.jpg"]`); len(got) != 0 {
		t.Fatal("grid requested the full-size source before the viewer opened")
	}
}

// An application's own signals can name a picture that is not there, for
// example after its list has shrunk.
func TestLightboxSurvivesAnIndexOutsideThePictures(t *testing.T) {
	index, open := rx.New(9), rx.New(true)
	dom, _ := lightboxFixture(t, LightboxOpts{Images: lightboxImages(3), Index: index, Open: open})
	dom.Flush()
	if got := dom.QueryAll("figcaption"); len(got) != 1 || got[0].Text() != "Caption 3" {
		t.Fatalf("got %d captions, want the nearest picture, Caption 3", len(got))
	}
	dom.QueryAll(`[role="dialog"]`)[0].KeyDown("ArrowLeft")
	if got := index.Peek(); got != 1 {
		t.Errorf("index after Previous: got %d, want 1", got)
	}
	empty, _ := lightboxFixture(t, LightboxOpts{Open: rx.New(true)})
	empty.Flush()
	if got := empty.QueryAll("figure"); len(got) != 0 {
		t.Errorf("a viewer without pictures: got %d figures, want none", len(got))
	}
}

func TestLightboxIsDarkUnlessModeNamesAnother(t *testing.T) {
	tests := []struct {
		name string
		mode rx.Getter[string]
		want string
	}{
		{"unset", nil, "dark"},
		{"empty", func(*rx.Track) string { return "" }, "dark"},
		{"contrast", func(*rx.Track) string { return "contrast" }, "contrast"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dom, _ := lightboxFixture(t, LightboxOpts{Common: kit.Common{Mode: tc.mode}, Images: lightboxImages(2), Open: rx.New(true)})
			dom.Flush()
			if got := dom.QueryAll(`[data-theme="` + tc.want + `"]`); len(got) == 0 {
				t.Errorf("the viewer has no data-theme %q", tc.want)
			}
		})
	}
}
