//go:build !js || !wasm

package kit

import (
	"context"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
)

func TestIssue343HideLabelAndPlain(t *testing.T) {
	t.Run("textfield hide label and plain", func(t *testing.T) {
		dom := testkit.Mount(t, func(ctx context.Context) h.Node {
			return TextField(ctx, TextFieldOpts{
				Common:    Common{ID: "tf-plain"},
				Label:     Lit("Message"),
				HideLabel: true,
				Plain:     true,
				Multiline: true,
				Value:     rx.New(""),
			})
		})
		labels := dom.QueryAll("label")
		if len(labels) != 1 {
			t.Fatalf("got %d labels, want 1", len(labels))
		}
		if got := attrOf(t, labels[0], "for"); got != "tf-plain" {
			t.Fatalf("label for = %q, want tf-plain", got)
		}
		if got := attrOf(t, labels[0], "id"); got != "tf-plain-label" {
			t.Fatalf("label id = %q, want tf-plain-label", got)
		}
		if got := attrOf(t, labels[0], "class"); !strings.Contains(got, ds.SrOnly.ClassName()) {
			t.Fatalf("hidden label class = %q, want sr-only class %q", got, ds.SrOnly.ClassName())
		}
		tas := dom.QueryAll("textarea")
		if len(tas) != 1 {
			t.Fatalf("got %d textareas, want 1", len(tas))
		}
		if got := attrOf(t, tas[0], "data-plain"); got != "true" {
			t.Fatalf("data-plain = %q, want true", got)
		}
		cssText := ""
		for _, entry := range cInput.Sheet().StyleEntries() {
			cssText += entry.CSS
		}
		for _, want := range []string{`[data-plain="true"]`, "background:transparent", "border:none", "box-shadow:none"} {
			if !strings.Contains(cssText, want) {
				t.Fatalf("cInput CSS missing %q in:\n%s", want, cssText)
			}
		}
	})

	t.Run("select hide label", func(t *testing.T) {
		for _, searchable := range []bool{false, true} {
			dom := testkit.Mount(t, func(ctx context.Context) h.Node {
				return Select(ctx, SelectOpts{
					Common:     Common{ID: "sel-hidden"},
					Label:      Lit("Model"),
					HideLabel:  true,
					Searchable: searchable,
					Value:      rx.New("a"),
					Options:    []Option{{Value: "a", Label: Lit("Alpha")}},
				})
			})
			labels := dom.QueryAll("label")
			if len(labels) != 1 {
				t.Fatalf("searchable=%v: got %d labels, want 1", searchable, len(labels))
			}
			if got := attrOf(t, labels[0], "for"); got != "sel-hidden" {
				t.Fatalf("searchable=%v: label for = %q, want sel-hidden", searchable, got)
			}
			if got := attrOf(t, labels[0], "class"); !strings.Contains(got, ds.SrOnly.ClassName()) {
				t.Fatalf("searchable=%v: hidden label class = %q, want sr-only class %q", searchable, got, ds.SrOnly.ClassName())
			}
		}
	})

	t.Run("select omits empty label", func(t *testing.T) {
		dom := testkit.Mount(t, func(ctx context.Context) h.Node {
			return Select(ctx, SelectOpts{
				Common:  Common{ID: "sel-nolabel", AriaLabel: Lit("Sort order")},
				Value:   rx.New("a"),
				Options: []Option{{Value: "a", Label: Lit("Alpha")}},
			})
		})
		if labels := dom.QueryAll("label"); len(labels) != 0 {
			t.Fatalf("got %d labels for empty Label, want 0", len(labels))
		}
	})
}
