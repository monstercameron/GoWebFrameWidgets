//go:build !js || !wasm

package kit

import (
	"context"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
)

func imageHTML(t *testing.T, o ImageOpts) string {
	t.Helper()
	dom := testkit.Mount(t, func(ctx context.Context) h.Node { return Image(ctx, o) })
	return dom.HTML()
}

// imageCSS is the stylesheet the picture rules compile to, without the spaces
// the renderer leaves out.
func imageCSS() string {
	var b strings.Builder
	for _, entry := range imageSheet.Sheet().StyleEntries() {
		b.WriteString(entry.CSS)
	}
	return strings.ReplaceAll(b.String(), " ", "")
}

// themeBlock returns the global rules of one colour mode: the text from its
// selector to the closing brace.
func themeBlock(t *testing.T, selector string) string {
	t.Helper()
	globals := css.RenderGlobalCSS(ds.Globals())
	start := strings.Index(globals, selector)
	if start < 0 {
		t.Fatalf("got no %s block in the global CSS", selector)
	}
	end := strings.Index(globals[start:], "}")
	return globals[start : start+end]
}

func TestImageIsLazyByDefault(t *testing.T) {
	html := imageHTML(t, ImageOpts{Src: "/a.svg", Alt: Lit("Ridge"), Width: 800, Height: 600})
	for _, want := range []string{`loading="lazy"`, `decoding="async"`} {
		if !strings.Contains(html, want) {
			t.Errorf("got %s, want %s", html, want)
		}
	}
	if strings.Contains(html, "fetchpriority") || strings.Contains(html, `loading="eager"`) {
		t.Errorf("got an eager image without Priority: %s", html)
	}
}

func TestImagePriorityIsEager(t *testing.T) {
	html := imageHTML(t, ImageOpts{Src: "/a.svg", Alt: Lit("Ridge"), Width: 800, Height: 600, Priority: true})
	for _, want := range []string{`loading="eager"`, `fetchpriority="high"`} {
		if !strings.Contains(html, want) {
			t.Errorf("got %s, want %s", html, want)
		}
	}
}

// A dark picture that is hidden is never fetched only while both are lazy, so
// a Priority pair must keep the hidden one lazy.
func TestImagePairFetchesOnlyTheShownPicture(t *testing.T) {
	html := imageHTML(t, ImageOpts{Src: "/light.svg", DarkSrc: "/dark.svg", Alt: Lit("Ridge"), Width: 800, Height: 600, Priority: true})
	if got := strings.Count(html, "<img"); got != 2 {
		t.Fatalf("got %d pictures, want 2 (light and dark)", got)
	}
	if got := strings.Count(html, `loading="lazy"`); got != 2 {
		t.Errorf("got %d lazy pictures, want both lazy", got)
	}
	if strings.Contains(html, `loading="eager"`) {
		t.Errorf("got an eager picture in a pair, which downloads the hidden one too: %s", html)
	}
	if got := strings.Count(html, `fetchpriority="high"`); got != 1 {
		t.Errorf("got %d high-priority pictures, want the light one only", got)
	}
}

func TestImagePairSharesAltAndSwitchesByTheme(t *testing.T) {
	html := imageHTML(t, ImageOpts{Src: "/light.svg", DarkSrc: "/dark.svg", Alt: Lit("Ridge"), Width: 800, Height: 600})
	if got := strings.Count(html, `alt="Ridge"`); got != 2 {
		t.Errorf("got alt on %d pictures, want both", got)
	}
	for _, want := range []string{`data-image="light"`, `data-image="dark"`} {
		if !strings.Contains(html, want) {
			t.Errorf("got %s, want %s", html, want)
		}
	}
}

func TestImageDecorativeHasEmptyAltOnEveryPicture(t *testing.T) {
	html := imageHTML(t, ImageOpts{Src: "/light.svg", DarkSrc: "/dark.svg", Decorative: true, Width: 800, Height: 600})
	if got := strings.Count(html, `alt=""`); got != 2 {
		t.Errorf("got empty alt on %d pictures, want both", got)
	}
}

func TestImageNarrowSourceUsesTheBelowMDBreakpoint(t *testing.T) {
	html := imageHTML(t, ImageOpts{Src: "/full.svg", NarrowSrc: "/phone.svg", Alt: Lit("Ridge"), Width: 800, Height: 600})
	want := `<source media="` + ds.BelowMD + `" srcset="/phone.svg"`
	if !strings.Contains(html, want) {
		t.Errorf("got %s, want %s", html, want)
	}
	if !strings.Contains(html, "<picture") {
		t.Errorf("got no picture element around the narrow source: %s", html)
	}
}

func TestImageWidthsBuildSrcsetAndSizes(t *testing.T) {
	html := imageHTML(t, ImageOpts{Src: "/a.jpg", Widths: []int{720, 1200}, Sizes: "100vw", Alt: Lit("Ridge"), Width: 1200, Height: 800})
	for _, want := range []string{`srcset="/a-720w.jpg 720w, /a-1200w.jpg 1200w"`, `sizes="100vw"`} {
		if !strings.Contains(html, want) {
			t.Errorf("got %s, want %s", html, want)
		}
	}
}

func TestImageAspectPresetsAreTokens(t *testing.T) {
	sheet := imageCSS()
	for _, tt := range []struct {
		aspect ImageAspect
		token  string
	}{
		{ImageAspectSquare, "--fw-ratio-square"}, {ImageAspect4x3, "--fw-ratio-4-3"}, {ImageAspect3x2, "--fw-ratio-3-2"},
		{ImageAspect16x9, "--fw-ratio-16-9"}, {ImageAspect16x10, "--fw-ratio-16-10"},
	} {
		rule := `[data-aspect="` + string(tt.aspect) + `"]`
		if !strings.Contains(sheet, rule) || !strings.Contains(sheet, "aspect-ratio:var("+tt.token+")") {
			t.Errorf("got no rule %s with aspect-ratio var(%s)", rule, tt.token)
		}
		html := imageHTML(t, ImageOpts{Src: "/a.jpg", Alt: Lit("Ridge"), Width: 1, Height: 1, Aspect: tt.aspect})
		if !strings.Contains(html, `data-aspect="`+string(tt.aspect)+`"`) {
			t.Errorf("got no data-aspect for %s: %s", tt.aspect, html)
		}
	}
}

func TestImageFitAndPositionAttributes(t *testing.T) {
	html := imageHTML(t, ImageOpts{Src: "/a.jpg", Alt: Lit("Ridge"), Width: 1, Height: 1, Aspect: ImageAspect16x9, Fit: ImageFitContain, Position: ImagePositionTop})
	for _, want := range []string{`data-fit="contain"`, `data-position="top"`} {
		if !strings.Contains(html, want) {
			t.Errorf("got %s, want %s", html, want)
		}
	}
	sheet := imageCSS()
	for _, want := range []string{`[data-fit="contain"]`, "object-fit:contain", `[data-position="top"]`, "object-position:top"} {
		if !strings.Contains(sheet, want) {
			t.Errorf("got no %s in the picture rules", want)
		}
	}
}

// The colour mode follows the nearest data-theme: each picture's display is a
// token that the theme blocks set, and no rule names an ancestor.
func TestImageFollowsTheNearestTheme(t *testing.T) {
	sheet := imageCSS()
	for _, want := range []string{`[data-image="light"]`, "display:var(--fw-image-light-display)", `[data-image="dark"]`, "display:var(--fw-image-dark-display)"} {
		if !strings.Contains(sheet, want) {
			t.Errorf("got no %s in the picture rules", want)
		}
	}
	if strings.Contains(sheet, "data-theme") {
		t.Errorf("got an ancestor selector in the picture rules, which would match the wrong theme when nested")
	}
	dark := themeBlock(t, `[data-theme="dark"]`)
	if !strings.Contains(dark, "--fw-image-dark-display:block") || !strings.Contains(dark, "--fw-image-light-display:none") {
		t.Errorf("got dark block %s, want the dark picture shown and the light one hidden", dark)
	}
	// Contrast has a black ground, so it shows the dark picture too.
	contrast := themeBlock(t, `[data-theme="contrast"]`)
	if !strings.Contains(contrast, "--fw-image-dark-display:block") || !strings.Contains(contrast, "--fw-image-light-display:none") {
		t.Errorf("got contrast block %s, want the dark picture shown in contrast mode", contrast)
	}
}

func TestImageDimInDarkUsesTheThemedFilter(t *testing.T) {
	html := imageHTML(t, ImageOpts{Src: "/a.jpg", Alt: Lit("Ridge"), Width: 1, Height: 1, DimInDark: true})
	if !strings.Contains(html, `data-dim="true"`) {
		t.Errorf("got no data-dim: %s", html)
	}
	if !strings.Contains(imageCSS(), "filter:var(--fw-filter-dim)") {
		t.Error("got no filter rule for the dim token")
	}
	if dark := themeBlock(t, `[data-theme="dark"]`); !strings.Contains(dark, "--fw-filter-dim:brightness(0.82)") {
		t.Errorf("got dark block %s, want the dim filter", dark)
	}
	if contrast := themeBlock(t, `[data-theme="contrast"]`); !strings.Contains(contrast, "--fw-filter-dim:none") {
		t.Errorf("got contrast block %s, want no dimming", contrast)
	}
}

func TestImageModeGivesItsOwnStage(t *testing.T) {
	html := imageHTML(t, ImageOpts{Common: Common{Mode: func(*rx.Track) string { return "dark" }}, Src: "/a.jpg", Alt: Lit("Ridge"), Width: 1, Height: 1})
	if !strings.Contains(html, `data-theme="dark"`) {
		t.Errorf("got no data-theme for the image's own mode: %s", html)
	}
}

func TestImageWarnsAboutMissingAltAndSize(t *testing.T) {
	var got []string
	restore := ds.SetWarnSink(func(m string) { got = append(got, m) })
	defer restore()
	ctx, owner := rx.NewRootContext(context.Background())
	defer owner.Dispose()
	Image(ctx, ImageOpts{Src: "/a.jpg"})
	joined := strings.Join(got, "\n")
	// Production builds warn about nothing, so the same call is checked both ways.
	for _, want := range []string{"Alt is empty", "Width and Height"} {
		switch has := strings.Contains(joined, want); {
		case ds.Dev && !has:
			t.Errorf("got warnings %q, want one about %s", joined, want)
		case !ds.Dev && has:
			t.Errorf("got warnings %q in a production build, want none", joined)
		}
	}
}

// A preview URL is always zero outside a browser: the picture keeps its place
// and its name, and asks for nothing. tests/browser/images.mjs shows a real one.
func TestImagePreviewWaitsInItsBox(t *testing.T) {
	html := imageHTML(t, ImageOpts{Common: Common{ID: "receipt"}, Preview: rx.Const(h.PreviewURL{}), Alt: Lit("Receipt"), Width: 800, Height: 600, Aspect: ImageAspectSquare})
	for _, want := range []string{`id="receipt"`, `role="img"`, `aria-label="Receipt"`, `width="800"`, `height="600"`, `viewBox="0 0 800 600"`, `data-aspect="square"`, `aria-busy="true"`} {
		if !strings.Contains(html, want) {
			t.Errorf("got %s, want %s", html, want)
		}
	}
	if strings.Contains(html, "<img") {
		t.Errorf("got %s, want no image element, which would show as broken", html)
	}
	html = imageHTML(t, ImageOpts{Preview: rx.Const(h.PreviewURL{}), Decorative: true, Width: 8, Height: 6})
	if !strings.Contains(html, `aria-hidden="true"`) || strings.Contains(html, "aria-label") {
		t.Errorf("got %s, want a decorative picture hidden while it waits", html)
	}
}
