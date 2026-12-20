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

	"github.com/monstercameron/GoWebFrameWidgets/charts"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
	"github.com/monstercameron/GoWebFrameWidgets/widgets"
)

func TestLabMotionCoverage(t *testing.T) {
	bundle := i18n.NewBundle("en")
	for _, catalog := range []func(string) map[string]string{Catalog, kit.Catalog, widgets.Catalog, charts.Catalog, TreeSelectCatalog, TransferListCatalog, SankeyCatalog, ComboCatalog, WaterfallCatalog, TreemapCatalog, BoxPlotCatalog, RangeBandCatalog, CandlestickCatalog} {
		bundle.AddMessages("en", catalog("en"))
	}
	for _, labs := range [][]*lab{controlLabs(), widgetLabs(), chartLabs()} {
		for _, l := range labs {
			t.Run(l.id, func(t *testing.T) {
				if strings.Contains(l.code(rx.Untracked(), l), "kit.Motion{") {
					t.Error("default snippet should omit motion")
				}
				l.byKey["motion"].str.Set("rise")
				l.byKey["motionSpeed"].str.Set("fast")
				code := l.code(rx.Untracked(), l)
				if !strings.Contains(code, "Preset: kit.MotionRise") || !strings.Contains(code, "Speed: kit.MotionFast") {
					t.Error("missing motion in snippet")
				}
				dom := testkit.Mount(t, func(ctx context.Context) h.Node { return l.preview(i18n.WithBundle(ctx, bundle), l) })
				if n := len(dom.QueryAll(`[data-motion="rise"]`)); n != 1 {
					t.Errorf("got %d motion targets, want 1", n)
				}
			})
		}
	}
}
