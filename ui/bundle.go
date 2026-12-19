package ui

import (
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
		for _, src := range []map[string]string{kit.Catalog(code), pages.Catalog(code), barCatalog(code), widgets.Catalog(code), charts.Catalog(code), newsCatalog(code)} {
			for k, v := range src {
				msgs[k] = v
			}
		}
		b.AddCatalog(code, i18n.Catalog{Messages: msgs, Plurals: kit.Plurals(code)})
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
			"bar.pages": "Páginas", "bar.tokens": "Tokens de diseño", "bar.controls": "Controles", "bar.widgets": "Widgets", "bar.charts": "Gráficos",
			"bar.filters": "Filtros", "bar.type": "Tipo de widget", "bar.news": "Novedades",
			"bar.language": "Idioma", "bar.releases": "versiones",
			"bar.mode": "Modo de color", "mode.light": "Claro", "mode.dark": "Oscuro", "mode.contrast": "Contraste",
			"bar.title.tokens": "Tokens de diseño · GoWebFrame Widgets", "bar.title.controls": "Controles · GoWebFrame Widgets", "bar.title.widgets": "Widgets · GoWebFrame Widgets", "bar.title.charts": "Gráficos · GoWebFrame Widgets",
			"type.all": "Todos", "type.overlay": "Superposiciones", "type.navigation": "Navegación", "type.input": "Entrada", "type.feedback": "Respuesta", "type.data": "Datos", "type.layout": "Disposición",
		}
	case "ar":
		return map[string]string{
			"bar.pages": "الصفحات", "bar.tokens": "رموز التصميم", "bar.controls": "عناصر التحكم", "bar.widgets": "الأدوات", "bar.charts": "المخططات",
			"bar.filters": "عوامل التصفية", "bar.type": "نوع الأداة", "bar.news": "الأخبار",
			"bar.language": "اللغة", "bar.releases": "إصدارات",
			"bar.mode": "وضع الألوان", "mode.light": "فاتح", "mode.dark": "داكن", "mode.contrast": "تباين عالٍ",
			"bar.title.tokens": "رموز التصميم · GoWebFrame Widgets", "bar.title.controls": "عناصر التحكم · GoWebFrame Widgets", "bar.title.widgets": "الأدوات · GoWebFrame Widgets", "bar.title.charts": "المخططات · GoWebFrame Widgets",
			"type.all": "الكل", "type.overlay": "الطبقات العلوية", "type.navigation": "التنقل", "type.input": "الإدخال", "type.feedback": "التنبيهات", "type.data": "البيانات", "type.layout": "التخطيط",
		}
	}
	return map[string]string{
		"bar.pages": "Pages", "bar.tokens": "Design tokens", "bar.controls": "Controls", "bar.widgets": "Widgets", "bar.charts": "Charts",
		"bar.filters": "Filters", "bar.type": "Widget type", "bar.news": "News",
		"bar.language": "Language", "bar.releases": "releases",
		"bar.mode": "Colour mode", "mode.light": "Light", "mode.dark": "Dark", "mode.contrast": "Contrast",
		"bar.title.tokens": "Design tokens · GoWebFrame Widgets", "bar.title.controls": "Controls · GoWebFrame Widgets", "bar.title.widgets": "Widgets · GoWebFrame Widgets", "bar.title.charts": "Charts · GoWebFrame Widgets",
		"type.all": "All", "type.overlay": "Overlays", "type.navigation": "Navigation", "type.input": "Input", "type.feedback": "Feedback", "type.data": "Data", "type.layout": "Layout",
	}
}
