//go:build !js || !wasm

package widgets

import (
	"context"
	"slices"
	"testing"
	"unicode/utf8"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func TestTagInputDuplicateOccurrencesAndReadOnly(t *testing.T) {
	tags := rx.NewEqual([]string{"A", "B", "A"}, slices.Equal[[]string])
	readOnly := rx.New(false)
	removedIndex, removedTag := -1, ""
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		ctx = withWidgetMessages(ctx)
		return TagInput(ctx, TagInputOpts{Common: kit.Common{ID: "tags"}, Max: 3, Label: kit.Lit("Tags"), Tags: tags,
			AllowDuplicates: true, ReadOnly: readOnly.Get, OnRemove: func(i int, tag string) { removedIndex, removedTag = i, tag }})
	})
	if got := len(dom.QueryAll("#tags button")); got != 3 {
		t.Fatalf("rendered chips %d, want 3", got)
	}
	field := dom.QueryAll("#tags-field")[0]
	field.Input("D")
	field.KeyDown("Enter")
	if got := tags.Peek(); !slices.Equal(got, []string{"A", "B", "A"}) {
		t.Fatalf("Max allowed an extra tag: %v", got)
	}
	dom.QueryAll("#tags button")[2].Click()
	if got := tags.Peek(); !slices.Equal(got, []string{"A", "B"}) || removedIndex != 2 || removedTag != "A" {
		t.Fatalf("tags %v, removed (%d, %q); want [A B], (2, A)", got, removedIndex, removedTag)
	}
	readOnly.Set(true)
	dom.Flush()
	field = dom.QueryAll("#tags-field")[0]
	if _, ok := field.Attr("readonly"); !ok {
		t.Fatal("read-only state is not reflected by the native input")
	}
	field.Input("C")
	field.KeyDown("Backspace")
	if got := tags.Peek(); !slices.Equal(got, []string{"A", "B"}) {
		t.Fatalf("read-only input changed tags to %v", got)
	}
}

func TestTagInputUnicodeLengthValidation(t *testing.T) {
	tags := rx.NewEqual([]string{}, slices.Equal[[]string])
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		ctx = withWidgetMessages(ctx)
		return TagInput(ctx, TagInputOpts{Label: kit.Lit("Tags"), Tags: tags, Validate: func(tag string) kit.Text {
			if utf8.RuneCountInString(tag) < 2 {
				return kit.Lit("Use two letters or more.")
			}
			return kit.Text{}
		}})
	})
	field := dom.QueryAll("input")[0]
	field.Input("é")
	field.KeyDown("Enter")
	if got := tags.Peek(); len(got) != 0 {
		t.Fatalf("one-rune Unicode tag accepted: %v", got)
	}
}
