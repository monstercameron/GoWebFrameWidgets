//go:build js && wasm

// Command sliderscale renders Slider and RangeSlider with and without marks, between
// a sentence and a button, so the browser suite can measure the room each one takes.
package main

import (
	"context"

	"github.com/monstercameron/GoWebFrameWerks/app"
	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/router"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func marks(low, mid, high string) []kit.SliderMark {
	return []kit.SliderMark{{Value: 0, Label: kit.Lit(low)}, {Value: 25, Label: kit.Lit(mid)}, {Value: 100, Label: kit.Lit(high)}}
}

func main() {
	mux := router.New(router.WithHashMode())
	mux.HandleIndex(func(ctx context.Context, _ *router.Context) h.Node {
		// The labels of the live slider's marks come and go with this.
		shown := rx.New(false)
		live := func(s string) kit.Text {
			return kit.Fn(func(t *rx.Track) string {
				if shown.Get(t) {
					return s
				}
				return ""
			})
		}
		slider := func(id string, axis kit.SliderOrientation, m []kit.SliderMark) h.Node {
			return kit.Slider(ctx, kit.SliderOpts{Common: kit.Common{ID: id}, Label: kit.Lit("Probe force"), Value: rx.New(50.0), Orientation: axis, Marks: m})
		}
		pair := func(id string, axis kit.SliderOrientation, m []kit.SliderMark) h.Node {
			return kit.RangeSlider(ctx, kit.RangeSliderOpts{Common: kit.Common{ID: id}, Label: kit.Lit("Interval"), Low: rx.New(25.0), High: rx.New(75.0), Orientation: axis, Marks: m})
		}
		query := func(name, fallback string) string {
			if v := router.From(ctx).Query(rx.Untracked(), name); v != "" {
				return v
			}
			return fallback
		}
		dir := query("dir", "ltr")
		if dir == "rtl" {
			i18n.SetLocale(ctx, "ar")
		}
		return h.Main(ds.Page(), ds.ColStack, css.Style(css.Decls("background: var(--fw-bg); color: var(--fw-fg)")), h.ID("main"), h.TabIndex(-1),
			h.Attr("dir", dir), h.Attr("data-theme", query("theme", "light")),
			h.P(ds.Muted, h.T("Set the force before the run.")),
			slider("plain", kit.SliderHorizontal, nil),
			slider("marked", kit.SliderHorizontal, marks("Low", "Quarter", "High")),
			slider("wrapped", kit.SliderHorizontal, marks("None", "A quarter", "Very high force")),
			slider("live", kit.SliderHorizontal, []kit.SliderMark{{Value: 50, Label: live("Middle")}}),
			kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: "toggle"}, Label: kit.Lit("Toggle marks"), OnClick: func() { shown.Set(!shown.Peek()) }}),
			pair("pair", kit.SliderHorizontal, nil),
			pair("pair-marked", kit.SliderHorizontal, marks("0", "25", "100")),
			slider("tall", kit.SliderVertical, nil),
			slider("tall-marked", kit.SliderVertical, marks("Low", "Quarter", "High")),
			pair("tall-pair", kit.SliderVertical, nil),
			pair("tall-pair-marked", kit.SliderVertical, marks("0", "25", "100")))
	})
	b := i18n.NewBundle("en")
	for _, locale := range []string{"en", "ar"} {
		b.AddCatalog(locale, i18n.Catalog{Messages: kit.Catalog(locale), Plurals: kit.Plurals(locale)})
	}
	if err := app.New(mux, app.WithGlobalCSS(ds.Globals()...), app.WithI18n(i18n.Config{DefaultLocale: "en", Supported: []string{"en", "ar"}, Bundle: b})).Mount("#app"); err != nil {
		println(err.Error())
	}
}
