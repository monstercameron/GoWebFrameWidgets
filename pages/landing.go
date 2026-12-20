package pages

import (
	"context"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/charts"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
	"github.com/monstercameron/GoWebFrameWidgets/widgets"
)

// Resolve the sample copy once per locale. The snippet is self-contained and
// works even in applications that don't import the showcase's translations.
type landingRecipe map[string]string

func newLandingRecipe(ctx context.Context) *landingRecipe {
	r := landingRecipe{}
	for _, key := range []string{"notice", "headline", "intro", "explore", "weekly", "tools", "realtime", "realtimeText", "reports", "reportsText"} {
		r[key] = kit.Msg("layout." + key).Resolve(ctx)
	}
	return &r
}

func (r landingRecipe) render(ctx context.Context, gap string) h.Node {
	label := func(k string) kit.Text { return kit.Lit(r[k]) }
	return widgets.Stack(ctx, widgets.StackOpts{Gap: layoutGaps[gap], Items: []func(context.Context) h.Node{
		func(ctx context.Context) h.Node {
			return widgets.Banner(ctx, widgets.BannerOpts{Text: label("notice"), Dismissible: true})
		},
		func(ctx context.Context) h.Node {
			return widgets.Hero(ctx, widgets.HeroOpts{HeadingLevel: 3, Title: label("headline"), Lead: label("intro"), Layout: widgets.HeroStacked,
				Controls: func(ctx context.Context) h.Node {
					return kit.Button(ctx, kit.ButtonOpts{Label: label("explore"), Href: "/charts"})
				},
				Visual: func(ctx context.Context) h.Node {
					return charts.Sparkline(ctx, charts.SparklineOpts{Title: label("weekly"), Area: true, Values: rx.Const(layoutReadings())})
				},
			})
		},
		func(ctx context.Context) h.Node {
			return widgets.FeatureGrid(ctx, widgets.FeatureGridOpts{Label: label("tools"), Gap: layoutGaps[gap], HeadingLevel: 4, Items: []widgets.CardOpts{
				{Title: label("realtime"), Text: label("realtimeText")}, {Title: label("reports"), Text: label("reportsText")},
			}})
		},
	}})
}

func (r landingRecipe) code(gap string) string {
	vals := make([]string, 0, 2*len(r)+2)
	for key, s := range r {
		vals = append(vals, "$"+key+"$", quote(s))
	}
	vals = append(vals, "$gap$", layoutGapCode[gap])
	return strings.NewReplacer(vals...).Replace(`widgets.Stack(ctx, widgets.StackOpts{
 Gap: $gap$,
 Items: []func(context.Context) h.Node{
  func(ctx context.Context) h.Node {
   return widgets.Banner(ctx, widgets.BannerOpts{Text: $notice$, Dismissible: true})
  },
  func(ctx context.Context) h.Node {
   return widgets.Hero(ctx, widgets.HeroOpts{
    HeadingLevel: 3, Title: $headline$, Lead: $intro$, Layout: widgets.HeroStacked,
    Controls: func(ctx context.Context) h.Node {
     return kit.Button(ctx, kit.ButtonOpts{Label: $explore$, Href: "/charts"})
    },
    Visual: func(ctx context.Context) h.Node {
     return charts.Sparkline(ctx, charts.SparklineOpts{
      Title: $weekly$, Area: true,
      Values: rx.Const([]float64{18, 19, 18, 21, 20, 22, 21, 24, 23, 22, 21.4}),
     })
    },
   })
  },
  func(ctx context.Context) h.Node {
   return widgets.FeatureGrid(ctx, widgets.FeatureGridOpts{
    Label: $tools$, Gap: $gap$, HeadingLevel: 4,
    Items: []widgets.CardOpts{
     {Title: $realtime$, Text: $realtimeText$},
     {Title: $reports$, Text: $reportsText$},
    },
   })
  },
 },
})`)
}
