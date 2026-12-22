//go:build js && wasm

// Command narrow renders widgets whose options set a property that a narrow or short
// screen sets too, so that the browser suite can check that the screen's rule wins: a
// SpecSection per HeadingWidth, a StatusPipeline of two stages and a NavRail per
// StickyOffset.
package main

import (
	"context"
	"maps"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/app"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/router"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
	"github.com/monstercameron/GoWebFrameWidgets/widgets"
)

func main() {
	mux := router.New(router.WithHashMode())
	mux.HandleIndex(func(ctx context.Context, _ *router.Context) h.Node {
		section := func(id string, width widgets.HeadingWidth, full bool) h.Node {
			return widgets.SpecSection(ctx, widgets.SpecSectionOpts{Common: kit.Common{ID: id}, Title: kit.Lit("Calibration"), Note: kit.Lit("Once a year."), HeadingWidth: width, Full: full,
				Body: func(context.Context) h.Node {
					return h.P(h.T("Set the gauge on the plate, wait until the reading is steady, and compare it with the reference block."))
				}})
		}
		return h.Main(h.H1(h.T("Narrow")),
			section("spec", widgets.HeadingWidthSpec, false),
			section("equal", widgets.HeadingWidthEqual, false),
			section("compact", widgets.HeadingWidthCompact, false),
			section("full", widgets.HeadingWidthCompact, true),
			widgets.StatusPipeline(ctx, widgets.StatusPipelineOpts{Common: kit.Common{ID: "pipeline"}, Label: kit.Lit("Import"), Stages: []widgets.StatusStage{
				{ID: "read", Title: kit.Lit("Read"), Value: kit.Lit("120 rows"), State: rx.Const(widgets.StatusStageComplete)},
				{ID: "check", Title: kit.Lit("Check"), Value: kit.Lit("40 of 120 rows"), State: rx.Const(widgets.StatusStageWorking)},
			}}))
	})
	for path, offset := range map[string]widgets.RailOffset{"bar": widgets.StickyOffsetBar, "zero": widgets.StickyOffsetZero, "wrapped": widgets.StickyOffsetWrapped} {
		mux.Handle("/rail/"+path, func(ctx context.Context, _ *router.Context) h.Node {
			items := make([]widgets.NavItem, 40)
			for i := range items {
				n := strconv.Itoa(i)
				items[i] = widgets.NavItem{ID: "i" + n, Label: kit.Lit("Section " + n)}
			}
			return widgets.NavRail(ctx, widgets.NavRailOpts{Common: kit.Common{ID: "rail"}, StickyOffset: offset, Groups: []widgets.NavGroup{{Items: items}}})
		})
	}
	b := i18n.NewBundle("en")
	catalog := maps.Clone(kit.Catalog("en"))
	maps.Copy(catalog, widgets.Catalog("en"))
	plurals := kit.Plurals("en")
	maps.Copy(plurals, widgets.Plurals("en"))
	b.AddCatalog("en", i18n.Catalog{Messages: catalog, Plurals: plurals})
	if err := app.New(mux, app.WithGlobalCSS(ds.Globals()...), app.WithI18n(i18n.Config{DefaultLocale: "en", Supported: []string{"en"}, Bundle: b})).Mount("#app"); err != nil {
		println(err.Error())
	}
}
