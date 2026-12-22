package kit

import (
	"maps"

	"github.com/monstercameron/GoWebFrameWerks/i18n"
)

// Catalog returns the strings the kit itself needs, keyed under "kit.". Merge
// it, and Plurals, into the application's i18n bundle.
func Catalog(locale string) map[string]string {
	switch locale {
	case "es":
		return catalogES()
	case "ar":
		return catalogAR()
	}
	return CatalogEN()
}

// CatalogEN returns only the English kit strings. An English-only program that
// merges it instead of Catalog links no other locale's table.
func CatalogEN() map[string]string {
	base := map[string]string{
		"kit.currency.invalid": "Enter a valid amount.", "kit.currency.preview": "= {amount}",
		"kit.required": "required", "kit.clear": "Clear", "kit.increase": "Increase", "kit.decrease": "Decrease",
		"kit.show": "Show", "kit.hide": "Hide", "kit.choosefile": "Choose file", "kit.nofile": "No file chosen",
		"kit.tabindents": "Tab inserts a tab character and Shift+Tab removes one. To leave the field from the keyboard, press Escape, then Tab.",
		"kit.presets":    "Preset colours", "kit.count": "{count} / {max}",
		"kit.file.position": "File {n}",
		"kit.file.too_many": "Choose fewer files.", "kit.file.too_large": "This file exceeds the size limit.", "kit.file.batch_large": "The selected files exceed the combined size limit.",
	}
	more := map[string]string{
		"kit.search": "Search", "kit.searching": "Searching", "kit.search.short": "Enter at least {min} characters to search.", "kit.rating.value": "{value} of {max}", "kit.rating.clear": "Clear rating",
		"kit.low": "Minimum", "kit.high": "Maximum", "kit.range.value": "{low} to {high}", "kit.cell": "{index} of {count}",
		"kit.nomatches": "No matches", "kit.options": "Show options", "kit.remove": "Remove {label}", "kit.selectall": "Select all",
		"kit.newtab": "opens in a new tab", "kit.maxreached": "Maximum of {max} reached", "kit.removed": "{label} removed", "kit.added": "{label} added",
		"kit.addedcount": "{count} added", "kit.moreselected": "Show {count} more", "kit.lessselected": "Show fewer", "kit.selectvisible": "Select visible", "kit.clearall": "Clear all", "kit.cleared": "All selections cleared", "kit.retry": "Retry",
		"kit.date.weekday":      "Choose a weekday.",
		"kit.selection.minimum": "Keep at least the required number of selections.",
		"kit.selection.maximum": "The selection limit has been reached.",
		"kit.duration.invalid":  "Enter a duration within the allowed range and step.",
		"kit.progress.active":   "In progress", "kit.progress.paused": "Paused", "kit.progress.failed": "Failed", "kit.progress.complete": "Complete",
		"kit.meter.low": "Low range", "kit.meter.mid": "Middle range", "kit.meter.high": "High range",
		"kit.meter.good": "Good range", "kit.meter.caution": "Use caution", "kit.meter.poor": "Outside preferred range",
		"kit.relative.now": "just now",
	}
	maps.Copy(base, more)
	maps.Copy(base, AdvancedControlCatalog("en"))
	return base
}

func catalogES() map[string]string {
	base := map[string]string{
		"kit.currency.invalid": "Escribe un importe válido.", "kit.currency.preview": "= {amount}",
		"kit.required": "obligatorio", "kit.clear": "Borrar", "kit.increase": "Aumentar", "kit.decrease": "Disminuir",
		"kit.show": "Mostrar", "kit.hide": "Ocultar", "kit.choosefile": "Elegir archivo", "kit.nofile": "Ningún archivo elegido",
		"kit.tabindents": "Tab inserta un carácter de tabulación y Mayús+Tab lo quita. Para salir del campo con el teclado, pulsa Escape y luego Tab.",
		"kit.presets":    "Colores predefinidos", "kit.count": "{count} / {max}",
		"kit.file.position": "Archivo {n}",
		"kit.file.too_many": "Elige menos archivos.", "kit.file.too_large": "Este archivo supera el límite de tamaño.", "kit.file.batch_large": "Los archivos elegidos superan el límite de tamaño total.",
	}
	more := map[string]string{
		"kit.search": "Buscar", "kit.searching": "Buscando", "kit.search.short": "Escribe al menos {min} caracteres para buscar.", "kit.rating.value": "{value} de {max}", "kit.rating.clear": "Borrar valoración",
		"kit.low": "Mínimo", "kit.high": "Máximo", "kit.range.value": "{low} a {high}", "kit.cell": "{index} de {count}",
		"kit.nomatches": "Sin coincidencias", "kit.options": "Mostrar opciones", "kit.remove": "Quitar {label}", "kit.selectall": "Seleccionar todo",
		"kit.newtab": "se abre en una pestaña nueva", "kit.maxreached": "Se alcanzó el máximo de {max}", "kit.removed": "{label} quitado", "kit.added": "{label} añadido",
		"kit.addedcount": "Se añadieron {count}", "kit.moreselected": "Mostrar {count} más", "kit.lessselected": "Mostrar menos", "kit.selectvisible": "Seleccionar visibles", "kit.clearall": "Borrar todo", "kit.cleared": "Se borraron todas las selecciones", "kit.retry": "Reintentar",
		"kit.date.weekday":      "Elige un día laborable.",
		"kit.selection.minimum": "Mantén al menos el número requerido de selecciones.",
		"kit.selection.maximum": "Se alcanzó el límite de selecciones.",
		"kit.duration.invalid":  "Introduce una duración dentro del rango y el incremento permitidos.",
		"kit.progress.active":   "En curso", "kit.progress.paused": "En pausa", "kit.progress.failed": "Fallido", "kit.progress.complete": "Completado",
		"kit.meter.low": "Rango bajo", "kit.meter.mid": "Rango medio", "kit.meter.high": "Rango alto",
		"kit.meter.good": "Rango adecuado", "kit.meter.caution": "Precaución", "kit.meter.poor": "Fuera del rango preferido",
		"kit.relative.now": "justo ahora",
	}
	maps.Copy(base, more)
	maps.Copy(base, AdvancedControlCatalog("es"))
	return base
}

func catalogAR() map[string]string {
	base := map[string]string{
		"kit.currency.invalid": "أدخل مبلغًا صحيحًا.", "kit.currency.preview": "= {amount}",
		"kit.required": "مطلوب", "kit.clear": "مسح", "kit.increase": "زيادة", "kit.decrease": "إنقاص",
		"kit.show": "إظهار", "kit.hide": "إخفاء", "kit.choosefile": "اختيار ملف", "kit.nofile": "لم يتم اختيار ملف",
		"kit.tabindents": "يُدخل مفتاح Tab محرف الجدولة، ويحذفه Shift+Tab. للخروج من الحقل بلوحة المفاتيح، اضغط Escape ثم Tab.",
		"kit.presets":    "ألوان جاهزة", "kit.count": "{count} من {max}",
		"kit.file.position": "الملف {n}",
		"kit.file.too_many": "اختر ملفات أقل.", "kit.file.too_large": "يتجاوز هذا الملف حد الحجم.", "kit.file.batch_large": "تتجاوز الملفات المختارة الحد الإجمالي للحجم.",
	}
	more := map[string]string{
		"kit.search": "بحث", "kit.searching": "جارٍ البحث", "kit.search.short": "أدخل {min} أحرف على الأقل للبحث.", "kit.rating.value": "{value} من {max}", "kit.rating.clear": "مسح التقييم",
		"kit.low": "الحد الأدنى", "kit.high": "الحد الأقصى", "kit.range.value": "{low} إلى {high}", "kit.cell": "{index} من {count}",
		"kit.nomatches": "لا توجد نتائج", "kit.options": "إظهار الخيارات", "kit.remove": "إزالة {label}", "kit.selectall": "تحديد الكل",
		"kit.newtab": "يفتح في علامة تبويب جديدة", "kit.maxreached": "تم بلوغ الحد الأقصى {max}", "kit.removed": "تمت إزالة {label}", "kit.added": "تمت إضافة {label}",
		"kit.addedcount": "تمت إضافة {count}", "kit.moreselected": "إظهار {count} إضافية", "kit.lessselected": "إظهار أقل", "kit.selectvisible": "تحديد الظاهر", "kit.clearall": "مسح الكل", "kit.cleared": "تم مسح كل الاختيارات", "kit.retry": "إعادة المحاولة",
		"kit.date.weekday":      "اختر يومًا من أيام الأسبوع.",
		"kit.selection.minimum": "أبقِ على الأقل العدد المطلوب من الاختيارات.",
		"kit.selection.maximum": "تم بلوغ الحد الأقصى للاختيارات.",
		"kit.duration.invalid":  "أدخل مدة ضمن النطاق والخطوة المسموح بهما.",
		"kit.progress.active":   "قيد التقدم", "kit.progress.paused": "متوقف مؤقتًا", "kit.progress.failed": "فشل", "kit.progress.complete": "مكتمل",
		"kit.meter.low": "النطاق المنخفض", "kit.meter.mid": "النطاق المتوسط", "kit.meter.high": "النطاق المرتفع",
		"kit.meter.good": "نطاق جيد", "kit.meter.caution": "توخ الحذر", "kit.meter.poor": "خارج النطاق المفضل",
		"kit.relative.now": "الآن",
	}
	maps.Copy(base, more)
	maps.Copy(base, AdvancedControlCatalog("ar"))
	return base
}

// PluralsEN returns only the English kit plural messages, for programs that
// have no other locale.
func PluralsEN() map[string]i18n.PluralForms {
	return map[string]i18n.PluralForms{"kit.files": {One: "{count} file chosen", Other: "{count} files chosen"}}
}

// Plurals returns the kit's plural messages for a locale.
func Plurals(locale string) map[string]i18n.PluralForms {
	switch locale {
	case "es":
		return map[string]i18n.PluralForms{"kit.files": {One: "{count} archivo elegido", Other: "{count} archivos elegidos"}}
	case "ar":
		return map[string]i18n.PluralForms{"kit.files": {
			Zero: "لم يتم اختيار ملفات", One: "تم اختيار ملف واحد", Two: "تم اختيار ملفين",
			Few: "تم اختيار {count} ملفات", Many: "تم اختيار {count} ملفًا", Other: "تم اختيار {count} ملف"}}
	}
	return PluralsEN()
}
