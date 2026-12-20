package charts

import (
	"maps"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// init lets the English text stand in for the chart strings when an application
// has not merged Catalog into its bundle.
func init() { kit.Fallback("ch.", func(string) map[string]string { return messagesEN }) }

// CatalogEN returns a copy of the English chart strings. An English-only program
// that merges it instead of Catalog links no other locale's table.
func CatalogEN() map[string]string { return maps.Clone(messagesEN) }

// Catalog returns a copy of the chart strings for a locale. Merge it into the
// application's i18n bundle.
func Catalog(locale string) map[string]string {
	switch locale {
	case "es":
		return maps.Clone(messagesES)
	case "ar":
		return maps.Clone(messagesAR)
	}
	return CatalogEN()
}

var messagesEN = map[string]string{
	"ch.hint":         "Use the arrow keys to move between values, Home and End to jump.",
	"ch.legend":       "Legend. Press a name to hide or show that series.",
	"ch.showdata":     "Show data",
	"ch.data":         "Data",
	"ch.empty":        "No data to show",
	"ch.name":         "{title}, {kind}",
	"ch.untitled":     "Untitled chart",
	"ch.series":       "Series {n}",
	"ch.point":        "{label}, {name}: {value}",
	"ch.value":        "{name}: {value}",
	"ch.total":        "Total",
	"ch.share":        "Share",
	"ch.category":     "Category",
	"ch.axis.x":       "X",
	"ch.axis.y":       "Y",
	"ch.value.col":    "Value",
	"ch.count":        "Count",
	"ch.range":        "Range",
	"ch.kind.line":    "line chart",
	"ch.kind.area":    "area chart",
	"ch.kind.bar":     "bar chart",
	"ch.kind.pie":     "pie chart",
	"ch.kind.donut":   "donut chart",
	"ch.kind.spark":   "sparkline",
	"ch.kind.scatter": "scatter chart",
	"ch.kind.gauge":   "gauge",
	"ch.kind.heat":    "heatmap",
	"ch.kind.hist":    "histogram",
	"ch.kind.radar":   "radar chart",
	"ch.kind.funnel":  "funnel chart",
	"ch.auto":         "{kind} of {n} values, from {min} to {max}.",
	"ch.auto.series":  "{kind} with {series} series of up to {n} values, from {min} to {max}.",
	"ch.heat.low":     "Low",
	"ch.heat.high":    "High",
	"ch.funnel.pct":   "{pct} of the first stage",
	"ch.gauge.read":   "Reading {value}",
	"ch.gauge.arc":    "{value} of {max}",
	"ch.gauge.band":   "Zone: {band}",
	"ch.dial.name":    "Dial indicator reading {value}",
	"ch.bin":          "{from} to {to}",
	"ch.other":        "Other",
}

var messagesES = map[string]string{
	"ch.hint":         "Usa las flechas para moverte entre valores y Inicio y Fin para saltar.",
	"ch.legend":       "Leyenda. Pulsa un nombre para ocultar o mostrar esa serie.",
	"ch.showdata":     "Mostrar datos",
	"ch.data":         "Datos",
	"ch.empty":        "No hay datos que mostrar",
	"ch.name":         "{title}, {kind}",
	"ch.untitled":     "Gráfico sin título",
	"ch.series":       "Serie {n}",
	"ch.point":        "{label}, {name}: {value}",
	"ch.value":        "{name}: {value}",
	"ch.total":        "Total",
	"ch.share":        "Proporción",
	"ch.category":     "Categoría",
	"ch.axis.x":       "X",
	"ch.axis.y":       "Y",
	"ch.value.col":    "Valor",
	"ch.count":        "Recuento",
	"ch.range":        "Rango",
	"ch.kind.line":    "gráfico de líneas",
	"ch.kind.area":    "gráfico de áreas",
	"ch.kind.bar":     "gráfico de barras",
	"ch.kind.pie":     "gráfico circular",
	"ch.kind.donut":   "gráfico de anillo",
	"ch.kind.spark":   "minigráfico",
	"ch.kind.scatter": "gráfico de dispersión",
	"ch.kind.gauge":   "indicador",
	"ch.kind.heat":    "mapa de calor",
	"ch.kind.hist":    "histograma",
	"ch.kind.radar":   "gráfico de radar",
	"ch.kind.funnel":  "gráfico de embudo",
	"ch.auto":         "{kind} de {n} valores, de {min} a {max}.",
	"ch.auto.series":  "{kind} con {series} series de hasta {n} valores, de {min} a {max}.",
	"ch.heat.low":     "Bajo",
	"ch.heat.high":    "Alto",
	"ch.funnel.pct":   "{pct} de la primera etapa",
	"ch.gauge.read":   "Lectura {value}",
	"ch.gauge.arc":    "{value} de {max}",
	"ch.gauge.band":   "Zona: {band}",
	"ch.dial.name":    "Indicador de esfera, lectura {value}",
	"ch.bin":          "{from} a {to}",
	"ch.other":        "Otros",
}

var messagesAR = map[string]string{
	"ch.hint":         "استخدم مفاتيح الأسهم للتنقل بين القيم، ومفتاحي البداية والنهاية للقفز.",
	"ch.legend":       "مفتاح الرسم. اضغط على اسم لإخفاء السلسلة أو إظهارها.",
	"ch.showdata":     "عرض البيانات",
	"ch.data":         "البيانات",
	"ch.empty":        "لا توجد بيانات للعرض",
	"ch.name":         "{title}، {kind}",
	"ch.untitled":     "رسم بياني بلا عنوان",
	"ch.series":       "السلسلة {n}",
	"ch.point":        "{label}، {name}: {value}",
	"ch.value":        "{name}: {value}",
	"ch.total":        "الإجمالي",
	"ch.share":        "الحصة",
	"ch.category":     "الفئة",
	"ch.axis.x":       "س",
	"ch.axis.y":       "ص",
	"ch.value.col":    "القيمة",
	"ch.count":        "العدد",
	"ch.range":        "المدى",
	"ch.kind.line":    "رسم بياني خطي",
	"ch.kind.area":    "رسم بياني مساحي",
	"ch.kind.bar":     "رسم بياني شريطي",
	"ch.kind.pie":     "رسم بياني دائري",
	"ch.kind.donut":   "رسم بياني حلقي",
	"ch.kind.spark":   "رسم خطي مصغّر",
	"ch.kind.scatter": "رسم بياني مبعثر",
	"ch.kind.gauge":   "مقياس",
	"ch.kind.heat":    "خريطة حرارية",
	"ch.kind.hist":    "مخطط تكراري",
	"ch.kind.radar":   "رسم بياني راداري",
	"ch.kind.funnel":  "رسم بياني قمعي",
	"ch.auto":         "{kind} من {n} قيم، من {min} إلى {max}.",
	"ch.auto.series":  "{kind} بـ {series} سلاسل وحتى {n} قيم، من {min} إلى {max}.",
	"ch.heat.low":     "منخفض",
	"ch.heat.high":    "مرتفع",
	"ch.funnel.pct":   "{pct} من المرحلة الأولى",
	"ch.gauge.read":   "القراءة {value}",
	"ch.gauge.arc":    "{value} من {max}",
	"ch.gauge.band":   "النطاق: {band}",
	"ch.dial.name":    "مؤشر القرص، القراءة {value}",
	"ch.bin":          "من {from} إلى {to}",
	"ch.other":        "أخرى",
}
