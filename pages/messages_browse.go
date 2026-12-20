package pages

import "github.com/monstercameron/GoWebFrameWerks/i18n"

// browsePageMessages holds the strings of the search and category filter that
// the Controls, Widgets and Charts pages share, by locale. The Widgets page's
// own categories stay in widgetsPageMessages.
var browsePageMessages = map[string]map[string]string{
	"en": {
		"browse.placeholder": "Name, option or kind",
		"browse.hint":        "Try a name or an option such as OnChange. Press / to jump here.",
		"browse.clear":       "Clear search",
		"browse.empty.title": "Nothing matches",
		"browse.empty.text":  "No component matches this search and category. Check the spelling, try an option name such as OnChange, or clear the search.",

		"ctl.search":         "Search controls",
		"ctl.filter":         "Kind",
		"ctl.type.all":       "All",
		"ctl.type.action":    "Actions",
		"ctl.type.text":      "Text and values",
		"ctl.type.choice":    "Choice",
		"ctl.type.selection": "Selection",
		"ctl.type.range":     "Range",
		"ctl.type.display":   "Display",

		"wb.search": "Search widgets",

		"chp.search":            "Search charts",
		"chp.filter":            "Kind",
		"chp.type.all":          "All",
		"chp.type.trend":        "Trend",
		"chp.type.comparison":   "Comparison",
		"chp.type.whole":        "Part of whole",
		"chp.type.distribution": "Distribution",
		"chp.type.value":        "Single value",
	},
	"es": {
		"browse.placeholder": "Nombre, opción o tipo",
		"browse.hint":        "Prueba un nombre o una opción como OnChange. Pulsa / para venir aquí.",
		"browse.clear":       "Borrar búsqueda",
		"browse.empty.title": "Nada coincide",
		"browse.empty.text":  "Ningún componente coincide con esta búsqueda y categoría. Revisa la ortografía, prueba el nombre de una opción como OnChange o borra la búsqueda.",

		"ctl.search":         "Buscar controles",
		"ctl.filter":         "Tipo",
		"ctl.type.all":       "Todos",
		"ctl.type.action":    "Acciones",
		"ctl.type.text":      "Texto y valores",
		"ctl.type.choice":    "Elección",
		"ctl.type.selection": "Selección",
		"ctl.type.range":     "Rango",
		"ctl.type.display":   "Visualización",

		"wb.search": "Buscar widgets",

		"chp.search":            "Buscar gráficos",
		"chp.filter":            "Tipo",
		"chp.type.all":          "Todos",
		"chp.type.trend":        "Tendencia",
		"chp.type.comparison":   "Comparación",
		"chp.type.whole":        "Parte de un todo",
		"chp.type.distribution": "Distribución",
		"chp.type.value":        "Valor único",
	},
	"ar": {
		"browse.placeholder": "الاسم أو الخيار أو النوع",
		"browse.hint":        "جرّب اسمًا أو خيارًا مثل OnChange. اضغط / للانتقال إلى هنا.",
		"browse.clear":       "مسح البحث",
		"browse.empty.title": "لا توجد نتائج مطابقة",
		"browse.empty.text":  "لا يوجد مكوّن يطابق هذا البحث وهذه الفئة. تحقق من الإملاء أو جرّب اسم خيار مثل OnChange أو امسح البحث.",

		"ctl.search":         "البحث في عناصر التحكم",
		"ctl.filter":         "النوع",
		"ctl.type.all":       "الكل",
		"ctl.type.action":    "الإجراءات",
		"ctl.type.text":      "النص والقيم",
		"ctl.type.choice":    "الاختيار",
		"ctl.type.selection": "التحديد",
		"ctl.type.range":     "النطاق",
		"ctl.type.display":   "العرض",

		"wb.search": "البحث في الودجات",

		"chp.search":            "البحث في المخططات",
		"chp.filter":            "النوع",
		"chp.type.all":          "الكل",
		"chp.type.trend":        "الاتجاه",
		"chp.type.comparison":   "المقارنة",
		"chp.type.whole":        "جزء من الكل",
		"chp.type.distribution": "التوزيع",
		"chp.type.value":        "قيمة واحدة",
	},
}

// Plurals returns the page plural messages for a locale: how many components
// the search leaves on a page. Merge it with the kit's, as ui does, so the
// bundle holds both.
func Plurals(locale string) map[string]i18n.PluralForms {
	switch locale {
	case "es":
		return map[string]i18n.PluralForms{
			"ctl.shown": {One: "Se muestra {count} de {total} controles", Other: "Se muestran {count} de {total} controles"},
			"wb.shown":  {One: "Se muestra {count} de {total} widgets", Other: "Se muestran {count} de {total} widgets"},
			"chp.shown": {One: "Se muestra {count} de {total} gráficos", Other: "Se muestran {count} de {total} gráficos"},
		}
	case "ar":
		return map[string]i18n.PluralForms{
			"ctl.shown": {Zero: "لا يظهر أي عنصر تحكم من {total}", One: "يظهر عنصر تحكم واحد من {total}", Two: "يظهر عنصرا تحكم من {total}",
				Few: "تظهر {count} عناصر تحكم من {total}", Many: "يظهر {count} عنصر تحكم من {total}", Other: "يظهر {count} عنصر تحكم من {total}"},
			"wb.shown": {Zero: "لا تظهر أي ودجة من {total}", One: "تظهر ودجة واحدة من {total}", Two: "تظهر ودجتان من {total}",
				Few: "تظهر {count} ودجات من {total}", Many: "تظهر {count} ودجة من {total}", Other: "تظهر {count} ودجة من {total}"},
			"chp.shown": {Zero: "لا يظهر أي مخطط من {total}", One: "يظهر مخطط واحد من {total}", Two: "يظهر مخططان من {total}",
				Few: "تظهر {count} مخططات من {total}", Many: "يظهر {count} مخططًا من {total}", Other: "يظهر {count} مخططًا من {total}"},
		}
	}
	return map[string]i18n.PluralForms{
		"ctl.shown": {One: "{count} of {total} controls shown", Other: "{count} of {total} controls shown"},
		"wb.shown":  {One: "{count} of {total} widgets shown", Other: "{count} of {total} widgets shown"},
		"chp.shown": {One: "{count} of {total} charts shown", Other: "{count} of {total} charts shown"},
	}
}
