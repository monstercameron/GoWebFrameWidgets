//go:build !js || !wasm

package pages

import (
	"context"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"

	"github.com/monstercameron/GoWebFrameWidgets/widgets/glyph/all"
)

// The Glyph lab previews the picked glyph, a glyph beside a sentence and one
// inside a button, and a gallery of every glyph with its name and description.
func TestGlyphLabPreviewShowsTheGallery(t *testing.T) {
	l := glyphLab()
	bundle := i18n.NewBundle("en")
	bundle.AddMessages("en", Catalog("en"))
	dom := testkit.Mount(t, func(ctx context.Context) h.Node { return l.preview(i18n.WithBundle(ctx, bundle), l) })
	first, _ := all.Describe(all.Names()[0])
	for _, text := range []string{"Every glyph by category", "Inline in a sentence", "Hover the button", first.Special} {
		if !strings.Contains(dom.Text(), text) {
			t.Errorf("preview text %q missing from %q", text, dom.Text())
		}
	}
	if got := strings.Count(dom.HTML(), `data-glyph="`); got < len(all.All()) {
		t.Errorf("the preview draws %d glyphs, want at least the gallery's %d", got, len(all.All()))
	}
}

// The lab's snippets name the symbol by the package's own name.
func TestGlyphLabSnippetNamesTheSymbol(t *testing.T) {
	name := all.Names()[0]
	l := glyphLab()
	for _, p := range l.params {
		if p.key == "symbol" {
			p.str.Set(name)
		}
	}
	code := l.code(rx.Untracked(), l)
	want := "glyph.Glyph(ctx, glyph.Opts"
	if !strings.Contains(code, want) || !strings.Contains(code, "glyph."+glyphVar(name)) {
		t.Errorf("got %s, want %s with glyph.%s", code, want, glyphVar(name))
	}
}
