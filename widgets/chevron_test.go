//go:build !js || !wasm

package widgets

import (
	"context"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// Browsers mirror ‹ and › in right-to-left text, so a widget that swaps them
// for Arabic shows arrows that point the wrong way.
func TestChevronsAreNotSwappedForRightToLeft(t *testing.T) {
	tests := map[string]func(context.Context) h.Node{
		"pagination": func(ctx context.Context) h.Node {
			return Pagination(ctx, PaginationOpts{Page: rx.New(2), Pages: 5, FirstLast: true})
		},
		"calendar":  func(ctx context.Context) h.Node { return Calendar(ctx, CalendarOpts{}) },
		"daterange": func(ctx context.Context) h.Node { return DateRangePicker(ctx, DateRangePickerOpts{}) },
		"carousel": func(ctx context.Context) h.Node {
			return Carousel(ctx, CarouselOpts{Slides: []Slide{{Label: kit.Lit("a")}, {Label: kit.Lit("b")}}})
		},
	}
	for name, build := range tests {
		t.Run(name, func(t *testing.T) {
			icons := func(locale string) string {
				dom := testkit.Mount(t, func(ctx context.Context) h.Node { return build(i18n.WithLocaleSignal(ctx, rx.New(locale))) })
				var out strings.Builder
				for _, b := range dom.QueryAll("button") {
					for _, r := range b.Text() {
						if strings.ContainsRune("‹›«»", r) {
							out.WriteRune(r)
						}
					}
				}
				return out.String()
			}
			ltr, rtl := icons("en"), icons("ar")
			if !strings.Contains(ltr, "‹") || !strings.Contains(ltr, "›") {
				t.Fatalf("en: got %q, want both arrows", ltr)
			}
			if rtl != ltr {
				t.Errorf("ar: got %q, want the same characters as en, %q", rtl, ltr)
			}
		})
	}
}
