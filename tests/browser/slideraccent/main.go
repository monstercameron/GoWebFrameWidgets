//go:build js && wasm

// Command slideraccent renders every range input of the kit beside a primary
// button, in the colour mode and theme of the URL's hash route, so that the browser
// suite can compare their colours.
package main

import (
	"context"
	"maps"

	"github.com/monstercameron/GoWebFrameWerks/app"
	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/router"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func main() {
	mux := router.New(router.WithHashMode())
	mux.Handle("/{mode}/{theme}", func(ctx context.Context, c *router.Context) h.Node {
		mode, cfg := c.PeekPathValue("mode"), ds.Config{}
		switch c.PeekPathValue("theme") {
		case "signal":
			cfg.Signal = ds.Signals[2].Colour
		case "brand":
			brand := ds.Accents[1].Colour
			cfg.Tokens = []ds.Token{{Name: "--fw-cyan", Light: brand.Light, Dark: brand.Dark}}
		}
		common := func(id string) kit.Common { return kit.Common{ID: id} }
		return h.Main(append(ds.Bind(rx.Const(cfg), rx.Const(mode)), h.Attr("data-page", ""), h.Attr("data-theme", mode),
			css.Style(css.Decls("display: grid; gap: var(--fw-space-md); padding: var(--fw-space-md); background: var(--fw-bg); color: var(--fw-fg); font-family: var(--fw-font-body)")),
			kit.Button(ctx, kit.ButtonOpts{Common: common("primary"), Label: kit.Lit("Save")}),
			kit.Checkbox(ctx, kit.CheckboxOpts{Common: common("check"), Label: kit.Lit("Pay extra"), Checked: rx.New(true)}),
			kit.Slider(ctx, kit.SliderOpts{Common: common("slider"), Label: kit.Lit("Extra payment"), Value: rx.New(50.0)}),
			kit.Slider(ctx, kit.SliderOpts{Common: common("vertical"), Label: kit.Lit("Level"), Value: rx.New(50.0), Orientation: kit.SliderVertical}),
			kit.RangeSlider(ctx, kit.RangeSliderOpts{Common: common("range"), Label: kit.Lit("Band"), Low: rx.New(50.0), High: rx.New(80.0)}),
			kit.ColorField(ctx, kit.ColorFieldOpts{Common: common("colour"), Label: kit.Lit("Colour"), Value: rx.New(ds.Accents[0].Colour.Light), Alpha: rx.New(0.5)}))...)
	})
	b := i18n.NewBundle("en")
	b.AddCatalog("en", i18n.Catalog{Messages: maps.Clone(kit.Catalog("en")), Plurals: kit.Plurals("en")})
	if err := app.New(mux, app.WithGlobalCSS(ds.Globals()...), app.WithI18n(i18n.Config{DefaultLocale: "en", Supported: []string{"en"}, Bundle: b})).Mount("#app"); err != nil {
		println(err.Error())
	}
}
