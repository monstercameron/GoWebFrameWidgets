package ui

import (
	"maps"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/i18n"

	"github.com/monstercameron/GoWebFrameWidgets/charts"
	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
	"github.com/monstercameron/GoWebFrameWidgets/pages"
	"github.com/monstercameron/GoWebFrameWidgets/widgets"
)

// supportedLocales are the interface languages, as (code, label). Arabic is
// right-to-left.
var supportedLocales = [][2]string{{"en", "EN"}, {"es", "ES"}, {"ar", "AR"}}

// newBundle merges every package's catalogue into one i18n bundle.
func newBundle() *i18n.Bundle {
	b := i18n.NewBundle("en")
	for _, l := range supportedLocales {
		code := l[0]
		msgs := map[string]string{}
		for _, src := range []map[string]string{kit.Catalog(code), pages.Catalog(code), pages.TreeSelectCatalog(code), pages.TransferListCatalog(code), pages.SankeyCatalog(code), pages.ComboCatalog(code), pages.WaterfallCatalog(code), pages.TreemapCatalog(code), pages.BoxPlotCatalog(code), pages.RangeBandCatalog(code), pages.CandlestickCatalog(code), barCatalog(code), widgets.Catalog(code), charts.Catalog(code), newsCatalog(code)} {
			for k, v := range src {
				msgs[k] = v
			}
		}
		plurals := kit.Plurals(code)
		maps.Copy(plurals, pages.Plurals(code))
		maps.Copy(plurals, widgets.Plurals(code))
		b.AddCatalog(code, i18n.Catalog{Messages: msgs, Plurals: plurals})
	}
	if ds.Dev {
		for _, l := range supportedLocales {
			if missing := b.MissingKeys(l[0]); len(missing) > 0 {
				ds.Warn("catalogue " + l[0] + " has no message for: " + strings.Join(missing, ", "))
			}
		}
	}
	return b
}

// barCatalog holds the strings of the top bar.
func barCatalog(locale string) map[string]string {
	switch locale {
	case "es":
		return map[string]string{
			"bar.pages": "Páginas", "bar.tokens": "Tokens de diseño", "bar.controls": "Controles", "bar.widgets": "Widgets", "bar.charts": "Gráficos", "bar.layouts": "Diseños", "bar.title.layouts": "Diseños · GoWebFrame Widgets",
			"bar.news":     "Novedades",
			"bar.language": "Idioma", "bar.releases": "versiones",
			"bar.title.tokens": "Tokens de diseño · GoWebFrame Widgets", "bar.title.controls": "Controles · GoWebFrame Widgets", "bar.title.widgets": "Widgets · GoWebFrame Widgets", "bar.title.charts": "Gráficos · GoWebFrame Widgets",
		}
	case "ar":
		return map[string]string{
			"bar.pages": "الصفحات", "bar.tokens": "رموز التصميم", "bar.controls": "عناصر التحكم", "bar.widgets": "الأدوات", "bar.charts": "المخططات", "bar.layouts": "التخطيطات", "bar.title.layouts": "التخطيطات · GoWebFrame Widgets",
			"bar.news":     "الأخبار",
			"bar.language": "اللغة", "bar.releases": "إصدارات",
			"bar.title.tokens": "رموز التصميم · GoWebFrame Widgets", "bar.title.controls": "عناصر التحكم · GoWebFrame Widgets", "bar.title.widgets": "الأدوات · GoWebFrame Widgets", "bar.title.charts": "المخططات · GoWebFrame Widgets",
		}
	}
	return map[string]string{
		"bar.pages": "Pages", "bar.tokens": "Design tokens", "bar.controls": "Controls", "bar.widgets": "Widgets", "bar.charts": "Charts", "bar.layouts": "Layouts", "bar.title.layouts": "Layouts · GoWebFrame Widgets",
		"bar.news":     "News",
		"bar.language": "Language", "bar.releases": "releases",
		"bar.title.tokens": "Design tokens · GoWebFrame Widgets", "bar.title.controls": "Controls · GoWebFrame Widgets", "bar.title.widgets": "Widgets · GoWebFrame Widgets", "bar.title.charts": "Charts · GoWebFrame Widgets",
	}
}
