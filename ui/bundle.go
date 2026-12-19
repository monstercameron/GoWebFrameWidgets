package ui

import (
	"github.com/monstercameron/GoWebFrameWerks/i18n"

	"gowebframewidgets/kit"
	"gowebframewidgets/pages"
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
		for _, src := range []map[string]string{kit.Catalog(code), pages.Catalog(code), barCatalog(code)} {
			for k, v := range src {
				msgs[k] = v
			}
		}
		b.AddCatalog(code, i18n.Catalog{Messages: msgs, Plurals: kit.Plurals(code)})
	}
	return b
}

// barCatalog holds the strings of the top bar.
func barCatalog(locale string) map[string]string {
	switch locale {
	case "es":
		return map[string]string{
			"bar.pages": "Páginas", "bar.tokens": "Tokens de diseño", "bar.controls": "Controles", "bar.widgets": "Widgets",
			"bar.filters": "Filtros", "bar.type": "Tipo de widget", "bar.latest": "Solo novedades", "bar.news": "Novedades",
			"bar.language": "Idioma", "bar.releases": "versiones",
			"type.all": "Todos", "type.overlay": "Superposiciones", "type.navigation": "Navegación", "type.input": "Entrada", "type.feedback": "Respuesta",
		}
	case "ar":
		return map[string]string{
			"bar.pages": "الصفحات", "bar.tokens": "رموز التصميم", "bar.controls": "عناصر التحكم", "bar.widgets": "الأدوات",
			"bar.filters": "عوامل التصفية", "bar.type": "نوع الأداة", "bar.latest": "الجديد فقط", "bar.news": "الأخبار",
			"bar.language": "اللغة", "bar.releases": "إصدارات",
			"type.all": "الكل", "type.overlay": "الطبقات العلوية", "type.navigation": "التنقل", "type.input": "الإدخال", "type.feedback": "التنبيهات",
		}
	}
	return map[string]string{
		"bar.pages": "Pages", "bar.tokens": "Design tokens", "bar.controls": "Controls", "bar.widgets": "Widgets",
		"bar.filters": "Filters", "bar.type": "Widget type", "bar.latest": "Latest only", "bar.news": "News",
		"bar.language": "Language", "bar.releases": "releases",
		"type.all": "All", "type.overlay": "Overlays", "type.navigation": "Navigation", "type.input": "Input", "type.feedback": "Feedback",
	}
}
